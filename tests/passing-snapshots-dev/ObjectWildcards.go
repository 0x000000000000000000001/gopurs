package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_mkRecord() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_mkRecord)
}

func Get_Main_getValue() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect())), gopurs_runtime.Func(func(_dollar_w0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordDict1("value", _dollar_w0_0)
		}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}))
		obj_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_unused13_2_2 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool((gopurs_runtime.RecordGet(obj_1_1, "value").IntVal) != (0))), gopurs_runtime.Value{})
		_ = _unused13_2_2
		point_3_3 := gopurs_runtime.Apply3(Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect())), gopurs_runtime.Func(func(_dollar_w0_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordDict2("x", "y", _dollar_w0_3, gopurs_runtime.Float(1.0))
		}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Float(2.0)
		}), gopurs_runtime.Value{})
		_unused31_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.RecordGet(point_3_3, "x").FloatVal()) == (2.0)), gopurs_runtime.Value{})
		_ = _unused31_4_4
		_unused40_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.RecordGet(point_3_3, "y").FloatVal()) == (1.0)), gopurs_runtime.Value{})
		_ = _unused40_5_5
		__ffi_effect_arg_7 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
	})
}

func Call_Main_mkRecord(_dollar_w0_0 gopurs_runtime.Value, _dollar_w1_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict3("bar", "baz", "foo", _dollar_w1_1, gopurs_runtime.StrWithCodeUnits("baz", 3), _dollar_w0_0)
}
