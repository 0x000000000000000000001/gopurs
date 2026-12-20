package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(3.0))
		_unused6_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused6_1_1
		_unused12_2_2 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(2.0)), gopurs_runtime.Value{})
		_ = _unused12_2_2
		_unused18_3_3 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(-1.0)), gopurs_runtime.Value{})
		_ = _unused18_3_3
		_unused24_4_4 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(-1.0)), gopurs_runtime.Value{})
		_ = _unused24_4_4
		_unused30_5_5 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(0.5)), gopurs_runtime.Value{})
		_ = _unused30_5_5
		_unused36_6_6 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused36_6_6
		_unused42_7_7 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _unused42_7_7
		_unused48_8_8 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _unused48_8_8
		_unused54_9_9 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused54_9_9
		_unused60_10_10 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused60_10_10
		_unused66_11_11 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused66_11_11
		_unused72_12_12 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _unused72_12_12
		_unused78_13_13 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused78_13_13
		_unused84_14_14 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _unused84_14_14
		_unused90_15_15 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused90_15_15
		_unused96_16_16 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _unused96_16_16
		_unused102_17_17 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()), gopurs_runtime.StrWithCodeUnits("foobar", 6)), gopurs_runtime.Value{})
		_ = _unused102_17_17
		_unused109_18_18 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _unused109_18_18
		_unused116_19_19 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused116_19_19
		_unused122_20_20 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused122_20_20
		__ffi_effect_arg_22 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_22)
	})
}
