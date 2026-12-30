package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_go__init gopurs_runtime.Value
var once_Main_go__init sync.Once

func Get_Main_go__init() gopurs_runtime.Value {
	once_Main_go__init.Do(func() {
		cache_Main_go__init = gopurs_runtime.RecordDict2("bar", "foo", gopurs_runtime.RecordDict2("baz", "qux", gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))), gopurs_runtime.Int(int64(1)))
	})
	return cache_Main_go__init
}

var cache_Main_after gopurs_runtime.Value
var once_Main_after sync.Once

func Get_Main_after() gopurs_runtime.Value {
	once_Main_after.Do(func() {
		cache_Main_after = gopurs_runtime.RecordUpdate2(Get_Main_go__init(), "foo", gopurs_runtime.Int(int64(10)), "bar", gopurs_runtime.RecordDict2("baz", "qux", gopurs_runtime.Int(int64(20)), gopurs_runtime.Int(int64(30))))
	})
	return cache_Main_after
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
			_ = __local_var_0_0
			var __t1 gopurs_runtime.Value
			{
				if ((gopurs_runtime.RecordGet(Get_Main_after(), "foo").IntVal) == (int64(10))) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_after(), "bar"), "baz").IntVal) == (int64(20))) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_after(), "bar"), "qux").IntVal) == (int64(30)))) {
					__t1 = __local_var_0_0
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					return Get_Data_Unit_unit()
				})
			}
		end_branch_1:
			return __t1
		}()
	})
	return cache_Main_main
}
