package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_4150657539 = struct {
	P_a int64
	P_b bool
	P_c string
	P_e float64
}

var cache_Main__dollar_dict_8 gopurs_runtime.Value
var once_Main__dollar_dict_8 sync.Once

func Get_Main__dollar_dict_8() gopurs_runtime.Value {
	once_Main__dollar_dict_8.Do(func() {
		cache_Main__dollar_dict_8 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_0())
	})
	return cache_Main__dollar_dict_8
}

func Get_Main_showFFI() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_showFFI(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dict_0_0_box))
	})
}

func Get_Main_showFFI__1828968440() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_showFFI__1828968440(__eta_norm_0_0_box.IntVal))
	})
}

func Get_Main_showFFI__419628743() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_showFFI__419628743(UnboxRec_Main_4150657539(__eta_norm_0_0_box)))
	})
}

func Get_Main_showFFI__3412550526() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_showFFI__3412550526(__eta_norm_0_0_box.StrVal()))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__callback_fn_1 := Get_Main_showImpl()
		__callback_arg_2 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		})}))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("b", 1)
		})}))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("c", 1)
		})}))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("e", 1)
		})}))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showChar()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_3 := GRec_Main_4150657539{int64(1), true, "d", 4.0}
		__ffi_effect_arg_4 := func(__native_callback func(gopurs_runtime.Value, GRec_Main_4150657539) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_2, __callback_arg_3)
			}
			return gopurs_runtime.Apply2(__callback_fn_1, __callback_arg_2, BoxRec_Main_4150657539(__callback_arg_3))
		}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Main_4150657539) gopurs_runtime.Value](__callback_fn_1)).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
		__ffi_effect_arg_6 := "Showing Int is correct"
		__ffi_effect_arg_7 := (gopurs_runtime.Apply2(Get_Main_showImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.Int(int64(4))).StrVal()) == ("4")
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_6, __ffi_effect_arg_7)
		__ffi_effect_arg_9 := "Showing String is correct"
		__ffi_effect_arg_10 := (gopurs_runtime.Apply2(Get_Main_showImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StrWithCodeUnits("string", 6)).StrVal()) == ("\"string\"")
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_9, __ffi_effect_arg_10)
		__ffi_effect_arg_12 := "Showing Record is correct"
		__callback_fn_13 := Get_Main_showImpl()
		__callback_arg_14 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		})}))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("b", 1)
		})}))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("c", 1)
		})}))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("e", 1)
		})}))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showChar()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_15 := GRec_Main_4150657539{int64(1), true, "d", 4.0}
		__ffi_effect_arg_16 := (func(__native_callback func(gopurs_runtime.Value, GRec_Main_4150657539) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_14, __callback_arg_15)
			}
			return gopurs_runtime.Apply2(__callback_fn_13, __callback_arg_14, BoxRec_Main_4150657539(__callback_arg_15))
		}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Main_4150657539) gopurs_runtime.Value](__callback_fn_13)).StrVal()) == ("{ a: 1, b: true, c: 'd', e: 4.0 }")
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_12, __ffi_effect_arg_16)
		__ffi_effect_arg_18 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		})}))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("b", 1)
		})}))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("c", 1)
		})}))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("e", 1)
		})}))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showChar()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main___cached_dict_0
}

func Call_Main_showFFI(dict_0_0 *Constructor_Data_Show_Show[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Main_showImpl(), dict_0_0.V0)
}

func Call_Main_showFFI__1828968440(__eta_norm_0_0 int64) string {
	return gopurs_runtime.Apply2(Get_Main_showImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.Int(__eta_norm_0_0)).StrVal()
}

func Call_Main_showFFI__419628743(__eta_norm_0_0 GRec_Main_4150657539) string {
	__callback_fn_0 := Get_Main_showImpl()
	__callback_arg_1 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StrWithCodeUnits("a", 1)
	})}))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StrWithCodeUnits("b", 1)
	})}))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StrWithCodeUnits("c", 1)
	})}))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StrWithCodeUnits("e", 1)
	})}))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showChar()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
	__callback_arg_2 := __eta_norm_0_0
	return func(__native_callback func(gopurs_runtime.Value, GRec_Main_4150657539) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, __callback_arg_1, BoxRec_Main_4150657539(__callback_arg_2))
	}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Main_4150657539) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_showFFI__3412550526(__eta_norm_0_0 string) string {
	return gopurs_runtime.Apply2(Get_Main_showImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.Str(__eta_norm_0_0)).StrVal()
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("a", "b", "c", "e")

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

func Rebox_Main_1386611502_3263178038(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[float64])(unsafe.Pointer(in))
}

func UnboxRec_Main_4150657539(orig gopurs_runtime.Value) GRec_Main_4150657539 {
	_ = orig
	clone := struct {
		P_a int64
		P_b bool
		P_c string
		P_e float64
	}{}
	if orig.Type == gopurs_runtime.TypeRecord4 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData4)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys4 == Get___gopurs_record_keys_Main_0() || (recordProjection_data.RecordKeys4 != nil && recordProjection_data.RecordKeys4.K0 == "a" && recordProjection_data.RecordKeys4.K1 == "b" && recordProjection_data.RecordKeys4.K2 == "c" && recordProjection_data.RecordKeys4.K3 == "e") {
			clone.P_a = recordProjection_data.V0.IntVal
			clone.P_b = (recordProjection_data.V1.IntVal) != (0)
			clone.P_c = recordProjection_data.V2.StrVal()
			clone.P_e = recordProjection_data.V3.FloatVal()
			return clone
		}
	}
	clone.P_a = gopurs_runtime.RecordGet(orig, "a").IntVal
	clone.P_b = (gopurs_runtime.RecordGet(orig, "b").IntVal) != (0)
	clone.P_c = gopurs_runtime.RecordGet(orig, "c").StrVal()
	clone.P_e = gopurs_runtime.RecordGet(orig, "e").FloatVal()
	return clone
}

func BoxRec_Main_4150657539(orig GRec_Main_4150657539) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_a), gopurs_runtime.Bool(orig.P_b), gopurs_runtime.Str(orig.P_c), gopurs_runtime.Float(orig.P_e))
}

func Get_Main_showImpl() gopurs_runtime.Value {
	return _Gopurs_Main_ShowImpl
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys4("a", "b", "c", "e")
