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
		__ffi_effect_arg_9 := message_2_2
		__ffi_effect_arg_10 := result_1_1
		_dollar___unused_5_6 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_9, __ffi_effect_arg_10)
		_ = _dollar___unused_5_6
		__local_var_6_11 := Call_Main_callUse(int64(7))
		result_7_12 := (__local_var_6_11) == (int64(9))
		_ = result_7_12
		message_8_13 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(9)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_11))
		__local_var_9_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_13))
		_ = __local_var_9_14
		var __t17 gopurs_runtime.Value
		if (result_7_12) != (true) {
			__t17 = gopurs_runtime.Apply(__local_var_9_14, gopurs_runtime.Value{})
		} else {
			__t17 = Get_Data_Unit_unit()
		}
		_dollar___unused_10_16 := __t17
		_ = _dollar___unused_10_16
		__ffi_effect_arg_19 := message_8_13
		__ffi_effect_arg_20 := result_7_12
		_dollar___unused_10_15 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		_ = _dollar___unused_10_15
		v_11_21 := Call_Worker_runSummary(int64(7))
		_ = v_11_21
		var __t23 string
		if v_11_21.V2 {
			__t23 = v_11_21.V1.P_name
		} else {
			__t23 = ""
		}
		__local_var_12_22 := __t23
		result_13_24 := (__local_var_12_22) == ("alpha")
		_ = result_13_24
		message_14_25 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("alpha"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_12_22))
		__local_var_15_26 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_25))
		_ = __local_var_15_26
		var __t29 gopurs_runtime.Value
		if (result_13_24) != (true) {
			__t29 = gopurs_runtime.Apply(__local_var_15_26, gopurs_runtime.Value{})
		} else {
			__t29 = Get_Data_Unit_unit()
		}
		_dollar___unused_16_28 := __t29
		_ = _dollar___unused_16_28
		__ffi_effect_arg_31 := message_14_25
		__ffi_effect_arg_32 := result_13_24
		_dollar___unused_16_27 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_31, __ffi_effect_arg_32)
		_ = _dollar___unused_16_27
		__local_var_17_33 := Call_Main_callRun(int64(-1))
		result_18_34 := (__local_var_17_33) == (int64(-1))
		_ = result_18_34
		message_19_35 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_17_33))
		__local_var_20_36 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_35))
		_ = __local_var_20_36
		var __t39 gopurs_runtime.Value
		if (result_18_34) != (true) {
			__t39 = gopurs_runtime.Apply(__local_var_20_36, gopurs_runtime.Value{})
		} else {
			__t39 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_38 := __t39
		_ = _dollar___unused_21_38
		__ffi_effect_arg_41 := message_19_35
		__ffi_effect_arg_42 := result_18_34
		_dollar___unused_21_37 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_41, __ffi_effect_arg_42)
		_ = _dollar___unused_21_37
		__local_var_22_43 := Call_Main_callUse(int64(-1))
		result_23_44 := (__local_var_22_43) == (int64(-1))
		_ = result_23_44
		message_24_45 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_22_43))
		__local_var_25_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_45))
		_ = __local_var_25_46
		var __t49 gopurs_runtime.Value
		if (result_23_44) != (true) {
			__t49 = gopurs_runtime.Apply(__local_var_25_46, gopurs_runtime.Value{})
		} else {
			__t49 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_48 := __t49
		_ = _dollar___unused_26_48
		__ffi_effect_arg_51 := message_24_45
		__ffi_effect_arg_52 := result_23_44
		_dollar___unused_26_47 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_51, __ffi_effect_arg_52)
		_ = _dollar___unused_26_47
		__ffi_effect_arg_54 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_54)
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
