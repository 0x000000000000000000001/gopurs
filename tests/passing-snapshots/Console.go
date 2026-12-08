package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_numSub()
}

func Get_Main_replicateM_() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictMonad_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, v1_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_replicateM_(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_0_box), v_1_box.FloatVal(), v1_2_box)
	})
}

func Get_Main_replicateM___919591297() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_replicateM___919591297(__eta_norm_1_0_box.FloatVal(), __eta_norm_0_1_box)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_1_0 := Exec_Main_replicateM___919591297(10.0, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Hello World!", 12)))
		_ = _dollar___unused_1_0
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_replicateM_(dictMonad_0 *Constructor_Control_Monad_Monad[gopurs_runtime.Value], v_1 float64, v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if (v_1) == (0.0) {
			return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictMonad_0.V0, gopurs_runtime.Value{}), "pure"), Get_Data_Unit_unit())
		}
	}
	{
		return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictMonad_0.V1, gopurs_runtime.Value{}), "bind"), v1_2, gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_Main_replicateM_(dictMonad_0, (v_1)-(1.0), v1_2)
		}))
	}
}

func Exec_Main_replicateM___919591297(__eta_norm_1_0_loop float64, __eta_norm_0_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
replicateM___919591297:
	for {
		if false {
			continue replicateM___919591297
		}
		var __eta_norm_1_0 float64 = __eta_norm_1_0_loop
		_ = __eta_norm_1_0
		var __eta_norm_0_1 gopurs_runtime.Value = __eta_norm_0_1_loop
		_ = __eta_norm_0_1
		{
			if (__eta_norm_1_0) == (0.0) {
				return Get_Data_Unit_unit()
			}
		}
		{
			_dollar___unused_2_0 := gopurs_runtime.Apply(__eta_norm_0_1, gopurs_runtime.Value{})
			_ = _dollar___unused_2_0
			__eta_norm_1_0_loop = (__eta_norm_1_0) - (1.0)
			__eta_norm_0_1_loop = __eta_norm_0_1
			continue replicateM___919591297
		}
	}
}

//go:noinline
func Call_Main_replicateM___919591297(__eta_norm_1_0_loop float64, __eta_norm_0_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__eff_lp_0 := __eta_norm_1_0_loop
		_ = __eff_lp_0
		var __eta_norm_0_1 gopurs_runtime.Value = __eta_norm_0_1_loop
		_ = __eta_norm_0_1
	replicateM___919591297:
		for {
			if false {
				continue replicateM___919591297
			}
			if false {
				continue replicateM___919591297
			}
			var __eta_norm_1_0 float64 = __eff_lp_0
			_ = __eta_norm_1_0
			{
				if (__eta_norm_1_0) == (0.0) {
					return Get_Data_Unit_unit()
				}
			}
			{
				_dollar___unused_2_0 := gopurs_runtime.Apply(__eta_norm_0_1, gopurs_runtime.Value{})
				_ = _dollar___unused_2_0
				__eff_lp_0 = (__eta_norm_1_0) - (1.0)
				continue replicateM___919591297
			}
		}
	})
}
