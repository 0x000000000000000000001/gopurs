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
		return gopurs_runtime.Float(Call_Main_test(_dollar_clause0_0_box.FloatVal(), gopurs_runtime.CoerceToStruct[Constructor_Main_C[gopurs_runtime.Value]](_dollar_clause1_1_box)))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(Call_Main_test(0.0, (&Constructor_Main_C[gopurs_runtime.Value]{1, gopurs_runtime.Float(1.0), (&Constructor_Main_C[gopurs_runtime.Value]{1, gopurs_runtime.Float(2.0), (&Constructor_Main_C[gopurs_runtime.Value]{1, gopurs_runtime.Float(3.0), (*Constructor_Main_C[gopurs_runtime.Value])(nil)})})}))))
		_unused9_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused9_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

type Constructor_Main_C[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 *Constructor_Main_C[gopurs_runtime.Value]
}

type Constructor_Main_N[T_a any] struct {
	Rc uint32
}

func Call_Main_test(_dollar_clause0_0_loop float64, _dollar_clause1_1_loop *Constructor_Main_C[gopurs_runtime.Value]) float64 {
test:
	for {
		if false {
			continue test
		}
		var _dollar_clause0_0 float64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 *Constructor_Main_C[gopurs_runtime.Value] = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		if _dollar_clause1_1 == nil {
			return _dollar_clause0_0
		} else {
			_dollar_clause0_0_loop = (_dollar_clause0_0) + ((_dollar_clause1_1).V0.FloatVal())
			_dollar_clause1_1_loop = (_dollar_clause1_1).V1
			continue test
		}
	}
}
