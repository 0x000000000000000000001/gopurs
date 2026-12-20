package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_either() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_either)
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

func Call_Main_either(_dollar_clause0_0 gopurs_runtime.Value, _dollar_clause1_1 gopurs_runtime.Value, _dollar_clause2_2 gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if _dollar_clause2_2.Type == 9 && _dollar_clause2_2.IntVal == 1485529257 {
			return gopurs_runtime.Apply(_dollar_clause0_0, (*Constructor_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause2_2.UnsafePtr).V0)
		}
	}
	{
		if _dollar_clause2_2.Type == 9 && _dollar_clause2_2.IntVal == 3726768370 {
			return gopurs_runtime.Apply(_dollar_clause1_1, (*Constructor_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause2_2.UnsafePtr).V0)
		}
	}
	{
		return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
}
