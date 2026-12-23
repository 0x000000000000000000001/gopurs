package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_4293211781 = struct {
	P_left  string
	P_right string
}

func Get_Main_sameLength() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(left_0_box gopurs_runtime.Value, right_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_sameLength(left_0_box.StrVal(), right_1_box.StrVal()))
	})
}

func Get_Main_differentLength() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(left_0_box gopurs_runtime.Value, right_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_differentLength(left_0_box.StrVal(), right_1_box.StrVal()))
	})
}

func Get_Main_shorter() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(left_0_box gopurs_runtime.Value, right_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_shorter(left_0_box.StrVal(), right_1_box.StrVal()))
	})
}

//go:noinline
func Get_Main_compareWith() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(measure_0_box gopurs_runtime.Value, left_1_box gopurs_runtime.Value, right_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_compareWith(func(boxedFn gopurs_runtime.Value) func(string) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).IntVal
			}
		}(measure_0_box), left_1_box.StrVal(), right_2_box.StrVal()))
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(expected_0_box gopurs_runtime.Value, left_1_box gopurs_runtime.Value, right_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check((expected_0_box.IntVal) != (0), left_1_box.StrVal(), right_2_box.StrVal())
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_check(true, "", "")
		_unused3_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused3_1_1
		_unused7_2_2 := gopurs_runtime.Apply(Call_Main_check(false, "", "a"), gopurs_runtime.Value{})
		_ = _unused7_2_2
		_unused11_3_3 := gopurs_runtime.Apply(Call_Main_check(true, "abc", "xyz"), gopurs_runtime.Value{})
		_ = _unused11_3_3
		_unused15_4_4 := gopurs_runtime.Apply(Call_Main_check(false, "abc", "ab"), gopurs_runtime.Value{})
		_ = _unused15_4_4
		_unused19_5_5 := gopurs_runtime.Apply(Call_Main_check(true, "é", "a"), gopurs_runtime.Value{})
		_ = _unused19_5_5
		_unused23_6_6 := gopurs_runtime.Apply(Call_Main_check(false, "é", "ab"), gopurs_runtime.Value{})
		_ = _unused23_6_6
		_unused27_7_7 := gopurs_runtime.Apply(Call_Main_check(true, "😀", "ab"), gopurs_runtime.Value{})
		_ = _unused27_7_7
		_unused31_8_8 := gopurs_runtime.Apply(Call_Main_check(false, "😀", "abcd"), gopurs_runtime.Value{})
		_ = _unused31_8_8
		_unused35_9_9 := gopurs_runtime.Apply(Call_Main_check(true, "é😀", "abc"), gopurs_runtime.Value{})
		_ = _unused35_9_9
		_unused39_10_10 := gopurs_runtime.Apply(Call_Main_check(true, "\xed\xa0\x80", "a"), gopurs_runtime.Value{})
		_ = _unused39_10_10
		_unused43_11_11 := gopurs_runtime.Apply(Call_Main_check(true, "\xed\xbf\xbf", "é"), gopurs_runtime.Value{})
		_ = _unused43_11_11
		_unused47_12_12 := gopurs_runtime.Apply(Call_Main_check(true, "𝌆", "ab"), gopurs_runtime.Value{})
		_ = _unused47_12_12
		_unused51_13_13 := gopurs_runtime.Apply(Call_Main_check(false, "\xed\xa0\x80", "ab"), gopurs_runtime.Value{})
		_ = _unused51_13_13
		reference_14_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(gopurs_runtime.ConcatString3("x", Data_String_CodeUnits_FromCharArray(func() []string {
			repNat_n_15 := int64(4096)
			_ = repNat_n_15
			repNat_v_15 := "é"
			if repNat_n_15 < 1 {
				_ = repNat_v_15
				return []string{}
			}
			repNat_out_15 := make([]string, int(repNat_n_15))
			for repNat_i_15 := range repNat_out_15 {
				repNat_out_15[repNat_i_15] = repNat_v_15
			}
			return repNat_out_15
		}()), "😀")))
		refRd_st_17 := gopurs_runtime.AsEffectRef(reference_14_14)
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		source_15_16 := refRd_val_17
		suffix_16_18 := func(_n int64, _s string) string {
			if _n <= 0 {
				return _s
			}
			if _n <= int64(len(_s)) {
				_k := int(_n)
				_ = _k
				for _i := 0; _i < _k; _i++ {
					if _s[_i] >= 0x80 {
						return gopurs_runtime.StringDropCU(_n, _s)
					}
				}
				return _s[_k:]
			}
			return gopurs_runtime.StringDropCU(_n, _s)
		}(int64(1), source_15_16.StrVal())
		copied_17_19 := Data_String_CodeUnits_FromCharArray(Data_String_CodeUnits_ToCharArray(suffix_16_18))
		_unused68_18_20 := gopurs_runtime.Apply(Call_Main_check(true, suffix_16_18, suffix_16_18), gopurs_runtime.Value{})
		_ = _unused68_18_20
		_unused72_19_21 := gopurs_runtime.Apply(Call_Main_check(true, suffix_16_18, copied_17_19), gopurs_runtime.Value{})
		_ = _unused72_19_21
		_unused76_20_22 := gopurs_runtime.Apply(Call_Main_check(false, source_15_16.StrVal(), suffix_16_18), gopurs_runtime.Value{})
		_ = _unused76_20_22
		__local_var_21_23 := Call_Main_shorter(suffix_16_18, source_15_16.StrVal())
		_ = __local_var_21_23
		var __t25 string
		{
			if __local_var_21_23 {
				__t25 = "Expected: true\x0aActual:   true"
				goto end_branch_25
			}
		}
		{
			__t25 = "Expected: true\x0aActual:   false"
		}
	end_branch_25:
		message_22_24 := __t25
		__local_var_23_26 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_24))
		_ = __local_var_23_26
		var __t29 gopurs_runtime.Value
		if (__local_var_21_23) != (true) {
			__t29 = gopurs_runtime.Apply(__local_var_23_26, gopurs_runtime.Value{})
		} else {
			__t29 = Get_Data_Unit_unit()
		}
		_unused21_24_28 := __t29
		_ = _unused21_24_28
		__ffi_effect_arg_31 := message_22_24
		__ffi_effect_arg_32 := __local_var_21_23
		_unused81_24_27 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_31, __ffi_effect_arg_32)
		_ = _unused81_24_27
		__local_var_25_33 := Call_Main_shorter(source_15_16.StrVal(), suffix_16_18)
		_ = __local_var_25_33
		var __t35 string
		{
			if __local_var_25_33 {
				__t35 = "Expected: false\x0aActual:   true"
				goto end_branch_35
			}
		}
		{
			__t35 = "Expected: false\x0aActual:   false"
		}
	end_branch_35:
		message_26_34 := __t35
		result_27_36 := (__local_var_25_33) != (true)
		_ = result_27_36
		__local_var_28_37 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_34))
		_ = __local_var_28_37
		var __t40 gopurs_runtime.Value
		if (result_27_36) != (true) {
			__t40 = gopurs_runtime.Apply(__local_var_28_37, gopurs_runtime.Value{})
		} else {
			__t40 = Get_Data_Unit_unit()
		}
		_unused21_29_39 := __t40
		_ = _unused21_29_39
		__ffi_effect_arg_42 := message_26_34
		__ffi_effect_arg_43 := result_27_36
		_unused86_29_38 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_42, __ffi_effect_arg_43)
		_ = _unused86_29_38
		partialRef_30_44 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_sameLength(), gopurs_runtime.Str(suffix_16_18)))
		refRd_st_46 := gopurs_runtime.AsEffectRef(partialRef_30_44)
		refRd_st_46.Mu.Lock()
		refRd_val_46 := refRd_st_46.Val
		refRd_st_46.Mu.Unlock()
		partial_31_45 := refRd_val_46
		__local_var_32_47 := (gopurs_runtime.Apply(partial_31_45, gopurs_runtime.Str(copied_17_19)).IntVal) != (0)
		_ = __local_var_32_47
		var __t49 string
		{
			if __local_var_32_47 {
				__t49 = "Expected: true\x0aActual:   true"
				goto end_branch_49
			}
		}
		{
			__t49 = "Expected: true\x0aActual:   false"
		}
	end_branch_49:
		message_33_48 := __t49
		__local_var_34_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_48))
		_ = __local_var_34_50
		var __t53 gopurs_runtime.Value
		if (__local_var_32_47) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_34_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_unused21_35_52 := __t53
		_ = _unused21_35_52
		__ffi_effect_arg_55 := message_33_48
		__ffi_effect_arg_56 := __local_var_32_47
		_unused99_35_51 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		_ = _unused99_35_51
		__local_var_36_57 := (gopurs_runtime.Apply(partial_31_45, gopurs_runtime.NormalizeStringValue(source_15_16)).IntVal) != (0)
		_ = __local_var_36_57
		var __t59 string
		{
			if __local_var_36_57 {
				__t59 = "Expected: false\x0aActual:   true"
				goto end_branch_59
			}
		}
		{
			__t59 = "Expected: false\x0aActual:   false"
		}
	end_branch_59:
		message_37_58 := __t59
		result_38_60 := (__local_var_36_57) != (true)
		_ = result_38_60
		__local_var_39_61 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_37_58))
		_ = __local_var_39_61
		var __t64 gopurs_runtime.Value
		if (result_38_60) != (true) {
			__t64 = gopurs_runtime.Apply(__local_var_39_61, gopurs_runtime.Value{})
		} else {
			__t64 = Get_Data_Unit_unit()
		}
		_unused21_40_63 := __t64
		_ = _unused21_40_63
		__ffi_effect_arg_66 := message_37_58
		__ffi_effect_arg_67 := result_38_60
		_unused104_40_62 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_66, __ffi_effect_arg_67)
		_ = _unused104_40_62
		measureRef_41_68 := gopurs_runtime.NewEffectRef(Get_Data_String_CodeUnits_length())
		refRd_st_70 := gopurs_runtime.AsEffectRef(measureRef_41_68)
		refRd_st_70.Mu.Lock()
		refRd_val_70 := refRd_st_70.Val
		refRd_st_70.Mu.Unlock()
		measure_42_69 := refRd_val_70
		__local_var_43_71 := Call_Main_compareWith(func(boxedFn gopurs_runtime.Value) func(string) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).IntVal
			}
		}(measure_42_69), suffix_16_18, copied_17_19)
		_ = __local_var_43_71
		var __t73 string
		{
			if __local_var_43_71 {
				__t73 = "Expected: true\x0aActual:   true"
				goto end_branch_73
			}
		}
		{
			__t73 = "Expected: true\x0aActual:   false"
		}
	end_branch_73:
		message_44_72 := __t73
		__local_var_45_74 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_72))
		_ = __local_var_45_74
		var __t77 gopurs_runtime.Value
		if (__local_var_43_71) != (true) {
			__t77 = gopurs_runtime.Apply(__local_var_45_74, gopurs_runtime.Value{})
		} else {
			__t77 = Get_Data_Unit_unit()
		}
		_unused21_46_76 := __t77
		_ = _unused21_46_76
		__ffi_effect_arg_79 := message_44_72
		__ffi_effect_arg_80 := __local_var_43_71
		_unused117_46_75 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_79, __ffi_effect_arg_80)
		_ = _unused117_46_75
		__local_var_47_81 := Call_Main_compareWith(func(boxedFn gopurs_runtime.Value) func(string) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).IntVal
			}
		}(measure_42_69), source_15_16.StrVal(), suffix_16_18)
		_ = __local_var_47_81
		var __t83 string
		{
			if __local_var_47_81 {
				__t83 = "Expected: false\x0aActual:   true"
				goto end_branch_83
			}
		}
		{
			__t83 = "Expected: false\x0aActual:   false"
		}
	end_branch_83:
		message_48_82 := __t83
		result_49_84 := (__local_var_47_81) != (true)
		_ = result_49_84
		__local_var_50_85 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_82))
		_ = __local_var_50_85
		var __t88 gopurs_runtime.Value
		if (result_49_84) != (true) {
			__t88 = gopurs_runtime.Apply(__local_var_50_85, gopurs_runtime.Value{})
		} else {
			__t88 = Get_Data_Unit_unit()
		}
		_unused21_51_87 := __t88
		_ = _unused21_51_87
		__ffi_effect_arg_90 := message_48_82
		__ffi_effect_arg_91 := result_49_84
		_unused122_51_86 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_90, __ffi_effect_arg_91)
		_ = _unused122_51_86
		__local_var_52_92 := Call_Main_compareWith(func(_unused0_52 string) int64 {
			return int64(0)
		}, source_15_16.StrVal(), suffix_16_18)
		_ = __local_var_52_92
		var __t94 string
		{
			if __local_var_52_92 {
				__t94 = "Expected: true\x0aActual:   true"
				goto end_branch_94
			}
		}
		{
			__t94 = "Expected: true\x0aActual:   false"
		}
	end_branch_94:
		message_53_93 := __t94
		__local_var_54_95 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_93))
		_ = __local_var_54_95
		var __t98 gopurs_runtime.Value
		if (__local_var_52_92) != (true) {
			__t98 = gopurs_runtime.Apply(__local_var_54_95, gopurs_runtime.Value{})
		} else {
			__t98 = Get_Data_Unit_unit()
		}
		_unused21_55_97 := __t98
		_ = _unused21_55_97
		__ffi_effect_arg_100 := message_53_93
		__ffi_effect_arg_101 := __local_var_52_92
		_unused129_55_96 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_100, __ffi_effect_arg_101)
		_ = _unused129_55_96
		__ffi_effect_arg_103 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_103)
	})
}

func Call_Main_sameLength(left_0 string, right_1 string) bool {
	return gopurs_runtime.StringCodeUnitsLengthsEqual(gopurs_runtime.Str(left_0), gopurs_runtime.Str(right_1))
}

func Call_Main_differentLength(left_0 string, right_1 string) bool {
	return (gopurs_runtime.StringCodeUnitsLengthsEqual(gopurs_runtime.Str(left_0), gopurs_runtime.Str(right_1))) != (true)
}

func Call_Main_shorter(left_0 string, right_1 string) bool {
	return (gopurs_runtime.StringLengthCU(left_0)) < (gopurs_runtime.StringLengthCU(right_1))
}

func Call_Main_compareWith(measure_0 func(string) int64, left_1 string, right_2 string) bool {
	return (measure_0(left_1)) == (measure_0(right_2))
}

func Call_Main_check(expected_0 bool, left_1 string, right_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		reference_4_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_4293211781(GRec_Main_4293211781{left_1, right_2}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(reference_4_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		input_5_1 := refRd_val_2
		__local_var_6_3 := Call_Main_sameLength(gopurs_runtime.RecordGet(input_5_1, "left").StrVal(), gopurs_runtime.RecordGet(input_5_1, "right").StrVal())
		_ = __local_var_6_3
		var __t5 string
		{
			if expected_0 {
				__t5 = "Expected: true"
				goto end_branch_5
			}
		}
		{
			__t5 = "Expected: false"
		}
	end_branch_5:
		var __t6 string
		{
			if __local_var_6_3 {
				__t6 = "\x0aActual:   true"
				goto end_branch_6
			}
		}
		{
			__t6 = "\x0aActual:   false"
		}
	end_branch_6:
		message_7_4 := gopurs_runtime.ConcatString(__t5, __t6)
		result_8_7 := (__local_var_6_3) == (expected_0)
		_ = result_8_7
		__local_var_9_8 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_4))
		_ = __local_var_9_8
		var __t11 gopurs_runtime.Value
		if (result_8_7) != (true) {
			__t11 = gopurs_runtime.Apply(__local_var_9_8, gopurs_runtime.Value{})
		} else {
			__t11 = Get_Data_Unit_unit()
		}
		_unused21_10_10 := __t11
		_ = _unused21_10_10
		__ffi_effect_arg_13 := message_7_4
		__ffi_effect_arg_14 := result_8_7
		_unused16_10_9 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_13, __ffi_effect_arg_14)
		_ = _unused16_10_9
		__local_var_11_15 := (expected_0) != (true)
		_ = __local_var_11_15
		__local_var_12_16 := Call_Main_differentLength(gopurs_runtime.RecordGet(input_5_1, "left").StrVal(), gopurs_runtime.RecordGet(input_5_1, "right").StrVal())
		_ = __local_var_12_16
		var __t18 string
		{
			if __local_var_11_15 {
				__t18 = "Expected: true"
				goto end_branch_18
			}
		}
		{
			__t18 = "Expected: false"
		}
	end_branch_18:
		var __t19 string
		{
			if __local_var_12_16 {
				__t19 = "\x0aActual:   true"
				goto end_branch_19
			}
		}
		{
			__t19 = "\x0aActual:   false"
		}
	end_branch_19:
		message_13_17 := gopurs_runtime.ConcatString(__t18, __t19)
		result_14_20 := (__local_var_12_16) == (__local_var_11_15)
		_ = result_14_20
		__local_var_15_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_17))
		_ = __local_var_15_21
		var __t23 gopurs_runtime.Value
		if (result_14_20) != (true) {
			__t23 = gopurs_runtime.Apply(__local_var_15_21, gopurs_runtime.Value{})
		} else {
			__t23 = Get_Data_Unit_unit()
		}
		_unused21_16_22 := __t23
		_ = _unused21_16_22
		__ffi_effect_arg_25 := message_13_17
		__ffi_effect_arg_26 := result_14_20
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_25, __ffi_effect_arg_26)
	})
}

func BoxRec_Main_4293211781(orig GRec_Main_4293211781) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_left), gopurs_runtime.Str(orig.P_right))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("left", "right")
