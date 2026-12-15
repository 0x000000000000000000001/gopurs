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
		__ffi_effect_arg_2 := message_0_0
		__ffi_effect_arg_3 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_2, __ffi_effect_arg_3)
		__ffi_effect_arg_5 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-8)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(-8)))
		__ffi_effect_arg_6 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_5, __ffi_effect_arg_6)
		__ffi_effect_arg_8 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-8)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(-8)))
		__ffi_effect_arg_9 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_8, __ffi_effect_arg_9)
		__ffi_effect_arg_11 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(2147483647)))
		__ffi_effect_arg_12 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_11, __ffi_effect_arg_12)
		__local_var_5_13 := gopurs_runtime.IntZshr(Get_Data_Bounded_bottomInt().IntVal, int64(1))
		result_6_14 := (__local_var_5_13) == (int64(1073741824))
		_ = result_6_14
		message_7_15 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1073741824)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_5_13))
		__local_var_8_16 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_15))
		_ = __local_var_8_16
		var __t19 gopurs_runtime.Value
		if (result_6_14) != (true) {
			__t19 = gopurs_runtime.Apply(__local_var_8_16, gopurs_runtime.Value{})
		} else {
			__t19 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_18 := __t19
		_ = _dollar___unused_9_18
		__ffi_effect_arg_21 := message_7_15
		__ffi_effect_arg_22 := result_6_14
		_dollar___unused_9_17 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_21, __ffi_effect_arg_22)
		_ = _dollar___unused_9_17
		__ffi_effect_arg_24 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483644)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(2147483644)))
		__ffi_effect_arg_25 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_24, __ffi_effect_arg_25)
		__ffi_effect_arg_27 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(1)))
		__ffi_effect_arg_28 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_27, __ffi_effect_arg_28)
		__ffi_effect_arg_30 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(4)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(4)))
		__ffi_effect_arg_31 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_30, __ffi_effect_arg_31)
		__ffi_effect_arg_33 := "Expected: true\x0aActual:   true"
		__ffi_effect_arg_34 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_33, __ffi_effect_arg_34)
		negRef_14_35 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-8)))
		zeroRef_15_36 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		thirtyTwoRef_16_37 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(32)))
		negThirtyTwoRef_17_38 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-32)))
		refRd_st_40 := gopurs_runtime.AsEffectRef(negRef_14_35)
		refRd_st_40.Mu.Lock()
		refRd_val_40 := refRd_st_40.Val
		refRd_st_40.Mu.Unlock()
		neg_18_39 := refRd_val_40
		refRd_st_42 := gopurs_runtime.AsEffectRef(zeroRef_15_36)
		refRd_st_42.Mu.Lock()
		refRd_val_42 := refRd_st_42.Val
		refRd_st_42.Mu.Unlock()
		zero_19_41 := refRd_val_42
		_ = zero_19_41
		refRd_st_44 := gopurs_runtime.AsEffectRef(thirtyTwoRef_16_37)
		refRd_st_44.Mu.Lock()
		refRd_val_44 := refRd_st_44.Val
		refRd_st_44.Mu.Unlock()
		thirtyTwo_20_43 := refRd_val_44
		_ = thirtyTwo_20_43
		refRd_st_46 := gopurs_runtime.AsEffectRef(negThirtyTwoRef_17_38)
		refRd_st_46.Mu.Lock()
		refRd_val_46 := refRd_st_46.Val
		refRd_st_46.Mu.Unlock()
		negThirtyTwo_21_45 := refRd_val_46
		_ = negThirtyTwo_21_45
		__local_var_22_47 := (gopurs_runtime.IntZshr(neg_18_39.IntVal, int64(0))) == (int64(-8))
		_ = __local_var_22_47
		var __t49 string
		{
			if __local_var_22_47 {
				__t49 = "Expected: true\x0aActual:   true"
				goto end_branch_49
			}
		}
		{
			__t49 = "Expected: true\x0aActual:   false"
		}
	end_branch_49:
		message_23_48 := __t49
		__local_var_24_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_48))
		_ = __local_var_24_50
		var __t53 gopurs_runtime.Value
		if (__local_var_22_47) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_24_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_dollar___unused_25_52 := __t53
		_ = _dollar___unused_25_52
		__ffi_effect_arg_55 := message_23_48
		__ffi_effect_arg_56 := __local_var_22_47
		_dollar___unused_25_51 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		_ = _dollar___unused_25_51
		__local_var_26_57 := (gopurs_runtime.IntZshr(neg_18_39.IntVal, zero_19_41.IntVal)) == (int64(-8))
		_ = __local_var_26_57
		var __t59 string
		{
			if __local_var_26_57 {
				__t59 = "Expected: true\x0aActual:   true"
				goto end_branch_59
			}
		}
		{
			__t59 = "Expected: true\x0aActual:   false"
		}
	end_branch_59:
		message_27_58 := __t59
		__local_var_28_60 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_58))
		_ = __local_var_28_60
		var __t63 gopurs_runtime.Value
		if (__local_var_26_57) != (true) {
			__t63 = gopurs_runtime.Apply(__local_var_28_60, gopurs_runtime.Value{})
		} else {
			__t63 = Get_Data_Unit_unit()
		}
		_dollar___unused_29_62 := __t63
		_ = _dollar___unused_29_62
		__ffi_effect_arg_65 := message_27_58
		__ffi_effect_arg_66 := __local_var_26_57
		_dollar___unused_29_61 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_65, __ffi_effect_arg_66)
		_ = _dollar___unused_29_61
		__local_var_30_67 := (gopurs_runtime.IntZshr(neg_18_39.IntVal, thirtyTwo_20_43.IntVal)) == (int64(-8))
		_ = __local_var_30_67
		var __t69 string
		{
			if __local_var_30_67 {
				__t69 = "Expected: true\x0aActual:   true"
				goto end_branch_69
			}
		}
		{
			__t69 = "Expected: true\x0aActual:   false"
		}
	end_branch_69:
		message_31_68 := __t69
		__local_var_32_70 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_68))
		_ = __local_var_32_70
		var __t73 gopurs_runtime.Value
		if (__local_var_30_67) != (true) {
			__t73 = gopurs_runtime.Apply(__local_var_32_70, gopurs_runtime.Value{})
		} else {
			__t73 = Get_Data_Unit_unit()
		}
		_dollar___unused_33_72 := __t73
		_ = _dollar___unused_33_72
		__ffi_effect_arg_75 := message_31_68
		__ffi_effect_arg_76 := __local_var_30_67
		_dollar___unused_33_71 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_75, __ffi_effect_arg_76)
		_ = _dollar___unused_33_71
		__local_var_34_77 := (gopurs_runtime.IntZshr(neg_18_39.IntVal, negThirtyTwo_21_45.IntVal)) == (int64(-8))
		_ = __local_var_34_77
		var __t79 string
		{
			if __local_var_34_77 {
				__t79 = "Expected: true\x0aActual:   true"
				goto end_branch_79
			}
		}
		{
			__t79 = "Expected: true\x0aActual:   false"
		}
	end_branch_79:
		message_35_78 := __t79
		__local_var_36_80 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_78))
		_ = __local_var_36_80
		var __t83 gopurs_runtime.Value
		if (__local_var_34_77) != (true) {
			__t83 = gopurs_runtime.Apply(__local_var_36_80, gopurs_runtime.Value{})
		} else {
			__t83 = Get_Data_Unit_unit()
		}
		_dollar___unused_37_82 := __t83
		_ = _dollar___unused_37_82
		__ffi_effect_arg_85 := message_35_78
		__ffi_effect_arg_86 := __local_var_34_77
		_dollar___unused_37_81 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_85, __ffi_effect_arg_86)
		_ = _dollar___unused_37_81
		__ffi_effect_arg_88 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_88)
	})
}
