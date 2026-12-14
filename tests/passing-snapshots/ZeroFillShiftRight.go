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

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		message_0_0 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-8)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(-8)))
		_dollar___unused_1_1 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_0_0), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-8)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(-8)))), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-8)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(-8)))), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(2147483647)))), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		__local_var_5_5 := gopurs_runtime.IntZshr(Get_Data_Bounded_bottomInt().IntVal, int64(1))
		result_6_6 := (__local_var_5_5) == (int64(1073741824))
		_ = result_6_6
		message_7_7 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1073741824)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_5_5))
		__local_var_8_8 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_7))
		_ = __local_var_8_8
		var __t11 gopurs_runtime.Value
		if (result_6_6) != (true) {
			__t11 = gopurs_runtime.Apply(__local_var_8_8, gopurs_runtime.Value{})
		} else {
			__t11 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_10 := __t11
		_ = _dollar___unused_9_10
		_dollar___unused_9_9 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_7_7), gopurs_runtime.Bool(result_6_6), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_12 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483644)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(2147483644)))), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_10_12
		_dollar___unused_11_13 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(1)))), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_11_13
		_dollar___unused_12_14 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(4)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(4)))), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_12_14
		_dollar___unused_13_15 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("Expected: true\x0aActual:   true", 29), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_13_15
		negRef_14_16 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-8)))
		zeroRef_15_17 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		thirtyTwoRef_16_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(32)))
		negThirtyTwoRef_17_19 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-32)))
		refRd_st_21 := gopurs_runtime.AsEffectRef(negRef_14_16)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		neg_18_20 := refRd_val_21
		refRd_st_23 := gopurs_runtime.AsEffectRef(zeroRef_15_17)
		refRd_st_23.Mu.Lock()
		refRd_val_23 := refRd_st_23.Val
		refRd_st_23.Mu.Unlock()
		zero_19_22 := refRd_val_23
		_ = zero_19_22
		refRd_st_25 := gopurs_runtime.AsEffectRef(thirtyTwoRef_16_18)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		thirtyTwo_20_24 := refRd_val_25
		_ = thirtyTwo_20_24
		refRd_st_27 := gopurs_runtime.AsEffectRef(negThirtyTwoRef_17_19)
		refRd_st_27.Mu.Lock()
		refRd_val_27 := refRd_st_27.Val
		refRd_st_27.Mu.Unlock()
		negThirtyTwo_21_26 := refRd_val_27
		_ = negThirtyTwo_21_26
		__local_var_22_28 := (gopurs_runtime.IntZshr(neg_18_20.IntVal, int64(0))) == (int64(-8))
		_ = __local_var_22_28
		var __t30 string
		{
			if __local_var_22_28 {
				__t30 = "Expected: true\x0aActual:   true"
				goto end_branch_30
			}
		}
		{
			__t30 = "Expected: true\x0aActual:   false"
		}
	end_branch_30:
		message_23_29 := __t30
		__local_var_24_31 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_29))
		_ = __local_var_24_31
		var __t34 gopurs_runtime.Value
		if (__local_var_22_28) != (true) {
			__t34 = gopurs_runtime.Apply(__local_var_24_31, gopurs_runtime.Value{})
		} else {
			__t34 = Get_Data_Unit_unit()
		}
		_dollar___unused_25_33 := __t34
		_ = _dollar___unused_25_33
		_dollar___unused_25_32 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_23_29), gopurs_runtime.Bool(__local_var_22_28), gopurs_runtime.Value{})
		_ = _dollar___unused_25_32
		__local_var_26_35 := (gopurs_runtime.IntZshr(neg_18_20.IntVal, zero_19_22.IntVal)) == (int64(-8))
		_ = __local_var_26_35
		var __t37 string
		{
			if __local_var_26_35 {
				__t37 = "Expected: true\x0aActual:   true"
				goto end_branch_37
			}
		}
		{
			__t37 = "Expected: true\x0aActual:   false"
		}
	end_branch_37:
		message_27_36 := __t37
		__local_var_28_38 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_36))
		_ = __local_var_28_38
		var __t41 gopurs_runtime.Value
		if (__local_var_26_35) != (true) {
			__t41 = gopurs_runtime.Apply(__local_var_28_38, gopurs_runtime.Value{})
		} else {
			__t41 = Get_Data_Unit_unit()
		}
		_dollar___unused_29_40 := __t41
		_ = _dollar___unused_29_40
		_dollar___unused_29_39 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_27_36), gopurs_runtime.Bool(__local_var_26_35), gopurs_runtime.Value{})
		_ = _dollar___unused_29_39
		__local_var_30_42 := (gopurs_runtime.IntZshr(neg_18_20.IntVal, thirtyTwo_20_24.IntVal)) == (int64(-8))
		_ = __local_var_30_42
		var __t44 string
		{
			if __local_var_30_42 {
				__t44 = "Expected: true\x0aActual:   true"
				goto end_branch_44
			}
		}
		{
			__t44 = "Expected: true\x0aActual:   false"
		}
	end_branch_44:
		message_31_43 := __t44
		__local_var_32_45 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_43))
		_ = __local_var_32_45
		var __t48 gopurs_runtime.Value
		if (__local_var_30_42) != (true) {
			__t48 = gopurs_runtime.Apply(__local_var_32_45, gopurs_runtime.Value{})
		} else {
			__t48 = Get_Data_Unit_unit()
		}
		_dollar___unused_33_47 := __t48
		_ = _dollar___unused_33_47
		_dollar___unused_33_46 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_31_43), gopurs_runtime.Bool(__local_var_30_42), gopurs_runtime.Value{})
		_ = _dollar___unused_33_46
		__local_var_34_49 := (gopurs_runtime.IntZshr(neg_18_20.IntVal, negThirtyTwo_21_26.IntVal)) == (int64(-8))
		_ = __local_var_34_49
		var __t51 string
		{
			if __local_var_34_49 {
				__t51 = "Expected: true\x0aActual:   true"
				goto end_branch_51
			}
		}
		{
			__t51 = "Expected: true\x0aActual:   false"
		}
	end_branch_51:
		message_35_50 := __t51
		__local_var_36_52 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_50))
		_ = __local_var_36_52
		var __t55 gopurs_runtime.Value
		if (__local_var_34_49) != (true) {
			__t55 = gopurs_runtime.Apply(__local_var_36_52, gopurs_runtime.Value{})
		} else {
			__t55 = Get_Data_Unit_unit()
		}
		_dollar___unused_37_54 := __t55
		_ = _dollar___unused_37_54
		_dollar___unused_37_53 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_35_50), gopurs_runtime.Bool(__local_var_34_49), gopurs_runtime.Value{})
		_ = _dollar___unused_37_53
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}
