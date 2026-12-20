package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_appendAndLog gopurs_runtime.Value
var once_Main_appendAndLog sync.Once

func Get_Main_appendAndLog() gopurs_runtime.Value {
	once_Main_appendAndLog.Do(func() {
		cache_Main_appendAndLog = func() gopurs_runtime.Value {
			__pfn_0_0 := Get_Data_Semigroup_concatString()
			return gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(Call_Data_Tuple_uncurry(__pfn_0_0, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](x_1))))
			})
		}()
	})
	return cache_Main_appendAndLog
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Main_appendAndLog(), gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("Do", 2), gopurs_runtime.StrWithCodeUnits("ne", 2)}))})
	})
	return cache_Main_main
}
