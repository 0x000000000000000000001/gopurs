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

var cache_Main_eqMaybe gopurs_runtime.Value
var once_Main_eqMaybe sync.Once

func Get_Main_eqMaybe() gopurs_runtime.Value {
	once_Main_eqMaybe.Do(func() {
		cache_Main_eqMaybe = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3960201844_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.Bool((y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr == nil))
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Bool((x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr != nil) && ((y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(x_0.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(y_1.UnsafePtr).V0.IntVal))))
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main_eqMaybe
}

var cache_Main_showMaybe gopurs_runtime.Value
var once_Main_showMaybe sync.Once

func Get_Main_showMaybe() gopurs_runtime.Value {
	once_Main_showMaybe.Do(func() {
		cache_Main_showMaybe = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_0.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main_showMaybe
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

var cache_Main_eqMaybe1 gopurs_runtime.Value
var once_Main_eqMaybe1 sync.Once

func Get_Main_eqMaybe1() gopurs_runtime.Value {
	once_Main_eqMaybe1.Do(func() {
		cache_Main_eqMaybe1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2775410910_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[GRec_Main_1228385150]]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.Bool((y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr == nil))
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Bool((x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr != nil) && ((y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr != nil) && ((((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(x_0.UnsafePtr).V0, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(y_1.UnsafePtr).V0, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(x_0.UnsafePtr).V0, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(y_1.UnsafePtr).V0, "position"), "line").IntVal))) && ((gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(x_0.UnsafePtr).V0, "value").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(y_1.UnsafePtr).V0, "value").IntVal)))))
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main_eqMaybe1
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

var cache_Main_showMaybe1 gopurs_runtime.Value
var once_Main_showMaybe1 sync.Once

func Get_Main_showMaybe1() gopurs_runtime.Value {
	once_Main_showMaybe1.Do(func() {
		cache_Main_showMaybe1 = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_823900094_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[GRec_Main_1228385150]]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 930809136 && v_1.UnsafePtr != nil {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "show"), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					if v_1.Type == 9 && v_1.IntVal == 930809136 && v_1.UnsafePtr == nil {
						__t1 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})})))}
		}()
	})
	return cache_Main_showMaybe1
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2983580639_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1228385150]{1, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "line").IntVal))) && ((gopurs_runtime.RecordGet(ra_0, "value").IntVal) == (gopurs_runtime.RecordGet(rb_1, "value").IntVal)))
		})})))}
	})
	return cache_Main_eqRec1
}

var cache_Main_showRecord1 gopurs_runtime.Value
var once_Main_showRecord1 sync.Once

func Get_Main_showRecord1() gopurs_runtime.Value {
	once_Main_showRecord1.Do(func() {
		cache_Main_showRecord1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
	})
	return cache_Main_showRecord1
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

func Get_Main_choose() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(flag_0_box gopurs_runtime.Value, left_1_box gopurs_runtime.Value, right_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1228385150(Call_Main_choose((flag_0_box.IntVal) != (0), UnboxRec_Main_1228385150(left_1_box), UnboxRec_Main_1228385150(right_2_box)))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__callback_fn_1 := Get_Effect_Ref__new()
		__callback_arg_2 := GRec_Main_1228385150{GRec_Main_3162655302{int64(2), int64(3)}, int64(7)}
		__local_var_0_0 := func(__native_callback func(GRec_Main_1228385150) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_2)
			}
			return gopurs_runtime.Apply(__callback_fn_1, BoxRec_Main_1228385150(__callback_arg_2))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1228385150) gopurs_runtime.Value](__callback_fn_1))
		__local_var_1_3 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_5 := gopurs_runtime.AsEffectRef(__local_var_1_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		__local_var_2_4 := refRd_val_5
		__local_var_3_6 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_3 gopurs_runtime.Value) gopurs_runtime.Value {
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
		refRd_st_10 := gopurs_runtime.AsEffectRef(__local_var_3_6)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		__local_var_4_9 := refRd_val_10
		__callback_fn_12 := __local_var_4_9
		__callback_arg_13 := __local_var_2_4
		__local_var_5_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1573067846("", GRec_Main_3323938798{Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(__callback_fn_12, __callback_arg_13))), (&Constructor_Data_Maybe_Just[int64]{1, int64(9)})}), gopurs_runtime.Value{})
		_ = __local_var_5_11
		__callback_fn_15 := __local_var_4_9
		__callback_arg_16 := gopurs_runtime.RecordUpdate1(__local_var_2_4, "value", gopurs_runtime.Int(int64(0)))
		__local_var_6_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1573067846("", GRec_Main_3323938798{Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(__callback_fn_15, __callback_arg_16))), Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136}))}), gopurs_runtime.Value{})
		_ = __local_var_6_14
		__local_var_7_17 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: token_7})}
		}), func(token_7 GRec_Main_1228385150) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: BoxRec_Main_1228385150(token_7)})}
		}))
		refRd_st_19 := gopurs_runtime.AsEffectRef(__local_var_7_17)
		refRd_st_19.Mu.Lock()
		refRd_val_19 := refRd_st_19.Val
		refRd_st_19.Mu.Unlock()
		__local_var_8_18 := refRd_val_19
		__callback_fn_21 := __local_var_8_18
		__callback_arg_22 := __local_var_2_4
		__local_var_9_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1809707238("", struct {
			P_actual   *Constructor_Data_Maybe_Just[GRec_Main_1228385150]
			P_expected *Constructor_Data_Maybe_Just[GRec_Main_1228385150]
		}{Rebox_Main_3094389156_1298836949(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(__callback_fn_21, __callback_arg_22))), (&Constructor_Data_Maybe_Just[GRec_Main_1228385150]{1, UnboxRec_Main_1228385150(__local_var_2_4)})}), gopurs_runtime.Value{})
		_ = __local_var_9_20
		namedRef_10_23 := gopurs_runtime.NewEffectRef(Get_Main_namedCallback())
		refRd_st_25 := gopurs_runtime.AsEffectRef(namedRef_10_23)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		__local_var_11_24 := refRd_val_25
		__local_var_12_26 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(input_12 gopurs_runtime.Value) gopurs_runtime.Value {
			__callback_fn_27 := __local_var_11_24
			__callback_arg_28 := input_12
			return gopurs_runtime.Apply(__callback_fn_27, __callback_arg_28)
		}), func(input_12 GRec_Main_1228385150) gopurs_runtime.Value {
			__callback_fn_29 := __local_var_11_24
			__callback_arg_30 := input_12
			return func(__native_callback func(GRec_Main_1228385150) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_30)
				}
				return gopurs_runtime.Apply(__callback_fn_29, BoxRec_Main_1228385150(__callback_arg_30))
			}(gopurs_runtime.FunctionData[func(GRec_Main_1228385150) gopurs_runtime.Value](__callback_fn_29))
		}))
		refRd_st_32 := gopurs_runtime.AsEffectRef(__local_var_12_26)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		__local_var_13_31 := refRd_val_32
		__callback_fn_34 := __local_var_13_31
		__callback_arg_35 := __local_var_2_4
		__local_var_14_33 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1573067846("", GRec_Main_3323938798{Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(__callback_fn_34, __callback_arg_35))), (&Constructor_Data_Maybe_Just[int64]{1, int64(10)})}), gopurs_runtime.Value{})
		_ = __local_var_14_33
		__local_var_15_36 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(offset_16 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(token_15, "value").IntVal, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(token_15, "position"), "line").IntVal), offset_16.IntVal))
			}), func(offset_16 int64) int64 {
				return gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(token_15, "value").IntVal, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(token_15, "position"), "line").IntVal), offset_16)
			})})}
		}), func(token_15 GRec_Main_1228385150) gopurs_runtime.Value {
			__fcap_37 := token_15.P_position
			_ = __fcap_37
			__fcap_38 := token_15.P_value
			_ = __fcap_38
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(offset_16 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(__fcap_38, __fcap_37.P_line), offset_16.IntVal))
			}), func(offset_16 int64) int64 {
				return gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(__fcap_38, __fcap_37.P_line), offset_16)
			})})}
		}))
		refRd_st_40 := gopurs_runtime.AsEffectRef(__local_var_15_36)
		refRd_st_40.Mu.Lock()
		refRd_val_40 := refRd_st_40.Val
		refRd_st_40.Mu.Unlock()
		__local_var_16_39 := refRd_val_40
		__callback_fn_42 := __local_var_16_39
		__callback_arg_43 := __local_var_2_4
		v_17_41 := gopurs_runtime.Apply(__callback_fn_42, __callback_arg_43)
		_ = v_17_41
		var __t49 gopurs_runtime.Value
		{
			if v_17_41.Type == 9 && v_17_41.IntVal == 930809136 && v_17_41.UnsafePtr == nil {
				__t49 = gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", struct {
					P_actual   bool
					P_expected bool
				}{false, true}), gopurs_runtime.Value{})
				goto end_branch_49
			}
		}
		{
			if v_17_41.Type == 9 && v_17_41.IntVal == 930809136 && v_17_41.UnsafePtr != nil {
				__local_var_18_45 := gopurs_runtime.NewEffectRef((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_17_41.UnsafePtr).V0)
				refRd_st_47 := gopurs_runtime.AsEffectRef(__local_var_18_45)
				refRd_st_47.Mu.Lock()
				refRd_val_47 := refRd_st_47.Val
				refRd_st_47.Mu.Unlock()
				__local_var_19_46 := refRd_val_47
				__local_var_20_48 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(__local_var_19_46, gopurs_runtime.Int(int64(4))).IntVal, int64(14)}), gopurs_runtime.Value{})
				_ = __local_var_20_48
				__t49 = gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(__local_var_19_46, gopurs_runtime.Int(int64(5))).IntVal, int64(15)}), gopurs_runtime.Value{})
				goto end_branch_49
			}
		}
		{
			__t49 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_49:
		__local_var_18_44 := __t49
		_ = __local_var_18_44
		__local_var_19_50 := gopurs_runtime.NewEffectRef(gopurs_runtime.Bool(true))
		refRd_st_52 := gopurs_runtime.AsEffectRef(__local_var_19_50)
		refRd_st_52.Mu.Lock()
		refRd_val_52 := refRd_st_52.Val
		refRd_st_52.Mu.Unlock()
		__local_var_20_51 := refRd_val_52
		other_21_53 := gopurs_runtime.RecordUpdate1(__local_var_2_4, "value", gopurs_runtime.Int(int64(12)))
		__local_var_22_54 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1808035263("", GRec_Main_302807310{Call_Main_choose((__local_var_20_51.IntVal) != (0), UnboxRec_Main_1228385150(__local_var_2_4), UnboxRec_Main_1228385150(other_21_53)), UnboxRec_Main_1228385150(__local_var_2_4)}), gopurs_runtime.Value{})
		_ = __local_var_22_54
		__local_var_23_55 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1808035263("", GRec_Main_302807310{Call_Main_choose(((__local_var_20_51.IntVal) != (0)) != (true), UnboxRec_Main_1228385150(__local_var_2_4), UnboxRec_Main_1228385150(other_21_53)), UnboxRec_Main_1228385150(other_21_53)}), gopurs_runtime.Value{})
		_ = __local_var_23_55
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

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_2775410910_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[GRec_Main_1228385150]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2818770644_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2983580639_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_1228385150]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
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

func Rebox_Main_3960201844_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[int64]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_823900094_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[GRec_Main_1228385150]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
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
