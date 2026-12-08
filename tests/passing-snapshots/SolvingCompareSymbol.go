package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_eq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_eq(uint32(v_0_box.IntVal), uint32(v1_1_box.IntVal)))
	})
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

var cache_Main_egLT gopurs_runtime.Value
var once_Main_egLT sync.Once

func Get_Main_egLT() gopurs_runtime.Value {
	once_Main_egLT.Do(func() {
		cache_Main_egLT = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}
	})
	return cache_Main_egLT
}

var cache_Main_egGT gopurs_runtime.Value
var once_Main_egGT sync.Once

func Get_Main_egGT() gopurs_runtime.Value {
	once_Main_egGT.Do(func() {
		cache_Main_egGT = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}
	})
	return cache_Main_egGT
}

var cache_Main_egEQ gopurs_runtime.Value
var once_Main_egEQ sync.Once

func Get_Main_egEQ() gopurs_runtime.Value {
	once_Main_egEQ.Do(func() {
		cache_Main_egEQ = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}
	})
	return cache_Main_egEQ
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_eq(v_0 uint32, v1_1 uint32) bool {
	{
		if v_0 == 1527465420 {
			return (v1_1 == 1527465420)
		}
	}
	{
		if v_0 == 380165415 {
			return (v1_1 == 380165415)
		}
	}
	{
		return (v_0 == 902936544) && (v1_1 == 902936544)
	}
}
