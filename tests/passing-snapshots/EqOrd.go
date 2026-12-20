package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

//go:noinline
func Get_Main_Pair() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer((&Constructor_Main_Pair[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

func Get_Main_eqPair() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_eqPair)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "true"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

type Constructor_Main_Pair[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
	V1 T_b
}

func Call_Main_eqPair(dict_0_0 gopurs_runtime.Value, dict_1_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1779257133_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Main_Pair[gopurs_runtime.Value, gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_arg0_2 gopurs_runtime.Value, _arg3_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "eq"), (*Constructor_Main_Pair[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_2.UnsafePtr).V0, (*Constructor_Main_Pair[gopurs_runtime.Value, gopurs_runtime.Value])(_arg3_3.UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_1_1, "eq"), (*Constructor_Main_Pair[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_2.UnsafePtr).V1, (*Constructor_Main_Pair[gopurs_runtime.Value, gopurs_runtime.Value])(_arg3_3.UnsafePtr).V1).IntVal) != (0)))
	})})))}
}

func Rebox_Main_1779257133_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Main_Pair[gopurs_runtime.Value, gopurs_runtime.Value]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}
