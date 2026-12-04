package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_abuseUnused() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_abuseUnused)
}

func Get_Main_abuseUnused__3578852186() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_abuseUnused__3578852186(__unused_0_box.IntVal))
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

func Call_Main_abuseUnused(__unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return __unused_0
}

func Call_Main_abuseUnused__3578852186(__unused_0 int64) int64 {
	return __unused_0
}
