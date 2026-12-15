package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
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

func Get_Main_tupleEq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_tupleEq)
}

func Call_Main_tupleEq1___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	return (((*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.StrVal())) && (((*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V1.StrVal()))
}

var cache_Main_tupleEq1 gopurs_runtime.Value
var once_Main_tupleEq1 sync.Once

func Get_Main_tupleEq1() gopurs_runtime.Value {
	once_Main_tupleEq1.Do(func() {
		cache_Main_tupleEq1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_tupleEq1___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_tupleEq1
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "empty string"
		__ffi_effect_arg_2 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_2)
		__ffi_effect_arg_4 := "quote"
		__ffi_effect_arg_5 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_4, __ffi_effect_arg_5)
		__ffi_effect_arg_7 := "starts with quote"
		__ffi_effect_arg_8 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_7, __ffi_effect_arg_8)
		__ffi_effect_arg_10 := "ends with quote"
		__ffi_effect_arg_11 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_10, __ffi_effect_arg_11)
		__ffi_effect_arg_13 := "two quotes"
		__ffi_effect_arg_14 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_13, __ffi_effect_arg_14)
		__ffi_effect_arg_16 := "starts with two quotes"
		__ffi_effect_arg_17 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		__ffi_effect_arg_19 := "ends with two quotes"
		__ffi_effect_arg_20 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		__ffi_effect_arg_22 := "starts and ends with two quotes"
		__ffi_effect_arg_23 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_22, __ffi_effect_arg_23)
		__ffi_effect_arg_25 := "mixture 1"
		__ffi_effect_arg_26 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_25, __ffi_effect_arg_26)
		__ffi_effect_arg_28 := "mixture 2"
		__ffi_effect_arg_29 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		__ffi_effect_arg_31 := "too many quotes 1"
		__ffi_effect_arg_32 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_31, __ffi_effect_arg_32)
		__ffi_effect_arg_34 := "too many quotes 2"
		__ffi_effect_arg_35 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_34, __ffi_effect_arg_35)
		__ffi_effect_arg_37 := "too many quotes 3"
		__ffi_effect_arg_38 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
		__ffi_effect_arg_40 := "too many quotes 4"
		__ffi_effect_arg_41 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_40, __ffi_effect_arg_41)
		__ffi_effect_arg_43 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_43)
	})
}

type Constructor_Main_Tuple[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
	V1 T_b
}

func Call_Main_tupleEq(dictEq_0 gopurs_runtime.Value, dictEq1_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_802550367_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(x_2 gopurs_runtime.Value, y_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_0, "eq"), (*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_2.UnsafePtr).V0, (*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_3.UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq1_1, "eq"), (*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_2.UnsafePtr).V1, (*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_3.UnsafePtr).V1).IntVal) != (0)))
	})})))}
}

func Rebox_Main_802550367_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}
