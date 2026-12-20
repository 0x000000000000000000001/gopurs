package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_test(_dollar_clause0_0_box.IntVal))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(Call_Main_test(int64(1))))
		_unused5_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused5_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_test(_dollar_clause0_0_loop int64) int64 {
	if (_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
	test__i32:
		for {
			if false {
				continue test__i32
			}
			_dollar_clause0_0 := _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			{
				if (_dollar_clause0_0) == (int32(100)) {
					return int64(100)
				}
			}
			{
				_dollar_clause0_0_loop = (int32(1)) + (_dollar_clause0_0)
				continue test__i32
			}
		}
	} else {
	test:
		for {
			if false {
				continue test
			}
			var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			{
				if (_dollar_clause0_0) == (int64(100)) {
					return int64(100)
				}
			}
			{
				_dollar_clause0_0_loop = gopurs_runtime.IntAdd(int64(1), _dollar_clause0_0)
				continue test
			}
		}
	}
}
