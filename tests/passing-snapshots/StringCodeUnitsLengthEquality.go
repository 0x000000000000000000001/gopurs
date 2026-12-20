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
		reference_14_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(gopurs_runtime.ConcatString3("x", Data_String_CodeUnits_FromCharArray(gopurs_runtime.BorrowStringArray(gopurs_runtime.UncurriedApp2(Get_Data_Array_replicateImpl(), gopurs_runtime.Int(int64(4096)), gopurs_runtime.StrWithCodeUnits("é", 1)))), "😀")))
		refRd_st_16 := gopurs_runtime.AsEffectRef(reference_14_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		source_15_15 := refRd_val_16
		suffix_16_17 := func(_n int64, _s string) string {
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
		}(int64(1), source_15_15.StrVal())
		copied_17_18 := Data_String_CodeUnits_FromCharArray(Data_String_CodeUnits_ToCharArray(suffix_16_17))
		_unused68_18_19 := gopurs_runtime.Apply(Call_Main_check(true, suffix_16_17, suffix_16_17), gopurs_runtime.Value{})
		_ = _unused68_18_19
		_unused72_19_20 := gopurs_runtime.Apply(Call_Main_check(true, suffix_16_17, copied_17_18), gopurs_runtime.Value{})
		_ = _unused72_19_20
		_unused76_20_21 := gopurs_runtime.Apply(Call_Main_check(false, source_15_15.StrVal(), suffix_16_17), gopurs_runtime.Value{})
		_ = _unused76_20_21
		__local_var_21_22 := Call_Main_shorter(suffix_16_17, source_15_15.StrVal())
		_ = __local_var_21_22
		var __t24 string
		{
			if __local_var_21_22 {
				__t24 = "Expected: true\x0aActual:   true"
				goto end_branch_24
			}
		}
		{
			__t24 = "Expected: true\x0aActual:   false"
		}
	end_branch_24:
		message_22_23 := __t24
		__local_var_23_25 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_23))
		_ = __local_var_23_25
		var __t28 gopurs_runtime.Value
		if (__local_var_21_22) != (true) {
			__t28 = gopurs_runtime.Apply(__local_var_23_25, gopurs_runtime.Value{})
		} else {
			__t28 = Get_Data_Unit_unit()
		}
		_unused21_24_27 := __t28
		_ = _unused21_24_27
		__ffi_effect_arg_30 := message_22_23
		__ffi_effect_arg_31 := __local_var_21_22
		_unused81_24_26 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_30, __ffi_effect_arg_31)
		_ = _unused81_24_26
		__local_var_25_32 := Call_Main_shorter(source_15_15.StrVal(), suffix_16_17)
		_ = __local_var_25_32
		var __t34 string
		{
			if __local_var_25_32 {
				__t34 = "Expected: false\x0aActual:   true"
				goto end_branch_34
			}
		}
		{
			__t34 = "Expected: false\x0aActual:   false"
		}
	end_branch_34:
		message_26_33 := __t34
		result_27_35 := (__local_var_25_32) != (true)
		_ = result_27_35
		__local_var_28_36 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_33))
		_ = __local_var_28_36
		var __t39 gopurs_runtime.Value
		if (result_27_35) != (true) {
			__t39 = gopurs_runtime.Apply(__local_var_28_36, gopurs_runtime.Value{})
		} else {
			__t39 = Get_Data_Unit_unit()
		}
		_unused21_29_38 := __t39
		_ = _unused21_29_38
		__ffi_effect_arg_41 := message_26_33
		__ffi_effect_arg_42 := result_27_35
		_unused86_29_37 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_41, __ffi_effect_arg_42)
		_ = _unused86_29_37
		partialRef_30_43 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_sameLength(), gopurs_runtime.Str(suffix_16_17)))
		refRd_st_45 := gopurs_runtime.AsEffectRef(partialRef_30_43)
		refRd_st_45.Mu.Lock()
		refRd_val_45 := refRd_st_45.Val
		refRd_st_45.Mu.Unlock()
		partial_31_44 := refRd_val_45
		__local_var_32_46 := (gopurs_runtime.Apply(partial_31_44, gopurs_runtime.Str(copied_17_18)).IntVal) != (0)
		_ = __local_var_32_46
		var __t48 string
		{
			if __local_var_32_46 {
				__t48 = "Expected: true\x0aActual:   true"
				goto end_branch_48
			}
		}
		{
			__t48 = "Expected: true\x0aActual:   false"
		}
	end_branch_48:
		message_33_47 := __t48
		__local_var_34_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_47))
		_ = __local_var_34_49
		var __t52 gopurs_runtime.Value
		if (__local_var_32_46) != (true) {
			__t52 = gopurs_runtime.Apply(__local_var_34_49, gopurs_runtime.Value{})
		} else {
			__t52 = Get_Data_Unit_unit()
		}
		_unused21_35_51 := __t52
		_ = _unused21_35_51
		__ffi_effect_arg_54 := message_33_47
		__ffi_effect_arg_55 := __local_var_32_46
		_unused99_35_50 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_54, __ffi_effect_arg_55)
		_ = _unused99_35_50
		__local_var_36_56 := (gopurs_runtime.Apply(partial_31_44, gopurs_runtime.NormalizeStringValue(source_15_15)).IntVal) != (0)
		_ = __local_var_36_56
		var __t58 string
		{
			if __local_var_36_56 {
				__t58 = "Expected: false\x0aActual:   true"
				goto end_branch_58
			}
		}
		{
			__t58 = "Expected: false\x0aActual:   false"
		}
	end_branch_58:
		message_37_57 := __t58
		result_38_59 := (__local_var_36_56) != (true)
		_ = result_38_59
		__local_var_39_60 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_37_57))
		_ = __local_var_39_60
		var __t63 gopurs_runtime.Value
		if (result_38_59) != (true) {
			__t63 = gopurs_runtime.Apply(__local_var_39_60, gopurs_runtime.Value{})
		} else {
			__t63 = Get_Data_Unit_unit()
		}
		_unused21_40_62 := __t63
		_ = _unused21_40_62
		__ffi_effect_arg_65 := message_37_57
		__ffi_effect_arg_66 := result_38_59
		_unused104_40_61 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_65, __ffi_effect_arg_66)
		_ = _unused104_40_61
		measureRef_41_67 := gopurs_runtime.NewEffectRef(Get_Data_String_CodeUnits_length())
		refRd_st_69 := gopurs_runtime.AsEffectRef(measureRef_41_67)
		refRd_st_69.Mu.Lock()
		refRd_val_69 := refRd_st_69.Val
		refRd_st_69.Mu.Unlock()
		measure_42_68 := refRd_val_69
		__local_var_43_70 := Call_Main_compareWith(func(boxedFn gopurs_runtime.Value) func(string) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).IntVal
			}
		}(measure_42_68), suffix_16_17, copied_17_18)
		_ = __local_var_43_70
		var __t72 string
		{
			if __local_var_43_70 {
				__t72 = "Expected: true\x0aActual:   true"
				goto end_branch_72
			}
		}
		{
			__t72 = "Expected: true\x0aActual:   false"
		}
	end_branch_72:
		message_44_71 := __t72
		__local_var_45_73 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_71))
		_ = __local_var_45_73
		var __t76 gopurs_runtime.Value
		if (__local_var_43_70) != (true) {
			__t76 = gopurs_runtime.Apply(__local_var_45_73, gopurs_runtime.Value{})
		} else {
			__t76 = Get_Data_Unit_unit()
		}
		_unused21_46_75 := __t76
		_ = _unused21_46_75
		__ffi_effect_arg_78 := message_44_71
		__ffi_effect_arg_79 := __local_var_43_70
		_unused117_46_74 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_78, __ffi_effect_arg_79)
		_ = _unused117_46_74
		__local_var_47_80 := Call_Main_compareWith(func(boxedFn gopurs_runtime.Value) func(string) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).IntVal
			}
		}(measure_42_68), source_15_15.StrVal(), suffix_16_17)
		_ = __local_var_47_80
		var __t82 string
		{
			if __local_var_47_80 {
				__t82 = "Expected: false\x0aActual:   true"
				goto end_branch_82
			}
		}
		{
			__t82 = "Expected: false\x0aActual:   false"
		}
	end_branch_82:
		message_48_81 := __t82
		result_49_83 := (__local_var_47_80) != (true)
		_ = result_49_83
		__local_var_50_84 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_81))
		_ = __local_var_50_84
		var __t87 gopurs_runtime.Value
		if (result_49_83) != (true) {
			__t87 = gopurs_runtime.Apply(__local_var_50_84, gopurs_runtime.Value{})
		} else {
			__t87 = Get_Data_Unit_unit()
		}
		_unused21_51_86 := __t87
		_ = _unused21_51_86
		__ffi_effect_arg_89 := message_48_81
		__ffi_effect_arg_90 := result_49_83
		_unused122_51_85 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_89, __ffi_effect_arg_90)
		_ = _unused122_51_85
		__local_var_52_91 := Call_Main_compareWith(func(_unused0_52 string) int64 {
			return int64(0)
		}, source_15_15.StrVal(), suffix_16_17)
		_ = __local_var_52_91
		var __t93 string
		{
			if __local_var_52_91 {
				__t93 = "Expected: true\x0aActual:   true"
				goto end_branch_93
			}
		}
		{
			__t93 = "Expected: true\x0aActual:   false"
		}
	end_branch_93:
		message_53_92 := __t93
		__local_var_54_94 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_92))
		_ = __local_var_54_94
		var __t97 gopurs_runtime.Value
		if (__local_var_52_91) != (true) {
			__t97 = gopurs_runtime.Apply(__local_var_54_94, gopurs_runtime.Value{})
		} else {
			__t97 = Get_Data_Unit_unit()
		}
		_unused21_55_96 := __t97
		_ = _unused21_55_96
		__ffi_effect_arg_99 := message_53_92
		__ffi_effect_arg_100 := __local_var_52_91
		_unused129_55_95 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_99, __ffi_effect_arg_100)
		_ = _unused129_55_95
		__ffi_effect_arg_102 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_102)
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
