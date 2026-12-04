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

type Constructor_Main_A struct {
	Rc uint32
}

type Constructor_Main_B struct {
	Rc uint32
}

type Constructor_Main_C struct {
	Rc uint32
}

type Constructor_Main_D struct {
	Rc uint32
}

type Constructor_Main_E struct {
	Rc uint32
}

type Constructor_Main_F struct {
	Rc uint32
}

type Constructor_Main_G struct {
	Rc uint32
}

type Constructor_Main_H struct {
	Rc uint32
}

type Constructor_Main_I struct {
	Rc uint32
}

type Constructor_Main_J struct {
	Rc uint32
}

type Constructor_Main_K struct {
	Rc uint32
}

type Constructor_Main_L struct {
	Rc uint32
}

type Constructor_Main_M struct {
	Rc uint32
}

type Constructor_Main_N struct {
	Rc uint32
}

type Constructor_Main_O struct {
	Rc uint32
}

type Constructor_Main_P struct {
	Rc uint32
}

type Constructor_Main_Q struct {
	Rc uint32
}

type Constructor_Main_R struct {
	Rc uint32
}

type Constructor_Main_S struct {
	Rc uint32
}

type Constructor_Main_T struct {
	Rc uint32
}

type Constructor_Main_U struct {
	Rc uint32
}

type Constructor_Main_V struct {
	Rc uint32
}

type Constructor_Main_W struct {
	Rc uint32
}

type Constructor_Main_X struct {
	Rc uint32
}

type Constructor_Main_Y struct {
	Rc uint32
}

type Constructor_Main_Z struct {
	Rc uint32
}
