package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Main_4150657539 = struct {
	P_a int64
	P_b bool
	P_c string
	P_e float64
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

func BoxRec_Main_4150657539(orig GRec_Main_4150657539) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_a), gopurs_runtime.Bool(orig.P_b), gopurs_runtime.Str(orig.P_c), gopurs_runtime.Float(orig.P_e))
}

func Get_Main_showImpl() gopurs_runtime.Value {
	return _Gopurs_Main_ShowImpl
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys4("a", "b", "c", "e")
