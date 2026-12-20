package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_f1() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_f1)
}

func Get_Main_f2__3313475196() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_unused2_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_f2__3313475196(_unused2_0_box.IntVal))
	})
}

//go:noinline
func Get_Main_f1__2116776489() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(g_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_f1__2116776489(func(boxedFn gopurs_runtime.Value) func(int64) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) string {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).StrVal()
			}
		}(g_unused_0_box)))
	})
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

func Call_Main_f2__3313475196(_unused2_0 int64) string {
	return "Done"
}

func Call_Main_f1__2116776489(g_unused_0 func(int64) string) string {
	return "Done"
}

func Call_Main_f2(_unused2_0 gopurs_runtime.Value) string {
	return "Done"
}
