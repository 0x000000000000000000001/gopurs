package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_update1() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_update1)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.RecordGet(Call_Main_update1(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.StrWithCodeUnits("", 0))), "foo")))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_update1(o_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordUpdate1(o_0, "foo", gopurs_runtime.StrWithCodeUnits("Foo", 3))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("foo")
