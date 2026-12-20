package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_EQ_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_EQ_dollar_Dict(func() struct {
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
			}{}

			return clone
		}())
	})
}

var cache_Main_eqAA gopurs_runtime.Value
var once_Main_eqAA sync.Once

func Get_Main_eqAA() gopurs_runtime.Value {
	once_Main_eqAA.Do(func() {
		cache_Main_eqAA = func() gopurs_runtime.Value {
			orig := struct{}{}
			_ = orig
			return gopurs_runtime.RecordDict0()
		}()
	})
	return cache_Main_eqAA
}

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dict_0_0_box gopurs_runtime.Value, _unused0_1_box gopurs_runtime.Value, _unused1_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_test(dict_0_0_box, _unused0_1_box, _unused1_2_box))
	})
}

func Get_Main_test__2358948232() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_unused0_0_box gopurs_runtime.Value, _unused1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_test__2358948232(_unused0_0_box.FloatVal(), _unused1_1_box.FloatVal()))
	})
}

func Get_Main_runTest() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_runTest(a_0_box))
	})
}

func Get_Main_runTest__2977915052() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_runTest__2977915052(a_0_box.FloatVal()))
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

type Constructor_Main_EQ[T_a any, T_b any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00450051
func init() {
	gopurs_runtime.RegisterValueDict(3323825930, "Constructor_Main_EQ")
}

func Call_Main_EQ_dollar_Dict(x_0 struct{}) gopurs_runtime.Value {
	return func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordDict0()
	}()
}

func Call_Main_test(dict_0_0 gopurs_runtime.Value, _unused0_1 gopurs_runtime.Value, _unused1_2 gopurs_runtime.Value) string {
	return "Done"
}

func Call_Main_test__2358948232(_unused0_0 float64, _unused1_1 float64) string {
	return "Done"
}

func Call_Main_runTest(a_0 gopurs_runtime.Value) string {
	return "Done"
}

func Call_Main_runTest__2977915052(a_0 float64) string {
	return "Done"
}
