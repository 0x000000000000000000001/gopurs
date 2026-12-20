package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

//go:noinline
func Get_Main_Pair() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer((&Constructor_Main_Pair[gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

func Get_Main_Multiplicative() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Multiplicative)
}

func Get_Main_semiringMultiplicative() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_semiringMultiplicative)
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = Call_Main_semiringMultiplicative(gopurs_runtime.Value{Type: 9, IntVal: 134961754, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringInt()))})
	})
	return cache_Main__dollar_dict_0
}

var cache_Main_newtypeMultiplicative gopurs_runtime.Value
var once_Main_newtypeMultiplicative sync.Once

func Get_Main_newtypeMultiplicative() gopurs_runtime.Value {
	once_Main_newtypeMultiplicative.Do(func() {
		cache_Main_newtypeMultiplicative = gopurs_runtime.Value{Type: 9, IntVal: 1443761658, UnsafePtr: unsafe.Pointer((&Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{}
		})}))}
	})
	return cache_Main_newtypeMultiplicative
}

func Get_Main_wrap() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrap(gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_0_box))
	})
}

func Get_Main_unwrap() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_0_box))
	})
}

func Get_Main_foldPair() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dict_0_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value, _arg0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foldPair(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](dict_0_0_box), f_1_box, gopurs_runtime.CoerceToStruct[Constructor_Main_Pair[gopurs_runtime.Value]](_arg0_2_box))
	})
}

func Get_Main_ala() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(dict_0_0_box gopurs_runtime.Value, dict_1_1_box gopurs_runtime.Value, _unused0_2_box gopurs_runtime.Value, f_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_ala(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_0_box), gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](dict_1_1_box), _unused0_2_box, f_3_box)
	})
}

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_test(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](dict_0_0_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.Apply(Call_Main_ala(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorFn()), gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_newtypeMultiplicative()), gopurs_runtime.Value{}, gopurs_runtime.Apply(Get_Main_foldPair(), gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))})), gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer((&Constructor_Main_Pair[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))}))}).IntVal))
		_unused7_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused7_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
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

func Call_Main_Multiplicative(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_semiringMultiplicative(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer((&Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_arg0_1 gopurs_runtime.Value, _arg2_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "mul"), _arg0_1, _arg2_2)
	})}))}
}

func Call_Main_wrap(dict_0_0 *Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
}

func Call_Main_unwrap(dict_0_0 *Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return Call_Safe_Coerce_coerce(gopurs_runtime.Apply(dict_0_0.V0, gopurs_runtime.Value{}))
}

func Call_Main_foldPair(dict_0_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value], f_1 gopurs_runtime.Value, _arg0_2 *Constructor_Main_Pair[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(dict_0_0), gopurs_runtime.Apply(f_1, (_arg0_2).V0), gopurs_runtime.Apply(f_1, (_arg0_2).V1))
}

func Call_Main_ala(dict_0_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], dict_1_1 *Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value], _unused0_2 gopurs_runtime.Value, f_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Call_Data_Functor_go__map(dict_0_0), Call_Safe_Coerce_coerce(gopurs_runtime.Apply(dict_1_1.V0, gopurs_runtime.Value{})), gopurs_runtime.Apply(f_3, Call_Safe_Coerce_coerce(gopurs_runtime.Value{})))
}

func Call_Main_test(dict_0_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]) gopurs_runtime.Value {
	return Call_Main_ala(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorFn()), gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_newtypeMultiplicative()), gopurs_runtime.Value{}, gopurs_runtime.Apply(Get_Main_foldPair(), gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(dict_0_0)}))
}
