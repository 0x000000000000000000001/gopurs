package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar___unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, v1_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_test(_dollar___unused_0_box, v_1_box, v1_2_box))
	})
}

func Get_Main_test1() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_test1(v_0_box, v1_1_box))
	})
}

func Get_Main_runTest() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_runTest(a_0_box))
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Call_Main_runTest(gopurs_runtime.Value{})))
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

func Call_Main_test(_dollar___unused_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value, v1_2 gopurs_runtime.Value) string {
	return "Done"
}

func Call_Main_test1(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) string {
	return "Done"
}

func Call_Main_runTest(a_0 gopurs_runtime.Value) string {
	return "Done"
}
