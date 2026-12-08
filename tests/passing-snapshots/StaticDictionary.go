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
		__local_var_0_0 := Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_callRun(int64(7)), int64(8)})
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_callUse(int64(7)), int64(9)}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		v_3_4 := Call_Worker_runSummary(int64(7))
		_ = v_3_4
		var __t5 string
		if v_3_4.V2 {
			__t5 = v_3_4.V1.P_name
		} else {
			__t5 = ""
		}
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", struct {
			P_actual   string
			P_expected string
		}{__t5, "alpha"}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_callRun(int64(-1)), int64(-1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_6
		_dollar___unused_5_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_callUse(int64(-1)), int64(-1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_7
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_callUse(n_0 int64) int64 {
	v_1_0 := Call_Worker_useSummary(n_0)
	if !v_1_0.V2 {
		return int64(-1)
	} else {
		return v_1_0.V1.P_id
	}
}

func Call_Main_callRun(n_0 int64) int64 {
	v_1_0 := Call_Worker_runSummary(n_0)
	if !v_1_0.V2 {
		return int64(-1)
	} else {
		return v_1_0.V1.P_id
	}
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
