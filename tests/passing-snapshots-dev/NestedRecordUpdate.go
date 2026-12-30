package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_go__init gopurs_runtime.Value
var once_Main_go__init sync.Once

func Get_Main_go__init() gopurs_runtime.Value {
	once_Main_go__init.Do(func() {
		cache_Main_go__init = gopurs_runtime.RecordDict2("bar", "foo", gopurs_runtime.RecordDict2("baz", "qux", gopurs_runtime.Int(int64(2)), gopurs_runtime.RecordDict2("lhs", "rhs", gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)))), gopurs_runtime.Int(int64(1)))
	})
	return cache_Main_go__init
}

var cache_Main_updated gopurs_runtime.Value
var once_Main_updated sync.Once

func Get_Main_updated() gopurs_runtime.Value {
	once_Main_updated.Do(func() {
		cache_Main_updated = gopurs_runtime.RecordUpdate2(Get_Main_go__init(), "foo", gopurs_runtime.Int(int64(10)), "bar", gopurs_runtime.RecordDict2("baz", "qux", gopurs_runtime.Int(int64(20)), gopurs_runtime.RecordDict2("lhs", "rhs", gopurs_runtime.Int(int64(30)), gopurs_runtime.Int(int64(40)))))
	})
	return cache_Main_updated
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
				if ((gopurs_runtime.RecordGet(Get_Main_updated(), "foo").IntVal) == (int64(10))) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_updated(), "bar"), "baz").IntVal) == (int64(20))) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_updated(), "bar"), "qux"), "lhs").IntVal) == (int64(30))) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_updated(), "bar"), "qux"), "rhs").IntVal) == (int64(40))))) {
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
