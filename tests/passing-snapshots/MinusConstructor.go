package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

//go:noinline
func Get_Main_Tuple() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3562159846, UnsafePtr: unsafe.Pointer((&Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

var cache_Main_test1 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("", 0)

func Get_Main_test1() gopurs_runtime.Value {
	return cache_Main_test1
}

var cache_Main_test2 gopurs_runtime.Value = gopurs_runtime.Int(int64(3))

func Get_Main_test2() gopurs_runtime.Value {
	return cache_Main_test2
}

func Get_Main_test3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_test3(Rebox_Main_1152654068_4242115998(gopurs_runtime.CoerceToStruct[Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar_clause0_0_box))))
	})
}

func Get_Main_test3__1438098810() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_test3__1438098810(Rebox_Main_1152654068_2291988990(gopurs_runtime.CoerceToStruct[Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar_clause0_0_box))))
	})
}

var cache_Main_test4 gopurs_runtime.Value = gopurs_runtime.Int(int64(7))

func Get_Main_test4() gopurs_runtime.Value {
	return cache_Main_test4
}

var cache_Main_test5 gopurs_runtime.Value = gopurs_runtime.Int(int64(8))

func Get_Main_test5() gopurs_runtime.Value {
	return cache_Main_test5
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		_unused7_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused7_1_1
		_unused14_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused14_2_2
		_unused27_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused27_3_3
		_unused34_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused34_4_4
		_unused41_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused41_5_5
		__ffi_effect_arg_7 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
	})
}

type Constructor_Main_Tuple[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
	V1 T_b
}

func Call_Main_test3(_dollar_clause0_0 *Constructor_Main_Tuple[*Constructor_Main_Tuple[int64, gopurs_runtime.Value], gopurs_runtime.Value]) int64 {
	return ((_dollar_clause0_0).V0).V0
}

func Call_Main_test3__1438098810(_dollar_clause0_0 *Constructor_Main_Tuple[*Constructor_Main_Tuple[int64, int64], int64]) int64 {
	return ((_dollar_clause0_0).V0).V0
}

func Rebox_Main_1152654068_2291988990(in *Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Main_Tuple[*Constructor_Main_Tuple[int64, int64], int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Tuple[*Constructor_Main_Tuple[int64, int64], int64]{}
	out.V0 = Rebox_Main_1152654068_4045719060(gopurs_runtime.CoerceToStruct[Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
	out.V1 = in.V1.IntVal
	return out
}

func Rebox_Main_1152654068_4045719060(in *Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Main_Tuple[int64, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Tuple[int64, int64]{}
	out.V0 = in.V0.IntVal
	out.V1 = in.V1.IntVal
	return out
}

func Rebox_Main_1152654068_4242115998(in *Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Main_Tuple[*Constructor_Main_Tuple[int64, gopurs_runtime.Value], gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Tuple[*Constructor_Main_Tuple[int64, gopurs_runtime.Value], gopurs_runtime.Value]{}
	out.V0 = Rebox_Main_1152654068_813227567(gopurs_runtime.CoerceToStruct[Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
	out.V1 = in.V1
	return out
}

func Rebox_Main_1152654068_813227567(in *Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Main_Tuple[int64, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Tuple[int64, gopurs_runtime.Value]{}
	out.V0 = in.V0.IntVal
	out.V1 = in.V1
	return out
}
