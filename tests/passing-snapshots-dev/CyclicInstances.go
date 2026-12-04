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

type Constructor_Main_B2 struct {
	Rc uint32
	V0 struct {
		P_x *Constructor_Main_B2
	}
}

type Constructor_Main_Z2 struct {
	Rc uint32
}

type Constructor_Main_B struct {
	Rc uint32
	V0 *Constructor_Main_B
}

type Constructor_Main_Z struct {
	Rc uint32
}
