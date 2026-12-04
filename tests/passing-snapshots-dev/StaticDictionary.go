package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Main_220637390 = struct {
	P_actual   string
	P_expected string
}

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

func Get_Main_callUse() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_callUse(n_0_box.IntVal))
	})
}

func Get_Main_callRun() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_callRun(n_0_box.IntVal))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_callRun(int64(7)), int64(8)}))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_callUse(int64(7)), int64(9)}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		v_3_4 := Call_Worker_runSummary(int64(7))
		_ = v_3_4
		var __t5 string
		{
			if v_3_4.V2 {
				__t5 = v_3_4.V1.P_name
				goto end_branch_5
			}
		}
		{
			if !v_3_4.V2 {
				__t5 = ""
				goto end_branch_5
			}
		}
		{
			__t5 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_5:
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), BoxRec_Main_220637390(GRec_Main_220637390{__t5, "alpha"}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_callRun(int64(-1)), int64(-1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_6
		_dollar___unused_5_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_callUse(int64(-1)), int64(-1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_7
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_callUse(n_0 int64) int64 {
	v_1_0 := Call_Worker_useSummary(n_0)
	_ = v_1_0
	var __t1 int64
	{
		if !v_1_0.V2 {
			__t1 = int64(-1)
			goto end_branch_1
		}
	}
	{
		if v_1_0.V2 {
			__t1 = v_1_0.V1.P_id
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[int64]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Call_Main_callRun(n_0 int64) int64 {
	v_1_0 := Call_Worker_runSummary(n_0)
	_ = v_1_0
	var __t1 int64
	{
		if !v_1_0.V2 {
			__t1 = int64(-1)
			goto end_branch_1
		}
	}
	{
		if v_1_0.V2 {
			__t1 = v_1_0.V1.P_id
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[int64]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func BoxRec_Main_1632667294(orig struct {
	P_active bool
	P_id     int64
	P_name   string
}) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict3("active", "id", "name", gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name))
}

func BoxRec_Main_220637390(orig GRec_Main_220637390) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(orig.P_actual), gopurs_runtime.Str(orig.P_expected))
}

func BoxRec_Main_3451133678(orig GRec_Main_3451133678) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(orig.P_actual), gopurs_runtime.Int(orig.P_expected))
}
