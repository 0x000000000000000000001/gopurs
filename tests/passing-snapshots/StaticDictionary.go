package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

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

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_callRun(int64(7))
		result_1_1 := (__local_var_0_0) == (int64(8))
		_ = result_1_1
		message_2_2 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(8)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_0_0))
		__local_var_3_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_2_2))
		_ = __local_var_3_3
		var __t5 gopurs_runtime.Value
		if (result_1_1) != (true) {
			__t5 = __local_var_3_3
		} else {
			__t5 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_4_4 := __t5
		_dollar___unused_5_7 := gopurs_runtime.Apply(__local_var_4_4, gopurs_runtime.Value{})
		_ = _dollar___unused_5_7
		_dollar___unused_5_6 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_2_2), gopurs_runtime.Bool(result_1_1), gopurs_runtime.Value{})
		_ = _dollar___unused_5_6
		__local_var_6_8 := Call_Main_callUse(int64(7))
		result_7_9 := (__local_var_6_8) == (int64(9))
		_ = result_7_9
		message_8_10 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(9)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_8))
		__local_var_9_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_10))
		_ = __local_var_9_11
		var __t14 gopurs_runtime.Value
		if (result_7_9) != (true) {
			__t14 = gopurs_runtime.Apply(__local_var_9_11, gopurs_runtime.Value{})
		} else {
			__t14 = Get_Data_Unit_unit()
		}
		_dollar___unused_10_13 := __t14
		_ = _dollar___unused_10_13
		_dollar___unused_10_12 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_8_10), gopurs_runtime.Bool(result_7_9), gopurs_runtime.Value{})
		_ = _dollar___unused_10_12
		v_11_15 := Call_Worker_runSummary(int64(7))
		_ = v_11_15
		var __t17 string
		if v_11_15.V2 {
			__t17 = v_11_15.V1.P_name
		} else {
			__t17 = ""
		}
		__local_var_12_16 := __t17
		result_13_18 := (__local_var_12_16) == ("alpha")
		_ = result_13_18
		message_14_19 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("alpha"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_12_16))
		__local_var_15_20 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_19))
		_ = __local_var_15_20
		var __t23 gopurs_runtime.Value
		if (result_13_18) != (true) {
			__t23 = gopurs_runtime.Apply(__local_var_15_20, gopurs_runtime.Value{})
		} else {
			__t23 = Get_Data_Unit_unit()
		}
		_dollar___unused_16_22 := __t23
		_ = _dollar___unused_16_22
		_dollar___unused_16_21 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_14_19), gopurs_runtime.Bool(result_13_18), gopurs_runtime.Value{})
		_ = _dollar___unused_16_21
		__local_var_17_24 := Call_Main_callRun(int64(-1))
		result_18_25 := (__local_var_17_24) == (int64(-1))
		_ = result_18_25
		message_19_26 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_17_24))
		__local_var_20_27 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_26))
		_ = __local_var_20_27
		var __t30 gopurs_runtime.Value
		if (result_18_25) != (true) {
			__t30 = gopurs_runtime.Apply(__local_var_20_27, gopurs_runtime.Value{})
		} else {
			__t30 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_29 := __t30
		_ = _dollar___unused_21_29
		_dollar___unused_21_28 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_19_26), gopurs_runtime.Bool(result_18_25), gopurs_runtime.Value{})
		_ = _dollar___unused_21_28
		__local_var_22_31 := Call_Main_callUse(int64(-1))
		result_23_32 := (__local_var_22_31) == (int64(-1))
		_ = result_23_32
		message_24_33 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_22_31))
		__local_var_25_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_33))
		_ = __local_var_25_34
		var __t37 gopurs_runtime.Value
		if (result_23_32) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_25_34, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_36 := __t37
		_ = _dollar___unused_26_36
		_dollar___unused_26_35 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_24_33), gopurs_runtime.Bool(result_23_32), gopurs_runtime.Value{})
		_ = _dollar___unused_26_35
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_callUse(n_0 int64) int64 {
	v_1_0 := Call_Worker_useSummary(n_0)
	if !(v_1_0.V2) {
		return int64(-1)
	} else {
		return v_1_0.V1.P_id
	}
}

func Call_Main_callRun(n_0 int64) int64 {
	v_1_0 := Call_Worker_runSummary(n_0)
	if !(v_1_0.V2) {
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
