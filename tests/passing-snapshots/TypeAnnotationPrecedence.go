package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_appendAndLog() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_appendAndLog(Rebox_Main_138441832_2080100712(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](x_0_box)))
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("Do", "ne")))
	})
	return cache_Main_main
}

func Call_Main_appendAndLog(x_0 *Constructor_Data_Tuple_Tuple[string, string]) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString((x_0).V0, (x_0).V1)))
}

func Rebox_Main_138441832_2080100712(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[string, string]{}
	out.V0 = in.V0.StrVal()
	out.V1 = in.V1.StrVal()
	return out
}
