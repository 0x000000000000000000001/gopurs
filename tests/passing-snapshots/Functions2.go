package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_test)
}

func Get_Main_test__1801063706() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(go__const_0_box gopurs_runtime.Value, _unused0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_test__1801063706(go__const_0_box.StrVal(), func() struct {
		} {
			orig := _unused0_1_box
			_ = orig
			clone := struct {
			}{}

			return clone
		}()))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "Not done"
		__ffi_effect_arg_2 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_2)
		__ffi_effect_arg_4 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
	})
}

func Call_Main_test(go__const_0 gopurs_runtime.Value, _unused0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return go__const_0
}

func Call_Main_test__1801063706(go__const_0 string, _unused0_1 struct{}) string {
	return go__const_0
}
