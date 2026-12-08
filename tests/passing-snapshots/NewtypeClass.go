package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1726508566 = struct {
	P_append gopurs_runtime.Value
}

var cache_Main_coerce gopurs_runtime.Value
var once_Main_coerce sync.Once

func Get_Main_coerce() gopurs_runtime.Value {
	once_Main_coerce.Do(func() {
		cache_Main_coerce = Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
	})
	return cache_Main_coerce
}

var cache_Main_coerce1 gopurs_runtime.Value
var once_Main_coerce1 sync.Once

func Get_Main_coerce1() gopurs_runtime.Value {
	once_Main_coerce1.Do(func() {
		cache_Main_coerce1 = Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
	})
	return cache_Main_coerce1
}

//go:noinline
func Get_Main_Pair() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer((&Constructor_Main_Pair[gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

func Get_Main_Pair__1394429419() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer(Rebox_Main_1557125915_791404512(Call_Main_Pair__1394429419(__eta_norm_1_0_box.IntVal, __eta_norm_0_1_box.IntVal)))}
	})
}

func Get_Main_Multiplicative() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Multiplicative)
}

func Get_Main_wrap() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar___unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrap(gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar___unused_0_box))
	})
}

var cache_Main_wrap1 gopurs_runtime.Value
var once_Main_wrap1 sync.Once

func Get_Main_wrap1() gopurs_runtime.Value {
	once_Main_wrap1.Do(func() {
		cache_Main_wrap1 = Call_Main_wrap(gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}))
	})
	return cache_Main_wrap1
}

func Get_Main_unwrap() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar___unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar___unused_0_box))
	})
}

var cache_Main_unwrap1 gopurs_runtime.Value
var once_Main_unwrap1 sync.Once

func Get_Main_unwrap1() gopurs_runtime.Value {
	once_Main_unwrap1.Do(func() {
		cache_Main_unwrap1 = Call_Main_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}))
	})
	return cache_Main_unwrap1
}

func Get_Main_semiringMultiplicative() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_semiringMultiplicative)
}

func Get_Main_foldPair() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictSemigroup_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foldPair(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](dictSemigroup_0_box), f_1_box, gopurs_runtime.CoerceToStruct[Constructor_Main_Pair[gopurs_runtime.Value]](v_2_box))
	})
}

func Get_Main_ala() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(dictFunctor_0_box gopurs_runtime.Value, _dollar___unused_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value, f_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_ala(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box), gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar___unused_1_box), v_2_box, f_3_box)
	})
}

var cache_Main_ala1 gopurs_runtime.Value
var once_Main_ala1 sync.Once

func Get_Main_ala1() gopurs_runtime.Value {
	once_Main_ala1.Do(func() {
		cache_Main_ala1 = gopurs_runtime.Apply2(Get_Main_ala(), Get_Data_Functor_functorFn(), gopurs_runtime.Value{})
	})
	return cache_Main_ala1
}

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictSemiring_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_test(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](dictSemiring_0_box))
	})
}

func Get_Main_test__2116427537() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_test__2116427537(Rebox_Main_791404512_1557125915(gopurs_runtime.CoerceToStruct[Constructor_Main_Pair[gopurs_runtime.Value]](__eta_norm_0_0_box))))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_0_0 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(Call_Main_test__2116427537((&Constructor_Main_Pair[int64]{1, int64(2), int64(3)})))), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Pair[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 T_a
}

type Constructor_Main_Newtype[T_t any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004e006500770074007900700065
func init() {
	gopurs_runtime.RegisterValueDict(1443761658, "Constructor_Main_Newtype", "Coercible0")
}

func Call_Main_Pair__1394429419(__eta_norm_1_0 int64, __eta_norm_0_1 int64) *Constructor_Main_Pair[int64] {
	return (&Constructor_Main_Pair[int64]{1, __eta_norm_1_0, __eta_norm_0_1})
}

func Call_Main_Multiplicative(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_wrap(_dollar___unused_0 *Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
}

func Call_Main_unwrap(_dollar___unused_0 *Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
}

func Call_Main_semiringMultiplicative(dictSemiring_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer((&Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(v_1 gopurs_runtime.Value, v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictSemiring_0, "mul"), v_1, v1_2)
	})}))}
}

func Call_Main_foldPair(dictSemigroup_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value], f_1 gopurs_runtime.Value, v_2 *Constructor_Main_Pair[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictSemigroup_0.V0, gopurs_runtime.Apply(f_1, (v_2).V0), gopurs_runtime.Apply(f_1, (v_2).V1))
}

func Call_Main_ala(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], _dollar___unused_1 *Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value], v_2 gopurs_runtime.Value, f_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictFunctor_0.V0, Call_Main_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{})), gopurs_runtime.Apply(f_3, Call_Main_wrap(gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}))))
}

func Call_Main_test(dictSemiring_0 *Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]) gopurs_runtime.Value {
	__callback_fn_0 := Get_Main_foldPair()
	__callback_arg_1 := GRec_Main_1726508566{gopurs_runtime.Func2(func(v_1 gopurs_runtime.Value, v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(dictSemiring_0.V1, v_1, v1_2)
	})}
	return Call_Main_ala(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorFn()), gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}), gopurs_runtime.Value{}, func(__native_callback func(GRec_Main_1726508566) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
			orig := __callback_arg_1
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_append)
		}())
	}(gopurs_runtime.FunctionData[func(GRec_Main_1726508566) gopurs_runtime.Value](__callback_fn_0)))
}

func Call_Main_test__2116427537(__eta_norm_0_0 *Constructor_Main_Pair[int64]) int64 {
	__callback_fn_0 := Get_Main_foldPair()
	__callback_arg_1 := GRec_Main_1726508566{gopurs_runtime.Func2(func(v_1 gopurs_runtime.Value, v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(gopurs_runtime.IntMul(v_1.IntVal, v1_2.IntVal))
	})}
	return gopurs_runtime.Apply(Call_Main_ala(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorFn()), gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}), gopurs_runtime.Value{}, func(__native_callback func(GRec_Main_1726508566) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
			orig := __callback_arg_1
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_append)
		}())
	}(gopurs_runtime.FunctionData[func(GRec_Main_1726508566) gopurs_runtime.Value](__callback_fn_0))), gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer(Rebox_Main_1557125915_791404512(__eta_norm_0_0))}).IntVal
}

func Rebox_Main_1557125915_791404512(in *Constructor_Main_Pair[int64]) *Constructor_Main_Pair[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Pair[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = gopurs_runtime.Int(in.V1)
	return out
}

func Rebox_Main_791404512_1557125915(in *Constructor_Main_Pair[gopurs_runtime.Value]) *Constructor_Main_Pair[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Pair[int64]{}
	out.V0 = in.V0.IntVal
	out.V1 = in.V1.IntVal
	return out
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("append")
