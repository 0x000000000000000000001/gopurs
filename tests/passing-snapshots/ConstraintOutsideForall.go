package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_Test_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Test_dollar_Dict(func() struct {
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
			}{}

			return clone
		}())
	})
}

var cache_Main_testUnit gopurs_runtime.Value
var once_Main_testUnit sync.Once

func Get_Main_testUnit() gopurs_runtime.Value {
	once_Main_testUnit.Do(func() {
		cache_Main_testUnit = func() gopurs_runtime.Value {
			orig := struct{}{}
			_ = orig
			return gopurs_runtime.RecordDict0()
		}()
	})
	return cache_Main_testUnit
}

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_test)
}

func Get_Main_test__816897530() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_test__816897530(a_0_box.StrVal()))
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

type Constructor_Main_Test[T_a any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0054006500730074
func init() {
	gopurs_runtime.RegisterValueDict(3423238824, "Constructor_Main_Test")
}

func Call_Main_Test_dollar_Dict(x_0 struct{}) gopurs_runtime.Value {
	return func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordDict0()
	}()
}

func Call_Main_test(dict_0_0 gopurs_runtime.Value, a_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return a_1
}

func Call_Main_test__816897530(a_0 string) string {
	return a_0
}
