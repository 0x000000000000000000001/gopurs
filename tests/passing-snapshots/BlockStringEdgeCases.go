package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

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
