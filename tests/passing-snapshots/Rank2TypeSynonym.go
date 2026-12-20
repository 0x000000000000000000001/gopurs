package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_foo() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_foo)
}

func Get_Main_foo__1945801103() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, _dollar_rdict_0_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foo__1945801103(x_0_box.FloatVal(), _dollar_rdict_0_0_unused_1_box)
	})
}

func Get_Main_bar() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_bar)
}

func Get_Main_bar__1772010080() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(3.0)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := Data_Show_ShowNumberImpl(3.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_foo(x_0 gopurs_runtime.Value, _dollar_rdict_0_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(_dollar_rdict_0_0_1, "Applicative0"), gopurs_runtime.Value{}), "pure"), x_0)
}

func Call_Main_foo__1945801103(x_0 float64, _dollar_rdict_0_0_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(x_0)
	})
}

func Call_Main_bar(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Float(3.0))
}
