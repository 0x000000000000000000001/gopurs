package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_bug() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_bug(a_0_box.FloatVal(), b_1_box.FloatVal()))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		var __t_tag_8 uint32 = func(ordCmp_x_7 float64, ordCmp_y_7 float64) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(1.0, 0.0)
		_ = __t_tag_8
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((uint32(__t_tag_8) == 1527465420) != (true)), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		var __t_tag_11 uint32 = func(ordCmp_x_10 float64, ordCmp_y_10 float64) uint32 {
			if (ordCmp_x_10) < (ordCmp_y_10) {
				return uint32(1527465420)
			}
			if (ordCmp_x_10) == (ordCmp_y_10) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(-1.0, 0.0)
		_ = __t_tag_11
		_dollar___unused_7_9 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((uint32(__t_tag_11) == 1527465420)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_9
		_dollar___unused_8_12 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_8_12
		_dollar___unused_9_13 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_9_13
		_dollar___unused_10_14 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_10_14
		_dollar___unused_11_15 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_11_15
		_dollar___unused_12_16 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_12_16
		_dollar___unused_13_17 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_13_17
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_bug(a_0 float64, b_1 float64) float64 {
	return -((a_0) - (b_1))
}
