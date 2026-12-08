package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

func Get_Main_bindFlipped() gopurs_runtime.Value {
	return Get_Control_Bind_bindFlipped__85096852()
}

var cache_Main_apply gopurs_runtime.Value
var once_Main_apply sync.Once

func Get_Main_apply() gopurs_runtime.Value {
	once_Main_apply.Do(func() {
		cache_Main_apply = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Effect_applyEffect()).V1
	})
	return cache_Main_apply
}

var cache_Main_apply1 gopurs_runtime.Value
var once_Main_apply1 sync.Once

func Get_Main_apply1() gopurs_runtime.Value {
	once_Main_apply1.Do(func() {
		cache_Main_apply1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Effect_applyEffect()).V1
	})
	return cache_Main_apply1
}

var cache_Main_apply2 gopurs_runtime.Value
var once_Main_apply2 sync.Once

func Get_Main_apply2() gopurs_runtime.Value {
	once_Main_apply2.Do(func() {
		cache_Main_apply2 = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Effect_applyEffect()).V1
	})
	return cache_Main_apply2
}

var cache_Main_go__map gopurs_runtime.Value
var once_Main_go__map sync.Once

func Get_Main_go__map() gopurs_runtime.Value {
	once_Main_go__map.Do(func() {
		cache_Main_go__map = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_functorEffect()).V0
	})
	return cache_Main_go__map
}

var cache_Main_pure gopurs_runtime.Value
var once_Main_pure sync.Once

func Get_Main_pure() gopurs_runtime.Value {
	once_Main_pure.Do(func() {
		cache_Main_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Main_pure
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		r_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StrWithCodeUnits("X", 1))
		refWr_st_6 := gopurs_runtime.AsEffectRef(r_1_0)
		refWr_st_6.Mu.Lock()
		refWr_st_6.Val = gopurs_runtime.StrWithCodeUnits("D", 1)
		refWr_st_6.Mu.Unlock()
		f_prime__2_4 := gopurs_runtime.Func3(func(v1_3 gopurs_runtime.Value, v2_4 gopurs_runtime.Value, v3_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString4(v1_3.StrVal(), v2_4.StrVal(), "n", v3_5.StrVal()))
		})
		refRd_st_8 := gopurs_runtime.AsEffectRef(r_1_0)
		refRd_st_8.Mu.Lock()
		refRd_val_8 := refRd_st_8.Val
		refRd_st_8.Mu.Unlock()
		a_prime__3_7 := refRd_val_8
		f_prime__2_3 := gopurs_runtime.Apply(f_prime__2_4, a_prime__3_7)
		f_prime__2_2 := gopurs_runtime.Apply(f_prime__2_3, gopurs_runtime.StrWithCodeUnits("o", 1))
		__local_var_2_1 := gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(f_prime__2_2, gopurs_runtime.StrWithCodeUnits("e", 1)))
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), __local_var_2_1, gopurs_runtime.Value{})
	})
}

type Constructor_Main_Nothing[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Just[T_a any] struct {
	Rc uint32
	V0 T_a
}
