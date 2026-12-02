package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_append__1694605992()
}

func Get_Main_show() gopurs_runtime.Value {
	return Get_Data_Show_show__1986550628()
}

func Get_Main_plus() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_plus(a_0_box.IntVal, b_1_box.IntVal))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Hello from gopurs", 17))
		_ = __local_var_0_0
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("2 + 2 = ", Data_Show_ShowIntImpl(int64(4)))), gopurs_runtime.Value{})
	})
}

func Call_Main_plus(a_0 int64, b_1 int64) int64 {
	return gopurs_runtime.IntAdd(a_0, b_1)
}
