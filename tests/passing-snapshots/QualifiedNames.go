package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_identity(x_0_box.StrVal()))
	})
}

func Get_Main_either() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_either)
}

//go:noinline
func Get_Main_either__1840012924() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_unused_0_box gopurs_runtime.Value, v1_unused_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_either__1840012924(func(boxedFn gopurs_runtime.Value) func(string) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) string {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).StrVal()
			}
		}(v_unused_0_box), func(boxedFn gopurs_runtime.Value) func(string) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) string {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).StrVal()
			}
		}(v1_unused_1_box), v2_2_box))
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

func Call_Main_identity(x_0 string) string {
	return x_0
}

func Call_Main_either(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
	var __t0 gopurs_runtime.Value
	{
		if v2_2.Type == 9 && v2_2.IntVal == 1485529257 {
			__t0 = gopurs_runtime.Apply(v_0, (*Constructor_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0)
			goto end_branch_0
		}
	}
	{
		if v2_2.Type == 9 && v2_2.IntVal == 3726768370 {
			__t0 = gopurs_runtime.Apply(v1_1, (*Constructor_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0)
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Main_either__1840012924(v_unused_0 func(string) string, v1_unused_1 func(string) string, v2_2 gopurs_runtime.Value) string {
	var __t0 string
	{
		if v2_2.Type == 9 && v2_2.IntVal == 1485529257 {
			__t0 = (*Constructor_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0.StrVal()
			goto end_branch_0
		}
	}
	{
		if v2_2.Type == 9 && v2_2.IntVal == 3726768370 {
			__t0 = (*Constructor_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0.StrVal()
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_0:
	return __t0
}
