package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_replicateM_() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_replicateM_(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dict_0_0_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Call_Main_replicateM_(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect())), gopurs_runtime.Float(10.0), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Hello World!", 12)))
		_unused6_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused6_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_replicateM_(dict_0_0 *Constructor_Control_Monad_Monad[gopurs_runtime.Value]) gopurs_runtime.Value {
	var _dollar_cse_0_1_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(dict_0_0.V0, gopurs_runtime.Value{}))
	_ = _dollar_cse_0_1_0
	var _dollar_cse_1_2_1 *Constructor_Control_Bind_Bind[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](gopurs_runtime.Apply(dict_0_0.V1, gopurs_runtime.Value{}))
	_ = _dollar_cse_1_2_1
	return gopurs_runtime.Func2(func(_dollar_clause0_3 gopurs_runtime.Value, _dollar_clause1_4 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if (_dollar_clause0_3.FloatVal()) == (0.0) {
				return gopurs_runtime.Apply(_dollar_cse_0_1_0.V1, Get_Data_Unit_unit())
			}
		}
		{
			return gopurs_runtime.Apply2(_dollar_cse_1_2_1.V1, _dollar_clause1_4, gopurs_runtime.Func(func(_unused6_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2(Call_Main_replicateM_(dict_0_0), gopurs_runtime.Float((_dollar_clause0_3.FloatVal())-(1.0)), _dollar_clause1_4)
			}))
		}
	})
}
