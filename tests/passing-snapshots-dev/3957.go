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
		__local_var_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_f(int64(99999))), gopurs_runtime.Int(int64(0))))
		_unused5_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused5_1_1
		_unused10_2_2 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_g(int64(100000))), gopurs_runtime.Int(int64(0))), gopurs_runtime.Value{})
		_ = _unused10_2_2
		_unused19_3_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_weirdsum(int64(0), gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			{
				if (x_3.IntVal) < (int64(5)) {
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 3271839782, UnsafePtr: unsafe.Pointer((&Constructor_Main_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
						if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
							return int64(int32((guardedLeft) * (guardedRight)))
						}
						return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
					}(int64(2), x_3.IntVal))}))}
					goto end_branch_4
				}
			}
			{
				__t4 = gopurs_runtime.Value{Type: 9, IntVal: 3271839782, UnsafePtr: unsafe.Pointer((*Constructor_Main_Just[gopurs_runtime.Value])(nil))}
			}
		end_branch_4:
			return __t4
		}), int64(100000))), gopurs_runtime.Int(int64(20))), gopurs_runtime.Value{})
		_ = _unused19_3_3
		_unused24_4_5 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_tricksyinners(int64(0), int64(100000))), gopurs_runtime.Int(int64(200009))), gopurs_runtime.Value{})
		_ = _unused24_4_5
		__ffi_effect_arg_7 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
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
