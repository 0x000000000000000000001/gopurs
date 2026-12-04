package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

//go:noinline
func Get_Main_C() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2167983901, UnsafePtr: unsafe.Pointer((&Constructor_Main_C[gopurs_runtime.Value]{1, value0, gopurs_runtime.CoerceToStruct[Constructor_Main_C[gopurs_runtime.Value]](value1)}))}
		})
	})
}

var cache_Main_N gopurs_runtime.Value
var once_Main_N sync.Once

func Get_Main_N() gopurs_runtime.Value {
	once_Main_N.Do(func() {
		cache_Main_N = gopurs_runtime.Value{Type: 9, IntVal: 2167983901, UnsafePtr: unsafe.Pointer((*Constructor_Main_C[gopurs_runtime.Value])(nil))}
	})
	return cache_Main_N
}

func Get_Main_C__375906512() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2167983901, UnsafePtr: unsafe.Pointer(Rebox_Main_3242048177_22075561(Call_Main_C__375906512(__eta_norm_1_0_box.FloatVal(), Rebox_Main_22075561_3242048177(gopurs_runtime.CoerceToStruct[Constructor_Main_C[gopurs_runtime.Value]](__eta_norm_0_unused_1_box)))))}
	})
}

func Get_Main_C__2528282516() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2167983901, UnsafePtr: unsafe.Pointer(Rebox_Main_3242048177_22075561(Call_Main_C__2528282516(__eta_norm_1_0_box.FloatVal(), Rebox_Main_22075561_3242048177(gopurs_runtime.CoerceToStruct[Constructor_Main_C[gopurs_runtime.Value]](__eta_norm_0_1_box)))))}
	})
}

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_test(v_0_box.FloatVal(), Rebox_Main_22075561_3242048177(gopurs_runtime.CoerceToStruct[Constructor_Main_C[gopurs_runtime.Value]](v1_1_box))))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(Call_Main_test(0.0, (&Constructor_Main_C[float64]{1, 1.0, (&Constructor_Main_C[float64]{1, 2.0, (&Constructor_Main_C[float64]{1, 3.0, (*Constructor_Main_C[float64])(nil)})})})))), gopurs_runtime.Value{})
		_ = __local_var_0_0
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_C[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 *Constructor_Main_C[T_a]
}

type Constructor_Main_N[T_a any] struct {
	Rc uint32
}

func Call_Main_C__375906512(__eta_norm_1_0 float64, __eta_norm_0_unused_1 *Constructor_Main_C[float64]) *Constructor_Main_C[float64] {
	return (&Constructor_Main_C[float64]{1, __eta_norm_1_0, (*Constructor_Main_C[float64])(nil)})
}

func Call_Main_C__2528282516(__eta_norm_1_0 float64, __eta_norm_0_1 *Constructor_Main_C[float64]) *Constructor_Main_C[float64] {
	return (&Constructor_Main_C[float64]{1, __eta_norm_1_0, __eta_norm_0_1})
}

func Call_Main_test(v_0_loop float64, v1_1_loop *Constructor_Main_C[float64]) float64 {
test:
	for {
		if false {
			continue test
		}
		var v_0 float64 = v_0_loop
		_ = v_0
		var v1_1 *Constructor_Main_C[float64] = v1_1_loop
		_ = v1_1
		var __t0 float64
		{
			if v1_1 == nil {
				__t0 = v_0
				goto end_branch_0
			}
		}
		{
			if v1_1 != nil {
				v_0_loop = (v_0) + ((v1_1).V0)
				v1_1_loop = (v1_1).V1
				continue test
				__t0 = func() float64 { panic("unreachable") }()
				goto end_branch_0
			}
		}
		{
			__t0 = gopurs_runtime.Fail[float64]("Failed pattern match")
		}
	end_branch_0:
		return __t0
	}
}

func Rebox_Main_22075561_3242048177(in *Constructor_Main_C[gopurs_runtime.Value]) *Constructor_Main_C[float64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_C[float64]{}
	out.V0 = in.V0.FloatVal()
	out.V1 = Rebox_Main_22075561_3242048177(in.V1)
	return out
}

func Rebox_Main_3242048177_22075561(in *Constructor_Main_C[float64]) *Constructor_Main_C[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_C[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Float(in.V0)
	out.V1 = Rebox_Main_3242048177_22075561(in.V1)
	return out
}
