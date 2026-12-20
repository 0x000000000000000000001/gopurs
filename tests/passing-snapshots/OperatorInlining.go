package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

var cache_Main__dollar_cse_0 gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main__dollar_cse_0() gopurs_runtime.Value {
	return cache_Main__dollar_cse_0
}

var cache_Main__dollar_cse_1 gopurs_runtime.Value = gopurs_runtime.Bool(false)

func Get_Main__dollar_cse_1() gopurs_runtime.Value {
	return cache_Main__dollar_cse_1
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := Data_Show_ShowNumberImpl(3.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := Data_Show_ShowNumberImpl(2.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
		__ffi_effect_arg_5 := Data_Show_ShowNumberImpl(-1.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
		__ffi_effect_arg_7 := Data_Show_ShowNumberImpl(-1.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
		__ffi_effect_arg_9 := Data_Show_ShowNumberImpl(0.5)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_9)
		__ffi_effect_arg_11 := "false"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_11)
		__ffi_effect_arg_13 := "true"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_13)
		__ffi_effect_arg_15 := "true"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_15)
		__ffi_effect_arg_17 := "false"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_17)
		__ffi_effect_arg_19 := "false"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_19)
		__ffi_effect_arg_21 := "false"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_21)
		__ffi_effect_arg_23 := "true"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_23)
		__ffi_effect_arg_25 := "false"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_25)
		__ffi_effect_arg_27 := "true"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_27)
		__ffi_effect_arg_29 := "false"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_29)
		__ffi_effect_arg_31 := "true"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_31)
		__ffi_effect_arg_33 := Data_Show_ShowStringImpl("foobar")
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_33)
		__ffi_effect_arg_35 := "true"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_35)
		__ffi_effect_arg_37 := "false"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_37)
		__ffi_effect_arg_39 := "false"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_39)
		__ffi_effect_arg_41 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_41)
	})
}
