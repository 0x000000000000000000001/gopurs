package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

type Constructor_Main_C[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 *Constructor_Main_C[gopurs_runtime.Value]
}

type Constructor_Main_N[T_a any] struct {
	Rc uint32
}

type Constructor_Main_L[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
}

type Constructor_Main_R[T_a any, T_b any] struct {
	Rc uint32
	V0 T_b
}
