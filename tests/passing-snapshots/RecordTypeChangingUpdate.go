package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1619665387 = struct {
	P_after *Constructor_Data_Maybe_Just[GRec_Main_731142276]
	P_close bool
	P_limit int64
	P_type  string
}

type GRec_Main_2898359835 = struct {
	P_after struct {
		V0 string
		V1 bool
	}
	P_close bool
	P_limit int64
	P_type  string
}

type GRec_Main_731142276 = struct {
	P_identifier string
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

var cache_Main_typeIsSymbol gopurs_runtime.Value
var once_Main_typeIsSymbol sync.Once

func Get_Main_typeIsSymbol() gopurs_runtime.Value {
	once_Main_typeIsSymbol.Do(func() {
		cache_Main_typeIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("type", 4)
		}))
	})
	return cache_Main_typeIsSymbol
}

var cache_Main_limitIsSymbol gopurs_runtime.Value
var once_Main_limitIsSymbol sync.Once

func Get_Main_limitIsSymbol() gopurs_runtime.Value {
	once_Main_limitIsSymbol.Do(func() {
		cache_Main_limitIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("limit", 5)
		}))
	})
	return cache_Main_limitIsSymbol
}

var cache_Main_closeIsSymbol gopurs_runtime.Value
var once_Main_closeIsSymbol sync.Once

func Get_Main_closeIsSymbol() gopurs_runtime.Value {
	once_Main_closeIsSymbol.Do(func() {
		cache_Main_closeIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("close", 5)
		}))
	})
	return cache_Main_closeIsSymbol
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

var cache_Main_identifierIsSymbol gopurs_runtime.Value
var once_Main_identifierIsSymbol sync.Once

func Get_Main_identifierIsSymbol() gopurs_runtime.Value {
	once_Main_identifierIsSymbol.Do(func() {
		cache_Main_identifierIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("identifier", 10)
		}))
	})
	return cache_Main_identifierIsSymbol
}

func Call_Main_eqRec1___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	var __t5 bool
	{
		var __t_tag_3 gopurs_runtime.Value = gopurs_runtime.RecordGet(ra_0, "after")
		_ = __t_tag_3
		if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 930809136 && __t_tag_3.UnsafePtr == nil {
			var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.RecordGet(rb_1, "after")
			_ = __t_tag_4
			__t5 = (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 930809136 && __t_tag_4.UnsafePtr == nil)
			goto end_branch_5
		}
	}
	{
		var __t_tag_0 gopurs_runtime.Value = gopurs_runtime.RecordGet(ra_0, "after")
		_ = __t_tag_0
		var __t_and_2 bool = false
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 930809136 && __t_tag_0.UnsafePtr != nil {
			var __t_tag_1 gopurs_runtime.Value = gopurs_runtime.RecordGet(rb_1, "after")
			_ = __t_tag_1
			__t_and_2 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 930809136 && __t_tag_1.UnsafePtr != nil) && ((gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(gopurs_runtime.RecordGet(ra_0, "after").UnsafePtr).V0, "identifier").StrVal()) == (gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(gopurs_runtime.RecordGet(rb_1, "after").UnsafePtr).V0, "identifier").StrVal()))
		}
		__t5 = __t_and_2
	}
end_branch_5:
	return (__t5) && ((((gopurs_runtime.RecordGet(ra_0, "close").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_1, "close").IntVal) != (0))) && (((gopurs_runtime.RecordGet(ra_0, "limit").IntVal) == (gopurs_runtime.RecordGet(rb_1, "limit").IntVal)) && ((gopurs_runtime.RecordGet(ra_0, "type").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "type").StrVal()))))
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqRec1___eq(_eq_x, _eq_y))
		})}))}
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

var cache_Main_showRecord1 gopurs_runtime.Value
var once_Main_showRecord1 sync.Once

func Get_Main_showRecord1() gopurs_runtime.Value {
	once_Main_showRecord1.Do(func() {
		cache_Main_showRecord1 = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_identifierIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))
			_ = __local_var_0_0
			return Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_afterIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_closeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_limitIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_typeIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), func() gopurs_runtime.Value {
				orig := struct {
					P_show gopurs_runtime.Value
				}{gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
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
				})}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_show)
			}()))
		}()
	})
	return cache_Main_showRecord1
}

func Get_Main_convert() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(options_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1619665387(Call_Main_convert(UnboxRec_Main_2898359835(options_0_box)))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		input_0_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_2898359835(GRec_Main_2898359835{struct {
			V0 string
			V1 bool
		}{"book-42", true}, true, int64(10), "book"}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_0_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		options_1_1 := refRd_val_2
		__local_var_2_3 := GRec_Main_1619665387{(&Constructor_Data_Maybe_Just[GRec_Main_731142276]{1, GRec_Main_731142276{"book-42"}}), true, int64(10), "book"}
		_ = __local_var_2_3
		__local_var_3_4 := Call_Main_convert(UnboxRec_Main_2898359835(options_1_1))
		_ = __local_var_3_4
		var __t6 bool
		{
			if __local_var_3_4.P_after == nil {
				__t6 = false
				goto end_branch_6
			}
		}
		{
			__t6 = (__local_var_3_4.P_after != nil) && (((__local_var_3_4.P_after).V0.P_identifier) == ((__local_var_2_3.P_after).V0.P_identifier))
		}
	end_branch_6:
		result_4_5 := (__t6) && ((__local_var_3_4.P_close) && (((__local_var_3_4.P_limit) == (__local_var_2_3.P_limit)) && ((__local_var_3_4.P_type) == (__local_var_2_3.P_type))))
		_ = result_4_5
		__local_var_5_8 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_identifierIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))
		_ = __local_var_5_8
		__callback_fn_10 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_afterIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_closeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_limitIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_typeIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), func() gopurs_runtime.Value {
			orig := struct {
				P_show gopurs_runtime.Value
			}{gopurs_runtime.Func(func(v_6 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t9 gopurs_runtime.Value
				{
					if v_6.Type == 9 && v_6.IntVal == 930809136 && v_6.UnsafePtr != nil {
						__t9 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_5_8, "show"), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_6.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_9
					}
				}
				{
					if v_6.Type == 9 && v_6.IntVal == 930809136 && v_6.UnsafePtr == nil {
						__t9 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
						goto end_branch_9
					}
				}
				{
					__t9 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_9:
				return __t9
			})}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_show)
		}())), "show")
		__callback_arg_11 := __local_var_2_3
		__local_var_5_12 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_identifierIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))
		_ = __local_var_5_12
		__callback_fn_14 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_afterIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_closeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_limitIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_typeIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), func() gopurs_runtime.Value {
			orig := struct {
				P_show gopurs_runtime.Value
			}{gopurs_runtime.Func(func(v_6 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t13 gopurs_runtime.Value
				{
					if v_6.Type == 9 && v_6.IntVal == 930809136 && v_6.UnsafePtr != nil {
						__t13 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_5_12, "show"), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_6.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_13
					}
				}
				{
					if v_6.Type == 9 && v_6.IntVal == 930809136 && v_6.UnsafePtr == nil {
						__t13 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
						goto end_branch_13
					}
				}
				{
					__t13 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_13:
				return __t13
			})}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_show)
		}())), "show")
		__callback_arg_15 := __local_var_3_4
		message_5_7 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1619665387) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_11)
			}
			return gopurs_runtime.Apply(__callback_fn_10, BoxRec_Main_1619665387(__callback_arg_11))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1619665387) gopurs_runtime.Value](__callback_fn_10)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1619665387) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_15)
			}
			return gopurs_runtime.Apply(__callback_fn_14, BoxRec_Main_1619665387(__callback_arg_15))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1619665387) gopurs_runtime.Value](__callback_fn_14)).StrVal())
		__local_var_6_16 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_7))
		_ = __local_var_6_16
		var __t19 gopurs_runtime.Value
		if (result_4_5) != (true) {
			__t19 = gopurs_runtime.Apply(__local_var_6_16, gopurs_runtime.Value{})
		} else {
			__t19 = Get_Data_Unit_unit()
		}
		_dollar___unused_7_18 := __t19
		_ = _dollar___unused_7_18
		_dollar___unused_7_17 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_5_7), gopurs_runtime.Bool(result_4_5), gopurs_runtime.Value{})
		_ = _dollar___unused_7_17
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_convert(options_0 GRec_Main_2898359835) GRec_Main_1619665387 {
	var __t0 struct {
		V0 struct {
			P_identifier string
		}
		V1 bool
	}
	{
		if options_0.P_after.V1 {
			__t0 = struct {
				V0 GRec_Main_731142276
				V1 bool
			}{GRec_Main_731142276{options_0.P_after.V0}, true}
			goto end_branch_0
		}
	}
	{
		__t0 = struct {
			V0 GRec_Main_731142276
			V1 bool
		}{struct {
			P_identifier string
		}{}, false}
	}
end_branch_0:
	return func() GRec_Main_1619665387 {
		originalRecord := options_0
		_ = originalRecord
		_ = originalRecord
		var clone struct {
			P_after *Constructor_Data_Maybe_Just[struct {
				P_identifier string
			}]
			P_close bool
			P_limit int64
			P_type  string
		}
		clone.P_close = originalRecord.P_close
		clone.P_limit = originalRecord.P_limit
		clone.P_type = originalRecord.P_type
		clone.P_after = func() *Constructor_Data_Maybe_Just[struct {
			P_identifier string
		}] {
			_v := __t0
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[struct {
					P_identifier string
				}]{Rc: 1, V0: _v.V0}
			}
			return nil
		}()
		return clone
	}()
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("after", "close", "limit", "type")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_0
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

func Rebox_Main_468922863_3094389156(in *Constructor_Data_Maybe_Just[GRec_Main_731142276]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = func() gopurs_runtime.Value {
		orig := in.V0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Str(orig.P_identifier))
	}()
	return out
}

func UnboxRec_Main_2898359835(orig gopurs_runtime.Value) GRec_Main_2898359835 {
	_ = orig
	clone := struct {
		P_after struct {
			V0 string
			V1 bool
		}
		P_close bool
		P_limit int64
		P_type  string
	}{}
	clone.P_after = func() struct {
		V0 string
		V1 bool
	} { _v := gopurs_runtime.RecordGet(orig, "after"); if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
		return struct {
			V0 string
			V1 bool
		}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0.StrVal(), V1: true}
	}; return struct {
		V0 string
		V1 bool
	}{V0: "", V1: false} }()
	clone.P_close = (gopurs_runtime.RecordGet(orig, "close").IntVal) != (0)
	clone.P_limit = gopurs_runtime.RecordGet(orig, "limit").IntVal
	clone.P_type = gopurs_runtime.RecordGet(orig, "type").StrVal()
	return clone
}

func BoxRec_Main_1619665387(orig GRec_Main_1619665387) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_3, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_468922863_3094389156(orig.P_after))}, gopurs_runtime.Bool(orig.P_close), gopurs_runtime.Int(orig.P_limit), gopurs_runtime.Str(orig.P_type))
}

func BoxRec_Main_2898359835(orig GRec_Main_2898359835) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_3, func() gopurs_runtime.Value {
		_v := orig.P_after
		if _v.V1 {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Str(_v.V0)})}
		}
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	}(), gopurs_runtime.Bool(orig.P_close), gopurs_runtime.Int(orig.P_limit), gopurs_runtime.Str(orig.P_type))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("show")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("identifier")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys4("after", "close", "limit", "type")
