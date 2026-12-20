package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_balanced1 gopurs_runtime.Value
var once_Main_balanced1 sync.Once

func Get_Main_balanced1() gopurs_runtime.Value {
	once_Main_balanced1.Do(func() {
		cache_Main_balanced1 = gopurs_runtime.RecordDict0()
	})
	return cache_Main_balanced1
}

func Get_Main_balanced2() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_balanced2)
}

func Get_Main_balanced() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dict_0_0_box gopurs_runtime.Value, _unused0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_balanced(dict_0_0_box, uint32(_unused0_1_box.IntVal)))
	})
}

var cache_Main_b0 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("ok", 2)

func Get_Main_b0() gopurs_runtime.Value {
	return cache_Main_b0
}

var cache_Main_b1 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("ok", 2)

func Get_Main_b1() gopurs_runtime.Value {
	return cache_Main_b1
}

var cache_Main_b2 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("ok", 2)

func Get_Main_b2() gopurs_runtime.Value {
	return cache_Main_b2
}

var cache_Main_b3 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("ok", 2)

func Get_Main_b3() gopurs_runtime.Value {
	return cache_Main_b3
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "ok"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "ok"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
		__ffi_effect_arg_5 := "ok"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
		__ffi_effect_arg_7 := "ok"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
		__ffi_effect_arg_9 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_9)
	})
}

type Constructor_Main_Balanced[T_sym any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00420061006c0061006e006300650064
func init() {
	gopurs_runtime.RegisterValueDict(2947706876, "Constructor_Main_Balanced")
}

func Call_Main_balanced2(dict_0_0 gopurs_runtime.Value, dict_1_1 gopurs_runtime.Value, dict_2_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict0()
}

func Call_Main_balanced(dict_0_0 gopurs_runtime.Value, _unused0_1 uint32) string {
	return "ok"
}
