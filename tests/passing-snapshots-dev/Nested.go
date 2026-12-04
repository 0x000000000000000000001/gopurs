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

type Constructor_Main_Extend[T_r any, T_a any] struct {
	Rc uint32
	V0 struct {
		P_next T_a
		P_prev gopurs_runtime.Value
	}
}

type Constructor_Main_Square[T_r any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Bigger[T_r any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}
