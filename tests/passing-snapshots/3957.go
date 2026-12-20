package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_Nothing gopurs_runtime.Value
var once_Main_Nothing sync.Once

func Get_Main_Nothing() gopurs_runtime.Value {
	once_Main_Nothing.Do(func() {
		cache_Main_Nothing = gopurs_runtime.Value{Type: 9, IntVal: 3271839782, UnsafePtr: unsafe.Pointer((*Constructor_Main_Just[gopurs_runtime.Value])(nil))}
	})
	return cache_Main_Nothing
}

func Get_Main_Just() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3271839782, UnsafePtr: unsafe.Pointer((&Constructor_Main_Just[gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_f() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_f(x_0_box.IntVal))
	})
}

func Get_Main_g() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_g(x_0_box.IntVal))
	})
}

func Get_Main_weirdsum() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(accum_0_box gopurs_runtime.Value, f_dollar_1_1_box gopurs_runtime.Value, n_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_weirdsum(accum_0_box.IntVal, f_dollar_1_1_box, n_2_box.IntVal))
	})
}

func Get_Main_tricksyinners() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(accum_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_tricksyinners(accum_0_box.IntVal, x_1_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_f(int64(99999))
		message_1_1 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_0_0))
		result_2_2 := (__local_var_0_0) == (int64(0))
		_ = result_2_2
		__local_var_3_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_1_1))
		_ = __local_var_3_3
		var __t5 gopurs_runtime.Value
		if (result_2_2) != (true) {
			__t5 = __local_var_3_3
		} else {
			__t5 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_4_4 := __t5
		_unused21_5_7 := gopurs_runtime.Apply(__local_var_4_4, gopurs_runtime.Value{})
		_ = _unused21_5_7
		__ffi_effect_arg_9 := message_1_1
		__ffi_effect_arg_10 := result_2_2
		_unused5_5_6 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_9, __ffi_effect_arg_10)
		_ = _unused5_5_6
		__local_var_6_11 := Call_Main_g(int64(100000))
		message_7_12 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_11))
		result_8_13 := (__local_var_6_11) == (int64(0))
		_ = result_8_13
		__local_var_9_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_12))
		_ = __local_var_9_14
		var __t17 gopurs_runtime.Value
		if (result_8_13) != (true) {
			__t17 = gopurs_runtime.Apply(__local_var_9_14, gopurs_runtime.Value{})
		} else {
			__t17 = Get_Data_Unit_unit()
		}
		_unused21_10_16 := __t17
		_ = _unused21_10_16
		__ffi_effect_arg_19 := message_7_12
		__ffi_effect_arg_20 := result_8_13
		_unused10_10_15 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		_ = _unused10_10_15
		__local_var_11_21 := Call_Main_weirdsum(int64(0), gopurs_runtime.Func(func(x_11 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t22 gopurs_runtime.Value
			{
				if (x_11.IntVal) < (int64(5)) {
					__t22 = gopurs_runtime.Value{Type: 9, IntVal: 3271839782, UnsafePtr: unsafe.Pointer((&Constructor_Main_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
						if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
							return int64(int32((guardedLeft) * (guardedRight)))
						}
						return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
					}(int64(2), x_11.IntVal))}))}
					goto end_branch_22
				}
			}
			{
				__t22 = gopurs_runtime.Value{Type: 9, IntVal: 3271839782, UnsafePtr: unsafe.Pointer((*Constructor_Main_Just[gopurs_runtime.Value])(nil))}
			}
		end_branch_22:
			return __t22
		}), int64(100000))
		message_12_23 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(20)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_11_21))
		result_13_24 := (__local_var_11_21) == (int64(20))
		_ = result_13_24
		__local_var_14_25 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_23))
		_ = __local_var_14_25
		var __t28 gopurs_runtime.Value
		if (result_13_24) != (true) {
			__t28 = gopurs_runtime.Apply(__local_var_14_25, gopurs_runtime.Value{})
		} else {
			__t28 = Get_Data_Unit_unit()
		}
		_unused21_15_27 := __t28
		_ = _unused21_15_27
		__ffi_effect_arg_30 := message_12_23
		__ffi_effect_arg_31 := result_13_24
		_unused19_15_26 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_30, __ffi_effect_arg_31)
		_ = _unused19_15_26
		__local_var_16_32 := Call_Main_tricksyinners(int64(0), int64(100000))
		message_17_33 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200009)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_16_32))
		result_18_34 := (__local_var_16_32) == (int64(200009))
		_ = result_18_34
		__local_var_19_35 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_33))
		_ = __local_var_19_35
		var __t38 gopurs_runtime.Value
		if (result_18_34) != (true) {
			__t38 = gopurs_runtime.Apply(__local_var_19_35, gopurs_runtime.Value{})
		} else {
			__t38 = Get_Data_Unit_unit()
		}
		_unused21_20_37 := __t38
		_ = _unused21_20_37
		__ffi_effect_arg_40 := message_17_33
		__ffi_effect_arg_41 := result_18_34
		_unused24_20_36 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_40, __ffi_effect_arg_41)
		_ = _unused24_20_36
		__ffi_effect_arg_43 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_43)
	})
}

type Constructor_Main_Nothing[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Just[T_a any] struct {
	Rc uint32
	V0 T_a
}

func Call_Main_f(x_0_loop int64) int64 {
	if (x_0_loop) == (int64(int32(x_0_loop))) {
		x_0_loop := int32(x_0_loop)
	f__i32:
		for {
			if false {
				continue f__i32
			}
			x_0 := x_0_loop
			_ = x_0
			{
				if (x_0) == (int32(0)) {
					return int64(0)
				}
			}
			{
				x_0_loop = (x_0) - (int32(1))
				continue f__i32
			}
		}
	} else {
	f:
		for {
			if false {
				continue f
			}
			var x_0 int64 = x_0_loop
			_ = x_0
			{
				if (x_0) == (int64(0)) {
					return int64(0)
				}
			}
			{
				x_0_loop = gopurs_runtime.IntSub(x_0, int64(1))
				continue f
			}
		}
	}
}

func Call_Main_g(x_0_loop int64) int64 {
	if (x_0_loop) == (int64(int32(x_0_loop))) {
		x_0_loop := int32(x_0_loop)
	g__i32:
		for {
			if false {
				continue g__i32
			}
			x_0 := x_0_loop
			_ = x_0
			{
				if (x_0) == (int32(0)) {
					return int64(0)
				}
			}
			{
				{
					if (x_0) == (x_0) {
						x_0_loop = (x_0) - (int32(1))
						continue g__i32
					}
				}
				{
					x_0_loop = (x_0) - (int32(2))
					continue g__i32
				}
			}
		}
	} else {
	g:
		for {
			if false {
				continue g
			}
			var x_0 int64 = x_0_loop
			_ = x_0
			{
				if (x_0) == (int64(0)) {
					return int64(0)
				}
			}
			{
				{
					if (x_0) == (x_0) {
						x_0_loop = gopurs_runtime.IntSub(x_0, int64(1))
						continue g
					}
				}
				{
					x_0_loop = gopurs_runtime.IntSub(x_0, int64(2))
					continue g
				}
			}
		}
	}
}

func Call_Main_weirdsum(accum_0_loop int64, f_dollar_1_1_loop gopurs_runtime.Value, n_2_loop int64) int64 {
weirdsum:
	for {
		if false {
			continue weirdsum
		}
		var accum_0 int64 = accum_0_loop
		_ = accum_0
		var f_dollar_1_1 gopurs_runtime.Value = f_dollar_1_1_loop
		_ = f_dollar_1_1
		var n_2 int64 = n_2_loop
		_ = n_2
		{
			if (n_2) == (int64(0)) {
				return accum_0
			}
		}
		{
			__local_var_3_0 := gopurs_runtime.Apply(f_dollar_1_1, gopurs_runtime.Int(n_2))
			_ = __local_var_3_0
			{
				if __local_var_3_0.Type == 9 && __local_var_3_0.IntVal == 3271839782 && __local_var_3_0.UnsafePtr != nil {
					accum_0_loop = gopurs_runtime.IntAdd(accum_0, (*Constructor_Main_Just[gopurs_runtime.Value])(__local_var_3_0.UnsafePtr).V0.IntVal)
					f_dollar_1_1_loop = f_dollar_1_1
					n_2_loop = gopurs_runtime.IntSub(n_2, int64(1))
					continue weirdsum
				}
			}
			{
				accum_0_loop = accum_0
				f_dollar_1_1_loop = f_dollar_1_1
				n_2_loop = gopurs_runtime.IntSub(n_2, int64(1))
				continue weirdsum
			}
		}
	}
}

func Call_Main_tricksyinners(accum_0_loop int64, x_1_loop int64) int64 {
	if ((accum_0_loop) == (int64(int32(accum_0_loop)))) && ((x_1_loop) == (int64(int32(x_1_loop)))) {
		accum_0_loop := int32(accum_0_loop)
		x_1_loop := int32(x_1_loop)
	tricksyinners__i32:
		for {
			if false {
				continue tricksyinners__i32
			}
			accum_0 := accum_0_loop
			_ = accum_0
			x_1 := x_1_loop
			_ = x_1
			{
				if (x_1) == (int32(0)) {
					return int64((accum_0) + (int32(gopurs_runtime.IntMulExact32(int64((x_1)+(int32(3))), int64((x_1)+(int32(3)))))))
				}
			}
			{
				accum_0_loop = (accum_0) + (int32(2))
				x_1_loop = (x_1) - (int32(1))
				continue tricksyinners__i32
			}
		}
	} else {
	tricksyinners:
		for {
			if false {
				continue tricksyinners
			}
			var accum_0 int64 = accum_0_loop
			_ = accum_0
			var x_1 int64 = x_1_loop
			_ = x_1
			{
				if (x_1) == (int64(0)) {
					return gopurs_runtime.IntAdd(accum_0, gopurs_runtime.IntMul(gopurs_runtime.IntAdd(x_1, int64(3)), gopurs_runtime.IntAdd(x_1, int64(3))))
				}
			}
			{
				accum_0_loop = gopurs_runtime.IntAdd(accum_0, int64(2))
				x_1_loop = gopurs_runtime.IntSub(x_1, int64(1))
				continue tricksyinners
			}
		}
	}
}
