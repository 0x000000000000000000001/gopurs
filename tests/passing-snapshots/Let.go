package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_numAdd()
}

func Get_Main_test8() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_test8(x_0_box.FloatVal()))
	})
}

var cache_Main_test7 gopurs_runtime.Value = gopurs_runtime.Float(1.0)

func Get_Main_test7() gopurs_runtime.Value {
	return cache_Main_test7
}

var cache_Main_test5 gopurs_runtime.Value
var once_Main_test5 sync.Once

func Get_Main_test5() gopurs_runtime.Value {
	once_Main_test5.Do(func() {
		cache_Main_test5 = func() gopurs_runtime.Value {
			var Call_local_Main_f__512709115_0_0_2 func(float64) float64
			_ = Call_local_Main_f__512709115_0_0_2
			var Call_local_Main_g_0_1_3 func(float64) float64
			_ = Call_local_Main_g_0_1_3
			Call_local_Main_f__512709115_0_0_2 = func(v_1 float64) float64 {
				var __t5 float64
				{
					var __t_tag_4 uint32 = func(ordCmp_x_3 float64, ordCmp_y_3 float64) uint32 {
						if (ordCmp_x_3) < (ordCmp_y_3) {
							return uint32(1527465420)
						}
						if (ordCmp_x_3) == (ordCmp_y_3) {
							return uint32(902936544)
						}
						return uint32(380165415)
					}(v_1, 0.0)
					_ = __t_tag_4
					if uint32(__t_tag_4) == 380165415 {
						__t5 = (Call_local_Main_g_0_1_3((v_1) / (2.0))) + (1.0)
						goto end_branch_5
					}
				}
				{
					__t5 = 0.0
				}
			end_branch_5:
				return __t5
			}
			Call_local_Main_g_0_1_3 = func(x_1 float64) float64 {
				return (Call_local_Main_f__512709115_0_0_2((x_1) - (1.0))) + (1.0)
			}
			return gopurs_runtime.Float(Call_local_Main_f__512709115_0_0_2(10.0))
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

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(2.0)))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(5.0)), gopurs_runtime.Value{})
		_ = __local_var_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(6.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		__local_var_4_4 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(3.0)), gopurs_runtime.Value{})
		_ = __local_var_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(Get_Main_test5().FloatVal())), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(1.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		__local_var_7_7 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(Call_Main_test8(100.0))), gopurs_runtime.Value{})
		_ = __local_var_7_7
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_test8(x_0 float64) float64 {
	var Call_local_Main_go__512709115_1_0_0 func(float64) float64
	_ = Call_local_Main_go__512709115_1_0_0
	var Call_local_Main_go__go_1_1_1 func(float64) float64
	_ = Call_local_Main_go__go_1_1_1
	Call_local_Main_go__512709115_1_0_0 = func(v_2 float64) float64 {
		var __t7 float64
		{
			var __t_tag_3 uint32 = func(ordCmp_x_2 float64, ordCmp_y_2 float64) uint32 {
				if (ordCmp_x_2) < (ordCmp_y_2) {
					return uint32(1527465420)
				}
				if (ordCmp_x_2) == (ordCmp_y_2) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}((x_0)-(0.1), (v_2)*(v_2))
			_ = __t_tag_3
			var __t_and_6 bool = false
			if uint32(__t_tag_3) == 1527465420 {
				var __t_tag_5 uint32 = func(ordCmp_x_4 float64, ordCmp_y_4 float64) uint32 {
					if (ordCmp_x_4) < (ordCmp_y_4) {
						return uint32(1527465420)
					}
					if (ordCmp_x_4) == (ordCmp_y_4) {
						return uint32(902936544)
					}
					return uint32(380165415)
				}((v_2)*(v_2), (x_0)+(0.1))
				_ = __t_tag_5
				__t_and_6 = (uint32(__t_tag_5) == 1527465420)
			}
			if __t_and_6 {
				__t7 = v_2
				goto end_branch_7
			}
		}
		{
			__t7 = Call_local_Main_go__go_1_1_1(((v_2) + ((x_0) / (v_2))) / (2.0))
		}
	end_branch_7:
		return __t7
	}
	Call_local_Main_go__go_1_1_1 = func(v_2_loop float64) float64 {
	go__go_1_1_1:
		for {
			if false {
				continue go__go_1_1_1
			}
			var v_2 float64 = v_2_loop
			_ = v_2
			var __t13 float64
			{
				var __t_tag_9 uint32 = func(ordCmp_x_8 float64, ordCmp_y_8 float64) uint32 {
					if (ordCmp_x_8) < (ordCmp_y_8) {
						return uint32(1527465420)
					}
					if (ordCmp_x_8) == (ordCmp_y_8) {
						return uint32(902936544)
					}
					return uint32(380165415)
				}((x_0)-(0.1), (v_2)*(v_2))
				_ = __t_tag_9
				var __t_and_12 bool = false
				if uint32(__t_tag_9) == 1527465420 {
					var __t_tag_11 uint32 = func(ordCmp_x_10 float64, ordCmp_y_10 float64) uint32 {
						if (ordCmp_x_10) < (ordCmp_y_10) {
							return uint32(1527465420)
						}
						if (ordCmp_x_10) == (ordCmp_y_10) {
							return uint32(902936544)
						}
						return uint32(380165415)
					}((v_2)*(v_2), (x_0)+(0.1))
					_ = __t_tag_11
					__t_and_12 = (uint32(__t_tag_11) == 1527465420)
				}
				if __t_and_12 {
					__t13 = v_2
					goto end_branch_13
				}
			}
			{
				v_2_loop = ((v_2) + ((x_0) / (v_2))) / (2.0)
				continue go__go_1_1_1
				__t13 = func() float64 { panic("unreachable") }()
			}
		end_branch_13:
			return __t13
		}
	}
	return Call_local_Main_go__512709115_1_0_0(x_0)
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
