package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_AVar__newVar(), gopurs_runtime.Int(int64(42)))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		__ffi_effect_arg_3 := __local_var_1_1
		__local_var_2_2 := Main_ReadWhileDraining(__ffi_effect_arg_3)()
		__local_var_3_4 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", struct {
			P_actual   bool
			P_expected bool
		}{__local_var_2_2, true}), gopurs_runtime.Value{})
		_ = __local_var_3_4
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Get_Main_readWhileDraining() gopurs_runtime.Value {
	return _Gopurs_Main_ReadWhileDraining
}
