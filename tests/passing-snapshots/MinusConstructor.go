package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate(a_0_box.IntVal))
	})
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

//go:noinline
func Get_Main_Tuple() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3562159846, UnsafePtr: unsafe.Pointer((&Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

func Get_Main_Tuple__158284501() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3562159846, UnsafePtr: unsafe.Pointer(Rebox_Main_2291988990_1152654068(Call_Main_Tuple__158284501(Rebox_Main_1152654068_4045719060(gopurs_runtime.CoerceToStruct[Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta_norm_1_0_box)), __eta_norm_0_1_box.IntVal)))}
	})
}

func Get_Main_Tuple__3273409525() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3562159846, UnsafePtr: unsafe.Pointer(Rebox_Main_4045719060_1152654068(Call_Main_Tuple__3273409525(__eta_norm_1_0_box.IntVal, __eta_norm_0_1_box.IntVal)))}
	})
}

func Get_Main_Tuple__1512896373() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3562159846, UnsafePtr: unsafe.Pointer(Rebox_Main_2590881780_1152654068(Call_Main_Tuple__1512896373(__eta_norm_1_0_box.StrVal(), __eta_norm_0_1_box.StrVal())))}
	})
}

var cache_Main_test5 gopurs_runtime.Value = gopurs_runtime.Int(int64(8))

func Get_Main_test5() gopurs_runtime.Value {
	return cache_Main_test5
}

var cache_Main_test4 gopurs_runtime.Value = gopurs_runtime.Int(int64(7))

func Get_Main_test4() gopurs_runtime.Value {
	return cache_Main_test4
}

func Get_Main_test3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_test3(Rebox_Main_1152654068_4242115998(gopurs_runtime.CoerceToStruct[Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v_0_box))))
	})
}

var cache_Main_test2 gopurs_runtime.Value = gopurs_runtime.Int(int64(3))

func Get_Main_test2() gopurs_runtime.Value {
	return cache_Main_test2
}

var cache_Main_test1 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("", 0)

func Get_Main_test1() gopurs_runtime.Value {
	return cache_Main_test1
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((Call_Main_test3((&Constructor_Main_Tuple[*Constructor_Main_Tuple[int64, gopurs_runtime.Value], gopurs_runtime.Value]{1, (&Constructor_Main_Tuple[int64, gopurs_runtime.Value]{1, int64(5), gopurs_runtime.Int(int64(10))}), gopurs_runtime.Int(int64(15))}))) == (int64(5))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Tuple[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
	V1 T_b
}

func Call_Main_negate(a_0 int64) int64 {
	return gopurs_runtime.IntNegate(a_0)
}

func Call_Main_Tuple__158284501(__eta_norm_1_0 *Constructor_Main_Tuple[int64, int64], __eta_norm_0_1 int64) *Constructor_Main_Tuple[*Constructor_Main_Tuple[int64, int64], int64] {
	return (&Constructor_Main_Tuple[*Constructor_Main_Tuple[int64, int64], int64]{1, __eta_norm_1_0, __eta_norm_0_1})
}

func Call_Main_Tuple__3273409525(__eta_norm_1_0 int64, __eta_norm_0_1 int64) *Constructor_Main_Tuple[int64, int64] {
	return (&Constructor_Main_Tuple[int64, int64]{1, __eta_norm_1_0, __eta_norm_0_1})
}

func Call_Main_Tuple__1512896373(__eta_norm_1_0 string, __eta_norm_0_1 string) *Constructor_Main_Tuple[string, string] {
	return (&Constructor_Main_Tuple[string, string]{1, __eta_norm_1_0, __eta_norm_0_1})
}

func Call_Main_test3(v_0 *Constructor_Main_Tuple[*Constructor_Main_Tuple[int64, gopurs_runtime.Value], gopurs_runtime.Value]) int64 {
	return ((v_0).V0).V0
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

func Rebox_Main_2291988990_1152654068(in *Constructor_Main_Tuple[*Constructor_Main_Tuple[int64, int64], int64]) *Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 3562159846, UnsafePtr: unsafe.Pointer(Rebox_Main_4045719060_1152654068(in.V0))}
	out.V1 = gopurs_runtime.Int(in.V1)
	return out
}

func Rebox_Main_2590881780_1152654068(in *Constructor_Main_Tuple[string, string]) *Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Str(in.V0)
	out.V1 = gopurs_runtime.Str(in.V1)
	return out
}

func Rebox_Main_4045719060_1152654068(in *Constructor_Main_Tuple[int64, int64]) *Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = gopurs_runtime.Int(in.V1)
	return out
}
