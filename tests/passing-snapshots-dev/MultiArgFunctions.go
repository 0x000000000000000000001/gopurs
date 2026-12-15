package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Main_g() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_g)
}

func Get_Main_f() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_f)
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Data_Function_Uncurried_runFn0(), gopurs_runtime.Apply(Get_Data_Function_Uncurried_mkFn0(), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(0.0)))
		})))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		__ffi_effect_arg_3 := Data_Show_ShowNumberImpl(0.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
		__ffi_effect_arg_5 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
		__ffi_effect_arg_7 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
		__ffi_effect_arg_9 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_9)
		__ffi_effect_arg_11 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_11)
		__ffi_effect_arg_13 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_13)
		__ffi_effect_arg_15 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_15)
		__ffi_effect_arg_17 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_17)
		__ffi_effect_arg_19 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_19)
		__ffi_effect_arg_21 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_21)
		_dollar___unused_12_22 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(gopurs_runtime.UncurriedApp2(Get_Main_g(), gopurs_runtime.Float(0.0), gopurs_runtime.Float(0.0)).FloatVal())), gopurs_runtime.Value{})
		_ = _dollar___unused_12_22
		__ffi_effect_arg_24 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_24)
	})
}

func Call_Main___scc_g(__scc_state int64, __scc_p0_loop gopurs_runtime.Value, __scc_p1_loop gopurs_runtime.Value) gopurs_runtime.Value {
__scc_loop_g:
	for {
		if false {
			continue __scc_loop_g
		}
		switch __scc_state {
		case 0:
			var __local_var_0 gopurs_runtime.Value = __scc_p0_loop
			_ = __local_var_0
			var __local_var_1 gopurs_runtime.Value = __scc_p1_loop
			_ = __local_var_1
			{
				if ((__local_var_0.FloatVal()) <= (0.0)) || ((__local_var_1.FloatVal()) <= (0.0)) {
					return __local_var_1
				}
			}
			{
				__scc_state = int64(1)
				__scc_p0_loop = gopurs_runtime.Float((__local_var_0.FloatVal()) - (0.0))
				__scc_p1_loop = gopurs_runtime.Float((__local_var_1.FloatVal()) - (0.0))
				continue __scc_loop_g
			}
		case 1:
			var __local_var_0 gopurs_runtime.Value = __scc_p0_loop
			_ = __local_var_0
			var __local_var_1 gopurs_runtime.Value = __scc_p1_loop
			_ = __local_var_1
			return gopurs_runtime.Float((gopurs_runtime.UncurriedApp2(Get_Main_g(), gopurs_runtime.Float(__local_var_0.FloatVal()), gopurs_runtime.Float(__local_var_1.FloatVal())).FloatVal()) + (gopurs_runtime.UncurriedApp2(Get_Main_g(), gopurs_runtime.Float(__local_var_1.FloatVal()), gopurs_runtime.Float(__local_var_0.FloatVal())).FloatVal()))
		default:
			panic("unreachable mutual-rec state")
		}
	}
}

func Call_Main_g(__local_var_0 gopurs_runtime.Value, __local_var_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Main___scc_g(int64(0), __local_var_0, __local_var_1)
}

func Call_Main_f(__local_var_0 gopurs_runtime.Value, __local_var_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Main___scc_g(int64(1), __local_var_0, __local_var_1)
}
