package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

func Get_Main_greet() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_greet)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_greet(gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.StrWithCodeUnits("Hello", 5), gopurs_runtime.StrWithCodeUnits("World", 5)))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_greet(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString4(gopurs_runtime.RecordGet(v_0, "greeting").StrVal(), ", ", gopurs_runtime.RecordGet(v_0, "name").StrVal(), ".")))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("greeting", "name")
