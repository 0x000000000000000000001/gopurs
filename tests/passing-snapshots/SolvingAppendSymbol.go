package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqStringImpl()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_when() gopurs_runtime.Value {
	return Get_Control_Applicative_when__3989841225()
}

func Get_Main_not() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolNot()
}

func Get_Main_conj() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolConj()
}

var cache_Main_symB gopurs_runtime.Value
var once_Main_symB sync.Once

func Get_Main_symB() gopurs_runtime.Value {
	once_Main_symB.Do(func() {
		cache_Main_symB = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}
	})
	return cache_Main_symB
}

var cache_Main_symA gopurs_runtime.Value
var once_Main_symA sync.Once

func Get_Main_symA() gopurs_runtime.Value {
	once_Main_symA.Do(func() {
		cache_Main_symA = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}
	})
	return cache_Main_symA
}

var cache_Main_sym gopurs_runtime.Value
var once_Main_sym sync.Once

func Get_Main_sym() gopurs_runtime.Value {
	once_Main_sym.Do(func() {
		cache_Main_sym = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}
	})
	return cache_Main_sym
}

var cache_Main_egBA gopurs_runtime.Value
var once_Main_egBA sync.Once

func Get_Main_egBA() gopurs_runtime.Value {
	once_Main_egBA.Do(func() {
		cache_Main_egBA = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}
	})
	return cache_Main_egBA
}

var cache_Main_egAB gopurs_runtime.Value
var once_Main_egAB sync.Once

func Get_Main_egAB() gopurs_runtime.Value {
	once_Main_egAB.Do(func() {
		cache_Main_egAB = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}
	})
	return cache_Main_egAB
}

var cache_Main_egA_prime_ gopurs_runtime.Value
var once_Main_egA_prime_ sync.Once

func Get_Main_egA_prime_() gopurs_runtime.Value {
	once_Main_egA_prime_.Do(func() {
		cache_Main_egA_prime_ = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}
	})
	return cache_Main_egA_prime_
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}
