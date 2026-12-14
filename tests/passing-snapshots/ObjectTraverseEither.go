package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sort "sort"
	sync "sync"
	unsafe "unsafe"
)

func Call_Main_eqEither___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	{
		if x_0.Type == 9 && x_0.IntVal == 3711209382 {
			return (y_1.Type == 9 && y_1.IntVal == 3711209382) && (((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.StrVal()) == ((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.StrVal()))
		}
	}
	return Call_Main___gopurs_cold_branch_0(x_0, y_1)
}

var cache_Main_eqEither gopurs_runtime.Value
var once_Main_eqEither sync.Once

func Get_Main_eqEither() gopurs_runtime.Value {
	once_Main_eqEither.Do(func() {
		cache_Main_eqEither = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqEither___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqEither
}

var cache_Main_showEither gopurs_runtime.Value
var once_Main_showEither sync.Once

func Get_Main_showEither() gopurs_runtime.Value {
	once_Main_showEither.Do(func() {
		cache_Main_showEither = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 3711209382 {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0.StrVal()), ")"))
					goto end_branch_0
				}
			}
			{
				if v_0.Type == 9 && v_0.IntVal == 2465973597 {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V1.IntVal)), ")"))
					}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0)).StrVal(), "))"))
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
	return cache_Main_showEither
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main_eqArray
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}
	})
	return cache_Main_showArray
}

func Call_Main_eqMaybe___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	if x_0.Type == 9 && y_1.Type == 9 && x_0.IntVal == y_1.IntVal && x_0.UnsafePtr == y_1.UnsafePtr {
		return true
	}
	{
		if x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr == nil {
			return (y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr == nil)
		}
	}
	{
		return (x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr != nil) && ((y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(x_0.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(y_1.UnsafePtr).V0.IntVal)))
	}
}

var cache_Main_eqMaybe gopurs_runtime.Value
var once_Main_eqMaybe sync.Once

func Get_Main_eqMaybe() gopurs_runtime.Value {
	once_Main_eqMaybe.Do(func() {
		cache_Main_eqMaybe = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqMaybe___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqMaybe
}

var cache_Main_showMaybe gopurs_runtime.Value
var once_Main_showMaybe sync.Once

func Get_Main_showMaybe() gopurs_runtime.Value {
	once_Main_showMaybe.Do(func() {
		cache_Main_showMaybe = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_0.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr == nil {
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
	return cache_Main_showMaybe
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
		calls_0_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		input_1_1 := func() gopurs_runtime.Value {
			objFromArr_src_2 := []*Constructor_Data_Tuple_Tuple[string, int64]{(&Constructor_Data_Tuple_Tuple[string, int64]{1, "a", int64(3)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "b", int64(7)})}
			objFromArr_dst_2 := gopurs_runtime.NewObjectTable(len(objFromArr_src_2), true)
			for _, objFromArr_item_2 := range objFromArr_src_2 {
				objFromArr_dst_2.SetInt(objFromArr_item_2.V0, objFromArr_item_2.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_2)
		}()
		__local_var_2_3 := func() gopurs_runtime.Value {
			objFromArr_src_4 := []*Constructor_Data_Tuple_Tuple[string, int64]{(&Constructor_Data_Tuple_Tuple[string, int64]{1, "a", int64(6)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "b", int64(14)})}
			objFromArr_dst_4 := gopurs_runtime.NewObjectTable(len(objFromArr_src_4), true)
			for _, objFromArr_item_4 := range objFromArr_src_4 {
				objFromArr_dst_4.SetInt(objFromArr_item_4.V0, objFromArr_item_4.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_4)
		}()
		_ = __local_var_2_3
		__local_var_3_5 := gopurs_runtime.Apply(Call_Main_run(calls_0_0), input_1_1)
		_ = __local_var_3_5
		var __t9 bool
		{
			if __local_var_3_5.Type == 9 && __local_var_3_5.IntVal == 3711209382 {
				__t9 = false
				goto end_branch_9
			}
		}
		__t9 = Call_Main___gopurs_cold_branch_1(__local_var_2_3, __local_var_3_5)
	end_branch_9:
		result_4_6 := __t9
		_ = result_4_6
		var __t11 string
		{
			if __local_var_3_5.Type == 9 && __local_var_3_5.IntVal == 3711209382 {
				__t11 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_5.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_11
			}
		}
		{
			if __local_var_3_5.Type == 9 && __local_var_3_5.IntVal == 2465973597 {
				__t11 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_5 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_5.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_5.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_5.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_11
			}
		}
		{
			__t11 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_11:
		message_5_10 := gopurs_runtime.ConcatString4("Expected: (Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_5.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_5.UnsafePtr).V1.IntVal)), ")"))
		}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), __local_var_2_3)).StrVal(), "))\x0aActual:   ", __t11)
		__local_var_6_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_10))
		_ = __local_var_6_12
		var __t15 gopurs_runtime.Value
		if (result_4_6) != (true) {
			__t15 = gopurs_runtime.Apply(__local_var_6_12, gopurs_runtime.Value{})
		} else {
			__t15 = Get_Data_Unit_unit()
		}
		_dollar___unused_7_14 := __t15
		_ = _dollar___unused_7_14
		_dollar___unused_7_13 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_5_10), gopurs_runtime.Bool(result_4_6), gopurs_runtime.Value{})
		_ = _dollar___unused_7_13
		refRd_st_18 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		actual_8_17 := refRd_val_18
		__local_var_9_19 := []string{"a", "b"}
		arrayEq_arg_21 := actual_8_17
		_ = arrayEq_arg_21
		arrayEq_arg_22 := __local_var_9_19
		_ = arrayEq_arg_22
		result_10_20 := func() bool {
			arrayEq_leftValue := arrayEq_arg_21
			arrayEq_rightValue := arrayEq_arg_22
			arrayEq_left_23 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
			_ = arrayEq_left_23
			arrayEq_right_23 := arrayEq_rightValue
			_ = arrayEq_right_23
			if (len(arrayEq_left_23)) != (len(arrayEq_right_23)) {
				return false
			}
			for arrayEq_index_23 := range arrayEq_left_23 {
				if ((arrayEq_left_23)[arrayEq_index_23].StrVal()) != ((arrayEq_right_23)[arrayEq_index_23]) {
					return false
				}
			}
			return true
		}()
		_ = result_10_20
		message_11_23 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_9_19)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_8_17).StrVal())
		__local_var_12_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_23))
		_ = __local_var_12_24
		var __t26 gopurs_runtime.Value
		if (result_10_20) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_12_24, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_dollar___unused_13_25 := __t26
		_ = _dollar___unused_13_25
		_dollar___unused_8_16 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_11_23), gopurs_runtime.Bool(result_10_20), gopurs_runtime.Value{})
		_ = _dollar___unused_8_16
		refWr_st_28 := gopurs_runtime.AsEffectRef(calls_0_0)
		refWr_st_28.Mu.Lock()
		refWr_st_28.Val = gopurs_runtime.StringArray([]string{})
		refWr_st_28.Mu.Unlock()
		__local_var_10_29 := gopurs_runtime.Apply(Call_Main_run(calls_0_0), func() gopurs_runtime.Value {
			objFromArr_src_30 := []*Constructor_Data_Tuple_Tuple[string, int64]{(&Constructor_Data_Tuple_Tuple[string, int64]{1, "a", int64(-1)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "b", int64(8)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "c", int64(-2)})}
			objFromArr_dst_30 := gopurs_runtime.NewObjectTable(len(objFromArr_src_30), true)
			for _, objFromArr_item_30 := range objFromArr_src_30 {
				objFromArr_dst_30.SetInt(objFromArr_item_30.V0, objFromArr_item_30.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_30)
		}())
		result_11_31 := (__local_var_10_29.Type == 9 && __local_var_10_29.IntVal == 3711209382) && (((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_29.UnsafePtr).V0.StrVal()) == ("a"))
		_ = result_11_31
		var __t33 string
		{
			if __local_var_10_29.Type == 9 && __local_var_10_29.IntVal == 3711209382 {
				__t33 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_29.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_33
			}
		}
		{
			if __local_var_10_29.Type == 9 && __local_var_10_29.IntVal == 2465973597 {
				__t33 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_12 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_12.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_12.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_29.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_33
			}
		}
		{
			__t33 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_33:
		message_12_32 := gopurs_runtime.ConcatString4("Expected: (Left ", Data_Show_ShowStringImpl("a"), ")\x0aActual:   ", __t33)
		__local_var_13_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_32))
		_ = __local_var_13_34
		var __t37 gopurs_runtime.Value
		if (result_11_31) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_13_34, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_dollar___unused_14_36 := __t37
		_ = _dollar___unused_14_36
		_dollar___unused_14_35 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_12_32), gopurs_runtime.Bool(result_11_31), gopurs_runtime.Value{})
		_ = _dollar___unused_14_35
		refRd_st_40 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_40.Mu.Lock()
		refRd_val_40 := refRd_st_40.Val
		refRd_st_40.Mu.Unlock()
		actual_15_39 := refRd_val_40
		__local_var_16_41 := []string{"a", "b", "c"}
		arrayEq_arg_43 := actual_15_39
		_ = arrayEq_arg_43
		arrayEq_arg_44 := __local_var_16_41
		_ = arrayEq_arg_44
		result_17_42 := func() bool {
			arrayEq_leftValue := arrayEq_arg_43
			arrayEq_rightValue := arrayEq_arg_44
			arrayEq_left_45 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
			_ = arrayEq_left_45
			arrayEq_right_45 := arrayEq_rightValue
			_ = arrayEq_right_45
			if (len(arrayEq_left_45)) != (len(arrayEq_right_45)) {
				return false
			}
			for arrayEq_index_45 := range arrayEq_left_45 {
				if ((arrayEq_left_45)[arrayEq_index_45].StrVal()) != ((arrayEq_right_45)[arrayEq_index_45]) {
					return false
				}
			}
			return true
		}()
		_ = result_17_42
		message_18_45 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_16_41)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_15_39).StrVal())
		__local_var_19_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_45))
		_ = __local_var_19_46
		var __t48 gopurs_runtime.Value
		if (result_17_42) != (true) {
			__t48 = gopurs_runtime.Apply(__local_var_19_46, gopurs_runtime.Value{})
		} else {
			__t48 = Get_Data_Unit_unit()
		}
		_dollar___unused_20_47 := __t48
		_ = _dollar___unused_20_47
		_dollar___unused_15_38 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_18_45), gopurs_runtime.Bool(result_17_42), gopurs_runtime.Value{})
		_ = _dollar___unused_15_38
		refWr_st_50 := gopurs_runtime.AsEffectRef(calls_0_0)
		refWr_st_50.Mu.Lock()
		refWr_st_50.Val = gopurs_runtime.StringArray([]string{})
		refWr_st_50.Mu.Unlock()
		__local_var_17_51 := gopurs_runtime.Apply(Call_Main_run(calls_0_0), Get_Foreign_Object_empty())
		_ = __local_var_17_51
		var __t55 bool
		{
			if __local_var_17_51.Type == 9 && __local_var_17_51.IntVal == 3711209382 {
				__t55 = false
				goto end_branch_55
			}
		}
		__t55 = Call_Main___gopurs_cold_branch_2(__local_var_17_51)
	end_branch_55:
		result_18_52 := __t55
		_ = result_18_52
		var __t57 string
		{
			if __local_var_17_51.Type == 9 && __local_var_17_51.IntVal == 3711209382 {
				__t57 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_51.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_57
			}
		}
		{
			if __local_var_17_51.Type == 9 && __local_var_17_51.IntVal == 2465973597 {
				__t57 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_19 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_19.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_19.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_51.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_57
			}
		}
		{
			__t57 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_57:
		message_19_56 := gopurs_runtime.ConcatString4("Expected: (Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_19 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_19.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_19.UnsafePtr).V1.IntVal)), ")"))
		}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), Get_Foreign_Object_empty())).StrVal(), "))\x0aActual:   ", __t57)
		__local_var_20_58 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_56))
		_ = __local_var_20_58
		var __t61 gopurs_runtime.Value
		if (result_18_52) != (true) {
			__t61 = gopurs_runtime.Apply(__local_var_20_58, gopurs_runtime.Value{})
		} else {
			__t61 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_60 := __t61
		_ = _dollar___unused_21_60
		_dollar___unused_21_59 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_19_56), gopurs_runtime.Bool(result_18_52), gopurs_runtime.Value{})
		_ = _dollar___unused_21_59
		refRd_st_64 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_64.Mu.Lock()
		refRd_val_64 := refRd_st_64.Val
		refRd_st_64.Mu.Unlock()
		actual_22_63 := refRd_val_64
		arrayEq_arg_66 := actual_22_63
		_ = arrayEq_arg_66
		arrayEq_arg_67 := []string{}
		_ = arrayEq_arg_67
		result_23_65 := func() bool {
			arrayEq_leftValue := arrayEq_arg_66
			arrayEq_rightValue := arrayEq_arg_67
			arrayEq_left_68 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
			_ = arrayEq_left_68
			arrayEq_right_68 := arrayEq_rightValue
			_ = arrayEq_right_68
			if (len(arrayEq_left_68)) != (len(arrayEq_right_68)) {
				return false
			}
			for arrayEq_index_68 := range arrayEq_left_68 {
				if ((arrayEq_left_68)[arrayEq_index_68].StrVal()) != ((arrayEq_right_68)[arrayEq_index_68]) {
					return false
				}
			}
			return true
		}()
		_ = result_23_65
		message_24_68 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_22_63).StrVal())
		__local_var_25_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_68))
		_ = __local_var_25_69
		var __t71 gopurs_runtime.Value
		if (result_23_65) != (true) {
			__t71 = gopurs_runtime.Apply(__local_var_25_69, gopurs_runtime.Value{})
		} else {
			__t71 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_70 := __t71
		_ = _dollar___unused_26_70
		_dollar___unused_22_62 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_24_68), gopurs_runtime.Bool(result_23_65), gopurs_runtime.Value{})
		_ = _dollar___unused_22_62
		held_23_72 := gopurs_runtime.NewEffectRef(Call_Main_partial(calls_0_0, int64(10)))
		_ = held_23_72
		refRd_st_75 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_75.Mu.Lock()
		refRd_val_75 := refRd_st_75.Val
		refRd_st_75.Mu.Unlock()
		actual_24_74 := refRd_val_75
		__local_var_25_76 := []string{"capture"}
		arrayEq_arg_78 := actual_24_74
		_ = arrayEq_arg_78
		arrayEq_arg_79 := __local_var_25_76
		_ = arrayEq_arg_79
		result_26_77 := func() bool {
			arrayEq_leftValue := arrayEq_arg_78
			arrayEq_rightValue := arrayEq_arg_79
			arrayEq_left_80 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
			_ = arrayEq_left_80
			arrayEq_right_80 := arrayEq_rightValue
			_ = arrayEq_right_80
			if (len(arrayEq_left_80)) != (len(arrayEq_right_80)) {
				return false
			}
			for arrayEq_index_80 := range arrayEq_left_80 {
				if ((arrayEq_left_80)[arrayEq_index_80].StrVal()) != ((arrayEq_right_80)[arrayEq_index_80]) {
					return false
				}
			}
			return true
		}()
		_ = result_26_77
		message_27_80 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_25_76)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_24_74).StrVal())
		__local_var_28_81 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_80))
		_ = __local_var_28_81
		var __t83 gopurs_runtime.Value
		if (result_26_77) != (true) {
			__t83 = gopurs_runtime.Apply(__local_var_28_81, gopurs_runtime.Value{})
		} else {
			__t83 = Get_Data_Unit_unit()
		}
		_dollar___unused_29_82 := __t83
		_ = _dollar___unused_29_82
		_dollar___unused_24_73 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_27_80), gopurs_runtime.Bool(result_26_77), gopurs_runtime.Value{})
		_ = _dollar___unused_24_73
		refRd_st_85 := gopurs_runtime.AsEffectRef(held_23_72)
		refRd_st_85.Mu.Lock()
		refRd_val_85 := refRd_st_85.Val
		refRd_st_85.Mu.Unlock()
		callback_25_84 := refRd_val_85
		__local_var_26_86 := Call_Foreign_Object_singleton__2569136781("a", int64(13))
		_ = __local_var_26_86
		__local_var_27_87 := gopurs_runtime.Apply(callback_25_84, Call_Foreign_Object_singleton__2569136781("a", int64(3)))
		_ = __local_var_27_87
		var __t91 bool
		{
			if __local_var_27_87.Type == 9 && __local_var_27_87.IntVal == 3711209382 {
				__t91 = false
				goto end_branch_91
			}
		}
		__t91 = Call_Main___gopurs_cold_branch_3(__local_var_26_86, __local_var_27_87)
	end_branch_91:
		result_28_88 := __t91
		_ = result_28_88
		var __t93 string
		{
			if __local_var_27_87.Type == 9 && __local_var_27_87.IntVal == 3711209382 {
				__t93 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_27_87.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_93
			}
		}
		{
			if __local_var_27_87.Type == 9 && __local_var_27_87.IntVal == 2465973597 {
				__t93 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_29 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_29.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_29.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_27_87.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_93
			}
		}
		{
			__t93 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_93:
		message_29_92 := gopurs_runtime.ConcatString4("Expected: (Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_29 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_29.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_29.UnsafePtr).V1.IntVal)), ")"))
		}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), __local_var_26_86)).StrVal(), "))\x0aActual:   ", __t93)
		__local_var_30_94 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_92))
		_ = __local_var_30_94
		var __t97 gopurs_runtime.Value
		if (result_28_88) != (true) {
			__t97 = gopurs_runtime.Apply(__local_var_30_94, gopurs_runtime.Value{})
		} else {
			__t97 = Get_Data_Unit_unit()
		}
		_dollar___unused_31_96 := __t97
		_ = _dollar___unused_31_96
		_dollar___unused_31_95 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_29_92), gopurs_runtime.Bool(result_28_88), gopurs_runtime.Value{})
		_ = _dollar___unused_31_95
		__local_var_32_98 := Call_Foreign_Object_singleton__2569136781("a", int64(17))
		_ = __local_var_32_98
		__local_var_33_99 := gopurs_runtime.Apply(callback_25_84, Call_Foreign_Object_singleton__2569136781("a", int64(7)))
		_ = __local_var_33_99
		var __t103 bool
		{
			if __local_var_33_99.Type == 9 && __local_var_33_99.IntVal == 3711209382 {
				__t103 = false
				goto end_branch_103
			}
		}
		__t103 = Call_Main___gopurs_cold_branch_4(__local_var_32_98, __local_var_33_99)
	end_branch_103:
		result_34_100 := __t103
		_ = result_34_100
		var __t105 string
		{
			if __local_var_33_99.Type == 9 && __local_var_33_99.IntVal == 3711209382 {
				__t105 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_33_99.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_105
			}
		}
		{
			if __local_var_33_99.Type == 9 && __local_var_33_99.IntVal == 2465973597 {
				__t105 = gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_35 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_35.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_35.UnsafePtr).V1.IntVal)), ")"))
				}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_33_99.UnsafePtr).V0)).StrVal(), "))")
				goto end_branch_105
			}
		}
		{
			__t105 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_105:
		message_35_104 := gopurs_runtime.ConcatString4("Expected: (Right (fromFoldable ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_35 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_35.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_35.UnsafePtr).V1.IntVal)), ")"))
		}), gopurs_runtime.Apply(Get_Foreign_Object_toArray(), __local_var_32_98)).StrVal(), "))\x0aActual:   ", __t105)
		__local_var_36_106 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_104))
		_ = __local_var_36_106
		var __t109 gopurs_runtime.Value
		if (result_34_100) != (true) {
			__t109 = gopurs_runtime.Apply(__local_var_36_106, gopurs_runtime.Value{})
		} else {
			__t109 = Get_Data_Unit_unit()
		}
		_dollar___unused_37_108 := __t109
		_ = _dollar___unused_37_108
		_dollar___unused_37_107 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_35_104), gopurs_runtime.Bool(result_34_100), gopurs_runtime.Value{})
		_ = _dollar___unused_37_107
		refRd_st_112 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_112.Mu.Lock()
		refRd_val_112 := refRd_st_112.Val
		refRd_st_112.Mu.Unlock()
		actual_38_111 := refRd_val_112
		__local_var_39_113 := []string{"capture"}
		arrayEq_arg_115 := actual_38_111
		_ = arrayEq_arg_115
		arrayEq_arg_116 := __local_var_39_113
		_ = arrayEq_arg_116
		result_40_114 := func() bool {
			arrayEq_leftValue := arrayEq_arg_115
			arrayEq_rightValue := arrayEq_arg_116
			arrayEq_left_117 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
			_ = arrayEq_left_117
			arrayEq_right_117 := arrayEq_rightValue
			_ = arrayEq_right_117
			if (len(arrayEq_left_117)) != (len(arrayEq_right_117)) {
				return false
			}
			for arrayEq_index_117 := range arrayEq_left_117 {
				if ((arrayEq_left_117)[arrayEq_index_117].StrVal()) != ((arrayEq_right_117)[arrayEq_index_117]) {
					return false
				}
			}
			return true
		}()
		_ = result_40_114
		message_41_117 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_39_113)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_38_111).StrVal())
		__local_var_42_118 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_117))
		_ = __local_var_42_118
		var __t120 gopurs_runtime.Value
		if (result_40_114) != (true) {
			__t120 = gopurs_runtime.Apply(__local_var_42_118, gopurs_runtime.Value{})
		} else {
			__t120 = Get_Data_Unit_unit()
		}
		_dollar___unused_43_119 := __t120
		_ = _dollar___unused_43_119
		_dollar___unused_38_110 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_41_117), gopurs_runtime.Bool(result_40_114), gopurs_runtime.Value{})
		_ = _dollar___unused_38_110
		__local_var_39_121 := func(_m gopurs_runtime.Value, _k string) struct {
			V0 gopurs_runtime.Value
			V1 bool
		} { _v, _ok := gopurs_runtime.ObjectLookup(_m, _k); return struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{_v, _ok} }(input_1_1, "a")
		_ = __local_var_39_121
		var __t123 bool
		{
			if !(__local_var_39_121.V1) {
				__t123 = false
				goto end_branch_123
			}
		}
		{
			__t123 = (__local_var_39_121.V1) && ((__local_var_39_121.V0.IntVal) == (int64(3)))
		}
	end_branch_123:
		result_40_122 := __t123
		_ = result_40_122
		var __t125 string
		if __local_var_39_121.V1 {
			__t125 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl(__local_var_39_121.V0.IntVal), ")")
		} else {
			__t125 = "Nothing"
		}
		message_41_124 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(3)), ")\x0aActual:   ", __t125)
		__local_var_42_126 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_124))
		_ = __local_var_42_126
		var __t129 gopurs_runtime.Value
		if (result_40_122) != (true) {
			__t129 = gopurs_runtime.Apply(__local_var_42_126, gopurs_runtime.Value{})
		} else {
			__t129 = Get_Data_Unit_unit()
		}
		_dollar___unused_43_128 := __t129
		_ = _dollar___unused_43_128
		_dollar___unused_43_127 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_41_124), gopurs_runtime.Bool(result_40_122), gopurs_runtime.Value{})
		_ = _dollar___unused_43_127
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.StringArray([]string{key_1}))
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
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(observed_3_2, int64(2)))}))}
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
	traverseObjectEither_arg_3 := func(v_3 gopurs_runtime.Value, value_4 gopurs_runtime.Value) gopurs_runtime.Value {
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
		__local_var_4_0 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0
		__t_and_1 = ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_5 gopurs_runtime.Value, v_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_6.IntVal) == (__local_var_7.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_5), cold_arg_0)
		}), __local_var_4_0).IntVal) != (0)) && ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_5 gopurs_runtime.Value, v_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_6.IntVal) == (__local_var_7.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_5), __local_var_4_0)
		}), cold_arg_0).IntVal) != (0))
	}
	return __t_and_1
}

//go:noinline
func Call_Main___gopurs_cold_branch_2(cold_arg_0 gopurs_runtime.Value) bool {
	var __t_and_1 bool = false
	if cold_arg_0.Type == 9 && cold_arg_0.IntVal == 2465973597 {
		__local_var_18_0 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0
		__t_and_1 = ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_19 gopurs_runtime.Value, v_20 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_21 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_20.IntVal) == (__local_var_21.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_19), Get_Foreign_Object_empty())
		}), __local_var_18_0).IntVal) != (0)) && ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_19 gopurs_runtime.Value, v_20 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_21 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_20.IntVal) == (__local_var_21.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_19), __local_var_18_0)
		}), Get_Foreign_Object_empty()).IntVal) != (0))
	}
	return __t_and_1
}

//go:noinline
func Call_Main___gopurs_cold_branch_3(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) bool {
	var __t_and_1 bool = false
	if cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597 {
		__local_var_28_0 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0
		__t_and_1 = ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_29 gopurs_runtime.Value, v_30 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_31 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_30.IntVal) == (__local_var_31.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_29), cold_arg_0)
		}), __local_var_28_0).IntVal) != (0)) && ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_29 gopurs_runtime.Value, v_30 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_31 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_30.IntVal) == (__local_var_31.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_29), __local_var_28_0)
		}), cold_arg_0).IntVal) != (0))
	}
	return __t_and_1
}

//go:noinline
func Call_Main___gopurs_cold_branch_4(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) bool {
	var __t_and_1 bool = false
	if cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597 {
		__local_var_34_0 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0
		__t_and_1 = ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_35 gopurs_runtime.Value, v_36 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_37 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_36.IntVal) == (__local_var_37.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_35), cold_arg_0)
		}), __local_var_34_0).IntVal) != (0)) && ((gopurs_runtime.Apply2(Get_Foreign_Object_all(), gopurs_runtime.Func2(func(k_35 gopurs_runtime.Value, v_36 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Bool(false), gopurs_runtime.Func(func(__local_var_37 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_36.IntVal) == (__local_var_37.IntVal))
			}), gopurs_runtime.NormalizeStringValue(k_35), __local_var_34_0)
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
