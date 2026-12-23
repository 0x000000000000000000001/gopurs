package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sort "sort"
	sync "sync"
	unsafe "unsafe"
)

func Call_Main__dollar_cse_8___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	if _dollar_x_0.Type == 9 && _dollar_y_1.Type == 9 && _dollar_x_0.IntVal == _dollar_y_1.IntVal && _dollar_x_0.UnsafePtr == _dollar_y_1.UnsafePtr {
		return true
	}
	{
		if _dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 930809136 && _dollar_x_0.UnsafePtr == nil {
			return (_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 930809136 && _dollar_y_1.UnsafePtr == nil)
		}
	}
	{
		return (_dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 930809136 && _dollar_x_0.UnsafePtr != nil) && ((_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 930809136 && _dollar_y_1.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.IntVal)))
	}
}

var cache_Main__dollar_cse_8 gopurs_runtime.Value
var once_Main__dollar_cse_8 sync.Once

func Get_Main__dollar_cse_8() gopurs_runtime.Value {
	once_Main__dollar_cse_8.Do(func() {
		cache_Main__dollar_cse_8 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_cse_8___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_cse_8
}

var cache_Main__dollar_cse_9 gopurs_runtime.Value
var once_Main__dollar_cse_9 sync.Once

func Get_Main__dollar_cse_9() gopurs_runtime.Value {
	once_Main__dollar_cse_9.Do(func() {
		cache_Main__dollar_cse_9 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 930809136 && _dollar_clause0_0.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_0.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 930809136 && _dollar_clause0_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main__dollar_cse_9
}

func Call_Main__dollar_dict_1___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	{
		if _dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 3711209382 {
			return (_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 3711209382) && (((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.StrVal()) == ((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.StrVal()))
		}
	}
	return Call_Main___gopurs_cold_branch_0(_dollar_x_0, _dollar_y_1)
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_dict_1___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_dict_1
}

var cache_Main__dollar_dict_3 gopurs_runtime.Value
var once_Main__dollar_dict_3 sync.Once

func Get_Main__dollar_dict_3() gopurs_runtime.Value {
	once_Main__dollar_dict_3.Do(func() {
		cache_Main__dollar_dict_3 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_clause0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 3711209382 {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_0.UnsafePtr).V0.StrVal()), ")"))
					goto end_branch_0
				}
			}
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 2465973597 {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_1 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_1.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_1.UnsafePtr).V1.IntVal)), ")"))
					}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_0.UnsafePtr).V0)).StrVal(), "))"))
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})}))}
	})
	return cache_Main__dollar_dict_3
}

var cache_Main__dollar_dict_4 gopurs_runtime.Value
var once_Main__dollar_dict_4 sync.Once

func Get_Main__dollar_dict_4() gopurs_runtime.Value {
	once_Main__dollar_dict_4.Do(func() {
		cache_Main__dollar_dict_4 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main__dollar_dict_4
}

var cache_Main__dollar_dict_5 gopurs_runtime.Value
var once_Main__dollar_dict_5 sync.Once

func Get_Main__dollar_dict_5() gopurs_runtime.Value {
	once_Main__dollar_dict_5.Do(func() {
		cache_Main__dollar_dict_5 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}
	})
	return cache_Main__dollar_dict_5
}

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
		__t9 = Call_Main___gopurs_cold_branch_1(__local_var_3_3, __local_var_4_5)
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
		refRd_st_19 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_19.Mu.Lock()
		refRd_val_19 := refRd_st_19.Val
		refRd_st_19.Mu.Unlock()
		actual_9_18 := refRd_val_19
		__local_var_10_20 := []string{"a", "b"}
		message_11_21 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_10_20)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_9_18).StrVal())
		arrayEq_arg_23 := actual_9_18
		_ = arrayEq_arg_23
		arrayEq_arg_24 := __local_var_10_20
		_ = arrayEq_arg_24
		result_12_22 := func() bool {
			arrayEq_leftValue := arrayEq_arg_23
			arrayEq_rightValue := arrayEq_arg_24
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_12_22
		__local_var_13_25 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_21))
		_ = __local_var_13_25
		var __t27 gopurs_runtime.Value
		if (result_12_22) != (true) {
			__t27 = gopurs_runtime.Apply(__local_var_13_25, gopurs_runtime.Value{})
		} else {
			__t27 = Get_Data_Unit_unit()
		}
		_unused21_14_26 := __t27
		_ = _unused21_14_26
		__ffi_effect_arg_29 := message_11_21
		__ffi_effect_arg_30 := result_12_22
		_unused36_9_17 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_29, __ffi_effect_arg_30)
		_ = _unused36_9_17
		refWr_st_32 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_32.Mu.Lock()
		refWr_st_32.Val = gopurs_runtime.StringArray([]string{})
		refWr_st_32.Mu.Unlock()
		__local_var_11_33 := gopurs_runtime.Apply(Call_Main_run(calls_1_0), func() gopurs_runtime.Value {
			objFromArr_src_34 := []*Constructor_Data_Tuple_Tuple[string, int64]{(&Constructor_Data_Tuple_Tuple[string, int64]{1, "a", int64(-1)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "b", int64(8)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "c", int64(-2)})}
			objFromArr_dst_34 := gopurs_runtime.NewObjectTable(len(objFromArr_src_34), true)
			for _, objFromArr_item_34 := range objFromArr_src_34 {
				objFromArr_dst_34.SetInt(objFromArr_item_34.V0, objFromArr_item_34.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_34)
		}())
		_ = __local_var_11_33
		var __t36 string
		{
			if __local_var_11_33.Type == 9 && __local_var_11_33.IntVal == 3711209382 {
				__t36 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_33.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_36
			}
		}
		{
			if __local_var_11_33.Type == 9 && __local_var_11_33.IntVal == 2465973597 {
				__t36 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_12 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_12.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_12.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_33.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_36
			}
		}
		{
			__t36 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_36:
		message_12_35 := gopurs_runtime.ConcatString4("Expected: (Left ", Data_Show_ShowStringImpl("a"), ")\x0aActual:   ", __t36)
		result_13_37 := (__local_var_11_33.Type == 9 && __local_var_11_33.IntVal == 3711209382) && (((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_33.UnsafePtr).V0.StrVal()) == ("a"))
		_ = result_13_37
		__local_var_14_38 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_35))
		_ = __local_var_14_38
		var __t41 gopurs_runtime.Value
		if (result_13_37) != (true) {
			__t41 = gopurs_runtime.Apply(__local_var_14_38, gopurs_runtime.Value{})
		} else {
			__t41 = Get_Data_Unit_unit()
		}
		_unused21_15_40 := __t41
		_ = _unused21_15_40
		__ffi_effect_arg_43 := message_12_35
		__ffi_effect_arg_44 := result_13_37
		_unused58_15_39 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_43, __ffi_effect_arg_44)
		_ = _unused58_15_39
		refRd_st_47 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_47.Mu.Lock()
		refRd_val_47 := refRd_st_47.Val
		refRd_st_47.Mu.Unlock()
		actual_16_46 := refRd_val_47
		__local_var_17_48 := []string{"a", "b", "c"}
		message_18_49 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_17_48)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_16_46).StrVal())
		arrayEq_arg_51 := actual_16_46
		_ = arrayEq_arg_51
		arrayEq_arg_52 := __local_var_17_48
		_ = arrayEq_arg_52
		result_19_50 := func() bool {
			arrayEq_leftValue := arrayEq_arg_51
			arrayEq_rightValue := arrayEq_arg_52
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_19_50
		__local_var_20_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_49))
		_ = __local_var_20_53
		var __t55 gopurs_runtime.Value
		if (result_19_50) != (true) {
			__t55 = gopurs_runtime.Apply(__local_var_20_53, gopurs_runtime.Value{})
		} else {
			__t55 = Get_Data_Unit_unit()
		}
		_unused21_21_54 := __t55
		_ = _unused21_21_54
		__ffi_effect_arg_57 := message_18_49
		__ffi_effect_arg_58 := result_19_50
		_unused68_16_45 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_57, __ffi_effect_arg_58)
		_ = _unused68_16_45
		refWr_st_60 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_60.Mu.Lock()
		refWr_st_60.Val = gopurs_runtime.StringArray([]string{})
		refWr_st_60.Mu.Unlock()
		__local_var_18_61 := gopurs_runtime.Apply(Call_Main_run(calls_1_0), Get_Foreign_Object_empty())
		_ = __local_var_18_61
		var __t63 string
		{
			if __local_var_18_61.Type == 9 && __local_var_18_61.IntVal == 3711209382 {
				__t63 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_61.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_63
			}
		}
		{
			if __local_var_18_61.Type == 9 && __local_var_18_61.IntVal == 2465973597 {
				__t63 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_19 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_19.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_19.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_61.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_63
			}
		}
		{
			__t63 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_63:
		message_19_62 := gopurs_runtime.ConcatString4("Expected: (Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_19 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_19.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_19.UnsafePtr).V1.IntVal)), ")"))
		}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), Get_Foreign_Object_empty())).StrVal(), "))\x0aActual:   ", __t63)
		_ = message_19_62
		var __t65 bool
		{
			if __local_var_18_61.Type == 9 && __local_var_18_61.IntVal == 3711209382 {
				__t65 = false
				goto end_branch_65
			}
		}
		__t65 = Call_Main___gopurs_cold_branch_2(__local_var_18_61)
	end_branch_65:
		result_20_64 := __t65
		_ = result_20_64
		__local_var_21_66 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_62))
		_ = __local_var_21_66
		var __t69 gopurs_runtime.Value
		if (result_20_64) != (true) {
			__t69 = gopurs_runtime.Apply(__local_var_21_66, gopurs_runtime.Value{})
		} else {
			__t69 = Get_Data_Unit_unit()
		}
		_unused21_22_68 := __t69
		_ = _unused21_22_68
		__ffi_effect_arg_71 := message_19_62
		__ffi_effect_arg_72 := result_20_64
		_unused83_22_67 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_71, __ffi_effect_arg_72)
		_ = _unused83_22_67
		refRd_st_75 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_75.Mu.Lock()
		refRd_val_75 := refRd_st_75.Val
		refRd_st_75.Mu.Unlock()
		actual_23_74 := refRd_val_75
		message_24_76 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_23_74).StrVal())
		arrayEq_arg_78 := actual_23_74
		_ = arrayEq_arg_78
		arrayEq_arg_79 := []string{}
		_ = arrayEq_arg_79
		result_25_77 := func() bool {
			arrayEq_leftValue := arrayEq_arg_78
			arrayEq_rightValue := arrayEq_arg_79
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_25_77
		__local_var_26_80 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_76))
		_ = __local_var_26_80
		var __t82 gopurs_runtime.Value
		if (result_25_77) != (true) {
			__t82 = gopurs_runtime.Apply(__local_var_26_80, gopurs_runtime.Value{})
		} else {
			__t82 = Get_Data_Unit_unit()
		}
		_unused21_27_81 := __t82
		_ = _unused21_27_81
		__ffi_effect_arg_84 := message_24_76
		__ffi_effect_arg_85 := result_25_77
		_unused93_23_73 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_84, __ffi_effect_arg_85)
		_ = _unused93_23_73
		held_24_86 := gopurs_runtime.NewEffectRef(Call_Main_partial(calls_1_0, int64(10)))
		_ = held_24_86
		refRd_st_89 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_89.Mu.Lock()
		refRd_val_89 := refRd_st_89.Val
		refRd_st_89.Mu.Unlock()
		actual_25_88 := refRd_val_89
		__local_var_26_90 := []string{"capture"}
		message_27_91 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_26_90)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_25_88).StrVal())
		arrayEq_arg_93 := actual_25_88
		_ = arrayEq_arg_93
		arrayEq_arg_94 := __local_var_26_90
		_ = arrayEq_arg_94
		result_28_92 := func() bool {
			arrayEq_leftValue := arrayEq_arg_93
			arrayEq_rightValue := arrayEq_arg_94
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_28_92
		__local_var_29_95 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_91))
		_ = __local_var_29_95
		var __t97 gopurs_runtime.Value
		if (result_28_92) != (true) {
			__t97 = gopurs_runtime.Apply(__local_var_29_95, gopurs_runtime.Value{})
		} else {
			__t97 = Get_Data_Unit_unit()
		}
		_unused21_30_96 := __t97
		_ = _unused21_30_96
		__ffi_effect_arg_99 := message_27_91
		__ffi_effect_arg_100 := result_28_92
		_unused107_25_87 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_99, __ffi_effect_arg_100)
		_ = _unused107_25_87
		refRd_st_102 := gopurs_runtime.AsEffectRef(held_24_86)
		refRd_st_102.Mu.Lock()
		refRd_val_102 := refRd_st_102.Val
		refRd_st_102.Mu.Unlock()
		callback_26_101 := refRd_val_102
		__local_var_27_103 := Call_Foreign_Object_singleton__2569136781("a", int64(13))
		_ = __local_var_27_103
		__local_var_28_104 := gopurs_runtime.Apply(callback_26_101, Call_Foreign_Object_singleton__2569136781("a", int64(3)))
		_ = __local_var_28_104
		var __t106 string
		{
			if __local_var_28_104.Type == 9 && __local_var_28_104.IntVal == 3711209382 {
				__t106 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_28_104.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_106
			}
		}
		{
			if __local_var_28_104.Type == 9 && __local_var_28_104.IntVal == 2465973597 {
				__t106 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_29 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_29.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_29.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_28_104.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_106
			}
		}
		{
			__t106 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_106:
		message_29_105 := gopurs_runtime.ConcatString4("Expected: (Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_29 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_29.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_29.UnsafePtr).V1.IntVal)), ")"))
		}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), __local_var_27_103)).StrVal(), "))\x0aActual:   ", __t106)
		_ = message_29_105
		var __t108 bool
		{
			if __local_var_28_104.Type == 9 && __local_var_28_104.IntVal == 3711209382 {
				__t108 = false
				goto end_branch_108
			}
		}
		__t108 = Call_Main___gopurs_cold_branch_3(__local_var_27_103, __local_var_28_104)
	end_branch_108:
		result_30_107 := __t108
		_ = result_30_107
		__local_var_31_109 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_105))
		_ = __local_var_31_109
		var __t112 gopurs_runtime.Value
		if (result_30_107) != (true) {
			__t112 = gopurs_runtime.Apply(__local_var_31_109, gopurs_runtime.Value{})
		} else {
			__t112 = Get_Data_Unit_unit()
		}
		_unused21_32_111 := __t112
		_ = _unused21_32_111
		__ffi_effect_arg_114 := message_29_105
		__ffi_effect_arg_115 := result_30_107
		_unused120_32_110 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
		_ = _unused120_32_110
		__local_var_33_116 := Call_Foreign_Object_singleton__2569136781("a", int64(17))
		_ = __local_var_33_116
		__local_var_34_117 := gopurs_runtime.Apply(callback_26_101, Call_Foreign_Object_singleton__2569136781("a", int64(7)))
		_ = __local_var_34_117
		var __t119 string
		{
			if __local_var_34_117.Type == 9 && __local_var_34_117.IntVal == 3711209382 {
				__t119 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_34_117.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_119
			}
		}
		{
			if __local_var_34_117.Type == 9 && __local_var_34_117.IntVal == 2465973597 {
				__t119 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_35 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_35.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_35.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_34_117.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_119
			}
		}
		{
			__t119 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_119:
		message_35_118 := gopurs_runtime.ConcatString4("Expected: (Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_arg0_35 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_35.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_35.UnsafePtr).V1.IntVal)), ")"))
		}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), __local_var_33_116)).StrVal(), "))\x0aActual:   ", __t119)
		_ = message_35_118
		var __t121 bool
		{
			if __local_var_34_117.Type == 9 && __local_var_34_117.IntVal == 3711209382 {
				__t121 = false
				goto end_branch_121
			}
		}
		__t121 = Call_Main___gopurs_cold_branch_4(__local_var_33_116, __local_var_34_117)
	end_branch_121:
		result_36_120 := __t121
		_ = result_36_120
		__local_var_37_122 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_118))
		_ = __local_var_37_122
		var __t125 gopurs_runtime.Value
		if (result_36_120) != (true) {
			__t125 = gopurs_runtime.Apply(__local_var_37_122, gopurs_runtime.Value{})
		} else {
			__t125 = Get_Data_Unit_unit()
		}
		_unused21_38_124 := __t125
		_ = _unused21_38_124
		__ffi_effect_arg_127 := message_35_118
		__ffi_effect_arg_128 := result_36_120
		_unused129_38_123 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_127, __ffi_effect_arg_128)
		_ = _unused129_38_123
		refRd_st_131 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_131.Mu.Lock()
		refRd_val_131 := refRd_st_131.Val
		refRd_st_131.Mu.Unlock()
		actual_39_130 := refRd_val_131
		__local_var_40_132 := []string{"capture"}
		message_41_133 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_40_132)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_39_130).StrVal())
		arrayEq_arg_135 := actual_39_130
		_ = arrayEq_arg_135
		arrayEq_arg_136 := __local_var_40_132
		_ = arrayEq_arg_136
		result_42_134 := func() bool {
			arrayEq_leftValue := arrayEq_arg_135
			arrayEq_rightValue := arrayEq_arg_136
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_42_134
		__local_var_43_137 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_133))
		_ = __local_var_43_137
		var __t139 gopurs_runtime.Value
		if (result_42_134) != (true) {
			__t139 = gopurs_runtime.Apply(__local_var_43_137, gopurs_runtime.Value{})
		} else {
			__t139 = Get_Data_Unit_unit()
		}
		_unused21_44_138 := __t139
		_ = _unused21_44_138
		__ffi_effect_arg_141 := message_41_133
		__ffi_effect_arg_142 := result_42_134
		_unused139_39_129 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_141, __ffi_effect_arg_142)
		_ = _unused139_39_129
		__local_var_40_143 := func(_m gopurs_runtime.Value, _k string) struct {
			V0 gopurs_runtime.Value
			V1 bool
		} { _v, _ok := gopurs_runtime.ObjectLookup(_m, _k); return struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{_v, _ok} }(input_2_1, "a")
		_ = __local_var_40_143
		var __t145 string
		if __local_var_40_143.V1 {
			__t145 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl(__local_var_40_143.V0.IntVal), ")")
		} else {
			__t145 = "Nothing"
		}
		message_41_144 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(3)), ")\x0aActual:   ", __t145)
		_ = message_41_144
		var __t147 bool
		{
			if !(__local_var_40_143.V1) {
				__t147 = false
				goto end_branch_147
			}
		}
		{
			__t147 = (__local_var_40_143.V1) && ((__local_var_40_143.V0.IntVal) == (int64(3)))
		}
	end_branch_147:
		result_42_146 := __t147
		_ = result_42_146
		__local_var_43_148 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_144))
		_ = __local_var_43_148
		var __t151 gopurs_runtime.Value
		if (result_42_146) != (true) {
			__t151 = gopurs_runtime.Apply(__local_var_43_148, gopurs_runtime.Value{})
		} else {
			__t151 = Get_Data_Unit_unit()
		}
		_unused21_44_150 := __t151
		_ = _unused21_44_150
		__ffi_effect_arg_153 := message_41_144
		__ffi_effect_arg_154 := result_42_146
		_unused146_44_149 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_153, __ffi_effect_arg_154)
		_ = _unused146_44_149
		__ffi_effect_arg_156 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_156)
	})
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) bool {
	var __t_and_3 bool = false
	if cold_arg_0.Type == 9 && cold_arg_0.IntVal == 2465973597 {
		var __t_and_2 bool = false
		if cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597 {
			__local_var_2_0 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0
			__local_var_3_1 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0
			__t_and_2 = ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_4 gopurs_runtime.Value, v_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_6 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool((v_5.IntVal) == (__local_var_6.IntVal))
				}), gopurs_runtime.NormalizeStringValue(k_4), __local_var_3_1)
			}), __local_var_2_0).IntVal) != (0)) && ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_4 gopurs_runtime.Value, v_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_6 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool((v_5.IntVal) == (__local_var_6.IntVal))
				}), gopurs_runtime.NormalizeStringValue(k_4), __local_var_2_0)
			}), __local_var_3_1).IntVal) != (0))
		}
		__t_and_3 = __t_and_2
	}
	return __t_and_3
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
func Call_Main___gopurs_cold_branch_1(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) bool {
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
func Call_Main___gopurs_cold_branch_2(cold_arg_0 gopurs_runtime.Value) bool {
	var __t_and_1 bool = false
	if cold_arg_0.Type == 9 && cold_arg_0.IntVal == 2465973597 {
		__local_var_20_0 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0
		__t_and_1 = ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_21 gopurs_runtime.Value, v_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_23 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_22.IntVal) == (__local_var_23.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_21), Get_Foreign_Object_empty())
		}), __local_var_20_0).IntVal) != (0)) && ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_21 gopurs_runtime.Value, v_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_23 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_22.IntVal) == (__local_var_23.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_21), __local_var_20_0)
		}), Get_Foreign_Object_empty()).IntVal) != (0))
	}
	return __t_and_1
}

//go:noinline
func Call_Main___gopurs_cold_branch_3(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) bool {
	var __t_and_1 bool = false
	if cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597 {
		__local_var_30_0 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0
		__t_and_1 = ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_31 gopurs_runtime.Value, v_32 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_33 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_32.IntVal) == (__local_var_33.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_31), cold_arg_0)
		}), __local_var_30_0).IntVal) != (0)) && ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_31 gopurs_runtime.Value, v_32 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_33 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_32.IntVal) == (__local_var_33.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_31), __local_var_30_0)
		}), cold_arg_0).IntVal) != (0))
	}
	return __t_and_1
}

//go:noinline
func Call_Main___gopurs_cold_branch_4(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) bool {
	var __t_and_1 bool = false
	if cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597 {
		__local_var_36_0 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0
		__t_and_1 = ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_37 gopurs_runtime.Value, v_38 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_39 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_38.IntVal) == (__local_var_39.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_37), cold_arg_0)
		}), __local_var_36_0).IntVal) != (0)) && ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_37 gopurs_runtime.Value, v_38 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_39 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_38.IntVal) == (__local_var_39.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_37), __local_var_36_0)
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

func Rebox_Main_1953100407_1386611502(in *Constructor_Data_Show_Show[[]string]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2818770644_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}
