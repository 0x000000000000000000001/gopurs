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
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3467499472_1386611502((&Constructor_Data_Show_Show[[]float64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl())})))}
	})
	return cache_Main_showArray
}

func Get_Main_logShow() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_logShow(a_0_box.FloatVal())
	})
}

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
		_dollar___unused_2_2 := gopurs_runtime.Apply(func(__local_var_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(__local_var_2.FloatVal())))
		}(gopurs_runtime.Float(0.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		__ffi_effect_arg_4 := gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
		__ffi_effect_arg_6 := gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_6)
		__ffi_effect_arg_8 := gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_8)
		__ffi_effect_arg_10 := gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_10)
		__ffi_effect_arg_12 := gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_12)
		__ffi_effect_arg_14 := gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_14)
		__ffi_effect_arg_16 := gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_16)
		__ffi_effect_arg_18 := gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
		__ffi_effect_arg_20 := gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0})).StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_20)
		__ffi_effect_arg_22 := Data_Show_ShowNumberImpl(gopurs_runtime.UncurriedApp2(Get_Main_g(), gopurs_runtime.Float(0.0), gopurs_runtime.Float(0.0)).FloatVal())
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_22)
		__ffi_effect_arg_24 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_24)
	})
}

func Call_Main_logShow(a_0 float64) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(a_0)))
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

func Rebox_Main_3467499472_1386611502(in *Constructor_Data_Show_Show[[]float64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}
