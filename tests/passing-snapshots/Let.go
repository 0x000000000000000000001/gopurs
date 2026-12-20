package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_test1(x_0_box.FloatVal()))
	})
}

func Get_Main_test2() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_test2(x_0_box.FloatVal(), y_1_box.FloatVal()))
	})
}

var cache_Main_test3 gopurs_runtime.Value = gopurs_runtime.Float(6.0)

func Get_Main_test3() gopurs_runtime.Value {
	return cache_Main_test3
}

func Get_Main_test4() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_test4)
}

var cache_Main_test5 gopurs_runtime.Value
var once_Main_test5 sync.Once

func Get_Main_test5() gopurs_runtime.Value {
	once_Main_test5.Do(func() {
		cache_Main_test5 = func() gopurs_runtime.Value {
			var Call_local_Main_g_0_0_0 func(float64) float64
			_ = Call_local_Main_g_0_0_0
			var Call_local_Main_f_0_1_1 func(float64) float64
			_ = Call_local_Main_f_0_1_1
			Call_local_Main_g_0_0_0 = func(x_1 float64) float64 {
				return (Call_local_Main_f_0_1_1((x_1) - (1.0))) + (1.0)
			}
			Call_local_Main_f_0_1_1 = func(_dollar_clause0_1 float64) float64 {
				var __t2 float64
				{
					if (_dollar_clause0_1) > (0.0) {
						__t2 = (Call_local_Main_g_0_0_0((_dollar_clause0_1) / (2.0))) + (1.0)
						goto end_branch_2
					}
				}
				{
					__t2 = 0.0
				}
			end_branch_2:
				return __t2
			}
			return gopurs_runtime.Float(Call_local_Main_f_0_1_1(10.0))
		}()
	})
	return cache_Main_test5
}

var cache_Main_test7 gopurs_runtime.Value = gopurs_runtime.Float(1.0)

func Get_Main_test7() gopurs_runtime.Value {
	return cache_Main_test7
}

func Get_Main_test8() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_test8(x_0_box.FloatVal()))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := Data_Show_ShowNumberImpl(2.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := Data_Show_ShowNumberImpl(5.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
		__ffi_effect_arg_5 := Data_Show_ShowNumberImpl(6.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
		__ffi_effect_arg_7 := Data_Show_ShowNumberImpl(3.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
		__ffi_effect_arg_9 := Data_Show_ShowNumberImpl(Get_Main_test5().FloatVal())
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_9)
		__ffi_effect_arg_11 := Data_Show_ShowNumberImpl(1.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_11)
		var __loop_res_14 float64
		{
			var _dollar_clause0_8_loop float64 = 100.0
			_ = _dollar_clause0_8_loop
		go__go_7_12_3:
			for {
				if false {
					continue go__go_7_12_3
				}
				var _dollar_clause0_8 float64 = _dollar_clause0_8_loop
				_ = _dollar_clause0_8
				var __t13 float64
				{
					if ((99.9) < ((_dollar_clause0_8) * (_dollar_clause0_8))) && (((_dollar_clause0_8) * (_dollar_clause0_8)) < (100.1)) {
						__t13 = _dollar_clause0_8
						goto end_branch_13
					}
				}
				{
					_dollar_clause0_8_loop = ((_dollar_clause0_8) + ((100.0) / (_dollar_clause0_8))) / (2.0)
					continue go__go_7_12_3
				}
			end_branch_13:
				__loop_res_14 = __t13
				goto __loop_done_14
			}
		}
	__loop_done_14:
		;
		__ffi_effect_arg_16 := Data_Show_ShowNumberImpl(__loop_res_14)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_16)
		__ffi_effect_arg_18 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
	})
}

func Call_Main_test1(x_0 float64) float64 {
	return (x_0) + (1.0)
}

func Call_Main_test2(x_0 float64, y_1 float64) float64 {
	return ((x_0) + (1.0)) + ((y_1) + (1.0))
}

func Call_Main_test4(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Float(3.0)
}

func Call_Main_test8(x_0 float64) float64 {
	{
		var _dollar_clause0_2_loop float64 = x_0
		_ = _dollar_clause0_2_loop
	go__go_1_0_2:
		for {
			if false {
				continue go__go_1_0_2
			}
			var _dollar_clause0_2 float64 = _dollar_clause0_2_loop
			_ = _dollar_clause0_2
			{
				if (((x_0) - (0.1)) < ((_dollar_clause0_2) * (_dollar_clause0_2))) && (((_dollar_clause0_2) * (_dollar_clause0_2)) < ((x_0) + (0.1))) {
					return _dollar_clause0_2
				}
			}
			{
				_dollar_clause0_2_loop = ((_dollar_clause0_2) + ((x_0) / (_dollar_clause0_2))) / (2.0)
				continue go__go_1_0_2
			}
		}
	}
}
