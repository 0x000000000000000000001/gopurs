package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_4293211781 = struct {
	P_left  string
	P_right string
}

func Get_Main_shorter() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(left_0_box gopurs_runtime.Value, right_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_shorter(left_0_box.StrVal(), right_1_box.StrVal()))
	})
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
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Main_check(false, "", "a"), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Main_check(true, "abc", "xyz"), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Call_Main_check(false, "abc", "ab"), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply(Call_Main_check(true, "é", "a"), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply(Call_Main_check(false, "é", "ab"), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply(Call_Main_check(true, "😀", "ab"), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply(Call_Main_check(false, "😀", "abcd"), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply(Call_Main_check(true, "é😀", "abc"), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply(Call_Main_check(true, "\xed\xa0\x80", "a"), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply(Call_Main_check(true, "\xed\xbf\xbf", "é"), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := gopurs_runtime.Apply(Call_Main_check(true, "𝌆", "ab"), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		_dollar___unused_13_13 := gopurs_runtime.Apply(Call_Main_check(false, "\xed\xa0\x80", "ab"), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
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
		_dollar___unused_18_19 := gopurs_runtime.Apply(Call_Main_check(true, suffix_16_17, suffix_16_17), gopurs_runtime.Value{})
		_ = _dollar___unused_18_19
		_dollar___unused_19_20 := gopurs_runtime.Apply(Call_Main_check(true, suffix_16_17, copied_17_18), gopurs_runtime.Value{})
		_ = _dollar___unused_19_20
		_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Main_check(false, source_15_15.StrVal(), suffix_16_17), gopurs_runtime.Value{})
		_ = _dollar___unused_20_21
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
		_dollar___unused_24_27 := __t28
		_ = _dollar___unused_24_27
		_dollar___unused_24_26 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_22_23), gopurs_runtime.Bool(__local_var_21_22), gopurs_runtime.Value{})
		_ = _dollar___unused_24_26
		__local_var_25_29 := Call_Main_shorter(source_15_15.StrVal(), suffix_16_17)
		result_26_30 := (__local_var_25_29) != (true)
		_ = result_26_30
		var __t32 string
		{
			if __local_var_25_29 {
				__t32 = "Expected: false\x0aActual:   true"
				goto end_branch_32
			}
		}
		{
			__t32 = "Expected: false\x0aActual:   false"
		}
	end_branch_32:
		message_27_31 := __t32
		__local_var_28_33 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_31))
		_ = __local_var_28_33
		var __t36 gopurs_runtime.Value
		if (result_26_30) != (true) {
			__t36 = gopurs_runtime.Apply(__local_var_28_33, gopurs_runtime.Value{})
		} else {
			__t36 = Get_Data_Unit_unit()
		}
		_dollar___unused_29_35 := __t36
		_ = _dollar___unused_29_35
		_dollar___unused_29_34 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_27_31), gopurs_runtime.Bool(result_26_30), gopurs_runtime.Value{})
		_ = _dollar___unused_29_34
		partialRef_30_37 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_sameLength(), gopurs_runtime.Str(suffix_16_17)))
		refRd_st_39 := gopurs_runtime.AsEffectRef(partialRef_30_37)
		refRd_st_39.Mu.Lock()
		refRd_val_39 := refRd_st_39.Val
		refRd_st_39.Mu.Unlock()
		partial_31_38 := refRd_val_39
		__local_var_32_40 := (gopurs_runtime.Apply(partial_31_38, gopurs_runtime.Str(copied_17_18)).IntVal) != (0)
		_ = __local_var_32_40
		var __t42 string
		{
			if __local_var_32_40 {
				__t42 = "Expected: true\x0aActual:   true"
				goto end_branch_42
			}
		}
		{
			__t42 = "Expected: true\x0aActual:   false"
		}
	end_branch_42:
		message_33_41 := __t42
		__local_var_34_43 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_41))
		_ = __local_var_34_43
		var __t46 gopurs_runtime.Value
		if (__local_var_32_40) != (true) {
			__t46 = gopurs_runtime.Apply(__local_var_34_43, gopurs_runtime.Value{})
		} else {
			__t46 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_45 := __t46
		_ = _dollar___unused_35_45
		_dollar___unused_35_44 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_33_41), gopurs_runtime.Bool(__local_var_32_40), gopurs_runtime.Value{})
		_ = _dollar___unused_35_44
		__local_var_36_47 := (gopurs_runtime.Apply(partial_31_38, gopurs_runtime.NormalizeStringValue(source_15_15)).IntVal) != (0)
		result_37_48 := (__local_var_36_47) != (true)
		_ = result_37_48
		var __t50 string
		{
			if __local_var_36_47 {
				__t50 = "Expected: false\x0aActual:   true"
				goto end_branch_50
			}
		}
		{
			__t50 = "Expected: false\x0aActual:   false"
		}
	end_branch_50:
		message_38_49 := __t50
		__local_var_39_51 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_49))
		_ = __local_var_39_51
		var __t54 gopurs_runtime.Value
		if (result_37_48) != (true) {
			__t54 = gopurs_runtime.Apply(__local_var_39_51, gopurs_runtime.Value{})
		} else {
			__t54 = Get_Data_Unit_unit()
		}
		_dollar___unused_40_53 := __t54
		_ = _dollar___unused_40_53
		_dollar___unused_40_52 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_38_49), gopurs_runtime.Bool(result_37_48), gopurs_runtime.Value{})
		_ = _dollar___unused_40_52
		measureRef_41_55 := gopurs_runtime.NewEffectRef(Get_Data_String_CodeUnits_length())
		refRd_st_57 := gopurs_runtime.AsEffectRef(measureRef_41_55)
		refRd_st_57.Mu.Lock()
		refRd_val_57 := refRd_st_57.Val
		refRd_st_57.Mu.Unlock()
		measure_42_56 := refRd_val_57
		__local_var_43_58 := Call_Main_compareWith(func(boxedFn gopurs_runtime.Value) func(string) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).IntVal
			}
		}(measure_42_56), suffix_16_17, copied_17_18)
		_ = __local_var_43_58
		var __t60 string
		{
			if __local_var_43_58 {
				__t60 = "Expected: true\x0aActual:   true"
				goto end_branch_60
			}
		}
		{
			__t60 = "Expected: true\x0aActual:   false"
		}
	end_branch_60:
		message_44_59 := __t60
		__local_var_45_61 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_59))
		_ = __local_var_45_61
		var __t64 gopurs_runtime.Value
		if (__local_var_43_58) != (true) {
			__t64 = gopurs_runtime.Apply(__local_var_45_61, gopurs_runtime.Value{})
		} else {
			__t64 = Get_Data_Unit_unit()
		}
		_dollar___unused_46_63 := __t64
		_ = _dollar___unused_46_63
		_dollar___unused_46_62 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_44_59), gopurs_runtime.Bool(__local_var_43_58), gopurs_runtime.Value{})
		_ = _dollar___unused_46_62
		__local_var_47_65 := Call_Main_compareWith(func(boxedFn gopurs_runtime.Value) func(string) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).IntVal
			}
		}(measure_42_56), source_15_15.StrVal(), suffix_16_17)
		result_48_66 := (__local_var_47_65) != (true)
		_ = result_48_66
		var __t68 string
		{
			if __local_var_47_65 {
				__t68 = "Expected: false\x0aActual:   true"
				goto end_branch_68
			}
		}
		{
			__t68 = "Expected: false\x0aActual:   false"
		}
	end_branch_68:
		message_49_67 := __t68
		__local_var_50_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_49_67))
		_ = __local_var_50_69
		var __t72 gopurs_runtime.Value
		if (result_48_66) != (true) {
			__t72 = gopurs_runtime.Apply(__local_var_50_69, gopurs_runtime.Value{})
		} else {
			__t72 = Get_Data_Unit_unit()
		}
		_dollar___unused_51_71 := __t72
		_ = _dollar___unused_51_71
		_dollar___unused_51_70 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_49_67), gopurs_runtime.Bool(result_48_66), gopurs_runtime.Value{})
		_ = _dollar___unused_51_70
		__local_var_52_73 := Call_Main_compareWith(func(v_52 string) int64 {
			return int64(0)
		}, source_15_15.StrVal(), suffix_16_17)
		_ = __local_var_52_73
		var __t75 string
		{
			if __local_var_52_73 {
				__t75 = "Expected: true\x0aActual:   true"
				goto end_branch_75
			}
		}
		{
			__t75 = "Expected: true\x0aActual:   false"
		}
	end_branch_75:
		message_53_74 := __t75
		__local_var_54_76 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_74))
		_ = __local_var_54_76
		var __t79 gopurs_runtime.Value
		if (__local_var_52_73) != (true) {
			__t79 = gopurs_runtime.Apply(__local_var_54_76, gopurs_runtime.Value{})
		} else {
			__t79 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_78 := __t79
		_ = _dollar___unused_55_78
		_dollar___unused_55_77 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_53_74), gopurs_runtime.Bool(__local_var_52_73), gopurs_runtime.Value{})
		_ = _dollar___unused_55_77
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_shorter(left_0 string, right_1 string) bool {
	return (gopurs_runtime.StringLengthCU(left_0)) < (gopurs_runtime.StringLengthCU(right_1))
}

func Call_Main_sameLength(left_0 string, right_1 string) bool {
	return gopurs_runtime.StringCodeUnitsLengthsEqual(gopurs_runtime.Str(left_0), gopurs_runtime.Str(right_1))
}

func Call_Main_differentLength(left_0 string, right_1 string) bool {
	return (gopurs_runtime.StringCodeUnitsLengthsEqual(gopurs_runtime.Str(left_0), gopurs_runtime.Str(right_1))) != (true)
}

func Call_Main_compareWith(measure_0 func(string) int64, left_1 string, right_2 string) bool {
	return (measure_0(left_1)) == (measure_0(right_2))
}

func Call_Main_check(expected_0 bool, left_1 string, right_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		reference_3_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_4293211781(GRec_Main_4293211781{left_1, right_2}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(reference_3_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		input_4_1 := refRd_val_2
		__local_var_5_3 := Call_Main_sameLength(gopurs_runtime.RecordGet(input_4_1, "left").StrVal(), gopurs_runtime.RecordGet(input_4_1, "right").StrVal())
		result_6_4 := (__local_var_5_3) == (expected_0)
		_ = result_6_4
		var __t6 string
		{
			if expected_0 {
				__t6 = "Expected: true"
				goto end_branch_6
			}
		}
		{
			__t6 = "Expected: false"
		}
	end_branch_6:
		var __t7 string
		{
			if __local_var_5_3 {
				__t7 = "\x0aActual:   true"
				goto end_branch_7
			}
		}
		{
			__t7 = "\x0aActual:   false"
		}
	end_branch_7:
		message_7_5 := gopurs_runtime.ConcatString(__t6, __t7)
		__local_var_8_8 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_5))
		_ = __local_var_8_8
		var __t11 gopurs_runtime.Value
		if (result_6_4) != (true) {
			__t11 = gopurs_runtime.Apply(__local_var_8_8, gopurs_runtime.Value{})
		} else {
			__t11 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_10 := __t11
		_ = _dollar___unused_9_10
		_dollar___unused_9_9 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_7_5), gopurs_runtime.Bool(result_6_4), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		__local_var_10_12 := (expected_0) != (true)
		__local_var_11_13 := Call_Main_differentLength(gopurs_runtime.RecordGet(input_4_1, "left").StrVal(), gopurs_runtime.RecordGet(input_4_1, "right").StrVal())
		result_12_14 := (__local_var_11_13) == (__local_var_10_12)
		_ = result_12_14
		var __t16 string
		{
			if __local_var_10_12 {
				__t16 = "Expected: true"
				goto end_branch_16
			}
		}
		{
			__t16 = "Expected: false"
		}
	end_branch_16:
		var __t17 string
		{
			if __local_var_11_13 {
				__t17 = "\x0aActual:   true"
				goto end_branch_17
			}
		}
		{
			__t17 = "\x0aActual:   false"
		}
	end_branch_17:
		message_13_15 := gopurs_runtime.ConcatString(__t16, __t17)
		__local_var_14_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_15))
		_ = __local_var_14_18
		var __t20 gopurs_runtime.Value
		if (result_12_14) != (true) {
			__t20 = gopurs_runtime.Apply(__local_var_14_18, gopurs_runtime.Value{})
		} else {
			__t20 = Get_Data_Unit_unit()
		}
		_dollar___unused_15_19 := __t20
		_ = _dollar___unused_15_19
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_13_15), gopurs_runtime.Bool(result_12_14), gopurs_runtime.Value{})
	})
}

func BoxRec_Main_4293211781(orig GRec_Main_4293211781) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_left), gopurs_runtime.Str(orig.P_right))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("left", "right")
