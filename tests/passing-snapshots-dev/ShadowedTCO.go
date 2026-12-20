package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_runNat() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_runNat)
}

func Get_Main_zero_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_zero_prime_)
}

func Get_Main_succ() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_succ)
}

func Get_Main_add() gopurs_runtime.Value {
	return gopurs_runtime.Func4(Call_Main_add)
}

func Get_Main_one_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_one_prime_)
}

func Get_Main_two() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_two)
}

func Get_Main_four() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_four)
}

var cache_Main_fourNumber gopurs_runtime.Value = gopurs_runtime.Float(4.0)

func Get_Main_fourNumber() gopurs_runtime.Value {
	return cache_Main_fourNumber
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := Data_Show_ShowNumberImpl(4.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_runNat(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(f_0, gopurs_runtime.Float(0.0), gopurs_runtime.Func(func(n_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float((n_1.FloatVal()) + (1.0))
	}))
}

func Call_Main_zero_prime_(z_0 gopurs_runtime.Value, _unused3_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return z_0
}

func Call_Main_succ(f_0 gopurs_runtime.Value, zero_prime__dollar_1_1 gopurs_runtime.Value, succ_dollar_1_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(succ_dollar_1_2, gopurs_runtime.Apply2(f_0, zero_prime__dollar_1_1, succ_dollar_1_2))
}

func Call_Main_add(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, zero_prime__dollar_1_2 gopurs_runtime.Value, succ_dollar_1_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(g_1, gopurs_runtime.Apply2(f_0, zero_prime__dollar_1_2, succ_dollar_1_3), succ_dollar_1_3)
}

func Call_Main_one_prime_(zero_prime__dollar_1_0 gopurs_runtime.Value, succ_dollar_1_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(succ_dollar_1_1, zero_prime__dollar_1_0)
}

func Call_Main_two(zero_prime__dollar_1_0 gopurs_runtime.Value, succ_dollar_1_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(succ_dollar_1_1, gopurs_runtime.Apply(succ_dollar_1_1, zero_prime__dollar_1_0))
}

func Call_Main_four(zero_prime__dollar_1_0 gopurs_runtime.Value, succ_dollar_1_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(succ_dollar_1_1, gopurs_runtime.Apply(succ_dollar_1_1, gopurs_runtime.Apply(succ_dollar_1_1, gopurs_runtime.Apply(succ_dollar_1_1, zero_prime__dollar_1_0))))
}
