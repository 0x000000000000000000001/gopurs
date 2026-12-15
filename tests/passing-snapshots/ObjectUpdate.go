package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_update1() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_update1)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := gopurs_runtime.RecordGet(Call_Main_update1(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.StrWithCodeUnits("", 0))), "foo").StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_update1(o_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordUpdate1(o_0, "foo", gopurs_runtime.StrWithCodeUnits("Foo", 3))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("foo")
