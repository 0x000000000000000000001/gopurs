package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_test)
}

func Get_Main_test__1801063706() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(go__const_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_test__1801063706(go__const_0_box.StrVal(), func() struct {
		} {
			orig := v_1_box
			_ = orig
			clone := struct {
			}{}

			return clone
		}()))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("Not done", 8), gopurs_runtime.Bool(true))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_test(go__const_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return go__const_0
}

func Call_Main_test__1801063706(go__const_0 string, v_1 struct{}) string {
	return go__const_0
}
