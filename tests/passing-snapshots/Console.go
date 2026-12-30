package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_replicateM___919591297() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_replicateM___919591297(__eta0_0_box.FloatVal(), __eta1_1_box)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused6_1_0 := Exec_Main_replicateM___919591297(10.0, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Hello World!", 12)))
		_ = _unused6_1_0
		__ffi_effect_arg_2 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_2)
	})
}

func Exec_Main_replicateM___919591297(__eta0_0_loop float64, __eta1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
replicateM___919591297:
	for {
		if false {
			continue replicateM___919591297
		}
		if (__eta0_0_loop) == (0.0) {
			return Get_Data_Unit_unit()
		}
		_unused6_2_0 := gopurs_runtime.Apply(__eta1_1_loop, gopurs_runtime.Value{})
		_ = _unused6_2_0
		__eta0_0_loop = (__eta0_0_loop) - (1.0)
		continue replicateM___919591297
	}
}

//go:noinline
func Call_Main_replicateM___919591297(__eta0_0_loop float64, __eta1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__eff_lp_0 := __eta0_0_loop
		_ = __eff_lp_0
		var __eta1_1 gopurs_runtime.Value = __eta1_1_loop
		_ = __eta1_1
	replicateM___919591297:
		for {
			if false {
				continue replicateM___919591297
			}
			if false {
				continue replicateM___919591297
			}
			var __eta0_0 float64 = __eff_lp_0
			_ = __eta0_0
			{
				if (__eta0_0) == (0.0) {
					return Get_Data_Unit_unit()
				}
			}
			{
				_unused6_2_0 := gopurs_runtime.Apply(__eta1_1, gopurs_runtime.Value{})
				_ = _unused6_2_0
				__eff_lp_0 = (__eta0_0) - (1.0)
				continue replicateM___919591297
			}
		}
	})
}
