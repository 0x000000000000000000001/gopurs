package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_literalBottom gopurs_runtime.Value = gopurs_runtime.Int(int64(-2147483648))

func Get_Main_literalBottom() gopurs_runtime.Value {
	return cache_Main_literalBottom
}

var cache_Main_foldedNegate gopurs_runtime.Value = gopurs_runtime.Int(int64(-2147483648))

func Get_Main_foldedNegate() gopurs_runtime.Value {
	return cache_Main_foldedNegate
}

var cache_Main_foldedAdd gopurs_runtime.Value
var once_Main_foldedAdd sync.Once

func Get_Main_foldedAdd() gopurs_runtime.Value {
	once_Main_foldedAdd.Do(func() {
		cache_Main_foldedAdd = gopurs_runtime.Int(gopurs_runtime.IntAdd(int64(2147483647), int64(1)))
	})
	return cache_Main_foldedAdd
}

var cache_Main_foldedSubtract gopurs_runtime.Value
var once_Main_foldedSubtract sync.Once

func Get_Main_foldedSubtract() gopurs_runtime.Value {
	once_Main_foldedSubtract.Do(func() {
		cache_Main_foldedSubtract = gopurs_runtime.Int(gopurs_runtime.IntSub(int64(-2147483648), int64(1)))
	})
	return cache_Main_foldedSubtract
}

var cache_Main_foldedMultiply gopurs_runtime.Value
var once_Main_foldedMultiply sync.Once

func Get_Main_foldedMultiply() gopurs_runtime.Value {
	once_Main_foldedMultiply.Do(func() {
		cache_Main_foldedMultiply = gopurs_runtime.Int(gopurs_runtime.IntMul(int64(2147483647), int64(2147483647)))
	})
	return cache_Main_foldedMultiply
}

var cache_Main_foldedShift gopurs_runtime.Value = gopurs_runtime.Int(int64(1))

func Get_Main_foldedShift() gopurs_runtime.Value {
	return cache_Main_foldedShift
}

//go:noinline
func Get_Main_check1() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(label_0_box gopurs_runtime.Value, op_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value, expected_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check1(label_0_box.StrVal(), func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(op_1_box), value_2_box.IntVal, expected_3_box.IntVal)
	})
}

func Get_Main_check2() gopurs_runtime.Value {
	return gopurs_runtime.Func5(func(label_0_box gopurs_runtime.Value, op_1_box gopurs_runtime.Value, left_2_box gopurs_runtime.Value, right_3_box gopurs_runtime.Value, expected_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check2(label_0_box.StrVal(), op_1_box, left_2_box.IntVal, right_3_box.IntVal, expected_4_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("2136: negating bottom does not exceed top", 41), gopurs_runtime.Bool(((gopurs_runtime.IntNegate(Get_Data_Bounded_bottomInt().IntVal)) > (Get_Data_Bounded_topInt().IntVal)) != (true)))
		_unused9_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused9_1_1
		_unused15_2_2 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("folded negation wraps", 21), gopurs_runtime.Bool((int64(-2147483648)) == (Get_Data_Bounded_bottomInt().IntVal)), gopurs_runtime.Value{})
		_ = _unused15_2_2
		_unused21_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("folded addition wraps", 21), gopurs_runtime.Bool((Get_Main_foldedAdd().IntVal) == (Get_Data_Bounded_bottomInt().IntVal)), gopurs_runtime.Value{})
		_ = _unused21_3_3
		_unused27_4_4 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("folded subtraction wraps", 24), gopurs_runtime.Bool((Get_Main_foldedSubtract().IntVal) == (Get_Data_Bounded_topInt().IntVal)), gopurs_runtime.Value{})
		_ = _unused27_4_4
		_unused32_5_5 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("multiplication follows the JS Number then Int conversion", 56), gopurs_runtime.Bool((Get_Main_foldedMultiply().IntVal) == (int64(0))), gopurs_runtime.Value{})
		_ = _unused32_5_5
		_unused37_6_6 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("folded shift masks the count", 28), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused37_6_6
		ref_7_8 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal))
		refRd_st_10 := gopurs_runtime.AsEffectRef(ref_7_8)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		a_8_9 := refRd_val_10
		_unused44_7_7 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime negation of bottom", 26), gopurs_runtime.Bool((gopurs_runtime.IntNegate(a_8_9.IntVal)) == (Get_Data_Bounded_bottomInt().IntVal)), gopurs_runtime.Value{})
		_ = _unused44_7_7
		ref_8_12 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(Get_Data_Bounded_topInt().IntVal))
		refRd_st_14 := gopurs_runtime.AsEffectRef(ref_8_12)
		refRd_st_14.Mu.Lock()
		refRd_val_14 := refRd_st_14.Val
		refRd_st_14.Mu.Unlock()
		a_9_13 := refRd_val_14
		_unused50_8_11 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime negation of top", 23), gopurs_runtime.Bool((gopurs_runtime.IntNegate(a_9_13.IntVal)) == (int64(-2147483647))), gopurs_runtime.Value{})
		_ = _unused50_8_11
		_unused56_9_15 := gopurs_runtime.Apply(Call_Main_check1("runtime complement", func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(Get_Data_Int_Bits_complement()), Get_Data_Bounded_bottomInt().IntVal, Get_Data_Bounded_topInt().IntVal), gopurs_runtime.Value{})
		_ = _unused56_9_15
		_unused63_10_16 := gopurs_runtime.Apply(Call_Main_check2("runtime addition", Get_Data_Semiring_intAdd(), Get_Data_Bounded_topInt().IntVal, int64(1), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _unused63_10_16
		_unused70_11_17 := gopurs_runtime.Apply(Call_Main_check2("runtime subtraction", Get_Data_Ring_intSub(), Get_Data_Bounded_bottomInt().IntVal, int64(1), Get_Data_Bounded_topInt().IntVal), gopurs_runtime.Value{})
		_ = _unused70_11_17
		_unused76_12_18 := gopurs_runtime.Apply(Call_Main_check2("runtime multiplication", Get_Data_Semiring_intMul(), Get_Data_Bounded_topInt().IntVal, int64(2), int64(-2)), gopurs_runtime.Value{})
		_ = _unused76_12_18
		_unused83_13_19 := gopurs_runtime.Apply(Call_Main_check2("runtime multiplication with Number rounding", Get_Data_Semiring_intMul(), Get_Data_Bounded_topInt().IntVal, Get_Data_Bounded_topInt().IntVal, int64(0)), gopurs_runtime.Value{})
		_ = _unused83_13_19
		_unused88_14_20 := gopurs_runtime.Apply(Call_Main_check2("runtime shift overflow", Get_Data_Int_Bits_shl(), int64(1), int64(31), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _unused88_14_20
		_unused92_15_21 := gopurs_runtime.Apply(Call_Main_check2("runtime shift count 32", Get_Data_Int_Bits_shl(), int64(1), int64(32), int64(1)), gopurs_runtime.Value{})
		_ = _unused92_15_21
		_unused97_16_22 := gopurs_runtime.Apply(Call_Main_check2("runtime negative shift count", Get_Data_Int_Bits_shl(), int64(1), int64(-1), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _unused97_16_22
		_unused103_17_23 := gopurs_runtime.Apply(Call_Main_check2("runtime arithmetic shift", Get_Data_Int_Bits_shr(), Get_Data_Bounded_bottomInt().IntVal, int64(32), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _unused103_17_23
		_unused108_18_24 := gopurs_runtime.Apply(Call_Main_check2("runtime unsigned shift", Get_Data_Int_Bits_zshr(), Get_Data_Bounded_bottomInt().IntVal, int64(1), int64(1073741824)), gopurs_runtime.Value{})
		_ = _unused108_18_24
		_unused112_19_25 := gopurs_runtime.Apply(Call_Main_check2("runtime unsigned shift with count 0", Get_Data_Int_Bits_zshr(), int64(-8), int64(0), int64(-8)), gopurs_runtime.Value{})
		_ = _unused112_19_25
		_unused118_20_26 := gopurs_runtime.Apply(Call_Main_check2("runtime unsigned shift with count 32", Get_Data_Int_Bits_zshr(), Get_Data_Bounded_bottomInt().IntVal, int64(32), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _unused118_20_26
		_unused122_21_27 := gopurs_runtime.Apply(Call_Main_check2("runtime unsigned shift with count -32", Get_Data_Int_Bits_zshr(), int64(-8), int64(-32), int64(-8)), gopurs_runtime.Value{})
		_ = _unused122_21_27
		divLeftRef_22_28 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal))
		divRightRef_23_29 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-1)))
		refRd_st_31 := gopurs_runtime.AsEffectRef(divLeftRef_22_28)
		refRd_st_31.Mu.Lock()
		refRd_val_31 := refRd_st_31.Val
		refRd_st_31.Mu.Unlock()
		divLeft_24_30 := refRd_val_31
		refRd_st_33 := gopurs_runtime.AsEffectRef(divRightRef_23_29)
		refRd_st_33.Mu.Lock()
		refRd_val_33 := refRd_st_33.Val
		refRd_st_33.Mu.Unlock()
		divRight_25_32 := refRd_val_33
		_unused146_26_34 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime Euclidean division boundary", 35), gopurs_runtime.Bool((Data_Show_ShowIntImpl(gopurs_runtime.IntDiv(divLeft_24_30.IntVal, divRight_25_32.IntVal))) == ("2147483648")), gopurs_runtime.Value{})
		_ = _unused146_26_34
		_unused153_27_35 := gopurs_runtime.Apply(Call_Main_check2("runtime modulo boundary", Get_Data_EuclideanRing_intMod(), Get_Data_Bounded_bottomInt().IntVal, Get_Data_Bounded_topInt().IntVal, int64(2147483646)), gopurs_runtime.Value{})
		_ = _unused153_27_35
		__ffi_effect_arg_37 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_37)
	})
}

func Call_Main_check1(label_0 string, op_1 func(int64) int64, value_2 int64, expected_3 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		ref_5_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(value_2))
		refRd_st_2 := gopurs_runtime.AsEffectRef(ref_5_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		a_6_1 := refRd_val_2
		return gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(label_0), gopurs_runtime.Bool((op_1(a_6_1.IntVal)) == (expected_3)), gopurs_runtime.Value{})
	})
}

func Call_Main_check2(label_0 string, op_1 gopurs_runtime.Value, left_2 int64, right_3 int64, expected_4 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		leftRef_6_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(left_2))
		rightRef_7_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(right_3))
		refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_6_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		a_8_2 := refRd_val_3
		refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_7_1)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		b_9_4 := refRd_val_5
		return gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(label_0), gopurs_runtime.Bool((gopurs_runtime.Apply2(op_1, gopurs_runtime.Int(a_8_2.IntVal), gopurs_runtime.Int(b_9_4.IntVal)).IntVal) == (expected_4)), gopurs_runtime.Value{})
	})
}
