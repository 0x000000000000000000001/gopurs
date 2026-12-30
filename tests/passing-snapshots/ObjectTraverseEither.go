package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sort "sort"
	unsafe "unsafe"
)

func Get_Main_track() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(calls_0_box gopurs_runtime.Value, key_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_track(calls_0_box, key_1_box.StrVal(), value_2_box.IntVal))
	})
}

func Get_Main_run() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_run)
}

func Get_Main_partial() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(calls_0_box gopurs_runtime.Value, offset_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_partial(calls_0_box, offset_1_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		calls_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		input_2_1 := func() gopurs_runtime.Value {
			objFromArr_src_2 := []*Constructor_Data_Tuple_Tuple[string, int64]{(&Constructor_Data_Tuple_Tuple[string, int64]{1, "a", int64(3)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "b", int64(7)})}
			objFromArr_dst_2 := gopurs_runtime.NewObjectTable(len(objFromArr_src_2), true)
			for _, objFromArr_item_2 := range objFromArr_src_2 {
				objFromArr_dst_2.SetInt(objFromArr_item_2.V0, objFromArr_item_2.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_2)
		}()
		__local_var_3_3 := func() gopurs_runtime.Value {
			objFromArr_src_4 := []*Constructor_Data_Tuple_Tuple[string, int64]{(&Constructor_Data_Tuple_Tuple[string, int64]{1, "a", int64(6)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "b", int64(14)})}
			objFromArr_dst_4 := gopurs_runtime.NewObjectTable(len(objFromArr_src_4), true)
			for _, objFromArr_item_4 := range objFromArr_src_4 {
				objFromArr_dst_4.SetInt(objFromArr_item_4.V0, objFromArr_item_4.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_4)
		}()
		_ = __local_var_3_3
		__local_var_4_5 := gopurs_runtime.Apply(Call_Main_run(calls_1_0), input_2_1)
		_ = __local_var_4_5
		var __t7 string
		{
			if __local_var_4_5.Type == 9 && __local_var_4_5.IntVal == 3711209382 {
				__t7 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_5.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_7
			}
		}
		{
			if __local_var_4_5.Type == 9 && __local_var_4_5.IntVal == 2465973597 {
				__t7 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_5 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_5.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_5.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_5.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_7
			}
		}
		{
			__t7 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_7:
		message_5_6 := gopurs_runtime.ConcatString4("Expected: (Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_5.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_5.UnsafePtr).V1.IntVal)), ")"))
		}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), __local_var_3_3)).StrVal(), "))\x0aActual:   ", __t7)
		_ = message_5_6
		var __t9 bool
		{
			if __local_var_4_5.Type == 9 && __local_var_4_5.IntVal == 3711209382 {
				__t9 = false
				goto end_branch_9
			}
		}
		__t9 = Call_Main___gopurs_cold_branch_0(__local_var_3_3, __local_var_4_5)
	end_branch_9:
		result_6_8 := __t9
		_ = result_6_8
		__local_var_7_10 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_6))
		_ = __local_var_7_10
		var __t13 gopurs_runtime.Value
		if (result_6_8) != (true) {
			__t13 = gopurs_runtime.Apply(__local_var_7_10, gopurs_runtime.Value{})
		} else {
			__t13 = Get_Data_Unit_unit()
		}
		_unused21_8_12 := __t13
		_ = _unused21_8_12
		__ffi_effect_arg_15 := message_5_6
		__ffi_effect_arg_16 := result_6_8
		_unused26_8_11 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_15, __ffi_effect_arg_16)
		_ = _unused26_8_11
		refRd_st_18 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		actual_9_17 := refRd_val_18
		message_10_19 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{"a", "b"})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_9_17).StrVal())
		arrayEq_arg_21 := actual_9_17
		_ = arrayEq_arg_21
		arrayEq_arg_22 := []string{"a", "b"}
		_ = arrayEq_arg_22
		result_11_20 := func() bool {
			arrayEq_leftValue := arrayEq_arg_21
			arrayEq_rightValue := arrayEq_arg_22
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_11_20
		__local_var_12_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_19))
		_ = __local_var_12_23
		var __t26 gopurs_runtime.Value
		if (result_11_20) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_12_23, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_unused21_13_25 := __t26
		_ = _unused21_13_25
		__ffi_effect_arg_28 := message_10_19
		__ffi_effect_arg_29 := result_11_20
		_unused36_13_24 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _unused36_13_24
		refWr_st_31 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_31.Mu.Lock()
		refWr_st_31.Val = gopurs_runtime.StringArray([]string{})
		refWr_st_31.Mu.Unlock()
		__local_var_15_32 := gopurs_runtime.Apply(Call_Main_run(calls_1_0), func() gopurs_runtime.Value {
			objFromArr_src_33 := []*Constructor_Data_Tuple_Tuple[string, int64]{(&Constructor_Data_Tuple_Tuple[string, int64]{1, "a", int64(-1)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "b", int64(8)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "c", int64(-2)})}
			objFromArr_dst_33 := gopurs_runtime.NewObjectTable(len(objFromArr_src_33), true)
			for _, objFromArr_item_33 := range objFromArr_src_33 {
				objFromArr_dst_33.SetInt(objFromArr_item_33.V0, objFromArr_item_33.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_33)
		}())
		_ = __local_var_15_32
		var __t35 string
		{
			if __local_var_15_32.Type == 9 && __local_var_15_32.IntVal == 3711209382 {
				__t35 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_32.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_35
			}
		}
		{
			if __local_var_15_32.Type == 9 && __local_var_15_32.IntVal == 2465973597 {
				__t35 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_16 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_16.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_16.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_32.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_35
			}
		}
		{
			__t35 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_35:
		message_16_34 := gopurs_runtime.ConcatString4("Expected: (Left ", Data_Show_ShowStringImpl("a"), ")\x0aActual:   ", __t35)
		result_17_36 := (__local_var_15_32.Type == 9 && __local_var_15_32.IntVal == 3711209382) && (((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_32.UnsafePtr).V0.StrVal()) == ("a"))
		_ = result_17_36
		__local_var_18_37 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_34))
		_ = __local_var_18_37
		var __t40 gopurs_runtime.Value
		if (result_17_36) != (true) {
			__t40 = gopurs_runtime.Apply(__local_var_18_37, gopurs_runtime.Value{})
		} else {
			__t40 = Get_Data_Unit_unit()
		}
		_unused21_19_39 := __t40
		_ = _unused21_19_39
		__ffi_effect_arg_42 := message_16_34
		__ffi_effect_arg_43 := result_17_36
		_unused58_19_38 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_42, __ffi_effect_arg_43)
		_ = _unused58_19_38
		refRd_st_45 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_45.Mu.Lock()
		refRd_val_45 := refRd_st_45.Val
		refRd_st_45.Mu.Unlock()
		actual_20_44 := refRd_val_45
		message_21_46 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{"a", "b", "c"})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_20_44).StrVal())
		arrayEq_arg_48 := actual_20_44
		_ = arrayEq_arg_48
		arrayEq_arg_49 := []string{"a", "b", "c"}
		_ = arrayEq_arg_49
		result_22_47 := func() bool {
			arrayEq_leftValue := arrayEq_arg_48
			arrayEq_rightValue := arrayEq_arg_49
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_22_47
		__local_var_23_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_46))
		_ = __local_var_23_50
		var __t53 gopurs_runtime.Value
		if (result_22_47) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_23_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_unused21_24_52 := __t53
		_ = _unused21_24_52
		__ffi_effect_arg_55 := message_21_46
		__ffi_effect_arg_56 := result_22_47
		_unused68_24_51 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		_ = _unused68_24_51
		refWr_st_58 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_58.Mu.Lock()
		refWr_st_58.Val = gopurs_runtime.StringArray([]string{})
		refWr_st_58.Mu.Unlock()
		__local_var_26_59 := gopurs_runtime.Apply(Call_Main_run(calls_1_0), Get_Foreign_Object_empty())
		_ = __local_var_26_59
		var __t61 string
		{
			if __local_var_26_59.Type == 9 && __local_var_26_59.IntVal == 3711209382 {
				__t61 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_26_59.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_61
			}
		}
		{
			if __local_var_26_59.Type == 9 && __local_var_26_59.IntVal == 2465973597 {
				__t61 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_27 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_27.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_27.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_26_59.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_61
			}
		}
		{
			__t61 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_61:
		message_27_60 := gopurs_runtime.ConcatString4("Expected: (Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_27 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_27.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_27.UnsafePtr).V1.IntVal)), ")"))
		}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), Get_Foreign_Object_empty())).StrVal(), "))\x0aActual:   ", __t61)
		_ = message_27_60
		var __t63 bool
		{
			if __local_var_26_59.Type == 9 && __local_var_26_59.IntVal == 3711209382 {
				__t63 = false
				goto end_branch_63
			}
		}
		__t63 = Call_Main___gopurs_cold_branch_1(__local_var_26_59)
	end_branch_63:
		result_28_62 := __t63
		_ = result_28_62
		__local_var_29_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_60))
		_ = __local_var_29_64
		var __t67 gopurs_runtime.Value
		if (result_28_62) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_29_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_unused21_30_66 := __t67
		_ = _unused21_30_66
		__ffi_effect_arg_69 := message_27_60
		__ffi_effect_arg_70 := result_28_62
		_unused83_30_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _unused83_30_65
		refRd_st_72 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_72.Mu.Lock()
		refRd_val_72 := refRd_st_72.Val
		refRd_st_72.Mu.Unlock()
		actual_31_71 := refRd_val_72
		message_32_73 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_31_71).StrVal())
		arrayEq_arg_75 := actual_31_71
		_ = arrayEq_arg_75
		arrayEq_arg_76 := []string{}
		_ = arrayEq_arg_76
		result_33_74 := func() bool {
			arrayEq_leftValue := arrayEq_arg_75
			arrayEq_rightValue := arrayEq_arg_76
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_33_74
		__local_var_34_77 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_73))
		_ = __local_var_34_77
		var __t80 gopurs_runtime.Value
		if (result_33_74) != (true) {
			__t80 = gopurs_runtime.Apply(__local_var_34_77, gopurs_runtime.Value{})
		} else {
			__t80 = Get_Data_Unit_unit()
		}
		_unused21_35_79 := __t80
		_ = _unused21_35_79
		__ffi_effect_arg_82 := message_32_73
		__ffi_effect_arg_83 := result_33_74
		_unused93_35_78 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_82, __ffi_effect_arg_83)
		_ = _unused93_35_78
		held_36_84 := gopurs_runtime.NewEffectRef(Call_Main_partial(calls_1_0, int64(10)))
		_ = held_36_84
		refRd_st_86 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_86.Mu.Lock()
		refRd_val_86 := refRd_st_86.Val
		refRd_st_86.Mu.Unlock()
		actual_37_85 := refRd_val_86
		message_38_87 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{"capture"})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_37_85).StrVal())
		arrayEq_arg_89 := actual_37_85
		_ = arrayEq_arg_89
		arrayEq_arg_90 := []string{"capture"}
		_ = arrayEq_arg_90
		result_39_88 := func() bool {
			arrayEq_leftValue := arrayEq_arg_89
			arrayEq_rightValue := arrayEq_arg_90
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_39_88
		__local_var_40_91 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_87))
		_ = __local_var_40_91
		var __t94 gopurs_runtime.Value
		if (result_39_88) != (true) {
			__t94 = gopurs_runtime.Apply(__local_var_40_91, gopurs_runtime.Value{})
		} else {
			__t94 = Get_Data_Unit_unit()
		}
		_unused21_41_93 := __t94
		_ = _unused21_41_93
		__ffi_effect_arg_96 := message_38_87
		__ffi_effect_arg_97 := result_39_88
		_unused107_41_92 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_96, __ffi_effect_arg_97)
		_ = _unused107_41_92
		refRd_st_99 := gopurs_runtime.AsEffectRef(held_36_84)
		refRd_st_99.Mu.Lock()
		refRd_val_99 := refRd_st_99.Val
		refRd_st_99.Mu.Unlock()
		callback_42_98 := refRd_val_99
		__local_var_43_100 := Call_Foreign_Object_singleton__2569136781("a", int64(13))
		_ = __local_var_43_100
		__local_var_44_101 := gopurs_runtime.Apply(callback_42_98, Call_Foreign_Object_singleton__2569136781("a", int64(3)))
		_ = __local_var_44_101
		var __t103 string
		{
			if __local_var_44_101.Type == 9 && __local_var_44_101.IntVal == 3711209382 {
				__t103 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_44_101.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_103
			}
		}
		{
			if __local_var_44_101.Type == 9 && __local_var_44_101.IntVal == 2465973597 {
				__t103 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_45 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_45.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_45.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_44_101.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_103
			}
		}
		{
			__t103 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_103:
		message_45_102 := gopurs_runtime.ConcatString4("Expected: (Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_45 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_45.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_45.UnsafePtr).V1.IntVal)), ")"))
		}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), __local_var_43_100)).StrVal(), "))\x0aActual:   ", __t103)
		_ = message_45_102
		var __t105 bool
		{
			if __local_var_44_101.Type == 9 && __local_var_44_101.IntVal == 3711209382 {
				__t105 = false
				goto end_branch_105
			}
		}
		__t105 = Call_Main___gopurs_cold_branch_2(__local_var_43_100, __local_var_44_101)
	end_branch_105:
		result_46_104 := __t105
		_ = result_46_104
		__local_var_47_106 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_102))
		_ = __local_var_47_106
		var __t109 gopurs_runtime.Value
		if (result_46_104) != (true) {
			__t109 = gopurs_runtime.Apply(__local_var_47_106, gopurs_runtime.Value{})
		} else {
			__t109 = Get_Data_Unit_unit()
		}
		_unused21_48_108 := __t109
		_ = _unused21_48_108
		__ffi_effect_arg_111 := message_45_102
		__ffi_effect_arg_112 := result_46_104
		_unused120_48_107 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_111, __ffi_effect_arg_112)
		_ = _unused120_48_107
		__local_var_49_113 := Call_Foreign_Object_singleton__2569136781("a", int64(17))
		_ = __local_var_49_113
		__local_var_50_114 := gopurs_runtime.Apply(callback_42_98, Call_Foreign_Object_singleton__2569136781("a", int64(7)))
		_ = __local_var_50_114
		var __t116 string
		{
			if __local_var_50_114.Type == 9 && __local_var_50_114.IntVal == 3711209382 {
				__t116 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_50_114.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_116
			}
		}
		{
			if __local_var_50_114.Type == 9 && __local_var_50_114.IntVal == 2465973597 {
				__t116 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_51 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_51.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_51.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_50_114.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_116
			}
		}
		{
			__t116 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_116:
		message_51_115 := gopurs_runtime.ConcatString4("Expected: (Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_51 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_51.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_51.UnsafePtr).V1.IntVal)), ")"))
		}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), __local_var_49_113)).StrVal(), "))\x0aActual:   ", __t116)
		_ = message_51_115
		var __t118 bool
		{
			if __local_var_50_114.Type == 9 && __local_var_50_114.IntVal == 3711209382 {
				__t118 = false
				goto end_branch_118
			}
		}
		__t118 = Call_Main___gopurs_cold_branch_3(__local_var_49_113, __local_var_50_114)
	end_branch_118:
		result_52_117 := __t118
		_ = result_52_117
		__local_var_53_119 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_51_115))
		_ = __local_var_53_119
		var __t122 gopurs_runtime.Value
		if (result_52_117) != (true) {
			__t122 = gopurs_runtime.Apply(__local_var_53_119, gopurs_runtime.Value{})
		} else {
			__t122 = Get_Data_Unit_unit()
		}
		_unused21_54_121 := __t122
		_ = _unused21_54_121
		__ffi_effect_arg_124 := message_51_115
		__ffi_effect_arg_125 := result_52_117
		_unused129_54_120 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_124, __ffi_effect_arg_125)
		_ = _unused129_54_120
		refRd_st_127 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_127.Mu.Lock()
		refRd_val_127 := refRd_st_127.Val
		refRd_st_127.Mu.Unlock()
		actual_55_126 := refRd_val_127
		message_56_128 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{"capture"})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_55_126).StrVal())
		arrayEq_arg_130 := actual_55_126
		_ = arrayEq_arg_130
		arrayEq_arg_131 := []string{"capture"}
		_ = arrayEq_arg_131
		result_57_129 := func() bool {
			arrayEq_leftValue := arrayEq_arg_130
			arrayEq_rightValue := arrayEq_arg_131
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_57_129
		__local_var_58_132 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_56_128))
		_ = __local_var_58_132
		var __t135 gopurs_runtime.Value
		if (result_57_129) != (true) {
			__t135 = gopurs_runtime.Apply(__local_var_58_132, gopurs_runtime.Value{})
		} else {
			__t135 = Get_Data_Unit_unit()
		}
		_unused21_59_134 := __t135
		_ = _unused21_59_134
		__ffi_effect_arg_137 := message_56_128
		__ffi_effect_arg_138 := result_57_129
		_unused139_59_133 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_137, __ffi_effect_arg_138)
		_ = _unused139_59_133
		__local_var_60_139 := func(_m gopurs_runtime.Value, _k string) struct {
			V0 gopurs_runtime.Value
			V1 bool
		} { _v, _ok := gopurs_runtime.ObjectLookup(_m, _k); return struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{_v, _ok} }(input_2_1, "a")
		_ = __local_var_60_139
		var __t141 string
		if __local_var_60_139.V1 {
			__t141 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl(__local_var_60_139.V0.IntVal), ")")
		} else {
			__t141 = "Nothing"
		}
		message_61_140 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(3)), ")\x0aActual:   ", __t141)
		_ = message_61_140
		var __t143 bool
		{
			if !(__local_var_60_139.V1) {
				__t143 = false
				goto end_branch_143
			}
		}
		{
			__t143 = (__local_var_60_139.V1) && ((__local_var_60_139.V0.IntVal) == (int64(3)))
		}
	end_branch_143:
		result_62_142 := __t143
		_ = result_62_142
		__local_var_63_144 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_140))
		_ = __local_var_63_144
		var __t147 gopurs_runtime.Value
		if (result_62_142) != (true) {
			__t147 = gopurs_runtime.Apply(__local_var_63_144, gopurs_runtime.Value{})
		} else {
			__t147 = Get_Data_Unit_unit()
		}
		_unused21_64_146 := __t147
		_ = _unused21_64_146
		__ffi_effect_arg_149 := message_61_140
		__ffi_effect_arg_150 := result_62_142
		_unused146_64_145 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_149, __ffi_effect_arg_150)
		_ = _unused146_64_145
		__ffi_effect_arg_152 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_152)
	})
}

func Call_Main_track(calls_0 gopurs_runtime.Value, key_1 string, value_2 int64) int64 {
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		concatArr_arg_2 := refMod_cur_1
		concatArr_arg_3 := []string{key_1}
		refMod_st_1.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_4 := gopurs_runtime.BorrowStringArray(concatArr_arg_2)
			concatNat_r_4 := concatArr_arg_3
			if len(concatNat_l_4) == 0 {
				return concatNat_r_4
			}
			if len(concatNat_r_4) == 0 {
				return concatNat_l_4
			}
			concatNat_out_4 := make([]string, len(concatNat_l_4)+len(concatNat_r_4))
			copy(concatNat_out_4, concatNat_l_4)
			copy(concatNat_out_4[len(concatNat_l_4):], concatNat_r_4)
			return concatNat_out_4
		}())
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return gopurs_runtime.Int(value_2)
	})).IntVal
}

func Call_Main_run(calls_0 gopurs_runtime.Value) gopurs_runtime.Value {
	traverseObjectEither_arg_0 := gopurs_runtime.Value{Type: 9, IntVal: 2078610234, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Foreign_Object_traversableWithIndexObject()))}
	_ = traverseObjectEither_arg_0
	traverseObjectEither_arg_1 := Get_Data_Either_applicativeEither()
	_ = traverseObjectEither_arg_1
	traverseObjectEither_arg_4 := func(key_1 gopurs_runtime.Value, value_2 gopurs_runtime.Value) gopurs_runtime.Value {
		observed_3_2 := Call_Main_track(calls_0, key_1.StrVal(), value_2.IntVal)
		_ = observed_3_2
		{
			if (observed_3_2) < (int64(0)) {
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: key_1}))}
			}
		}
		{
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(gopurs_runtime.IntMulGuardedLeft(observed_3_2, int64(2), (int64(1))<<(52)))}))}
		}
	}
	_ = traverseObjectEither_arg_4
	return gopurs_runtime.Func(func(traverseObjectEither_input_5 gopurs_runtime.Value) gopurs_runtime.Value {
		traverseObjectEither_values_5 := gopurs_runtime.UnboxObject(traverseObjectEither_input_5)
		traverseObjectEither_keys_5 := make([]string, 0, len(traverseObjectEither_values_5))
		for traverseObjectEither_key_5 := range traverseObjectEither_values_5 {
			traverseObjectEither_keys_5 = append(traverseObjectEither_keys_5, traverseObjectEither_key_5)
		}
		sort.Strings(traverseObjectEither_keys_5)
		traverseObjectEither_output_5 := make(map[string]any, len(traverseObjectEither_values_5))
		traverseObjectEither_firstError_5 := gopurs_runtime.Value{}
		traverseObjectEither_failed_5 := false
		for _, traverseObjectEither_key_5 := range traverseObjectEither_keys_5 {
			traverseObjectEither_result_5 := traverseObjectEither_arg_4(gopurs_runtime.Str(traverseObjectEither_key_5), gopurs_runtime.Box((traverseObjectEither_values_5)[traverseObjectEither_key_5]))
			if traverseObjectEither_result_5.Type == 9 && traverseObjectEither_result_5.IntVal == 2465973597 {
				traverseObjectEither_output_5[traverseObjectEither_key_5] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseObjectEither_result_5.UnsafePtr).V0
			} else {
				if traverseObjectEither_result_5.Type == 9 && traverseObjectEither_result_5.IntVal == 3711209382 {
					if !(traverseObjectEither_failed_5) {
						traverseObjectEither_firstError_5 = traverseObjectEither_result_5
						traverseObjectEither_failed_5 = true
					}
				} else {
					panic("Failed pattern match")
				}
			}
		}
		if traverseObjectEither_failed_5 {
			return traverseObjectEither_firstError_5
		}
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Any(traverseObjectEither_output_5)}))}
	})
}

func Call_Main_partial(calls_0 gopurs_runtime.Value, offset_1 int64) gopurs_runtime.Value {
	captured_2_0 := Call_Main_track(calls_0, "capture", offset_1)
	traverseObjectEither_arg_1 := gopurs_runtime.Value{Type: 9, IntVal: 2078610234, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Foreign_Object_traversableWithIndexObject()))}
	_ = traverseObjectEither_arg_1
	traverseObjectEither_arg_2 := Get_Data_Either_applicativeEither()
	_ = traverseObjectEither_arg_2
	traverseObjectEither_arg_3 := func(_unused6_3 gopurs_runtime.Value, value_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(gopurs_runtime.IntAdd(value_4.IntVal, captured_2_0))}))}
	}
	_ = traverseObjectEither_arg_3
	return gopurs_runtime.Func(func(traverseObjectEither_input_4 gopurs_runtime.Value) gopurs_runtime.Value {
		traverseObjectEither_values_4 := gopurs_runtime.UnboxObject(traverseObjectEither_input_4)
		traverseObjectEither_keys_4 := make([]string, 0, len(traverseObjectEither_values_4))
		for traverseObjectEither_key_4 := range traverseObjectEither_values_4 {
			traverseObjectEither_keys_4 = append(traverseObjectEither_keys_4, traverseObjectEither_key_4)
		}
		sort.Strings(traverseObjectEither_keys_4)
		traverseObjectEither_output_4 := make(map[string]any, len(traverseObjectEither_values_4))
		traverseObjectEither_firstError_4 := gopurs_runtime.Value{}
		traverseObjectEither_failed_4 := false
		for _, traverseObjectEither_key_4 := range traverseObjectEither_keys_4 {
			traverseObjectEither_result_4 := traverseObjectEither_arg_3(gopurs_runtime.Str(traverseObjectEither_key_4), gopurs_runtime.Box((traverseObjectEither_values_4)[traverseObjectEither_key_4]))
			if traverseObjectEither_result_4.Type == 9 && traverseObjectEither_result_4.IntVal == 2465973597 {
				traverseObjectEither_output_4[traverseObjectEither_key_4] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseObjectEither_result_4.UnsafePtr).V0
			} else {
				if traverseObjectEither_result_4.Type == 9 && traverseObjectEither_result_4.IntVal == 3711209382 {
					if !(traverseObjectEither_failed_4) {
						traverseObjectEither_firstError_4 = traverseObjectEither_result_4
						traverseObjectEither_failed_4 = true
					}
				} else {
					panic("Failed pattern match")
				}
			}
		}
		if traverseObjectEither_failed_4 {
			return traverseObjectEither_firstError_4
		}
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Any(traverseObjectEither_output_4)}))}
	})
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) bool {
	var __t_and_1 bool = false
	if cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597 {
		__local_var_6_0 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0
		__t_and_1 = ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_7 gopurs_runtime.Value, v_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_9 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_8.IntVal) == (__local_var_9.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_7), cold_arg_0)
		}), __local_var_6_0).IntVal) != (0)) && ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_7 gopurs_runtime.Value, v_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_9 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_8.IntVal) == (__local_var_9.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_7), __local_var_6_0)
		}), cold_arg_0).IntVal) != (0))
	}
	return __t_and_1
}

//go:noinline
func Call_Main___gopurs_cold_branch_1(cold_arg_0 gopurs_runtime.Value) bool {
	var __t_and_1 bool = false
	if cold_arg_0.Type == 9 && cold_arg_0.IntVal == 2465973597 {
		__local_var_28_0 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0
		__t_and_1 = ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_29 gopurs_runtime.Value, v_30 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_31 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_30.IntVal) == (__local_var_31.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_29), Get_Foreign_Object_empty())
		}), __local_var_28_0).IntVal) != (0)) && ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_29 gopurs_runtime.Value, v_30 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_31 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_30.IntVal) == (__local_var_31.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_29), __local_var_28_0)
		}), Get_Foreign_Object_empty()).IntVal) != (0))
	}
	return __t_and_1
}

//go:noinline
func Call_Main___gopurs_cold_branch_2(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) bool {
	var __t_and_1 bool = false
	if cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597 {
		__local_var_46_0 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0
		__t_and_1 = ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_47 gopurs_runtime.Value, v_48 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_49 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_48.IntVal) == (__local_var_49.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_47), cold_arg_0)
		}), __local_var_46_0).IntVal) != (0)) && ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_47 gopurs_runtime.Value, v_48 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_49 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_48.IntVal) == (__local_var_49.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_47), __local_var_46_0)
		}), cold_arg_0).IntVal) != (0))
	}
	return __t_and_1
}

//go:noinline
func Call_Main___gopurs_cold_branch_3(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) bool {
	var __t_and_1 bool = false
	if cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597 {
		__local_var_52_0 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0
		__t_and_1 = ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_53 gopurs_runtime.Value, v_54 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_55 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_54.IntVal) == (__local_var_55.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_53), cold_arg_0)
		}), __local_var_52_0).IntVal) != (0)) && ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_53 gopurs_runtime.Value, v_54 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_55 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_54.IntVal) == (__local_var_55.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_53), __local_var_52_0)
		}), cold_arg_0).IntVal) != (0))
	}
	return __t_and_1
}

func Rebox_Main_1812164904_3467869399(in *Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_TraversableWithIndex_TraversableWithIndex[string, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_TraversableWithIndex_TraversableWithIndex[string, gopurs_runtime.Value])(unsafe.Pointer(in))
}
