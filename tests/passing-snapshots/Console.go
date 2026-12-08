package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Main_replicateM___gopurs_eta_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictMonad_0_box gopurs_runtime.Value, __eta_0_6_box gopurs_runtime.Value, __eta_1_7_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_replicateM___gopurs_eta_0(dictMonad_0_box, __eta_0_6_box.FloatVal(), __eta_1_7_box)
	})
}

func Get_Main_replicateM_() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictMonad_8_box gopurs_runtime.Value, __eta_0_9_box gopurs_runtime.Value, __eta_1_10_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_replicateM_(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_8_box), __eta_0_9_box.FloatVal(), __eta_1_10_box)
	})
}

func Get_Main_replicateM___919591297() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_replicateM___919591297(__eta_norm_1_0_box.FloatVal(), __eta_norm_0_1_box)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Hello World!", 12))
		_dollar___unused_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_2
		_dollar___unused_1_1 := Exec_Main_replicateM___919591297(9.0, __local_var_0_0)
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_replicateM___gopurs_eta_0(dictMonad_0 gopurs_runtime.Value, __eta_0_6 float64, __eta_1_7 gopurs_runtime.Value) gopurs_runtime.Value {
	var Applicative0_1_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}))
	_ = Applicative0_1_0
	var Bind1_2_1 *Constructor_Control_Bind_Bind[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Bind1"), gopurs_runtime.Value{}))
	_ = Bind1_2_1
	{
		if (__eta_0_6) == (0.0) {
			return gopurs_runtime.Apply(Applicative0_1_0.V1, Get_Data_Unit_unit())
		}
	}
	{
		return gopurs_runtime.Apply2(Bind1_2_1.V1, __eta_1_7, gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_Main_replicateM___gopurs_eta_0(dictMonad_0, (__eta_0_6)-(1.0), __eta_1_7)
		}))
	}
}

func Call_Main_replicateM_(dictMonad_8 *Constructor_Control_Monad_Monad[gopurs_runtime.Value], __eta_0_9 float64, __eta_1_10 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Main_replicateM___gopurs_eta_0(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(dictMonad_8)}, __eta_0_9, __eta_1_10)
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
