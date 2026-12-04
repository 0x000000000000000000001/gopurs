package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1228385150 = struct {
	P_position GRec_Main_3162655302
	P_value    int64
}

type GRec_Main_1995637998 = struct {
	P_actual   *Constructor_Data_Maybe_Just[GRec_Main_1228385150]
	P_expected *Constructor_Data_Maybe_Just[GRec_Main_1228385150]
}

type GRec_Main_302807310 = struct {
	P_actual   GRec_Main_1228385150
	P_expected GRec_Main_1228385150
}

type GRec_Main_3162655302 = struct {
	P_column int64
	P_line   int64
}

type GRec_Main_3323938798 = struct {
	P_actual   *Constructor_Data_Maybe_Just[int64]
	P_expected *Constructor_Data_Maybe_Just[int64]
}

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
}

var cache_Main_eqMaybe gopurs_runtime.Value
var once_Main_eqMaybe sync.Once

func Get_Main_eqMaybe() gopurs_runtime.Value {
	once_Main_eqMaybe.Do(func() {
		cache_Main_eqMaybe = Call_Data_Maybe_eqMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqMaybe
}

var cache_Main_showMaybe gopurs_runtime.Value
var once_Main_showMaybe sync.Once

func Get_Main_showMaybe() gopurs_runtime.Value {
	once_Main_showMaybe.Do(func() {
		cache_Main_showMaybe = Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main_showMaybe
}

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

var cache_Main_eqMaybe1 gopurs_runtime.Value
var once_Main_eqMaybe1 sync.Once

func Get_Main_eqMaybe1() gopurs_runtime.Value {
	once_Main_eqMaybe1.Do(func() {
		cache_Main_eqMaybe1 = Call_Data_Maybe_eqMaybe(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_positionIsSymbol(), Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_columnIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})))))
	})
	return cache_Main_eqMaybe1
}

var cache_Main_showMaybe1 gopurs_runtime.Value
var once_Main_showMaybe1 sync.Once

func Get_Main_showMaybe1() gopurs_runtime.Value {
	once_Main_showMaybe1.Do(func() {
		cache_Main_showMaybe1 = Call_Data_Maybe_showMaybe(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))))
	})
	return cache_Main_showMaybe1
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_positionIsSymbol(), Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_columnIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))))
	})
	return cache_Main_eqRec1
}

func Get_Main_namedCallback() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(input_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_namedCallback(UnboxRec_Main_1228385150(input_0_box))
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
			_v := Call_Main_consume(callback_0_box, UnboxRec_Main_1228385150(input_1_box))
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_choose() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(flag_0_box gopurs_runtime.Value, left_1_box gopurs_runtime.Value, right_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1228385150(Call_Main_choose((flag_0_box.IntVal) != (0), UnboxRec_Main_1228385150(left_1_box), UnboxRec_Main_1228385150(right_2_box)))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__callback_fn_1 := Get_Effect_Ref_go__new()
		__callback_arg_2 := GRec_Main_1228385150{GRec_Main_3162655302{int64(2), int64(3)}, int64(7)}
		__local_var_0_0 := func(__native_callback func(GRec_Main_1228385150) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_2)
			}
			return gopurs_runtime.Apply(__callback_fn_1, BoxRec_Main_1228385150(__callback_arg_2))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1228385150) gopurs_runtime.Value](__callback_fn_1))
		inputRef_1_3 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_5 := gopurs_runtime.AsEffectRef(inputRef_1_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		input_2_4 := refRd_val_5
		callbackRef_3_6 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t7 gopurs_runtime.Value
			{
				if (gopurs_runtime.RecordGet(token_3, "value").IntVal) > (int64(0)) {
					__t7 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(token_3, "value").IntVal, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(token_3, "position"), "column").IntVal))})}
					goto end_branch_7
				}
			}
			{
				__t7 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}
		end_branch_7:
			return __t7
		}), func(token_3 GRec_Main_1228385150) gopurs_runtime.Value {
			var __t8 gopurs_runtime.Value
			{
				if (token_3.P_value) > (int64(0)) {
					__t8 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(gopurs_runtime.IntAdd(token_3.P_value, token_3.P_position.P_column))})}
					goto end_branch_8
				}
			}
			{
				__t8 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}
		end_branch_8:
			return __t8
		}))
		refRd_st_10 := gopurs_runtime.AsEffectRef(callbackRef_3_6)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		callback_4_9 := refRd_val_10
		_ = callback_4_9
		_dollar___unused_5_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqMaybe()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showMaybe())), BoxRec_Main_3323938798(GRec_Main_3323938798{func() *Constructor_Data_Maybe_Just[int64] {
			_v := Call_Main_consume(callback_4_9, UnboxRec_Main_1228385150(input_2_4))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[int64]{Rc: 1, V0: _v.V0.IntVal}
			}
			return nil
		}(), (&Constructor_Data_Maybe_Just[int64]{1, int64(9)})}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_11
		_dollar___unused_6_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqMaybe()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showMaybe())), BoxRec_Main_3323938798(GRec_Main_3323938798{func() *Constructor_Data_Maybe_Just[int64] {
			_v := Call_Main_consume(callback_4_9, UnboxRec_Main_1228385150(gopurs_runtime.RecordUpdate1(input_2_4, "value", gopurs_runtime.Int(int64(0)))))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[int64]{Rc: 1, V0: _v.V0.IntVal}
			}
			return nil
		}(), Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_12
		identityRef_7_13 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: token_7})}
		}), func(token_7 GRec_Main_1228385150) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: BoxRec_Main_1228385150(token_7)})}
		}))
		refRd_st_15 := gopurs_runtime.AsEffectRef(identityRef_7_13)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		identity_8_14 := refRd_val_15
		_ = identity_8_14
		_dollar___unused_9_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqMaybe1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showMaybe1())), BoxRec_Main_1995637998(GRec_Main_1995637998{func() *Constructor_Data_Maybe_Just[struct {
			P_position struct {
				P_column int64
				P_line   int64
			}
			P_value int64
		}] {
			_v := Call_Main_consume(identity_8_14, UnboxRec_Main_1228385150(input_2_4))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[struct {
					P_position struct {
						P_column int64
						P_line   int64
					}
					P_value int64
				}]{Rc: 1, V0: UnboxRec_Main_1228385150(_v.V0)}
			}
			return nil
		}(), (&Constructor_Data_Maybe_Just[GRec_Main_1228385150]{1, UnboxRec_Main_1228385150(input_2_4)})}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_16
		namedRef_10_17 := gopurs_runtime.NewEffectRef(Get_Main_namedCallback())
		refRd_st_19 := gopurs_runtime.AsEffectRef(namedRef_10_17)
		refRd_st_19.Mu.Lock()
		refRd_val_19 := refRd_st_19.Val
		refRd_st_19.Mu.Unlock()
		named_11_18 := refRd_val_19
		partialRef_12_20 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_consume(), named_11_18))
		refRd_st_22 := gopurs_runtime.AsEffectRef(partialRef_12_20)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		partial_13_21 := refRd_val_22
		__callback_fn_24 := partial_13_21
		__callback_arg_25 := input_2_4
		_dollar___unused_14_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqMaybe()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showMaybe())), BoxRec_Main_3323938798(GRec_Main_3323938798{Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(__callback_fn_24, __callback_arg_25))), (&Constructor_Data_Maybe_Just[int64]{1, int64(10)})}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_23
		factoryRef_15_26 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Func(func(offset_16 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(token_15, "value").IntVal, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(token_15, "position"), "line").IntVal), offset_16.IntVal))
			})})}
		}), func(token_15 GRec_Main_1228385150) gopurs_runtime.Value {
			__fcap_27 := token_15.P_position
			_ = __fcap_27
			__fcap_28 := token_15.P_value
			_ = __fcap_28
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Func(func(offset_16 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(__fcap_28, __fcap_27.P_line), offset_16.IntVal))
			})})}
		}))
		refRd_st_30 := gopurs_runtime.AsEffectRef(factoryRef_15_26)
		refRd_st_30.Mu.Lock()
		refRd_val_30 := refRd_st_30.Val
		refRd_st_30.Mu.Unlock()
		factory_16_29 := refRd_val_30
		v_17_31 := Call_Main_consume(factory_16_29, UnboxRec_Main_1228385150(input_2_4))
		_ = v_17_31
		var __t37 gopurs_runtime.Value
		{
			if !v_17_31.V1 {
				__t37 = gopurs_runtime.Apply(gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), BoxRec_Main_4106090606(GRec_Main_4106090606{false, true})), gopurs_runtime.Value{})
				goto end_branch_37
			}
		}
		{
			if v_17_31.V1 {
				closureRef_18_33 := gopurs_runtime.NewEffectRef(v_17_31.V0)
				refRd_st_35 := gopurs_runtime.AsEffectRef(closureRef_18_33)
				refRd_st_35.Mu.Lock()
				refRd_val_35 := refRd_st_35.Val
				refRd_st_35.Mu.Unlock()
				saved_19_34 := refRd_val_35
				_dollar___unused_20_36 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(saved_19_34, gopurs_runtime.Int(int64(4))).IntVal, int64(14)}), gopurs_runtime.Value{})
				_ = _dollar___unused_20_36
				__t37 = gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(saved_19_34, gopurs_runtime.Int(int64(5))).IntVal, int64(15)}), gopurs_runtime.Value{})
				goto end_branch_37
			}
		}
		{
			__t37 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_37:
		_dollar___unused_18_32 := __t37
		_ = _dollar___unused_18_32
		flagRef_19_38 := gopurs_runtime.NewEffectRef(gopurs_runtime.Bool(true))
		refRd_st_40 := gopurs_runtime.AsEffectRef(flagRef_19_38)
		refRd_st_40.Mu.Lock()
		refRd_val_40 := refRd_st_40.Val
		refRd_st_40.Mu.Unlock()
		flag_20_39 := refRd_val_40
		other_21_41 := gopurs_runtime.RecordUpdate1(input_2_4, "value", gopurs_runtime.Int(int64(12)))
		_dollar___unused_22_42 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))))), BoxRec_Main_302807310(GRec_Main_302807310{Call_Main_choose((flag_20_39.IntVal) != (0), UnboxRec_Main_1228385150(input_2_4), UnboxRec_Main_1228385150(other_21_41)), UnboxRec_Main_1228385150(input_2_4)}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_42
		_dollar___unused_23_43 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))))), BoxRec_Main_302807310(GRec_Main_302807310{Call_Main_choose(((flag_20_39.IntVal) != (0)) != (true), UnboxRec_Main_1228385150(input_2_4), UnboxRec_Main_1228385150(other_21_41)), UnboxRec_Main_1228385150(other_21_41)}), gopurs_runtime.Value{})
		_ = _dollar___unused_23_43
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_namedCallback(input_0 GRec_Main_1228385150) struct {
	V0 int64
	V1 bool
} {
	return struct {
		V0 int64
		V1 bool
	}{gopurs_runtime.IntAdd(input_0.P_value, input_0.P_position.P_line), true}
}

func Call_Main_consume(callback_0 gopurs_runtime.Value, input_1 GRec_Main_1228385150) struct {
	V0 gopurs_runtime.Value
	V1 bool
} {
	__callback_fn_0 := callback_0
	_ = __callback_fn_0
	__callback_arg_1 := input_1
	_ = __callback_arg_1
	return func() struct {
		V0 gopurs_runtime.Value
		V1 bool
	} { _v := func(__native_callback func(struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_1228385150(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}) gopurs_runtime.Value](__callback_fn_0)); if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
		return struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
	}; return struct {
		V0 gopurs_runtime.Value
		V1 bool
	}{V0: gopurs_runtime.Value{}, V1: false} }()
}

func Call_Main_choose(flag_0 bool, left_1 GRec_Main_1228385150, right_2 GRec_Main_1228385150) GRec_Main_1228385150 {
	var __t0 struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}
	{
		if flag_0 {
			__t0 = left_1
			goto end_branch_0
		}
	}
	{
		__t0 = right_2
	}
end_branch_0:
	return __t0
}

func Rebox_Main_1170268447_3094389156(in *Constructor_Data_Maybe_Just[int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	return out
}

func Rebox_Main_1298836949_3094389156(in *Constructor_Data_Maybe_Just[GRec_Main_1228385150]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = BoxRec_Main_1228385150(in.V0)
	return out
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

func Rebox_Main_1386611502_2818770644(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_823900094(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[GRec_Main_1228385150]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}]])(unsafe.Pointer(in))
}

func Rebox_Main_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[int64]{}
	out.V0 = in.V0.IntVal
	return out
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2737952170(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[bool])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2775410910(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[GRec_Main_1228385150]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}]])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2983580639(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[GRec_Main_1228385150] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_3960201844(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[int64]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[int64]])(unsafe.Pointer(in))
}

func UnboxRec_Main_1228385150(orig gopurs_runtime.Value) GRec_Main_1228385150 {
	_ = orig
	clone := struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}{}
	clone.P_position = UnboxRec_Main_3162655302(gopurs_runtime.RecordGet(orig, "position"))
	clone.P_value = gopurs_runtime.RecordGet(orig, "value").IntVal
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
		if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
			clone.P_column = recordProjection_value0
			clone.P_line = recordProjection_value1
			return clone
		}
	}
	clone.P_column = gopurs_runtime.RecordGet(orig, "column").IntVal
	clone.P_line = gopurs_runtime.RecordGet(orig, "line").IntVal
	return clone
}

func BoxRec_Main_1228385150(orig GRec_Main_1228385150) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("position", "value", BoxRec_Main_3162655302(orig.P_position), gopurs_runtime.Int(orig.P_value))
}

func BoxRec_Main_1995637998(orig GRec_Main_1995637998) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_1298836949_3094389156(orig.P_actual))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_1298836949_3094389156(orig.P_expected))})
}

func BoxRec_Main_302807310(orig GRec_Main_302807310) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", BoxRec_Main_1228385150(orig.P_actual), BoxRec_Main_1228385150(orig.P_expected))
}

func BoxRec_Main_3162655302(orig GRec_Main_3162655302) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("column", "line", gopurs_runtime.Int(orig.P_column), gopurs_runtime.Int(orig.P_line))
}

func BoxRec_Main_3323938798(orig GRec_Main_3323938798) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_1170268447_3094389156(orig.P_actual))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_1170268447_3094389156(orig.P_expected))})
}

func BoxRec_Main_3451133678(orig GRec_Main_3451133678) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(orig.P_actual), gopurs_runtime.Int(orig.P_expected))
}

func BoxRec_Main_4106090606(orig GRec_Main_4106090606) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(orig.P_actual), gopurs_runtime.Bool(orig.P_expected))
}
