package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_f() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(dictPartial_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value, y_2_box gopurs_runtime.Value, z_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_f(dictPartial_0_box, x_1_box.FloatVal(), y_2_box.FloatVal(), z_3_box.FloatVal()))
	})
}

func Get_Main_f1() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value, z_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_f1(x_0_box.FloatVal(), y_1_box.FloatVal(), z_2_box.FloatVal()))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(1.0)))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_f(dictPartial_0 gopurs_runtime.Value, x_1 float64, y_2 float64, z_3 float64) float64 {
	{
		if ((x_1) == (1.0)) && (((z_3) == (2.0)) && ((y_2) == (3.0))) {
			return 1.0
		}
	}
	{
		return gopurs_runtime.Fail[float64]("Failed pattern match")
	}
}

func Call_Main_f1(x_0 float64, y_1 float64, z_2 float64) float64 {
	{
		if ((x_0) == (1.0)) && (((z_2) == (2.0)) && ((y_1) == (3.0))) {
			return 1.0
		}
	}
	{
		return gopurs_runtime.Fail[float64]("Failed pattern match")
	}
}
