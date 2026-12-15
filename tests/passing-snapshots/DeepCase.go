package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_f() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_f(x_0_box.FloatVal(), y_1_box.FloatVal()))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := Data_Show_ShowNumberImpl(112.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_f(x_0 float64, y_1 float64) float64 {
	{
		if (y_1) == (0.0) {
			return ((x_0) + (x_0)) + (y_1)
		}
	}
	{
		return (((1.0) + ((y_1) * (y_1))) + (x_0)) + (y_1)
	}
}
