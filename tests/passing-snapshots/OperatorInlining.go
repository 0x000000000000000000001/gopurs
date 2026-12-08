package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(3.0)))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(2.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(-1.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(-1.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(0.5)), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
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
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t9), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		var __t11 string
		{
			if (1.0) < (2.0) {
				__t11 = "true"
				goto end_branch_11
			}
		}
		{
			__t11 = "false"
		}
	end_branch_11:
		_dollar___unused_7_10 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t11), gopurs_runtime.Value{})
		_ = _dollar___unused_7_10
		var __t15 string
		{
			var __t_tag_14 uint32 = func(ordCmp_x_13 float64, ordCmp_y_13 float64) uint32 {
				if (ordCmp_x_13) < (ordCmp_y_13) {
					return uint32(1527465420)
				}
				if (ordCmp_x_13) == (ordCmp_y_13) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(1.0, 2.0)
			_ = __t_tag_14
			if (uint32(__t_tag_14) == 380165415) != (true) {
				__t15 = "true"
				goto end_branch_15
			}
		}
		{
			__t15 = "false"
		}
	end_branch_15:
		_dollar___unused_8_12 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t15), gopurs_runtime.Value{})
		_ = _dollar___unused_8_12
		var __t17 string
		{
			if ((1.0) < (2.0)) != (true) {
				__t17 = "true"
				goto end_branch_17
			}
		}
		{
			__t17 = "false"
		}
	end_branch_17:
		_dollar___unused_9_16 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t17), gopurs_runtime.Value{})
		_ = _dollar___unused_9_16
		_dollar___unused_10_18 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("false", 5), gopurs_runtime.Value{})
		_ = _dollar___unused_10_18
		_dollar___unused_11_19 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("false", 5), gopurs_runtime.Value{})
		_ = _dollar___unused_11_19
		_dollar___unused_12_20 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("true", 4), gopurs_runtime.Value{})
		_ = _dollar___unused_12_20
		_dollar___unused_13_21 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("false", 5), gopurs_runtime.Value{})
		_ = _dollar___unused_13_21
		_dollar___unused_14_22 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("true", 4), gopurs_runtime.Value{})
		_ = _dollar___unused_14_22
		_dollar___unused_15_23 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("false", 5), gopurs_runtime.Value{})
		_ = _dollar___unused_15_23
		_dollar___unused_16_24 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("true", 4), gopurs_runtime.Value{})
		_ = _dollar___unused_16_24
		_dollar___unused_17_25 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowStringImpl("foobar")), gopurs_runtime.Value{})
		_ = _dollar___unused_17_25
		_dollar___unused_18_26 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("true", 4), gopurs_runtime.Value{})
		_ = _dollar___unused_18_26
		_dollar___unused_19_27 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("false", 5), gopurs_runtime.Value{})
		_ = _dollar___unused_19_27
		_dollar___unused_20_28 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("false", 5), gopurs_runtime.Value{})
		_ = _dollar___unused_20_28
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}
