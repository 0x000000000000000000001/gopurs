package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_foo() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_foo)
}

func Get_Main_bar() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_bar)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused9_0_0 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(3.0)), gopurs_runtime.Value{})
		_ = _unused9_0_0
		__ffi_effect_arg_2 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_2)
	})
}

func Call_Main_foo(x_0 gopurs_runtime.Value, _dollar_rdict_0_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(_dollar_rdict_0_0_1, "Applicative0"), gopurs_runtime.Value{}), "pure"), x_0)
}

func Call_Main_bar(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Float(3.0))
}
