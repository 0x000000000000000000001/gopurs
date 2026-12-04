package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_f2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_f2(v_0_box))
	})
}

func Get_Main_f1() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_f1)
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(Call_Main_f1(Get_Main_f2())))
	})
	return cache_Main_main
}

func Call_Main_f2(v_0 gopurs_runtime.Value) string {
	return "Done"
}

func Call_Main_f1(g_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(g_0, gopurs_runtime.Int(int64(1)))
}
