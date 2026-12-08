package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_test8() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_test8(x_0_box.FloatVal()))
	})
}

var cache_Main_test7 gopurs_runtime.Value
var once_Main_test7 sync.Once

func Get_Main_test7() gopurs_runtime.Value {
	once_Main_test7.Do(func() {
		cache_Main_test7 = func() gopurs_runtime.Value {
			var __t0 float64
			{
				if (func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_0
				}(gopurs_runtime.Bool(true)).IntVal) != (0) {
					__t0 = func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
						return x_0
					}(gopurs_runtime.Float(1.0)).FloatVal()
					goto end_branch_0
				}
			}
			{
				__t0 = func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_0
				}(gopurs_runtime.Float(2.0)).FloatVal()
			}
		end_branch_0:
			return gopurs_runtime.Float(__t0)
		}()
	})
	return cache_Main_test7
}

var cache_Main_test5 gopurs_runtime.Value
var once_Main_test5 sync.Once

func Get_Main_test5() gopurs_runtime.Value {
	once_Main_test5.Do(func() {
		cache_Main_test5 = func() gopurs_runtime.Value {
			var Call_local_Main_g_0_0_1 func(float64) float64
			_ = Call_local_Main_g_0_0_1
			var Call_local_Main_f_0_1_2 func(float64) float64
			_ = Call_local_Main_f_0_1_2
			Call_local_Main_g_0_0_1 = func(x_1 float64) float64 {
				return (Call_local_Main_f_0_1_2((x_1) - (1.0))) + (1.0)
			}
			Call_local_Main_f_0_1_2 = func(v_1 float64) float64 {
				var __t2 float64
				{
					if (v_1) > (0.0) {
						__t2 = (Call_local_Main_g_0_0_1((v_1) / (2.0))) + (1.0)
						goto end_branch_2
					}
				}
				{
					__t2 = 0.0
				}
			end_branch_2:
				return __t2
			}
			return gopurs_runtime.Float(Call_local_Main_f_0_1_2(10.0))
		}()
	})
	return cache_Main_test5
}

func Get_Main_test4() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_test4)
}

var cache_Main_test3 gopurs_runtime.Value = gopurs_runtime.Float(6.0)

func Get_Main_test3() gopurs_runtime.Value {
	return cache_Main_test3
}

func Get_Main_test2() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_test2(x_0_box.FloatVal(), y_1_box.FloatVal()))
	})
}

func Get_Main_test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_test1(x_0_box.FloatVal()))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber())), gopurs_runtime.Float(2.0))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber())), gopurs_runtime.Float(5.0), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber())), gopurs_runtime.Float(6.0), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Get_Partial_Unsafe_unsafePartial(), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber())), gopurs_runtime.Float(3.0))
		}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber())), gopurs_runtime.Float(Get_Main_test5().FloatVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber())), gopurs_runtime.Float(Get_Main_test7().FloatVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		var __loop_res_10 float64
		{
			var v_8_loop float64 = 100.0
			_ = v_8_loop
		go__go_7_8_3:
			for {
				if false {
					continue go__go_7_8_3
				}
				var v_8 float64 = v_8_loop
				_ = v_8
				var __t9 float64
				{
					if ((99.9) < ((v_8) * (v_8))) && (((v_8) * (v_8)) < (100.1)) {
						__t9 = v_8
						goto end_branch_9
					}
				}
				{
					v_8_loop = ((v_8) + ((100.0) / (v_8))) / (2.0)
					continue go__go_7_8_3
				}
			end_branch_9:
				__loop_res_10 = __t9
				goto __loop_done_10
			}
		}
	__loop_done_10:
		;
		_dollar___unused_7_7 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber())), gopurs_runtime.Float(__loop_res_10), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_test8(x_0 float64) float64 {
	{
		var v_2_loop float64 = x_0
		_ = v_2_loop
	go__go_1_0_0:
		for {
			if false {
				continue go__go_1_0_0
			}
			var v_2 float64 = v_2_loop
			_ = v_2
			{
				if (((x_0) - (0.1)) < ((v_2) * (v_2))) && (((v_2) * (v_2)) < ((x_0) + (0.1))) {
					return v_2
				}
			}
			{
				v_2_loop = ((v_2) + ((x_0) / (v_2))) / (2.0)
				continue go__go_1_0_0
			}
		}
	}
}

func Call_Main_test4(dictPartial_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Float(3.0)
}

func Call_Main_test2(x_0 float64, y_1 float64) float64 {
	return (((x_0) + (1.0)) + (y_1)) + (1.0)
}

func Call_Main_test1(x_0 float64) float64 {
	return (x_0) + (1.0)
}
