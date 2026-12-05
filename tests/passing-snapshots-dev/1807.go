package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_fn() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_fn)
}

var cache_Main_a gopurs_runtime.Value
var once_Main_a sync.Once

func Get_Main_a() gopurs_runtime.Value {
	once_Main_a.Do(func() {
		cache_Main_a = gopurs_runtime.RecordDict1("b", gopurs_runtime.RecordDict1("c", gopurs_runtime.RecordDict1("d", gopurs_runtime.Int(int64(2)))))
	})
	return cache_Main_a
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if (gopurs_runtime.IntAdd(Call_Main_fn(Get_Main_a()).IntVal, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_a(), "b"), "c"), "d").IntVal)) == (int64(4)) {
					__t0 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Fail", 4))
			}
		end_branch_0:
			return __t0
		}()
	})
	return cache_Main_main
}

func Call_Main_fn(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v_0, "b"), "c"), "d")
}
