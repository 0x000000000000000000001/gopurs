package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_sum() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictSemiring_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value, y_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sum(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](dictSemiring_0_box), x_1_box, y_2_box)
	})
}

func Get_Main_sum__1139587456() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_sum__1139587456(x_0_box.IntVal, y_1_box.IntVal))
	})
}

func Get_Main_sum__1069076592() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_sum__1069076592(x_0_box.FloatVal(), y_1_box.FloatVal()))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := Data_Show_ShowNumberImpl(3.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := Data_Show_ShowIntImpl(int64(3))
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
		__ffi_effect_arg_5 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
	})
}

func Call_Main_sum(dictSemiring_0 *Constructor_Data_Semiring_Semiring[gopurs_runtime.Value], x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictSemiring_0.V0, x_1, y_2)
}

func Call_Main_sum__1139587456(x_0 int64, y_1 int64) int64 {
	return gopurs_runtime.IntAdd(x_0, y_1)
}

func Call_Main_sum__1069076592(x_0 float64, y_1 float64) float64 {
	return (x_0) + (y_1)
}
