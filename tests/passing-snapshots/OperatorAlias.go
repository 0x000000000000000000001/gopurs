package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_what() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_what)
}

func Get_Main_what__2050517843() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, _unused0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_what__2050517843(a_0_box.StrVal(), (_unused0_1_box.IntVal) != (0)))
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

func Call_Main_what(a_0 gopurs_runtime.Value, _unused0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return a_0
}

func Call_Main_what__2050517843(a_0 string, _unused0_1 bool) string {
	return a_0
}
