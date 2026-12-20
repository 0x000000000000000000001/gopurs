package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_get1() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(y_0_box gopurs_runtime.Value, xs_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_get1(y_0_box, gopurs_runtime.CoerceToStruct[Constructor_List_Cons[gopurs_runtime.Value]](xs_1_box))
	})
}

func Get_Main_get2() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_get2(_dollar_clause0_0_box, gopurs_runtime.CoerceToStruct[Constructor_List_Cons[gopurs_runtime.Value]](_dollar_clause1_1_box))
	})
}

func Get_Main_get3() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_get3(_dollar_clause0_0_box, gopurs_runtime.CoerceToStruct[Constructor_List_Cons[gopurs_runtime.Value]](_dollar_clause1_1_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("Incorrect result!", 17), gopurs_runtime.Bool(true))
		_unused9_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused9_1_1
		_unused19_2_2 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("Incorrect result!", 17), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused19_2_2
		_unused29_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("Incorrect result!", 17), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused29_3_3
		__ffi_effect_arg_5 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
	})
}

func Call_Main_get1(y_0 gopurs_runtime.Value, xs_1 *Constructor_List_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	{
		var __t_and_1 bool = false
		if xs_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[gopurs_runtime.Value] = (xs_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			return ((xs_1).V1).V0
		}
	}
	{
		return y_0
	}
}

func Call_Main_get2(_dollar_clause0_0 gopurs_runtime.Value, _dollar_clause1_1 *Constructor_List_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	{
		var __t_and_1 bool = false
		if _dollar_clause1_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[gopurs_runtime.Value] = (_dollar_clause1_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			return ((_dollar_clause1_1).V1).V0
		}
	}
	{
		return _dollar_clause0_0
	}
}

func Call_Main_get3(_dollar_clause0_0 gopurs_runtime.Value, _dollar_clause1_1 *Constructor_List_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	{
		var __t_and_1 bool = false
		if _dollar_clause1_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[gopurs_runtime.Value] = (_dollar_clause1_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			return ((_dollar_clause1_1).V1).V0
		}
	}
	{
		return _dollar_clause0_0
	}
}
