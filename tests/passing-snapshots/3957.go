package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_intSub()
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_mul() gopurs_runtime.Value {
	return Get_Data_Semiring_intMul()
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2867988789()
}

func Get_Main_lessThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThan(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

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
		_dollar___unused_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_f(int64(99999)), int64(0)}), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		_dollar___unused_1_1 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_g(int64(100000)), int64(0)}), gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_weirdsum(int64(0), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t3 gopurs_runtime.Value
			{
				if (x_2.IntVal) < (int64(5)) {
					__t3 = gopurs_runtime.Value{Type: 9, IntVal: 3271839782, UnsafePtr: unsafe.Pointer((&Constructor_Main_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
						if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
							return int64(int32((guardedLeft) * (guardedRight)))
						}
						return gopurs_runtime.IntMul(guardedLeft, guardedRight)
					}(int64(2), x_2.IntVal))}))}
					goto end_branch_3
				}
			}
			{
				__t3 = gopurs_runtime.Value{Type: 9, IntVal: 3271839782, UnsafePtr: unsafe.Pointer((*Constructor_Main_Just[gopurs_runtime.Value])(nil))}
			}
		end_branch_3:
			return __t3
		}), int64(100000)), int64(20)}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_4 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_tricksyinners(int64(0), int64(100000)), int64(200009)}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_4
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

func Call_Main_lessThan(a1_0 int64, a2_1 int64) bool {
	return (a1_0) < (a2_1)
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
		return func() int64 {
			accum_0_loop := int32(accum_0_loop)
			x_1_loop := int32(x_1_loop)
		tricksyinners:
			for {
				if false {
					continue tricksyinners
				}
				accum_0 := accum_0_loop
				_ = accum_0
				x_1 := x_1_loop
				_ = x_1
				{
					if (x_1) == (int32(0)) {
						return int64((accum_0) + (int32(gopurs_runtime.IntMul(int64((x_1)+(int32(3))), int64((x_1)+(int32(3)))))))
					}
				}
				{
					accum_0_loop = (accum_0) + (int32(2))
					x_1_loop = (x_1) - (int32(1))
					continue tricksyinners
				}
			}
		}()
	}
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

func Call_Main_g(x_0_loop int64) int64 {
	if (x_0_loop) == (int64(int32(x_0_loop))) {
		return func() int64 {
			x_0_loop := int32(x_0_loop)
		g:
			for {
				if false {
					continue g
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
						continue g
					}
				}
				{
					x_0_loop = (x_0) - (int32(2))
					continue g
				}
			}
		}()
	}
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

func Call_Main_f(x_0_loop int64) int64 {
	if (x_0_loop) == (int64(int32(x_0_loop))) {
		return func() int64 {
			x_0_loop := int32(x_0_loop)
		f:
			for {
				if false {
					continue f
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
					continue f
				}
			}
		}()
	}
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

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_2656528265_4188394610(in *Constructor_Main_Just[int64]) *Constructor_Main_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Just[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	return out
}
