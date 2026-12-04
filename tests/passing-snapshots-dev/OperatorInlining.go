package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(3.0))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(2.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(-1.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(-1.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(0.5)), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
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
		_dollar___unused_6_6 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool((uint32(__t_tag_8) == 380165415))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		var __t_tag_11 uint32 = func(ordCmp_x_10 float64, ordCmp_y_10 float64) uint32 {
			if (ordCmp_x_10) < (ordCmp_y_10) {
				return uint32(1527465420)
			}
			if (ordCmp_x_10) == (ordCmp_y_10) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(1.0, 2.0)
		_ = __t_tag_11
		_dollar___unused_7_9 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool((uint32(__t_tag_11) == 1527465420))), gopurs_runtime.Value{})
		_ = _dollar___unused_7_9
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
		_dollar___unused_8_12 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool((uint32(__t_tag_14) == 380165415) != (true))), gopurs_runtime.Value{})
		_ = _dollar___unused_8_12
		var __t_tag_17 uint32 = func(ordCmp_x_16 float64, ordCmp_y_16 float64) uint32 {
			if (ordCmp_x_16) < (ordCmp_y_16) {
				return uint32(1527465420)
			}
			if (ordCmp_x_16) == (ordCmp_y_16) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(1.0, 2.0)
		_ = __t_tag_17
		_dollar___unused_9_15 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool((uint32(__t_tag_17) == 1527465420) != (true))), gopurs_runtime.Value{})
		_ = _dollar___unused_9_15
		_dollar___unused_10_18 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _dollar___unused_10_18
		_dollar___unused_11_19 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _dollar___unused_11_19
		_dollar___unused_12_20 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_20
		_dollar___unused_13_21 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_21
		_dollar___unused_14_22 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _dollar___unused_14_22
		_dollar___unused_15_23 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _dollar___unused_15_23
		_dollar___unused_16_24 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _dollar___unused_16_24
		_dollar___unused_17_25 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()), gopurs_runtime.StrWithCodeUnits("foobar", 6)), gopurs_runtime.Value{})
		_ = _dollar___unused_17_25
		_dollar___unused_18_26 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _dollar___unused_18_26
		_dollar___unused_19_27 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _dollar___unused_19_27
		_dollar___unused_20_28 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _dollar___unused_20_28
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_3263178038(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[float64])(unsafe.Pointer(in))
}
