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
		return gopurs_runtime.Float(Call_Main_match2(gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](_dollar_clause0_0_box)))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("Incorrect result!", 17), gopurs_runtime.Bool((Call_Main_match2((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Float(1.0), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Float(2.0), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Float(3.0), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Float(4.0), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Float(5.0), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Float(6.0), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Float(7.0), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Float(8.0), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Float(9.0), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)})})})})})})})})}))) == (100.0)))
		_unused16_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused16_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

type Constructor_Main_Cons[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 *Constructor_Main_Cons[gopurs_runtime.Value]
}

type Constructor_Main_Nil[T_a any] struct {
	Rc uint32
}

func Call_Main_match2(_dollar_clause0_0 *Constructor_Main_Cons[gopurs_runtime.Value]) float64 {
	{
		var __t_and_1 bool = false
		if _dollar_clause0_0 != nil {
			var __t_tag_0 *Constructor_Main_Cons[gopurs_runtime.Value] = (_dollar_clause0_0).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			return (((_dollar_clause0_0).V0.FloatVal()) * (((_dollar_clause0_0).V1).V0.FloatVal())) + (Call_Main_match2(((_dollar_clause0_0).V1).V1))
		}
	}
	{
		return 0.0
	}
}
