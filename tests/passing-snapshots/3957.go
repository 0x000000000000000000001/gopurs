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

func Get_Main_Just__1283418637() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3271839782, UnsafePtr: unsafe.Pointer(Rebox_Main_2656528265_4188394610(Call_Main_Just__1283418637(__eta_norm_0_0_box.IntVal)))}
	})
}

func Get_Main_weirdsum() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(accum_0_box gopurs_runtime.Value, f1_1_box gopurs_runtime.Value, n_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_weirdsum(accum_0_box.IntVal, f1_1_box, n_2_box.IntVal))
	})
}

func Get_Main_tricksyinners() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(accum_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_tricksyinners(accum_0_box.IntVal, x_1_box.IntVal))
	})
}

func Get_Main_g() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_g(x_0_box.IntVal))
	})
}

func Get_Main_f() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_f(x_0_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_f(int64(99999))
		result_1_1 := (__local_var_0_0) == (int64(0))
		_ = result_1_1
		message_2_2 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_0_0))
		__local_var_3_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_2_2))
		_ = __local_var_3_3
		var __t5 gopurs_runtime.Value
		if (result_1_1) != (true) {
			__t5 = __local_var_3_3
		} else {
			__t5 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_4_4 := __t5
		_dollar___unused_5_7 := gopurs_runtime.Apply(__local_var_4_4, gopurs_runtime.Value{})
		_ = _dollar___unused_5_7
		_dollar___unused_5_6 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_2_2), gopurs_runtime.Bool(result_1_1), gopurs_runtime.Value{})
		_ = _dollar___unused_5_6
		__local_var_6_8 := Call_Main_g(int64(100000))
		result_7_9 := (__local_var_6_8) == (int64(0))
		_ = result_7_9
		message_8_10 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_8))
		__local_var_9_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_10))
		_ = __local_var_9_11
		var __t14 gopurs_runtime.Value
		if (result_7_9) != (true) {
			__t14 = gopurs_runtime.Apply(__local_var_9_11, gopurs_runtime.Value{})
		} else {
			__t14 = Get_Data_Unit_unit()
		}
		_dollar___unused_10_13 := __t14
		_ = _dollar___unused_10_13
		_dollar___unused_10_12 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_8_10), gopurs_runtime.Bool(result_7_9), gopurs_runtime.Value{})
		_ = _dollar___unused_10_12
		__local_var_11_15 := Call_Main_weirdsum(int64(0), gopurs_runtime.Func(func(x_11 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t16 gopurs_runtime.Value
			{
				if (x_11.IntVal) < (int64(5)) {
					__t16 = gopurs_runtime.Value{Type: 9, IntVal: 3271839782, UnsafePtr: unsafe.Pointer((&Constructor_Main_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
						if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
							return int64(int32((guardedLeft) * (guardedRight)))
						}
						return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
					}(int64(2), x_11.IntVal))}))}
					goto end_branch_16
				}
			}
			{
				__t16 = gopurs_runtime.Value{Type: 9, IntVal: 3271839782, UnsafePtr: unsafe.Pointer((*Constructor_Main_Just[gopurs_runtime.Value])(nil))}
			}
		end_branch_16:
			return __t16
		}), int64(100000))
		result_12_17 := (__local_var_11_15) == (int64(20))
		_ = result_12_17
		message_13_18 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(20)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_11_15))
		__local_var_14_19 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_18))
		_ = __local_var_14_19
		var __t22 gopurs_runtime.Value
		if (result_12_17) != (true) {
			__t22 = gopurs_runtime.Apply(__local_var_14_19, gopurs_runtime.Value{})
		} else {
			__t22 = Get_Data_Unit_unit()
		}
		_dollar___unused_15_21 := __t22
		_ = _dollar___unused_15_21
		_dollar___unused_15_20 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_13_18), gopurs_runtime.Bool(result_12_17), gopurs_runtime.Value{})
		_ = _dollar___unused_15_20
		__local_var_16_23 := Call_Main_tricksyinners(int64(0), int64(100000))
		result_17_24 := (__local_var_16_23) == (int64(200009))
		_ = result_17_24
		message_18_25 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200009)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_16_23))
		__local_var_19_26 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_25))
		_ = __local_var_19_26
		var __t29 gopurs_runtime.Value
		if (result_17_24) != (true) {
			__t29 = gopurs_runtime.Apply(__local_var_19_26, gopurs_runtime.Value{})
		} else {
			__t29 = Get_Data_Unit_unit()
		}
		_dollar___unused_20_28 := __t29
		_ = _dollar___unused_20_28
		_dollar___unused_20_27 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_18_25), gopurs_runtime.Bool(result_17_24), gopurs_runtime.Value{})
		_ = _dollar___unused_20_27
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Nothing[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Just[T_a any] struct {
	Rc uint32
	V0 T_a
}

func Call_Main_Just__1283418637(__eta_norm_0_0 int64) *Constructor_Main_Just[int64] {
	return (&Constructor_Main_Just[int64]{1, __eta_norm_0_0})
}

func Call_Main_weirdsum(accum_0_loop int64, f1_1_loop gopurs_runtime.Value, n_2_loop int64) int64 {
weirdsum:
	for {
		if false {
			continue weirdsum
		}
		var accum_0 int64 = accum_0_loop
		_ = accum_0
		var f1_1 gopurs_runtime.Value = f1_1_loop
		_ = f1_1
		var n_2 int64 = n_2_loop
		_ = n_2
		{
			if (n_2) == (int64(0)) {
				return accum_0
			}
		}
		{
			__local_var_3_0 := gopurs_runtime.Apply(f1_1, gopurs_runtime.Int(n_2))
			_ = __local_var_3_0
			{
				if __local_var_3_0.Type == 9 && __local_var_3_0.IntVal == 3271839782 && __local_var_3_0.UnsafePtr != nil {
					accum_0_loop = gopurs_runtime.IntAdd(accum_0, (*Constructor_Main_Just[gopurs_runtime.Value])(__local_var_3_0.UnsafePtr).V0.IntVal)
					f1_1_loop = f1_1
					n_2_loop = gopurs_runtime.IntSub(n_2, int64(1))
					continue weirdsum
				}
			}
			{
				accum_0_loop = accum_0
				f1_1_loop = f1_1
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

func Rebox_Main_2656528265_4188394610(in *Constructor_Main_Just[int64]) *Constructor_Main_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Just[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	return out
}
