package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_testRunFn() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.UncurriedApp3(Get_Main_add3(), gopurs_runtime.StrWithCodeUnits("a", 1), gopurs_runtime.StrWithCodeUnits("b", 1), gopurs_runtime.StrWithCodeUnits("c", 1))
		return gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((__local_var_0_0.StrVal()) == ("abc")), gopurs_runtime.Value{})
	})
}

func Get_Main_testBothWays() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Main_testBothWays(), gopurs_runtime.Value{})
		_ = __local_var_0_0
		__local_var_1_1 := gopurs_runtime.Apply(Get_Main_testRunFn(), gopurs_runtime.Value{})
		_ = __local_var_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Get_Main_add3() gopurs_runtime.Value {
	return _Gopurs_Main_Add3
}
