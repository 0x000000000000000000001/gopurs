package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_append__1694605992()
}

func Get_Main_show() gopurs_runtime.Value {
	return Get_Data_Show_show__1986550628()
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Main_printLine(), gopurs_runtime.Str(Main_Greet("gopurs")))
		_ = __local_var_0_0
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		return gopurs_runtime.Apply2(Get_Main_printLine(), gopurs_runtime.Str(gopurs_runtime.ConcatString("2 + 2 = ", Data_Show_ShowIntImpl(Main_AddInts(int64(2), int64(2))))), gopurs_runtime.Value{})
	})
}

func Get_Main_addInts() gopurs_runtime.Value {
	return _Gopurs_Main_AddInts
}

func Get_Main_greet() gopurs_runtime.Value {
	return _Gopurs_Main_Greet
}

func Get_Main_printLine() gopurs_runtime.Value {
	return _Gopurs_Main_PrintLine
}
