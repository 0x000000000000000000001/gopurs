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
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_test(_dollar_clause0_0_box.FloatVal(), Rebox_Main_22075561_3242048177(gopurs_runtime.CoerceToStruct[Constructor_Main_C[gopurs_runtime.Value]](_dollar_clause1_1_box))))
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

func Call_Main_test(_dollar_clause0_0_loop float64, _dollar_clause1_1_loop *Constructor_Main_C[float64]) float64 {
test:
	for {
		if false {
			continue test
		}
		var _dollar_clause0_0 float64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 *Constructor_Main_C[float64] = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		if _dollar_clause1_1 == nil {
			return _dollar_clause0_0
		} else {
			_dollar_clause0_0_loop = (_dollar_clause0_0) + ((_dollar_clause1_1).V0)
			_dollar_clause1_1_loop = (_dollar_clause1_1).V1
			continue test
		}
	}
}

func Rebox_Main_22075561_3242048177(in *Constructor_Main_C[gopurs_runtime.Value]) *Constructor_Main_C[float64] {
	if in == nil {
		return nil
	}
	_n := 0
	for _p := in; _p != nil; _p = _p.V1 {
		_n++
	}
	_slab := make([]Constructor_Main_C[float64], _n)
	_i := 0
	for _cur := in; _cur != nil; _cur = _cur.V1 {
		_node := &_slab[_i]
		_node.V0 = _cur.V0.FloatVal()
		if _i+1 < _n {
			_node.V1 = &_slab[_i+1]
		}
		_i++
	}
	return &_slab[0]
}
