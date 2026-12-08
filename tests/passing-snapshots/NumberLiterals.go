package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	math "math"
	sync "sync"
)

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqStringImpl()
}

func Get_Main_show() gopurs_runtime.Value {
	return Get_Data_Show_showNumberImpl()
}

var cache_Main_pure gopurs_runtime.Value
var once_Main_pure sync.Once

func Get_Main_pure() gopurs_runtime.Value {
	once_Main_pure.Do(func() {
		cache_Main_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Main_pure
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

func Get_Main_show1() gopurs_runtime.Value {
	return Get_Data_Show_showStringImpl()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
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

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_negate(a_0_box.FloatVal()))
	})
}

func Get_Main_div() gopurs_runtime.Value {
	return Get_Data_EuclideanRing_numDiv()
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(str_0_box gopurs_runtime.Value, num_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(str_0_box.StrVal(), num_1_box.FloatVal())
	})
}

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(str_0_box gopurs_runtime.Value, num_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_test(str_0_box.StrVal(), num_1_box.FloatVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_test("0.17", 0.17)
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Main_test("0.25996181067141905", 0.25996181067141905), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Main_test("0.3572019862807257", 0.3572019862807257), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Call_Main_test("0.46817723004874223", 0.46817723004874223), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply(Call_Main_test("0.9640035681058178", 0.9640035681058178), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply(Call_Main_test("4.23808622486133", 4.23808622486133), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply(Call_Main_test("4.540362294799751", 4.540362294799751), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply(Call_Main_test("5.212384849884261", 5.212384849884261), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply(Call_Main_test("13.958257048123212", 13.958257048123212), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply(Call_Main_test("32.96176575630599", 32.96176575630599), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply(Call_Main_test("38.47735512322269", 38.47735512322269), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := gopurs_runtime.Apply(Call_Main_test("10000000000.0", 10000000000.0), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		_dollar___unused_13_13 := gopurs_runtime.Apply(Call_Main_test("10000000000.0", 10000000000.0), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		_dollar___unused_14_14 := gopurs_runtime.Apply(Call_Main_test("0.00001", 0.00001), gopurs_runtime.Value{})
		_ = _dollar___unused_14_14
		_dollar___unused_15_15 := gopurs_runtime.Apply(Call_Main_test("0.00001", 0.00001), gopurs_runtime.Value{})
		_ = _dollar___unused_15_15
		_dollar___unused_16_16 := gopurs_runtime.Apply(Call_Main_test("1.5339794352098402e-118", 1.5339794352098402e-118), gopurs_runtime.Value{})
		_ = _dollar___unused_16_16
		_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Main_test("2.108934760892056e-59", 2.108934760892056e-59), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		_dollar___unused_18_18 := gopurs_runtime.Apply(Call_Main_test("2.250634744599241e-19", 2.250634744599241e-19), gopurs_runtime.Value{})
		_ = _dollar___unused_18_18
		_dollar___unused_19_19 := gopurs_runtime.Apply(Call_Main_test("5.960464477539063e-8", 5.960464477539063e-8), gopurs_runtime.Value{})
		_ = _dollar___unused_19_19
		_dollar___unused_20_20 := gopurs_runtime.Apply(Call_Main_test("5e-324", 5e-324), gopurs_runtime.Value{})
		_ = _dollar___unused_20_20
		_dollar___unused_21_21 := gopurs_runtime.Apply(Call_Main_test("5e-324", 5e-324), gopurs_runtime.Value{})
		_ = _dollar___unused_21_21
		_dollar___unused_22_22 := gopurs_runtime.Apply(Call_Main_test("0.0", 0.0), gopurs_runtime.Value{})
		_ = _dollar___unused_22_22
		_dollar___unused_23_23 := gopurs_runtime.Apply(Call_Main_test("0.0", gopurs_runtime.NegativeZero()), gopurs_runtime.Value{})
		_ = _dollar___unused_23_23
		_dollar___unused_24_24 := gopurs_runtime.Apply(Call_Main_test("-5e-324", -5e-324), gopurs_runtime.Value{})
		_ = _dollar___unused_24_24
		_dollar___unused_25_25 := gopurs_runtime.Apply(Call_Main_test("1e-7", 1e-7), gopurs_runtime.Value{})
		_ = _dollar___unused_25_25
		_dollar___unused_26_26 := gopurs_runtime.Apply(Call_Main_test("-1e-7", -1e-7), gopurs_runtime.Value{})
		_ = _dollar___unused_26_26
		_dollar___unused_27_27 := gopurs_runtime.Apply(Call_Main_test("1e-8", 1e-8), gopurs_runtime.Value{})
		_ = _dollar___unused_27_27
		_dollar___unused_28_28 := gopurs_runtime.Apply(Call_Main_test("1e-9", 1e-9), gopurs_runtime.Value{})
		_ = _dollar___unused_28_28
		_dollar___unused_29_29 := gopurs_runtime.Apply(Call_Main_test("0.000001", 0.000001), gopurs_runtime.Value{})
		_ = _dollar___unused_29_29
		_dollar___unused_30_30 := gopurs_runtime.Apply(Call_Main_test("9.999999999999997e-7", 9.999999999999997e-7), gopurs_runtime.Value{})
		_ = _dollar___unused_30_30
		_dollar___unused_31_31 := gopurs_runtime.Apply(Call_Main_test("100000000000000000000.0", 100000000000000000000.0), gopurs_runtime.Value{})
		_ = _dollar___unused_31_31
		_dollar___unused_32_32 := gopurs_runtime.Apply(Call_Main_test("999999999999999900000.0", 999999999999999900000.0), gopurs_runtime.Value{})
		_ = _dollar___unused_32_32
		_dollar___unused_33_33 := gopurs_runtime.Apply(Call_Main_test("1e+21", 1e+21), gopurs_runtime.Value{})
		_ = _dollar___unused_33_33
		_dollar___unused_34_34 := gopurs_runtime.Apply(Call_Main_test("-1e+21", -1e+21), gopurs_runtime.Value{})
		_ = _dollar___unused_34_34
		_dollar___unused_35_35 := gopurs_runtime.Apply(Call_Main_test("9007199254740991.0", 9007199254740991.0), gopurs_runtime.Value{})
		_ = _dollar___unused_35_35
		_dollar___unused_36_36 := gopurs_runtime.Apply(Call_Main_test("1000000000000000100.0", 1000000000000000100.0), gopurs_runtime.Value{})
		_ = _dollar___unused_36_36
		_dollar___unused_37_37 := gopurs_runtime.Apply(Call_Main_test("2.2250738585072014e-308", 2.2250738585072014e-308), gopurs_runtime.Value{})
		_ = _dollar___unused_37_37
		_dollar___unused_38_38 := gopurs_runtime.Apply(Call_Main_test("1.7976931348623157e+308", 1.7976931348623157e+308), gopurs_runtime.Value{})
		_ = _dollar___unused_38_38
		_dollar___unused_39_39 := gopurs_runtime.Apply(Call_Main_test("Infinity", math.Inf(1)), gopurs_runtime.Value{})
		_ = _dollar___unused_39_39
		_dollar___unused_40_40 := gopurs_runtime.Apply(Call_Main_test("-Infinity", math.Inf(-1)), gopurs_runtime.Value{})
		_ = _dollar___unused_40_40
		_dollar___unused_41_41 := gopurs_runtime.Apply(Call_Main_test("NaN", math.NaN()), gopurs_runtime.Value{})
		_ = _dollar___unused_41_41
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_negate(a_0 float64) float64 {
	return -(a_0)
}

func Call_Main_check(str_0 string, num_1 float64) gopurs_runtime.Value {
	{
		if (Data_Show_ShowNumberImpl(num_1)) == (str_0) {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
	}
	{
		return gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(str_0), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(num_1))), ".")), gopurs_runtime.Bool(false))
	}
}

func Call_Main_test(str_0 string, num_1 float64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := Call_Main_check(str_0, num_1)
		_dollar___unused_3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
		_ = _dollar___unused_3_1
		ref_4_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(num_1))
		refRd_st_4 := gopurs_runtime.AsEffectRef(ref_4_2)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		dynamic_5_3 := refRd_val_4
		return gopurs_runtime.Apply(Call_Main_check(str_0, dynamic_5_3.FloatVal()), gopurs_runtime.Value{})
	})
}
