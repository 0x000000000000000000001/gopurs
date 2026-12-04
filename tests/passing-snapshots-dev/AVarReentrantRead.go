package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_AVar_go__new(), gopurs_runtime.Int(int64(42)))
		avar_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		__ffi_effect_arg_3 := avar_1_1
		delivered_2_2 := Main_ReadWhileDraining(__ffi_effect_arg_3)()
		_dollar___unused_3_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), BoxRec_Main_4106090606(GRec_Main_4106090606{delivered_2_2, true}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_4
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2737952170(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[bool])(unsafe.Pointer(in))
}

func BoxRec_Main_4106090606(orig GRec_Main_4106090606) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(orig.P_actual), gopurs_runtime.Bool(orig.P_expected))
}

func Get_Main_readWhileDraining() gopurs_runtime.Value {
	return _Gopurs_Main_ReadWhileDraining
}
