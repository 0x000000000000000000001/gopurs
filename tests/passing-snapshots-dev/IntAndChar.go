package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_f() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_f(_dollar_clause0_0_box.IntVal))
	})
}

func Get_Main_g() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_g(_dollar_clause0_0_box.StrVal()))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		_unused7_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused7_1_1
		_unused14_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused14_2_2
		_unused21_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused21_3_3
		_unused28_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused28_4_4
		__ffi_effect_arg_6 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_6)
	})
}

func Call_Main_f(_dollar_clause0_0 int64) int64 {
	{
		if (_dollar_clause0_0) == (int64(1)) {
			return int64(1)
		}
	}
	{
		return int64(0)
	}
}

func Call_Main_g(_dollar_clause0_0 string) string {
	{
		if (_dollar_clause0_0) == ("a") {
			return "a"
		}
	}
	{
		return "b"
	}
}
