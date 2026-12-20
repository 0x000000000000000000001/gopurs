package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_A gopurs_runtime.Value
var once_Main_A sync.Once

func Get_Main_A() gopurs_runtime.Value {
	once_Main_A.Do(func() {
		cache_Main_A = gopurs_runtime.Value{Type: 9, IntVal: int64(4219254943), UnsafePtr: nil}
	})
	return cache_Main_A
}

var cache_Main_B gopurs_runtime.Value
var once_Main_B sync.Once

func Get_Main_B() gopurs_runtime.Value {
	once_Main_B.Do(func() {
		cache_Main_B = gopurs_runtime.Value{Type: 9, IntVal: int64(4250879068), UnsafePtr: nil}
	})
	return cache_Main_B
}

var cache_Main_C gopurs_runtime.Value
var once_Main_C sync.Once

func Get_Main_C() gopurs_runtime.Value {
	once_Main_C.Do(func() {
		cache_Main_C = gopurs_runtime.Value{Type: 9, IntVal: int64(2167983901), UnsafePtr: nil}
	})
	return cache_Main_C
}

func Get_Main_f() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_f(_dollar_clause0_0_box.StrVal(), _dollar_clause1_1_box.StrVal(), uint32(_dollar_clause2_2_box.IntVal)))
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

type Constructor_Main_A struct {
	Rc uint32
}

type Constructor_Main_B struct {
	Rc uint32
}

type Constructor_Main_C struct {
	Rc uint32
}

type Constructor_Main_N[T_a any] struct {
	Rc uint32
}

type Constructor_Main_J[T_a any] struct {
	Rc uint32
	V0 T_a
}

func Call_Main_f(_dollar_clause0_0 string, _dollar_clause1_1 string, _dollar_clause2_2 uint32) string {
	{
		if _dollar_clause2_2 == 4219254943 {
			return _dollar_clause0_0
		}
	}
	{
		if _dollar_clause2_2 == 4250879068 {
			return _dollar_clause1_1
		}
	}
	{
		if _dollar_clause2_2 == 2167983901 {
			return "Done"
		}
	}
	{
		return gopurs_runtime.Fail[string]("Failed pattern match")
	}
}
