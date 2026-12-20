package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

//go:noinline
func Get_Main_B() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4250879068, UnsafePtr: unsafe.Pointer((&Constructor_Main_B[gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

func Get_Main_memptyB() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_memptyB)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_1 := Call_Main_memptyB(Get_Data_Monoid_monoidArray())
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqUnit()))}), "eq"), gopurs_runtime.Apply((*Constructor_Main_B[gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0, gopurs_runtime.Int(int64(0))), gopurs_runtime.Apply((*Constructor_Main_B[gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V1, gopurs_runtime.Int(int64(0)))).IntVal) != (0)))
		_unused12_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused12_1_2
		__ffi_effect_arg_4 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
	})
}

type Constructor_Main_B[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 T_a
}

func Call_Main_memptyB(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	_dollar_cse_0_1_0 := Call_Data_Monoid_mempty(dict_0_0)
	return gopurs_runtime.Value{Type: 9, IntVal: 4250879068, UnsafePtr: unsafe.Pointer((&Constructor_Main_B[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return _dollar_cse_0_1_0
	}), gopurs_runtime.Func(func(_unused6_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return _dollar_cse_0_1_0
	})}))}
}
