package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_AVar_go__new(), gopurs_runtime.Int(int64(42)))
		avar_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		__ffi_effect_arg_3 := avar_1_1
		delivered_2_2 := Main_ReadWhileDraining(__ffi_effect_arg_3)()
		_dollar___unused_3_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(delivered_2_2), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_4
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Get_Main_readWhileDraining() gopurs_runtime.Value {
	return _Gopurs_Main_ReadWhileDraining
}
