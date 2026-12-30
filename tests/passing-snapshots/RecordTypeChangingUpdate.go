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

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("type", 4)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("limit", 5)
		})}))}
	})
	return cache_Main__dollar_dict_2
}

var cache_Main__dollar_dict_4 gopurs_runtime.Value
var once_Main__dollar_dict_4 sync.Once

func Get_Main__dollar_dict_4() gopurs_runtime.Value {
	once_Main__dollar_dict_4.Do(func() {
		cache_Main__dollar_dict_4 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("close", 5)
		})}))}
	})
	return cache_Main__dollar_dict_4
}

var cache_Main__dollar_dict_6 gopurs_runtime.Value
var once_Main__dollar_dict_6 sync.Once

func Get_Main__dollar_dict_6() gopurs_runtime.Value {
	once_Main__dollar_dict_6.Do(func() {
		cache_Main__dollar_dict_6 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("after", 5)
		})}))}
	})
	return cache_Main__dollar_dict_6
}

var cache_Main__dollar_dict_7 gopurs_runtime.Value
var once_Main__dollar_dict_7 sync.Once

func Get_Main__dollar_dict_7() gopurs_runtime.Value {
	once_Main__dollar_dict_7.Do(func() {
		cache_Main__dollar_dict_7 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("identifier", 10)
		})}))}
	})
	return cache_Main__dollar_dict_7
}

func Get_Main_convert() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(options_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1619665387(Call_Main_convert(UnboxRec_Main_2898359835(options_0_box)))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		input_1_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_2898359835(GRec_Main_2898359835{struct {
			V0 string
			V1 bool
		}{"book-42", true}, true, int64(10), "book"}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		options_2_1 := refRd_val_2
		__local_var_3_3 := Call_Main_convert(UnboxRec_Main_2898359835(options_2_1))
		__local_var_4_5 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))
		_ = __local_var_4_5
		__callback_fn_7 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3392520708_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[GRec_Main_731142276]]{1, gopurs_runtime.Func(func(_dollar_clause0_5 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t6 gopurs_runtime.Value
			{
				if _dollar_clause0_5.Type == 9 && _dollar_clause0_5.IntVal == 930809136 && _dollar_clause0_5.UnsafePtr != nil {
					__t6 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_4_5, "show"), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_5.UnsafePtr).V0).StrVal(), ")"))
					goto end_branch_6
				}
			}
			{
				if _dollar_clause0_5.Type == 9 && _dollar_clause0_5.IntVal == 930809136 && _dollar_clause0_5.UnsafePtr == nil {
					__t6 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_6
				}
			}
			{
				__t6 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_6:
			return __t6
		})})))})), "show")
		__callback_arg_8 := GRec_Main_1619665387{(&Constructor_Data_Maybe_Just[GRec_Main_731142276]{1, GRec_Main_731142276{"book-42"}}), true, int64(10), "book"}
		__local_var_4_9 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))
		_ = __local_var_4_9
		__callback_fn_11 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3392520708_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[GRec_Main_731142276]]{1, gopurs_runtime.Func(func(_dollar_clause0_5 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t10 gopurs_runtime.Value
			{
				if _dollar_clause0_5.Type == 9 && _dollar_clause0_5.IntVal == 930809136 && _dollar_clause0_5.UnsafePtr != nil {
					__t10 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_4_9, "show"), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_5.UnsafePtr).V0).StrVal(), ")"))
					goto end_branch_10
				}
			}
			{
				if _dollar_clause0_5.Type == 9 && _dollar_clause0_5.IntVal == 930809136 && _dollar_clause0_5.UnsafePtr == nil {
					__t10 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_10
				}
			}
			{
				__t10 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_10:
			return __t10
		})})))})), "show")
		__callback_arg_12 := __local_var_3_3
		message_4_4 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1619665387) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_8)
			}
			return gopurs_runtime.Apply(__callback_fn_7, BoxRec_Main_1619665387(__callback_arg_8))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1619665387) gopurs_runtime.Value](__callback_fn_7)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1619665387) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_12)
			}
			return gopurs_runtime.Apply(__callback_fn_11, BoxRec_Main_1619665387(__callback_arg_12))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1619665387) gopurs_runtime.Value](__callback_fn_11)).StrVal())
		_ = message_4_4
		var __t14 bool
		{
			if __local_var_3_3.P_after == nil {
				__t14 = false
				goto end_branch_14
			}
		}
		{
			__t14 = (__local_var_3_3.P_after != nil) && (((__local_var_3_3.P_after).V0.P_identifier) == ("book-42"))
		}
	end_branch_14:
		result_5_13 := (__t14) && ((__local_var_3_3.P_close) && (((__local_var_3_3.P_limit) == (int64(10))) && ((__local_var_3_3.P_type) == ("book"))))
		_ = result_5_13
		__local_var_6_15 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_4))
		_ = __local_var_6_15
		var __t18 gopurs_runtime.Value
		if (result_5_13) != (true) {
			__t18 = gopurs_runtime.Apply(__local_var_6_15, gopurs_runtime.Value{})
		} else {
			__t18 = Get_Data_Unit_unit()
		}
		_unused21_7_17 := __t18
		_ = _unused21_7_17
		__ffi_effect_arg_20 := message_4_4
		__ffi_effect_arg_21 := result_5_13
		_unused14_7_16 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_20, __ffi_effect_arg_21)
		_ = _unused14_7_16
		__ffi_effect_arg_23 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_23)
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
		}{GRec_Main_731142276{}, false}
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

func Rebox_Main_3392520708_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[GRec_Main_731142276]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_468922863_3094389156(in *Constructor_Data_Maybe_Just[GRec_Main_731142276]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = func() gopurs_runtime.Value {
		orig := in.V0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_identifier))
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
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_468922863_3094389156(orig.P_after))}, gopurs_runtime.Bool(orig.P_close), gopurs_runtime.Int(orig.P_limit), gopurs_runtime.Str(orig.P_type))
}

func BoxRec_Main_2898359835(orig GRec_Main_2898359835) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_1, func() gopurs_runtime.Value {
		_v := orig.P_after
		if _v.V1 {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Str(_v.V0)})}
		}
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	}(), gopurs_runtime.Bool(orig.P_close), gopurs_runtime.Int(orig.P_limit), gopurs_runtime.Str(orig.P_type))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("identifier")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys4("after", "close", "limit", "type")
