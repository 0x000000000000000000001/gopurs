package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_f() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(dictPartial_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value, y_2_box gopurs_runtime.Value, z_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_f(dictPartial_0_box, x_1_box.FloatVal(), y_2_box.FloatVal(), z_3_box.FloatVal()))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(gopurs_runtime.Apply4(Get_Partial_Unsafe_unsafePartial(), gopurs_runtime.Func4(func(_dollar___unused_0 gopurs_runtime.Value, x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value, z_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t1 gopurs_runtime.Value
			{
				if ((x_1.FloatVal()) == (1.0)) && (((z_3.FloatVal()) == (2.0)) && ((y_2.FloatVal()) == (3.0))) {
					__t1 = gopurs_runtime.Float(1.0)
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_1:
			return __t1
		}), gopurs_runtime.Float(1.0), gopurs_runtime.Float(3.0), gopurs_runtime.Float(2.0)).FloatVal())))
		_dollar___unused_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_2
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_f(dictPartial_0 gopurs_runtime.Value, x_1 float64, y_2 float64, z_3 float64) float64 {
	var __t0 float64
	{
		if ((x_1) == (1.0)) && (((z_3) == (2.0)) && ((y_2) == (3.0))) {
			__t0 = 1.0
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[float64]("Failed pattern match")
	}
end_branch_0:
	return __t0
}
