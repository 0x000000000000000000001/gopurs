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
		_dollar___unused_0_0 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(3.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_foo(x_0 gopurs_runtime.Value, dictMonad_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_1, "Applicative0"), gopurs_runtime.Value{}), "pure"), x_0)
}

func Call_Main_bar(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Float(3.0))
}
