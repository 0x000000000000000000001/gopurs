package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
}

type GRec_Main_4293211781 = struct {
	P_left  string
	P_right string
}

func Get_Main_lessThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThan(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

func Get_Main_notEq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_notEq(x_0_box.IntVal, y_1_box.IntVal))
	})
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

var cache_Main_bind1 gopurs_runtime.Value
var once_Main_bind1 sync.Once

func Get_Main_bind1() gopurs_runtime.Value {
	once_Main_bind1.Do(func() {
		cache_Main_bind1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind1
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2127306453()
}

func Get_Main_not() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolNot()
}

var cache_Main_bind2 gopurs_runtime.Value
var once_Main_bind2 sync.Once

func Get_Main_bind2() gopurs_runtime.Value {
	once_Main_bind2.Do(func() {
		cache_Main_bind2 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind2
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

var cache_Main_bind3 gopurs_runtime.Value
var once_Main_bind3 sync.Once

func Get_Main_bind3() gopurs_runtime.Value {
	once_Main_bind3.Do(func() {
		cache_Main_bind3 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind3
}

var cache_Main_bind4 gopurs_runtime.Value
var once_Main_bind4 sync.Once

func Get_Main_bind4() gopurs_runtime.Value {
	once_Main_bind4.Do(func() {
		cache_Main_bind4 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind4
}

var cache_Main_bind5 gopurs_runtime.Value
var once_Main_bind5 sync.Once

func Get_Main_bind5() gopurs_runtime.Value {
	once_Main_bind5.Do(func() {
		cache_Main_bind5 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind5
}

var cache_Main_bind6 gopurs_runtime.Value
var once_Main_bind6 sync.Once

func Get_Main_bind6() gopurs_runtime.Value {
	once_Main_bind6.Do(func() {
		cache_Main_bind6 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind6
}

var cache_Main_bind7 gopurs_runtime.Value
var once_Main_bind7 sync.Once

func Get_Main_bind7() gopurs_runtime.Value {
	once_Main_bind7.Do(func() {
		cache_Main_bind7 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind7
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
		_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{Call_Main_shorter(suffix_16_17, source_15_15.StrVal()), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_22
		_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{Call_Main_shorter(source_15_15.StrVal(), suffix_16_17), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_23
		partialRef_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_sameLength(), gopurs_runtime.Str(suffix_16_17)))
		refRd_st_26 := gopurs_runtime.AsEffectRef(partialRef_23_24)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		partial_24_25 := refRd_val_26
		_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(partial_24_25, gopurs_runtime.Str(copied_17_18)).IntVal) != (0), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_25_27
		_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(partial_24_25, gopurs_runtime.NormalizeStringValue(source_15_15)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_26_28
		measureRef_27_29 := gopurs_runtime.NewEffectRef(Get_Data_String_CodeUnits_length())
		refRd_st_31 := gopurs_runtime.AsEffectRef(measureRef_27_29)
		refRd_st_31.Mu.Lock()
		refRd_val_31 := refRd_st_31.Val
		refRd_st_31.Mu.Unlock()
		measure_28_30 := refRd_val_31
		_dollar___unused_29_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{Call_Main_compareWith(func(boxedFn gopurs_runtime.Value) func(string) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).IntVal
			}
		}(measure_28_30), suffix_16_17, copied_17_18), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_29_32
		_dollar___unused_30_33 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{Call_Main_compareWith(func(boxedFn gopurs_runtime.Value) func(string) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).IntVal
			}
		}(measure_28_30), source_15_15.StrVal(), suffix_16_17), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_30_33
		_dollar___unused_31_34 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{Call_Main_compareWith(func(v_31 string) int64 {
			return int64(0)
		}, source_15_15.StrVal(), suffix_16_17), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_31_34
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_lessThan(a1_0 int64, a2_1 int64) bool {
	return (a1_0) < (a2_1)
}

func Call_Main_notEq(x_0 int64, y_1 int64) bool {
	return ((x_0) == (y_1)) != (true)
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
		_dollar___unused_5_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{Call_Main_sameLength(gopurs_runtime.RecordGet(input_4_1, "left").StrVal(), gopurs_runtime.RecordGet(input_4_1, "right").StrVal()), expected_0}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_3
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{Call_Main_differentLength(gopurs_runtime.RecordGet(input_4_1, "left").StrVal(), gopurs_runtime.RecordGet(input_4_1, "right").StrVal()), (expected_0) != (true)}), gopurs_runtime.Value{})
	})
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func BoxRec_Main_4293211781(orig GRec_Main_4293211781) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_left), gopurs_runtime.Str(orig.P_right))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("left", "right")
