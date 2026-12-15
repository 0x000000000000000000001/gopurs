package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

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

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__local_var_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate(__local_var_0_box.IntVal))
	})
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_intSub()
}

func Get_Main_mul() gopurs_runtime.Value {
	return Get_Data_Semiring_intMul()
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
		__ffi_effect_arg_1 := "2136: negating bottom does not exceed top"
		__ffi_effect_arg_2 := ((gopurs_runtime.IntNegate(Get_Data_Bounded_bottomInt().IntVal)) > (Get_Data_Bounded_topInt().IntVal)) != (true)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_2)
		__ffi_effect_arg_4 := "folded negation wraps"
		__ffi_effect_arg_5 := (int64(-2147483648)) == (Get_Data_Bounded_bottomInt().IntVal)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_4, __ffi_effect_arg_5)
		__ffi_effect_arg_7 := "folded addition wraps"
		__ffi_effect_arg_8 := (Get_Main_foldedAdd().IntVal) == (Get_Data_Bounded_bottomInt().IntVal)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_7, __ffi_effect_arg_8)
		__ffi_effect_arg_10 := "folded subtraction wraps"
		__ffi_effect_arg_11 := (Get_Main_foldedSubtract().IntVal) == (Get_Data_Bounded_topInt().IntVal)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_10, __ffi_effect_arg_11)
		__ffi_effect_arg_13 := "multiplication follows the JS Number then Int conversion"
		__ffi_effect_arg_14 := (Get_Main_foldedMultiply().IntVal) == (int64(0))
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_13, __ffi_effect_arg_14)
		__ffi_effect_arg_16 := "folded shift masks the count"
		__ffi_effect_arg_17 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		ref_7_19 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal))
		refRd_st_21 := gopurs_runtime.AsEffectRef(ref_7_19)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		a_8_20 := refRd_val_21
		__ffi_effect_arg_23 := "runtime negation of bottom"
		__ffi_effect_arg_24 := (gopurs_runtime.IntNegate(a_8_20.IntVal)) == (Get_Data_Bounded_bottomInt().IntVal)
		_dollar___unused_7_18 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_23, __ffi_effect_arg_24)
		_ = _dollar___unused_7_18
		ref_8_26 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(Get_Data_Bounded_topInt().IntVal))
		refRd_st_28 := gopurs_runtime.AsEffectRef(ref_8_26)
		refRd_st_28.Mu.Lock()
		refRd_val_28 := refRd_st_28.Val
		refRd_st_28.Mu.Unlock()
		a_9_27 := refRd_val_28
		__ffi_effect_arg_30 := "runtime negation of top"
		__ffi_effect_arg_31 := (gopurs_runtime.IntNegate(a_9_27.IntVal)) == (int64(-2147483647))
		_dollar___unused_8_25 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_30, __ffi_effect_arg_31)
		_ = _dollar___unused_8_25
		_dollar___unused_9_32 := gopurs_runtime.Apply(Call_Main_check1("runtime complement", func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(Get_Data_Int_Bits_complement()), Get_Data_Bounded_bottomInt().IntVal, Get_Data_Bounded_topInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_9_32
		_dollar___unused_10_33 := gopurs_runtime.Apply(Call_Main_check2("runtime addition", Get_Data_Semiring_intAdd(), Get_Data_Bounded_topInt().IntVal, int64(1), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_10_33
		_dollar___unused_11_34 := gopurs_runtime.Apply(Call_Main_check2("runtime subtraction", Get_Data_Ring_intSub(), Get_Data_Bounded_bottomInt().IntVal, int64(1), Get_Data_Bounded_topInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_11_34
		_dollar___unused_12_35 := gopurs_runtime.Apply(Call_Main_check2("runtime multiplication", Get_Data_Semiring_intMul(), Get_Data_Bounded_topInt().IntVal, int64(2), int64(-2)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_35
		_dollar___unused_13_36 := gopurs_runtime.Apply(Call_Main_check2("runtime multiplication with Number rounding", Get_Data_Semiring_intMul(), Get_Data_Bounded_topInt().IntVal, Get_Data_Bounded_topInt().IntVal, int64(0)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_36
		_dollar___unused_14_37 := gopurs_runtime.Apply(Call_Main_check2("runtime shift overflow", Get_Data_Int_Bits_shl(), int64(1), int64(31), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_14_37
		_dollar___unused_15_38 := gopurs_runtime.Apply(Call_Main_check2("runtime shift count 32", Get_Data_Int_Bits_shl(), int64(1), int64(32), int64(1)), gopurs_runtime.Value{})
		_ = _dollar___unused_15_38
		_dollar___unused_16_39 := gopurs_runtime.Apply(Call_Main_check2("runtime negative shift count", Get_Data_Int_Bits_shl(), int64(1), int64(-1), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_16_39
		_dollar___unused_17_40 := gopurs_runtime.Apply(Call_Main_check2("runtime arithmetic shift", Get_Data_Int_Bits_shr(), Get_Data_Bounded_bottomInt().IntVal, int64(32), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_17_40
		_dollar___unused_18_41 := gopurs_runtime.Apply(Call_Main_check2("runtime unsigned shift", Get_Data_Int_Bits_zshr(), Get_Data_Bounded_bottomInt().IntVal, int64(1), int64(1073741824)), gopurs_runtime.Value{})
		_ = _dollar___unused_18_41
		_dollar___unused_19_42 := gopurs_runtime.Apply(Call_Main_check2("runtime unsigned shift with count 0", Get_Data_Int_Bits_zshr(), int64(-8), int64(0), int64(-8)), gopurs_runtime.Value{})
		_ = _dollar___unused_19_42
		_dollar___unused_20_43 := gopurs_runtime.Apply(Call_Main_check2("runtime unsigned shift with count 32", Get_Data_Int_Bits_zshr(), Get_Data_Bounded_bottomInt().IntVal, int64(32), Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_20_43
		_dollar___unused_21_44 := gopurs_runtime.Apply(Call_Main_check2("runtime unsigned shift with count -32", Get_Data_Int_Bits_zshr(), int64(-8), int64(-32), int64(-8)), gopurs_runtime.Value{})
		_ = _dollar___unused_21_44
		divLeftRef_22_45 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal))
		divRightRef_23_46 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-1)))
		refRd_st_48 := gopurs_runtime.AsEffectRef(divLeftRef_22_45)
		refRd_st_48.Mu.Lock()
		refRd_val_48 := refRd_st_48.Val
		refRd_st_48.Mu.Unlock()
		divLeft_24_47 := refRd_val_48
		refRd_st_50 := gopurs_runtime.AsEffectRef(divRightRef_23_46)
		refRd_st_50.Mu.Lock()
		refRd_val_50 := refRd_st_50.Val
		refRd_st_50.Mu.Unlock()
		divRight_25_49 := refRd_val_50
		__ffi_effect_arg_52 := "runtime Euclidean division boundary"
		__ffi_effect_arg_53 := (Data_Show_ShowIntImpl(gopurs_runtime.IntDiv(divLeft_24_47.IntVal, divRight_25_49.IntVal))) == ("2147483648")
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_52, __ffi_effect_arg_53)
		_dollar___unused_27_54 := gopurs_runtime.Apply(Call_Main_check2("runtime modulo boundary", Get_Data_EuclideanRing_intMod(), Get_Data_Bounded_bottomInt().IntVal, Get_Data_Bounded_topInt().IntVal, int64(2147483646)), gopurs_runtime.Value{})
		_ = _dollar___unused_27_54
		__ffi_effect_arg_56 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_56)
	})
}

func Call_Main_negate(__local_var_0 int64) int64 {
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
		__ffi_effect_arg_7 := label_0
		__ffi_effect_arg_8 := (gopurs_runtime.Apply2(op_1, gopurs_runtime.Int(a_8_2.IntVal), gopurs_runtime.Int(b_9_4.IntVal)).IntVal) == (expected_4)
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_7, __ffi_effect_arg_8)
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
		__ffi_effect_arg_4 := label_0
		__ffi_effect_arg_5 := (op_1(a_6_1.IntVal)) == (expected_3)
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_4, __ffi_effect_arg_5)
	})
}
