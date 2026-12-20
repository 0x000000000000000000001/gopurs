package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_f1() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_f1)
}

func Get_Main_f2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_unused2_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_f2(_unused2_0_box))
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

func Call_Main_f1(g_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(g_0, gopurs_runtime.Int(int64(1)))
}

func Call_Main_f2(_unused2_0 gopurs_runtime.Value) string {
	return "Done"
}
