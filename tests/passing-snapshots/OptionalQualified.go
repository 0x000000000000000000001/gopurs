package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_bind() gopurs_runtime.Value {
	return Get_Control_Bind_bind()
}

func Get_Main_bind__863466554() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind__863466554)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Exec_Main_bind__863466554(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind__863466554(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}
