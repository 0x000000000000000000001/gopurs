package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Main_4284954697 = struct {
	P_bar gopurs_runtime.Value
	P_baz string
	P_foo gopurs_runtime.Value
}

func Get_Main_mkRecord() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_4284954697(Call_Main_mkRecord(v_0_box, v1_1_box))
	})
}

func Get_Main_getValue() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect())), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordDict1("value", v_0)
		}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}))
		obj_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool((gopurs_runtime.RecordGet(obj_1_1, "value").IntVal) != (0))), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		point_3_3 := gopurs_runtime.Apply3(Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect())), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordDict2("x", "y", v_3, gopurs_runtime.Float(1.0))
		}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Float(2.0)
		}), gopurs_runtime.Value{})
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.RecordGet(point_3_3, "x").FloatVal()) == (2.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.RecordGet(point_3_3, "y").FloatVal()) == (1.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(Call_Main_mkRecord(gopurs_runtime.Float(1.0), gopurs_runtime.StrWithCodeUnits("Done", 4)).P_bar), gopurs_runtime.Value{})
	})
}

func Call_Main_mkRecord(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) GRec_Main_4284954697 {
	return GRec_Main_4284954697{v1_1, "baz", v_0}
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func BoxRec_Main_4284954697(orig GRec_Main_4284954697) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict3("bar", "baz", "foo", orig.P_bar, gopurs_runtime.Str(orig.P_baz), orig.P_foo)
}
