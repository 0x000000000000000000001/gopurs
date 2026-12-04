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
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), Call_Data_Tuple_uncurry(Get_Data_Semigroup_concatString(), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("Do", 2), gopurs_runtime.StrWithCodeUnits("ne", 2)})))
	})
	return cache_Main_main
}

func Call_Main_appendAndLog(x_0 *Constructor_Data_Tuple_Tuple[string, string]) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Console_log(), Call_Data_Tuple_uncurry(Get_Data_Semigroup_concatString(), Rebox_Main_2080100712_138441832(x_0)))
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

func Rebox_Main_2080100712_138441832(in *Constructor_Data_Tuple_Tuple[string, string]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Str(in.V0)
	out.V1 = gopurs_runtime.Str(in.V1)
	return out
}
