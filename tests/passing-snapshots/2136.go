package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_intSub()
}

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate(a_0_box.IntVal))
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

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

var cache_Main_bottom gopurs_runtime.Value
var once_Main_bottom sync.Once

func Get_Main_bottom() gopurs_runtime.Value {
	once_Main_bottom.Do(func() {
		cache_Main_bottom = gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal)
	})
	return cache_Main_bottom
}

var cache_Main_top gopurs_runtime.Value
var once_Main_top sync.Once

func Get_Main_top() gopurs_runtime.Value {
	once_Main_top.Do(func() {
		cache_Main_top = gopurs_runtime.Int(Get_Data_Bounded_topInt().IntVal)
	})
	return cache_Main_top
}

func Get_Main_negate1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__local_var_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate1(__local_var_0_box.IntVal))
	})
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_sub1() gopurs_runtime.Value {
	return Get_Data_Ring_intSub()
}

func Get_Main_mul() gopurs_runtime.Value {
	return Get_Data_Semiring_intMul()
}

func Get_Main_eq1() gopurs_runtime.Value {
	return Get_Data_Eq_eqStringImpl()
}

func Get_Main_show() gopurs_runtime.Value {
	return Get_Data_Show_showIntImpl()
}

func Get_Main_div() gopurs_runtime.Value {
	return Get_Data_EuclideanRing_intDiv()
}

func Get_Main_mod() gopurs_runtime.Value {
	return Get_Data_EuclideanRing_intMod()
}

var cache_Main_literalBottom gopurs_runtime.Value = gopurs_runtime.Int(int64(-2147483648))

func Get_Main_literalBottom() gopurs_runtime.Value {
	return cache_Main_literalBottom
}

var cache_Main_foldedSubtract gopurs_runtime.Value = gopurs_runtime.Int(int64(2147483647))

func Get_Main_foldedSubtract() gopurs_runtime.Value {
	return cache_Main_foldedSubtract
}

var cache_Main_foldedShift gopurs_runtime.Value = gopurs_runtime.Int(int64(1))

func Get_Main_foldedShift() gopurs_runtime.Value {
	return cache_Main_foldedShift
}

var cache_Main_foldedNegate gopurs_runtime.Value = gopurs_runtime.Int(int64(-2147483648))

func Get_Main_foldedNegate() gopurs_runtime.Value {
	return cache_Main_foldedNegate
}

var cache_Main_foldedMultiply gopurs_runtime.Value
var once_Main_foldedMultiply sync.Once

func Get_Main_foldedMultiply() gopurs_runtime.Value {
	once_Main_foldedMultiply.Do(func() {
		cache_Main_foldedMultiply = gopurs_runtime.Int(gopurs_runtime.IntMul(int64(2147483647), int64(2147483647)))
	})
	return cache_Main_foldedMultiply
}

var cache_Main_foldedAdd gopurs_runtime.Value = gopurs_runtime.Int(int64(-2147483648))

func Get_Main_foldedAdd() gopurs_runtime.Value {
	return cache_Main_foldedAdd
}

func Get_Main_check2() gopurs_runtime.Value {
	return gopurs_runtime.Func5(func(label_0_box gopurs_runtime.Value, op_1_box gopurs_runtime.Value, left_2_box gopurs_runtime.Value, right_3_box gopurs_runtime.Value, expected_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check2(label_0_box.StrVal(), op_1_box, left_2_box.IntVal, right_3_box.IntVal, expected_4_box.IntVal)
	})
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

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("2136: negating bottom does not exceed top", 41), gopurs_runtime.Bool(((gopurs_runtime.IntNegate(Get_Data_Bounded_bottomInt().IntVal)) > (Get_Data_Bounded_topInt().IntVal)) != (true)))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("folded negation wraps", 21), gopurs_runtime.Bool((int64(-2147483648)) == (Get_Data_Bounded_bottomInt().IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("folded addition wraps", 21), gopurs_runtime.Bool((Get_Main_foldedAdd().IntVal) == (Get_Data_Bounded_bottomInt().IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("folded subtraction wraps", 24), gopurs_runtime.Bool((Get_Main_foldedSubtract().IntVal) == (Get_Data_Bounded_topInt().IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("multiplication follows the JS Number then Int conversion", 56), gopurs_runtime.Bool((Get_Main_foldedMultiply().IntVal) == (int64(0))), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("folded shift masks the count", 28), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply(Call_Main_check1("runtime negation of bottom", func(__local_var_7 int64) int64 {
			return gopurs_runtime.IntNegate(__local_var_7)
		}, Get_Data_Bounded_bottomInt().IntVal, Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply(Call_Main_check1("runtime negation of top", func(__local_var_8 int64) int64 {
			return gopurs_runtime.IntNegate(__local_var_8)
		}, Get_Data_Bounded_topInt().IntVal, int64(-2147483647)), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply(Call_Main_check1("runtime complement", func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(Get_Data_Int_Bits_complement()), Get_Data_Bounded_bottomInt().IntVal, Get_Data_Bounded_topInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply(Call_Main_check2("runtime addition", Get_Data_Semiring_intAdd(), Get_Data_Bounded_topInt().IntVal, int64(1), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply(Call_Main_check2("runtime subtraction", Get_Data_Ring_intSub(), Get_Data_Bounded_bottomInt().IntVal, int64(1), Get_Data_Bounded_topInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := gopurs_runtime.Apply(Call_Main_check2("runtime multiplication", Get_Data_Semiring_intMul(), Get_Data_Bounded_topInt().IntVal, int64(2), int64(-2)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		_dollar___unused_13_13 := gopurs_runtime.Apply(Call_Main_check2("runtime multiplication with Number rounding", Get_Data_Semiring_intMul(), Get_Data_Bounded_topInt().IntVal, Get_Data_Bounded_topInt().IntVal, int64(0)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		_dollar___unused_14_14 := gopurs_runtime.Apply(Call_Main_check2("runtime shift overflow", Get_Data_Int_Bits_shl(), int64(1), int64(31), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_14_14
		_dollar___unused_15_15 := gopurs_runtime.Apply(Call_Main_check2("runtime shift count 32", Get_Data_Int_Bits_shl(), int64(1), int64(32), int64(1)), gopurs_runtime.Value{})
		_ = _dollar___unused_15_15
		_dollar___unused_16_16 := gopurs_runtime.Apply(Call_Main_check2("runtime negative shift count", Get_Data_Int_Bits_shl(), int64(1), int64(-1), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_16_16
		_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Main_check2("runtime arithmetic shift", Get_Data_Int_Bits_shr(), Get_Data_Bounded_bottomInt().IntVal, int64(32), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		_dollar___unused_18_18 := gopurs_runtime.Apply(Call_Main_check2("runtime unsigned shift", Get_Data_Int_Bits_zshr(), Get_Data_Bounded_bottomInt().IntVal, int64(1), int64(1073741824)), gopurs_runtime.Value{})
		_ = _dollar___unused_18_18
		_dollar___unused_19_19 := gopurs_runtime.Apply(Call_Main_check2("runtime unsigned shift with count 0", Get_Data_Int_Bits_zshr(), int64(-8), int64(0), int64(-8)), gopurs_runtime.Value{})
		_ = _dollar___unused_19_19
		_dollar___unused_20_20 := gopurs_runtime.Apply(Call_Main_check2("runtime unsigned shift with count 32", Get_Data_Int_Bits_zshr(), Get_Data_Bounded_bottomInt().IntVal, int64(32), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_20_20
		_dollar___unused_21_21 := gopurs_runtime.Apply(Call_Main_check2("runtime unsigned shift with count -32", Get_Data_Int_Bits_zshr(), int64(-8), int64(-32), int64(-8)), gopurs_runtime.Value{})
		_ = _dollar___unused_21_21
		divLeftRef_22_22 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal))
		divRightRef_23_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-1)))
		refRd_st_25 := gopurs_runtime.AsEffectRef(divLeftRef_22_22)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		divLeft_24_24 := refRd_val_25
		refRd_st_27 := gopurs_runtime.AsEffectRef(divRightRef_23_23)
		refRd_st_27.Mu.Lock()
		refRd_val_27 := refRd_st_27.Val
		refRd_st_27.Mu.Unlock()
		divRight_25_26 := refRd_val_27
		_dollar___unused_26_28 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("runtime Euclidean division boundary", 35), gopurs_runtime.Bool((Data_Show_ShowIntImpl(gopurs_runtime.IntDiv(divLeft_24_24.IntVal, divRight_25_26.IntVal))) == ("2147483648")), gopurs_runtime.Value{})
		_ = _dollar___unused_26_28
		_dollar___unused_27_29 := gopurs_runtime.Apply(Call_Main_check2("runtime modulo boundary", Get_Data_EuclideanRing_intMod(), Get_Data_Bounded_bottomInt().IntVal, Get_Data_Bounded_topInt().IntVal, int64(2147483646)), gopurs_runtime.Value{})
		_ = _dollar___unused_27_29
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_negate(a_0 int64) int64 {
	return gopurs_runtime.IntNegate(a_0)
}

func Call_Main_negate1(__local_var_0 int64) int64 {
	return gopurs_runtime.IntNegate(__local_var_0)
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
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(label_0), gopurs_runtime.Bool((gopurs_runtime.Apply2(op_1, gopurs_runtime.Int(a_8_2.IntVal), gopurs_runtime.Int(b_9_4.IntVal)).IntVal) == (expected_4)), gopurs_runtime.Value{})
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
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(label_0), gopurs_runtime.Bool((op_1(a_6_1.IntVal)) == (expected_3)), gopurs_runtime.Value{})
	})
}
