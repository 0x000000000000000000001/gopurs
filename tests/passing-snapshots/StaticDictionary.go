package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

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
		__local_var_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_callRun(int64(7)), int64(8)}), gopurs_runtime.Value{})
		_ = __local_var_0_0
		__local_var_1_1 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_callUse(int64(7)), int64(9)}), gopurs_runtime.Value{})
		_ = __local_var_1_1
		v_2_3 := Call_Worker_runSummary(int64(7))
		_ = v_2_3
		var __t4 string
		{
			if v_2_3.V2 {
				__t4 = v_2_3.V1.P_name
				goto end_branch_4
			}
		}
		{
			if !v_2_3.V2 {
				__t4 = ""
				goto end_branch_4
			}
		}
		{
			__t4 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_4:
		__local_var_2_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", struct {
			P_actual   string
			P_expected string
		}{__t4, "alpha"}), gopurs_runtime.Value{})
		_ = __local_var_2_2
		__local_var_3_5 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_callRun(int64(-1)), int64(-1)}), gopurs_runtime.Value{})
		_ = __local_var_3_5
		__local_var_4_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_callUse(int64(-1)), int64(-1)}), gopurs_runtime.Value{})
		_ = __local_var_4_6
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

func BoxRec_Main_1632667294(orig struct {
	P_active bool
	P_id     int64
	P_name   string
}) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys3("active", "id", "name")
