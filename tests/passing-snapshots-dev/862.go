package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_id_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_id_prime_)
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(Get_Main_id_prime_(), gopurs_runtime.StrWithCodeUnits("Done", 4))))
	})
	return cache_Main_main
}

func Call_Main_id_prime_(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}
