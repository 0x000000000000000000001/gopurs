package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_f() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_g() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_g(a_0_box.IntVal, b_1_box.IntVal))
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

func Call_Main_g(a_0 int64, b_1 int64) int64 {
	return gopurs_runtime.IntAdd(a_0, b_1)
}
