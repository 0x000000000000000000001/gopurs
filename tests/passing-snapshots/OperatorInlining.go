package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(3.0)))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(2.0)), gopurs_runtime.Value{})
		_ = __local_var_2_2
		__local_var_3_3 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(-1.0)), gopurs_runtime.Value{})
		_ = __local_var_3_3
		__local_var_4_4 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(-1.0)), gopurs_runtime.Value{})
		_ = __local_var_4_4
		__local_var_5_5 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(0.5)), gopurs_runtime.Value{})
		_ = __local_var_5_5
		var __t9 string
		{
			var __t_tag_8 uint32 = func(ordCmp_x_7 float64, ordCmp_y_7 float64) uint32 {
				if (ordCmp_x_7) < (ordCmp_y_7) {
					return uint32(1527465420)
				}
				if (ordCmp_x_7) == (ordCmp_y_7) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(1.0, 2.0)
			_ = __t_tag_8
			if uint32(__t_tag_8) == 380165415 {
				__t9 = "true"
				goto end_branch_9
			}
		}
		{
			__t9 = "false"
		}
	end_branch_9:
		__local_var_6_6 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t9), gopurs_runtime.Value{})
		_ = __local_var_6_6
		var __t13 string
		{
			var __t_tag_12 uint32 = func(ordCmp_x_11 float64, ordCmp_y_11 float64) uint32 {
				if (ordCmp_x_11) < (ordCmp_y_11) {
					return uint32(1527465420)
				}
				if (ordCmp_x_11) == (ordCmp_y_11) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(1.0, 2.0)
			_ = __t_tag_12
			if uint32(__t_tag_12) == 1527465420 {
				__t13 = "true"
				goto end_branch_13
			}
		}
		{
			__t13 = "false"
		}
	end_branch_13:
		__local_var_7_10 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t13), gopurs_runtime.Value{})
		_ = __local_var_7_10
		var __t17 string
		{
			var __t_tag_16 uint32 = func(ordCmp_x_15 float64, ordCmp_y_15 float64) uint32 {
				if (ordCmp_x_15) < (ordCmp_y_15) {
					return uint32(1527465420)
				}
				if (ordCmp_x_15) == (ordCmp_y_15) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(1.0, 2.0)
			_ = __t_tag_16
			if (uint32(__t_tag_16) == 380165415) != (true) {
				__t17 = "true"
				goto end_branch_17
			}
		}
		{
			__t17 = "false"
		}
	end_branch_17:
		__local_var_8_14 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t17), gopurs_runtime.Value{})
		_ = __local_var_8_14
		var __t21 string
		{
			var __t_tag_20 uint32 = func(ordCmp_x_19 float64, ordCmp_y_19 float64) uint32 {
				if (ordCmp_x_19) < (ordCmp_y_19) {
					return uint32(1527465420)
				}
				if (ordCmp_x_19) == (ordCmp_y_19) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(1.0, 2.0)
			_ = __t_tag_20
			if (uint32(__t_tag_20) == 1527465420) != (true) {
				__t21 = "true"
				goto end_branch_21
			}
		}
		{
			__t21 = "false"
		}
	end_branch_21:
		__local_var_9_18 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t21), gopurs_runtime.Value{})
		_ = __local_var_9_18
		__local_var_10_22 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("false", 5), gopurs_runtime.Value{})
		_ = __local_var_10_22
		__local_var_11_23 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("false", 5), gopurs_runtime.Value{})
		_ = __local_var_11_23
		__local_var_12_24 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("true", 4), gopurs_runtime.Value{})
		_ = __local_var_12_24
		__local_var_13_25 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("false", 5), gopurs_runtime.Value{})
		_ = __local_var_13_25
		__local_var_14_26 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("true", 4), gopurs_runtime.Value{})
		_ = __local_var_14_26
		__local_var_15_27 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("false", 5), gopurs_runtime.Value{})
		_ = __local_var_15_27
		__local_var_16_28 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("true", 4), gopurs_runtime.Value{})
		_ = __local_var_16_28
		__local_var_17_29 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowStringImpl("foobar")), gopurs_runtime.Value{})
		_ = __local_var_17_29
		__local_var_18_30 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("true", 4), gopurs_runtime.Value{})
		_ = __local_var_18_30
		__local_var_19_31 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("false", 5), gopurs_runtime.Value{})
		_ = __local_var_19_31
		__local_var_20_32 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("false", 5), gopurs_runtime.Value{})
		_ = __local_var_20_32
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}
