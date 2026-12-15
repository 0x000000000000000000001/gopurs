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

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_test(v_0_box.FloatVal(), Rebox_Main_22075561_3242048177(gopurs_runtime.CoerceToStruct[Constructor_Main_C[gopurs_runtime.Value]](v1_1_box))))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := Data_Show_ShowNumberImpl(Call_Main_test(0.0, (&Constructor_Main_C[float64]{1, 1.0, (&Constructor_Main_C[float64]{1, 2.0, (&Constructor_Main_C[float64]{1, 3.0, (*Constructor_Main_C[float64])(nil)})})})))
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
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
		if v1_1 == nil {
			return v_0
		} else {
			v_0_loop = (v_0) + ((v1_1).V0)
			v1_1_loop = (v1_1).V1
			continue test
		}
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
