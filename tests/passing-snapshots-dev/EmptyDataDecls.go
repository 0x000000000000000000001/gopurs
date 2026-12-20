package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_ArrayBox() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

var cache_Main_nil gopurs_runtime.Value
var once_Main_nil sync.Once

func Get_Main_nil() gopurs_runtime.Value {
	once_Main_nil.Do(func() {
		cache_Main_nil = gopurs_runtime.Array(([]gopurs_runtime.Value)(nil))
	})
	return cache_Main_nil
}

func Get_Main_cons_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_cons_prime_)
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

type Constructor_Main_ArrayBox[T_n any, T_a any] struct {
	Rc uint32
	V0 []gopurs_runtime.Value
}

func Call_Main_cons_prime_(x_0 gopurs_runtime.Value, _arg0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	concatArr_arg_0 := gopurs_runtime.Array1(x_0)
	concatArr_arg_1 := _arg0_1
	return gopurs_runtime.Array(gopurs_runtime.ArrayValues(gopurs_runtime.ConcatArrayPair(concatArr_arg_0, concatArr_arg_1)))
}
