package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

type GRec_Main_2053638815 = struct {
	P_x float64
	P_y float64
}

func Get_Main_getX() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_getX)
}

var cache_Main_point gopurs_runtime.Value
var once_Main_point sync.Once

func Get_Main_point() gopurs_runtime.Value {
	once_Main_point.Do(func() {
		cache_Main_point = BoxRec_Main_2053638815(GRec_Main_2053638815{1.0, 0.0})
	})
	return cache_Main_point
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := Data_Show_ShowNumberImpl(1.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "OK"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
		__ffi_effect_arg_5 := "Nested"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
		__ffi_effect_arg_7 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
	})
}

func Call_Main_getX(_dollar_w0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(_dollar_w0_0, "x")
}

func BoxRec_Main_2053638815(orig GRec_Main_2053638815) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Float(orig.P_x), gopurs_runtime.Float(orig.P_y))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("x", "y")
