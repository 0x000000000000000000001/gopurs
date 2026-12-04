package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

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

var cache_Main_egLT gopurs_runtime.Value
var once_Main_egLT sync.Once

func Get_Main_egLT() gopurs_runtime.Value {
	once_Main_egLT.Do(func() {
		cache_Main_egLT = gopurs_runtime.Value{Type: 9, IntVal: int64(Call_Type_Data_Symbol_compare(gopurs_runtime.Value{}, uint32(513803634), uint32(513803634))), UnsafePtr: nil}
	})
	return cache_Main_egLT
}

var cache_Main_egGT gopurs_runtime.Value
var once_Main_egGT sync.Once

func Get_Main_egGT() gopurs_runtime.Value {
	once_Main_egGT.Do(func() {
		cache_Main_egGT = gopurs_runtime.Value{Type: 9, IntVal: int64(Call_Type_Data_Symbol_compare(gopurs_runtime.Value{}, uint32(513803634), uint32(513803634))), UnsafePtr: nil}
	})
	return cache_Main_egGT
}

var cache_Main_egEQ gopurs_runtime.Value
var once_Main_egEQ sync.Once

func Get_Main_egEQ() gopurs_runtime.Value {
	once_Main_egEQ.Do(func() {
		cache_Main_egEQ = gopurs_runtime.Value{Type: 9, IntVal: int64(Call_Type_Data_Symbol_compare(gopurs_runtime.Value{}, uint32(513803634), uint32(513803634))), UnsafePtr: nil}
	})
	return cache_Main_egEQ
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}
