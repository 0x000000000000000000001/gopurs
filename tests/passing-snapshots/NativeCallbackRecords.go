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

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

var cache_Main_bind1 gopurs_runtime.Value
var once_Main_bind1 sync.Once

func Get_Main_bind1() gopurs_runtime.Value {
	once_Main_bind1.Do(func() {
		cache_Main_bind1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind1
}

func Get_Main_greaterThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_greaterThan(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

var cache_Main_bind2 gopurs_runtime.Value
var once_Main_bind2 sync.Once

func Get_Main_bind2() gopurs_runtime.Value {
	once_Main_bind2.Do(func() {
		cache_Main_bind2 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind2
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__374790306()
}

var cache_Main_bind3 gopurs_runtime.Value
var once_Main_bind3 sync.Once

func Get_Main_bind3() gopurs_runtime.Value {
	once_Main_bind3.Do(func() {
		cache_Main_bind3 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind3
}

var cache_Main_bind4 gopurs_runtime.Value
var once_Main_bind4 sync.Once

func Get_Main_bind4() gopurs_runtime.Value {
	once_Main_bind4.Do(func() {
		cache_Main_bind4 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind4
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

var cache_Main_valueIsSymbol gopurs_runtime.Value
var once_Main_valueIsSymbol sync.Once

func Get_Main_valueIsSymbol() gopurs_runtime.Value {
	once_Main_valueIsSymbol.Do(func() {
		cache_Main_valueIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("value", 5)
		}))
	})
	return cache_Main_valueIsSymbol
}

var cache_Main_positionIsSymbol gopurs_runtime.Value
var once_Main_positionIsSymbol sync.Once

func Get_Main_positionIsSymbol() gopurs_runtime.Value {
	once_Main_positionIsSymbol.Do(func() {
		cache_Main_positionIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("position", 8)
		}))
	})
	return cache_Main_positionIsSymbol
}

var cache_Main_lineIsSymbol gopurs_runtime.Value
var once_Main_lineIsSymbol sync.Once

func Get_Main_lineIsSymbol() gopurs_runtime.Value {
	once_Main_lineIsSymbol.Do(func() {
		cache_Main_lineIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("line", 4)
		}))
	})
	return cache_Main_lineIsSymbol
}

var cache_Main_columnIsSymbol gopurs_runtime.Value
var once_Main_columnIsSymbol sync.Once

func Get_Main_columnIsSymbol() gopurs_runtime.Value {
	once_Main_columnIsSymbol.Do(func() {
		cache_Main_columnIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("column", 6)
		}))
	})
	return cache_Main_columnIsSymbol
}

var cache_Main_eqRowCons1 gopurs_runtime.Value
var once_Main_eqRowCons1 sync.Once

func Get_Main_eqRowCons1() gopurs_runtime.Value {
	once_Main_eqRowCons1.Do(func() {
		cache_Main_eqRowCons1 = func() gopurs_runtime.Value {
			orig := struct {
				P_eqRecord gopurs_runtime.Value
			}{gopurs_runtime.Func3(func(v_0 gopurs_runtime.Value, ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_1, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_2, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_1, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_2, "position"), "line").IntVal))) && ((gopurs_runtime.RecordGet(ra_1, "value").IntVal) == (gopurs_runtime.RecordGet(rb_2, "value").IntVal)))
			})}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_eqRecord)
		}()
	})
	return cache_Main_eqRowCons1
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
		cache_Main_showRecordFieldsCons = Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))
	})
	return cache_Main_showRecordFieldsCons
}

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__640907996()
}

var cache_Main_bind5 gopurs_runtime.Value
var once_Main_bind5 sync.Once

func Get_Main_bind5() gopurs_runtime.Value {
	once_Main_bind5.Do(func() {
		cache_Main_bind5 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind5
}

var cache_Main_bind6 gopurs_runtime.Value
var once_Main_bind6 sync.Once

func Get_Main_bind6() gopurs_runtime.Value {
	once_Main_bind6.Do(func() {
		cache_Main_bind6 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind6
}

var cache_Main_bind7 gopurs_runtime.Value
var once_Main_bind7 sync.Once

func Get_Main_bind7() gopurs_runtime.Value {
	once_Main_bind7.Do(func() {
		cache_Main_bind7 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind7
}

var cache_Main_bind8 gopurs_runtime.Value
var once_Main_bind8 sync.Once

func Get_Main_bind8() gopurs_runtime.Value {
	once_Main_bind8.Do(func() {
		cache_Main_bind8 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind8
}

func Get_Main_assertEqual2() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2127306453()
}

var cache_Main_bind9 gopurs_runtime.Value
var once_Main_bind9 sync.Once

func Get_Main_bind9() gopurs_runtime.Value {
	once_Main_bind9.Do(func() {
		cache_Main_bind9 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind9
}

var cache_Main_bind10 gopurs_runtime.Value
var once_Main_bind10 sync.Once

func Get_Main_bind10() gopurs_runtime.Value {
	once_Main_bind10.Do(func() {
		cache_Main_bind10 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind10
}

func Get_Main_assertEqual3() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2867988789()
}

var cache_Main_bind11 gopurs_runtime.Value
var once_Main_bind11 sync.Once

func Get_Main_bind11() gopurs_runtime.Value {
	once_Main_bind11.Do(func() {
		cache_Main_bind11 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind11
}

var cache_Main_bind12 gopurs_runtime.Value
var once_Main_bind12 sync.Once

func Get_Main_bind12() gopurs_runtime.Value {
	once_Main_bind12.Do(func() {
		cache_Main_bind12 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind12
}

func Get_Main_assertEqual4() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2832848779()
}

func Get_Main_not() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolNot()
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

func Get_Main_consume__186119419() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(callback_0_box gopurs_runtime.Value, input_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_consume__186119419(callback_0_box, UnboxRec_Main_1228385150(input_1_box))
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_consume__3591009769() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(callback_0_box gopurs_runtime.Value, input_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_consume__3591009769(callback_0_box, UnboxRec_Main_1228385150(input_1_box))
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: BoxRec_Main_1228385150(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_consume__3961633801() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(callback_0_box gopurs_runtime.Value, input_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_consume__3961633801(callback_0_box, UnboxRec_Main_1228385150(input_1_box))
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func(nativeFn func(int64) int64) gopurs_runtime.Value {
					return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Int(nativeFn(boxFnArg0.IntVal))
					}), nativeFn)
				}(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_consume__775892937() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(callback_0_box gopurs_runtime.Value, input_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_consume__775892937(callback_0_box, UnboxRec_Main_1228385150(input_1_box))
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)})}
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
		inputRef_0_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_1228385150(GRec_Main_1228385150{GRec_Main_3162655302{int64(2), int64(3)}, int64(7)}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(inputRef_0_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		input_1_1 := refRd_val_2
		callbackRef_2_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			{
				if (gopurs_runtime.RecordGet(token_2, "value").IntVal) > (int64(0)) {
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(token_2, "value").IntVal, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(token_2, "position"), "column").IntVal))}))}
					goto end_branch_4
				}
			}
			{
				__t4 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}
		end_branch_4:
			return __t4
		}), func(token_2 GRec_Main_1228385150) gopurs_runtime.Value {
			var __t5 gopurs_runtime.Value
			{
				if (token_2.P_value) > (int64(0)) {
					__t5 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(gopurs_runtime.IntAdd(token_2.P_value, token_2.P_position.P_column))}))}
					goto end_branch_5
				}
			}
			{
				__t5 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}
		end_branch_5:
			return __t5
		}))
		refRd_st_7 := gopurs_runtime.AsEffectRef(callbackRef_2_3)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		callback_3_6 := refRd_val_7
		__callback_fn_9 := callback_3_6
		__callback_arg_10 := input_1_1
		_dollar___unused_4_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__374790306(GRec_Main_3323938798{Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(__callback_fn_9, __callback_arg_10))), (&Constructor_Data_Maybe_Just[int64]{1, int64(9)})}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_8
		__callback_fn_12 := callback_3_6
		__callback_arg_13 := gopurs_runtime.RecordUpdate1(input_1_1, "value", gopurs_runtime.Int(int64(0)))
		_dollar___unused_5_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__374790306(GRec_Main_3323938798{Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(__callback_fn_12, __callback_arg_13))), Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_11
		identityRef_6_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, token_6}))}
		}), func(token_6 GRec_Main_1228385150) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, BoxRec_Main_1228385150(token_6)}))}
		}))
		refRd_st_16 := gopurs_runtime.AsEffectRef(identityRef_6_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		identity_7_15 := refRd_val_16
		__callback_fn_18 := identity_7_15
		__callback_arg_19 := input_1_1
		_dollar___unused_8_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__640907996(struct {
			P_actual   *Constructor_Data_Maybe_Just[GRec_Main_1228385150]
			P_expected *Constructor_Data_Maybe_Just[GRec_Main_1228385150]
		}{Rebox_Main_3094389156_1298836949(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(__callback_fn_18, __callback_arg_19))), (&Constructor_Data_Maybe_Just[GRec_Main_1228385150]{1, UnboxRec_Main_1228385150(input_1_1)})}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_17
		namedRef_9_20 := gopurs_runtime.NewEffectRef(Get_Main_namedCallback())
		refRd_st_22 := gopurs_runtime.AsEffectRef(namedRef_9_20)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		named_10_21 := refRd_val_22
		partialRef_11_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(input_11 gopurs_runtime.Value) gopurs_runtime.Value {
			__callback_fn_24 := named_10_21
			__callback_arg_25 := input_11
			return gopurs_runtime.Apply(__callback_fn_24, __callback_arg_25)
		}), func(input_11 GRec_Main_1228385150) gopurs_runtime.Value {
			__callback_fn_26 := named_10_21
			__callback_arg_27 := input_11
			return func(__native_callback func(GRec_Main_1228385150) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_27)
				}
				return gopurs_runtime.Apply(__callback_fn_26, BoxRec_Main_1228385150(__callback_arg_27))
			}(gopurs_runtime.FunctionData[func(GRec_Main_1228385150) gopurs_runtime.Value](__callback_fn_26))
		}))
		refRd_st_29 := gopurs_runtime.AsEffectRef(partialRef_11_23)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		partial_12_28 := refRd_val_29
		__callback_fn_31 := partial_12_28
		__callback_arg_32 := input_1_1
		_dollar___unused_13_30 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__374790306(GRec_Main_3323938798{Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(__callback_fn_31, __callback_arg_32))), (&Constructor_Data_Maybe_Just[int64]{1, int64(10)})}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_30
		factoryRef_14_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_14 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(offset_15 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(token_14, "value").IntVal, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(token_14, "position"), "line").IntVal), offset_15.IntVal))
			}), func(offset_15 int64) int64 {
				return gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(token_14, "value").IntVal, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(token_14, "position"), "line").IntVal), offset_15)
			})}))}
		}), func(token_14 GRec_Main_1228385150) gopurs_runtime.Value {
			__fcap_34 := token_14.P_position
			__fcap_35 := token_14.P_value
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(offset_15 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(__fcap_35, __fcap_34.P_line), offset_15.IntVal))
			}), func(offset_15 int64) int64 {
				return gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(__fcap_35, __fcap_34.P_line), offset_15)
			})}))}
		}))
		refRd_st_37 := gopurs_runtime.AsEffectRef(factoryRef_14_33)
		refRd_st_37.Mu.Lock()
		refRd_val_37 := refRd_st_37.Val
		refRd_st_37.Mu.Unlock()
		factory_15_36 := refRd_val_37
		__callback_fn_39 := factory_15_36
		__callback_arg_40 := input_1_1
		v_16_38 := gopurs_runtime.Apply(__callback_fn_39, __callback_arg_40)
		_ = v_16_38
		var __t46 gopurs_runtime.Value
		{
			if v_16_38.Type == 9 && v_16_38.IntVal == 930809136 && v_16_38.UnsafePtr == nil {
				__t46 = gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", struct {
					P_actual   bool
					P_expected bool
				}{false, true}), gopurs_runtime.Value{})
				goto end_branch_46
			}
		}
		{
			if v_16_38.Type == 9 && v_16_38.IntVal == 930809136 && v_16_38.UnsafePtr != nil {
				closureRef_17_42 := gopurs_runtime.NewEffectRef((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_16_38.UnsafePtr).V0)
				refRd_st_44 := gopurs_runtime.AsEffectRef(closureRef_17_42)
				refRd_st_44.Mu.Lock()
				refRd_val_44 := refRd_st_44.Val
				refRd_st_44.Mu.Unlock()
				saved_18_43 := refRd_val_44
				_dollar___unused_19_45 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(saved_18_43, gopurs_runtime.Int(int64(4))).IntVal, int64(14)}), gopurs_runtime.Value{})
				_ = _dollar___unused_19_45
				__t46 = gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(saved_18_43, gopurs_runtime.Int(int64(5))).IntVal, int64(15)}), gopurs_runtime.Value{})
				goto end_branch_46
			}
		}
		{
			__t46 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_46:
		_dollar___unused_17_41 := __t46
		_ = _dollar___unused_17_41
		flagRef_18_47 := gopurs_runtime.NewEffectRef(gopurs_runtime.Bool(true))
		refRd_st_49 := gopurs_runtime.AsEffectRef(flagRef_18_47)
		refRd_st_49.Mu.Lock()
		refRd_val_49 := refRd_st_49.Val
		refRd_st_49.Mu.Unlock()
		flag_19_48 := refRd_val_49
		other_20_50 := gopurs_runtime.RecordUpdate1(input_1_1, "value", gopurs_runtime.Int(int64(12)))
		_dollar___unused_21_51 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3781821398(Rebox_Main_1386611502_3179957759(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_0())), "", GRec_Main_302807310{Call_Main_choose((flag_19_48.IntVal) != (0), UnboxRec_Main_1228385150(input_1_1), UnboxRec_Main_1228385150(other_20_50)), UnboxRec_Main_1228385150(input_1_1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_51
		_dollar___unused_22_52 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3781821398(Rebox_Main_1386611502_3179957759(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_1())), "", GRec_Main_302807310{Call_Main_choose(((flag_19_48.IntVal) != (0)) != (true), UnboxRec_Main_1228385150(input_1_1), UnboxRec_Main_1228385150(other_20_50)), UnboxRec_Main_1228385150(other_20_50)}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_52
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
	})
	return cache_Main___cached_dict_1
}

func Call_Main_greaterThan(a1_0 int64, a2_1 int64) bool {
	return (a1_0) > (a2_1)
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

func Call_Main_consume__186119419(callback_0 gopurs_runtime.Value, input_1 GRec_Main_1228385150) struct {
	V0 int64
	V1 bool
} {
	__callback_fn_0 := callback_0
	_ = __callback_fn_0
	__callback_arg_1 := input_1
	_ = __callback_arg_1
	return func() struct {
		V0 int64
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
			V0 int64
			V1 bool
		}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0.IntVal, V1: true}
	}; return struct {
		V0 int64
		V1 bool
	}{V0: int64(0), V1: false} }()
}

func Call_Main_consume__3591009769(callback_0 gopurs_runtime.Value, input_1 GRec_Main_1228385150) struct {
	V0 GRec_Main_1228385150
	V1 bool
} {
	__callback_fn_0 := callback_0
	_ = __callback_fn_0
	__callback_arg_1 := input_1
	_ = __callback_arg_1
	return func() struct {
		V0 struct {
			P_position struct {
				P_column int64
				P_line   int64
			}
			P_value int64
		}
		V1 bool
	} {
		_v := func(__native_callback func(struct {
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
		}) gopurs_runtime.Value](__callback_fn_0))
		if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
			return struct {
				V0 struct {
					P_position struct {
						P_column int64
						P_line   int64
					}
					P_value int64
				}
				V1 bool
			}{V0: UnboxRec_Main_1228385150((*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0), V1: true}
		}
		return struct {
			V0 struct {
				P_position struct {
					P_column int64
					P_line   int64
				}
				P_value int64
			}
			V1 bool
		}{V0: struct {
			P_position struct {
				P_column int64
				P_line   int64
			}
			P_value int64
		}{}, V1: false}
	}()
}

func Call_Main_consume__3961633801(callback_0 gopurs_runtime.Value, input_1 GRec_Main_1228385150) struct {
	V0 func(int64) int64
	V1 bool
} {
	__callback_fn_0 := callback_0
	_ = __callback_fn_0
	__callback_arg_1 := input_1
	_ = __callback_arg_1
	return func() struct {
		V0 func(int64) int64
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
			V0 func(int64) int64
			V1 bool
		}{V0: func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}((*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0), V1: true}
	}; return struct {
		V0 func(int64) int64
		V1 bool
	}{V0: nil, V1: false} }()
}

func Call_Main_consume__775892937(callback_0 gopurs_runtime.Value, input_1 GRec_Main_1228385150) struct {
	V0 int64
	V1 bool
} {
	__callback_fn_0 := callback_0
	_ = __callback_fn_0
	__callback_arg_1 := input_1
	_ = __callback_arg_1
	return func() struct {
		V0 int64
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
			V0 int64
			V1 bool
		}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0.IntVal, V1: true}
	}; return struct {
		V0 int64
		V1 bool
	}{V0: int64(0), V1: false} }()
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

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("position", "value")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("column", "line")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_1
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

func Rebox_Main_1386611502_3179957759(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[GRec_Main_1228385150] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}])(unsafe.Pointer(in))
}

func Rebox_Main_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[int64]{}
	out.V0 = in.V0.IntVal
	return out
}

func Rebox_Main_3094389156_1298836949(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[GRec_Main_1228385150] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}]{}
	out.V0 = UnboxRec_Main_1228385150(in.V0)
	return out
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_1() || (recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line") {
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
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, BoxRec_Main_3162655302(orig.P_position), gopurs_runtime.Int(orig.P_value))
}

func BoxRec_Main_3162655302(orig GRec_Main_3162655302) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_column), gopurs_runtime.Int(orig.P_line))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("eqRecord")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("position", "value")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys2("column", "line")
