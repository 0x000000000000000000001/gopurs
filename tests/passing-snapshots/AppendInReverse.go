package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_Balanced_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Balanced_dollar_Dict(func() struct {
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
			}{}

			return clone
		}())
	})
}

var cache_Main_balanced1 gopurs_runtime.Value
var once_Main_balanced1 sync.Once

func Get_Main_balanced1() gopurs_runtime.Value {
	once_Main_balanced1.Do(func() {
		cache_Main_balanced1 = func() gopurs_runtime.Value {
			orig := struct{}{}
			_ = orig
			return gopurs_runtime.RecordDict0()
		}()
	})
	return cache_Main_balanced1
}

func Get_Main_balanced2() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_balanced2)
}

func Get_Main__dollar_cse_1() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main__dollar_cse_1)
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = func() gopurs_runtime.Value {
			orig := struct{}{}
			_ = orig
			return gopurs_runtime.RecordDict0()
		}()
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = func() gopurs_runtime.Value {
			orig := struct{}{}
			_ = orig
			return gopurs_runtime.RecordDict0()
		}()
	})
	return cache_Main__dollar_dict_1
}

func Get_Main_balanced() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dict_0_0_box gopurs_runtime.Value, _unused0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_balanced(dict_0_0_box, uint32(_unused0_1_box.IntVal)))
	})
}

func Get_Main_balanced__369194310() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_unused0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_balanced__369194310(uint32(_unused0_unused_0_box.IntVal)))
	})
}

func Get_Main_balanced__2913270742() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_unused0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_balanced__2913270742(uint32(_unused0_unused_0_box.IntVal)))
	})
}

func Get_Main_balanced__2011166935() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_unused0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_balanced__2011166935(uint32(_unused0_unused_0_box.IntVal)))
	})
}

func Get_Main_balanced__3734118965() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_unused0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_balanced__3734118965(uint32(_unused0_unused_0_box.IntVal)))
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

func Call_Main_Balanced_dollar_Dict(x_0 struct{}) gopurs_runtime.Value {
	return func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordDict0()
	}()
}

func Call_Main_balanced2(dict_0_0 gopurs_runtime.Value, dict_1_1 gopurs_runtime.Value, dict_2_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict0()
}

func Call_Main__dollar_cse_1(dict_2_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict0()
}

func Call_Main_balanced(dict_0_0 gopurs_runtime.Value, _unused0_1 uint32) string {
	return "ok"
}

func Call_Main_balanced__369194310(_unused0_unused_0 uint32) string {
	return "ok"
}

func Call_Main_balanced__2913270742(_unused0_unused_0 uint32) string {
	return "ok"
}

func Call_Main_balanced__2011166935(_unused0_unused_0 uint32) string {
	return "ok"
}

func Call_Main_balanced__3734118965(_unused0_unused_0 uint32) string {
	return "ok"
}
