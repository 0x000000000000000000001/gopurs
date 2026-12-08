package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dictShow_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_test(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dictShow_0_box), x_1_box))
	})
}

func Get_Main_test__462775186() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_test__462775186(x_unused_0_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_0_0 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_test(dictShow_0 *Constructor_Data_Show_Show[gopurs_runtime.Value], x_1 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(dictShow_0.V0, x_1).StrVal()
}

func Call_Main_test__462775186(x_unused_0 gopurs_runtime.Value) string {
	return "unit"
}
