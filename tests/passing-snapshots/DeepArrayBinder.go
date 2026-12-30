package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

//go:noinline
func Get_Main_Cons() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, value0, gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](value1)}))}
		})
	})
}

var cache_Main_Nil gopurs_runtime.Value
var once_Main_Nil sync.Once

func Get_Main_Nil() gopurs_runtime.Value {
	once_Main_Nil.Do(func() {
		cache_Main_Nil = gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(nil))}
	})
	return cache_Main_Nil
}

func Get_Main_match2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_match2(Rebox_Main_176455803_332595043(gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](_dollar_clause0_0_box))))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "Incorrect result!"
		__ffi_effect_arg_2 := (Call_Main_match2((&Constructor_Main_Cons[float64]{1, 1.0, (&Constructor_Main_Cons[float64]{1, 2.0, (&Constructor_Main_Cons[float64]{1, 3.0, (&Constructor_Main_Cons[float64]{1, 4.0, (&Constructor_Main_Cons[float64]{1, 5.0, (&Constructor_Main_Cons[float64]{1, 6.0, (&Constructor_Main_Cons[float64]{1, 7.0, (&Constructor_Main_Cons[float64]{1, 8.0, (&Constructor_Main_Cons[float64]{1, 9.0, (*Constructor_Main_Cons[float64])(nil)})})})})})})})})}))) == (100.0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_2)
		__ffi_effect_arg_4 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
	})
}

type Constructor_Main_Cons[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 *Constructor_Main_Cons[T_a]
}

type Constructor_Main_Nil[T_a any] struct {
	Rc uint32
}

func Call_Main_match2(_dollar_clause0_0 *Constructor_Main_Cons[float64]) float64 {
	{
		var __t_and_1 bool = false
		if _dollar_clause0_0 != nil {
			var __t_tag_0 *Constructor_Main_Cons[float64] = (_dollar_clause0_0).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			return (((_dollar_clause0_0).V0) * (((_dollar_clause0_0).V1).V0)) + (Call_Main_match2(((_dollar_clause0_0).V1).V1))
		}
	}
	{
		return 0.0
	}
}

func Rebox_Main_176455803_332595043(in *Constructor_Main_Cons[gopurs_runtime.Value]) *Constructor_Main_Cons[float64] {
	if in == nil {
		return nil
	}
	_n := 0
	for _p := in; _p != nil; _p = _p.V1 {
		_n++
	}
	_slab := make([]Constructor_Main_Cons[float64], _n)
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
