package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
}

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
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply(Call_Main_check(false, "", "a"), gopurs_runtime.Value{})
		_ = __local_var_2_2
		__local_var_3_3 := gopurs_runtime.Apply(Call_Main_check(true, "abc", "xyz"), gopurs_runtime.Value{})
		_ = __local_var_3_3
		__local_var_4_4 := gopurs_runtime.Apply(Call_Main_check(false, "abc", "ab"), gopurs_runtime.Value{})
		_ = __local_var_4_4
		__local_var_5_5 := gopurs_runtime.Apply(Call_Main_check(true, "é", "a"), gopurs_runtime.Value{})
		_ = __local_var_5_5
		__local_var_6_6 := gopurs_runtime.Apply(Call_Main_check(false, "é", "ab"), gopurs_runtime.Value{})
		_ = __local_var_6_6
		__local_var_7_7 := gopurs_runtime.Apply(Call_Main_check(true, "😀", "ab"), gopurs_runtime.Value{})
		_ = __local_var_7_7
		__local_var_8_8 := gopurs_runtime.Apply(Call_Main_check(false, "😀", "abcd"), gopurs_runtime.Value{})
		_ = __local_var_8_8
		__local_var_9_9 := gopurs_runtime.Apply(Call_Main_check(true, "é😀", "abc"), gopurs_runtime.Value{})
		_ = __local_var_9_9
		__local_var_10_10 := gopurs_runtime.Apply(Call_Main_check(true, "\xed\xa0\x80", "a"), gopurs_runtime.Value{})
		_ = __local_var_10_10
		__local_var_11_11 := gopurs_runtime.Apply(Call_Main_check(true, "\xed\xbf\xbf", "é"), gopurs_runtime.Value{})
		_ = __local_var_11_11
		__local_var_12_12 := gopurs_runtime.Apply(Call_Main_check(true, "𝌆", "ab"), gopurs_runtime.Value{})
		_ = __local_var_12_12
		__local_var_13_13 := gopurs_runtime.Apply(Call_Main_check(false, "\xed\xa0\x80", "ab"), gopurs_runtime.Value{})
		_ = __local_var_13_13
		__local_var_14_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(gopurs_runtime.ConcatString3("x", Data_String_CodeUnits_FromCharArray(gopurs_runtime.BorrowStringArray(gopurs_runtime.UncurriedApp2(Get_Data_Array_replicateImpl(), gopurs_runtime.Int(int64(4096)), gopurs_runtime.StrWithCodeUnits("é", 1)))), "😀")))
		refRd_st_16 := gopurs_runtime.AsEffectRef(__local_var_14_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		__local_var_15_15 := refRd_val_16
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
		}(int64(1), __local_var_15_15.StrVal())
		copied_17_18 := Data_String_CodeUnits_FromCharArray(Data_String_CodeUnits_ToCharArray(suffix_16_17))
		__local_var_18_19 := gopurs_runtime.Apply(Call_Main_check(true, suffix_16_17, suffix_16_17), gopurs_runtime.Value{})
		_ = __local_var_18_19
		__local_var_19_20 := gopurs_runtime.Apply(Call_Main_check(true, suffix_16_17, copied_17_18), gopurs_runtime.Value{})
		_ = __local_var_19_20
		__local_var_20_21 := gopurs_runtime.Apply(Call_Main_check(false, __local_var_15_15.StrVal(), suffix_16_17), gopurs_runtime.Value{})
		_ = __local_var_20_21
		__local_var_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{Call_Main_shorter(suffix_16_17, __local_var_15_15.StrVal()), true}), gopurs_runtime.Value{})
		_ = __local_var_21_22
		__local_var_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{Call_Main_shorter(__local_var_15_15.StrVal(), suffix_16_17), false}), gopurs_runtime.Value{})
		_ = __local_var_22_23
		__local_var_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_sameLength(), gopurs_runtime.Str(suffix_16_17)))
		refRd_st_26 := gopurs_runtime.AsEffectRef(__local_var_23_24)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		__local_var_24_25 := refRd_val_26
		__local_var_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.Str(copied_17_18)).IntVal) != (0), true}), gopurs_runtime.Value{})
		_ = __local_var_25_27
		__local_var_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.NormalizeStringValue(__local_var_15_15)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_26_28
		measureRef_27_29 := gopurs_runtime.NewEffectRef(Get_Data_String_CodeUnits_length())
		refRd_st_31 := gopurs_runtime.AsEffectRef(measureRef_27_29)
		refRd_st_31.Mu.Lock()
		refRd_val_31 := refRd_st_31.Val
		refRd_st_31.Mu.Unlock()
		__local_var_28_30 := refRd_val_31
		__local_var_29_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{Call_Main_compareWith(func(boxedFn gopurs_runtime.Value) func(string) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).IntVal
			}
		}(__local_var_28_30), suffix_16_17, copied_17_18), true}), gopurs_runtime.Value{})
		_ = __local_var_29_32
		__local_var_30_33 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{Call_Main_compareWith(func(boxedFn gopurs_runtime.Value) func(string) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).IntVal
			}
		}(__local_var_28_30), __local_var_15_15.StrVal(), suffix_16_17), false}), gopurs_runtime.Value{})
		_ = __local_var_30_33
		__local_var_31_34 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{Call_Main_compareWith(func(v_31 string) int64 {
			return int64(0)
		}, __local_var_15_15.StrVal(), suffix_16_17), true}), gopurs_runtime.Value{})
		_ = __local_var_31_34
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

//go:noinline
func Call_Main_check(expected_0 bool, left_1 string, right_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__callback_fn_1 := Get_Effect_Ref__new()
		__callback_arg_2 := GRec_Main_4293211781{left_1, right_2}
		__local_var_3_0 := func(__native_callback func(GRec_Main_4293211781) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_2)
			}
			return gopurs_runtime.Apply(__callback_fn_1, BoxRec_Main_4293211781(__callback_arg_2))
		}(gopurs_runtime.FunctionData[func(GRec_Main_4293211781) gopurs_runtime.Value](__callback_fn_1))
		__local_var_4_3 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		refRd_st_5 := gopurs_runtime.AsEffectRef(__local_var_4_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		__local_var_5_4 := refRd_val_5
		__local_var_6_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{Call_Main_sameLength(gopurs_runtime.RecordGet(__local_var_5_4, "left").StrVal(), gopurs_runtime.RecordGet(__local_var_5_4, "right").StrVal()), expected_0}), gopurs_runtime.Value{})
		_ = __local_var_6_6
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{Call_Main_differentLength(gopurs_runtime.RecordGet(__local_var_5_4, "left").StrVal(), gopurs_runtime.RecordGet(__local_var_5_4, "right").StrVal()), (expected_0) != (true)}), gopurs_runtime.Value{})
	})
}

func BoxRec_Main_4293211781(orig GRec_Main_4293211781) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_left), gopurs_runtime.Str(orig.P_right))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("left", "right")
