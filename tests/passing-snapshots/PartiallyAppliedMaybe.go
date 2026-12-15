package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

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

func Get_Main_addMaybe() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(left_0_box gopurs_runtime.Value, right_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_addMaybe(left_0_box.IntVal, right_1_box.IntVal)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_partialMaybe() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(left_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_partialMaybe(left_0_box.IntVal)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(20)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		saved_3_3 := gopurs_runtime.NewEffectRef(Call_Main_partialMaybe(seed_2_1.IntVal))
		refRd_st_5 := gopurs_runtime.AsEffectRef(saved_3_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		partial_4_4 := refRd_val_5
		__local_var_5_6 := gopurs_runtime.Apply(partial_4_4, gopurs_runtime.Int(int64(22)))
		_ = __local_var_5_6
		var __t8 bool
		{
			if __local_var_5_6.Type == 9 && __local_var_5_6.IntVal == 930809136 && __local_var_5_6.UnsafePtr == nil {
				__t8 = false
				goto end_branch_8
			}
		}
		{
			__t8 = (__local_var_5_6.Type == 9 && __local_var_5_6.IntVal == 930809136 && __local_var_5_6.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_5_6.UnsafePtr).V0.IntVal) == (int64(42)))
		}
	end_branch_8:
		result_6_7 := __t8
		_ = result_6_7
		var __t10 string
		{
			if __local_var_5_6.Type == 9 && __local_var_5_6.IntVal == 930809136 && __local_var_5_6.UnsafePtr != nil {
				__t10 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_5_6.UnsafePtr).V0.IntVal), ")")
				goto end_branch_10
			}
		}
		{
			if __local_var_5_6.Type == 9 && __local_var_5_6.IntVal == 930809136 && __local_var_5_6.UnsafePtr == nil {
				__t10 = "Nothing"
				goto end_branch_10
			}
		}
		{
			__t10 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_10:
		message_7_9 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(42)), ")\x0aActual:   ", __t10)
		__local_var_8_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_9))
		_ = __local_var_8_11
		var __t14 gopurs_runtime.Value
		if (result_6_7) != (true) {
			__t14 = gopurs_runtime.Apply(__local_var_8_11, gopurs_runtime.Value{})
		} else {
			__t14 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_13 := __t14
		_ = _dollar___unused_9_13
		__ffi_effect_arg_16 := message_7_9
		__ffi_effect_arg_17 := result_6_7
		_dollar___unused_9_12 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		_ = _dollar___unused_9_12
		__local_var_10_18 := gopurs_runtime.Apply(partial_4_4, gopurs_runtime.Int(int64(0)))
		_ = __local_var_10_18
		var __t20 bool
		{
			if __local_var_10_18.Type == 9 && __local_var_10_18.IntVal == 930809136 && __local_var_10_18.UnsafePtr == nil {
				__t20 = false
				goto end_branch_20
			}
		}
		{
			__t20 = (__local_var_10_18.Type == 9 && __local_var_10_18.IntVal == 930809136 && __local_var_10_18.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_10_18.UnsafePtr).V0.IntVal) == (int64(20)))
		}
	end_branch_20:
		result_11_19 := __t20
		_ = result_11_19
		var __t22 string
		{
			if __local_var_10_18.Type == 9 && __local_var_10_18.IntVal == 930809136 && __local_var_10_18.UnsafePtr != nil {
				__t22 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_10_18.UnsafePtr).V0.IntVal), ")")
				goto end_branch_22
			}
		}
		{
			if __local_var_10_18.Type == 9 && __local_var_10_18.IntVal == 930809136 && __local_var_10_18.UnsafePtr == nil {
				__t22 = "Nothing"
				goto end_branch_22
			}
		}
		{
			__t22 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_22:
		message_12_21 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(20)), ")\x0aActual:   ", __t22)
		__local_var_13_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_21))
		_ = __local_var_13_23
		var __t26 gopurs_runtime.Value
		if (result_11_19) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_13_23, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_dollar___unused_14_25 := __t26
		_ = _dollar___unused_14_25
		__ffi_effect_arg_28 := message_12_21
		__ffi_effect_arg_29 := result_11_19
		_dollar___unused_14_24 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _dollar___unused_14_24
		__local_var_15_30 := gopurs_runtime.Apply(partial_4_4, gopurs_runtime.Int(int64(-1)))
		_ = __local_var_15_30
		var __t35 bool
		{
			if __local_var_15_30.Type == 9 && __local_var_15_30.IntVal == 930809136 && __local_var_15_30.UnsafePtr == nil {
				var __t_tag_32 struct {
					V0 int64
					V1 bool
				} = struct {
					V0 int64
					V1 bool
				}{int64(0), false}
				_ = __t_tag_32
				__t35 = !(__t_tag_32.V1)
				goto end_branch_35
			}
		}
		{
			var __t_and_34 bool = false
			if __local_var_15_30.Type == 9 && __local_var_15_30.IntVal == 930809136 && __local_var_15_30.UnsafePtr != nil {
				var __t_tag_33 struct {
					V0 int64
					V1 bool
				} = struct {
					V0 int64
					V1 bool
				}{int64(0), false}
				_ = __t_tag_33
				__t_and_34 = (__t_tag_33.V1) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_15_30.UnsafePtr).V0.IntVal) == (struct {
					V0 gopurs_runtime.Value
					V1 bool
				}{gopurs_runtime.Value{}, false}.V0.IntVal))
			}
			__t35 = __t_and_34
		}
	end_branch_35:
		result_16_31 := __t35
		_ = result_16_31
		var __t39 string
		{
			var __t_tag_37 struct {
				V0 int64
				V1 bool
			} = struct {
				V0 int64
				V1 bool
			}{int64(0), false}
			_ = __t_tag_37
			if __t_tag_37.V1 {
				__t39 = gopurs_runtime.ConcatString3("Expected: (Just ", Data_Show_ShowIntImpl(struct {
					V0 gopurs_runtime.Value
					V1 bool
				}{gopurs_runtime.Value{}, false}.V0.IntVal), ")\x0aActual:   ")
				goto end_branch_39
			}
		}
		{
			var __t_tag_38 struct {
				V0 int64
				V1 bool
			} = struct {
				V0 int64
				V1 bool
			}{int64(0), false}
			_ = __t_tag_38
			if !(__t_tag_38.V1) {
				__t39 = "Expected: Nothing\x0aActual:   "
				goto end_branch_39
			}
		}
		{
			__t39 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").StrVal()
		}
	end_branch_39:
		var __t40 string
		{
			if __local_var_15_30.Type == 9 && __local_var_15_30.IntVal == 930809136 && __local_var_15_30.UnsafePtr != nil {
				__t40 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_15_30.UnsafePtr).V0.IntVal), ")")
				goto end_branch_40
			}
		}
		{
			if __local_var_15_30.Type == 9 && __local_var_15_30.IntVal == 930809136 && __local_var_15_30.UnsafePtr == nil {
				__t40 = "Nothing"
				goto end_branch_40
			}
		}
		{
			__t40 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").StrVal()
		}
	end_branch_40:
		message_17_36 := gopurs_runtime.ConcatString(__t39, __t40)
		__local_var_18_41 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_36))
		_ = __local_var_18_41
		var __t44 gopurs_runtime.Value
		if (result_16_31) != (true) {
			__t44 = gopurs_runtime.Apply(__local_var_18_41, gopurs_runtime.Value{})
		} else {
			__t44 = Get_Data_Unit_unit()
		}
		_dollar___unused_19_43 := __t44
		_ = _dollar___unused_19_43
		__ffi_effect_arg_46 := message_17_36
		__ffi_effect_arg_47 := result_16_31
		_dollar___unused_19_42 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_46, __ffi_effect_arg_47)
		_ = _dollar___unused_19_42
		negativeSaved_20_48 := gopurs_runtime.NewEffectRef(Call_Main_partialMaybe(gopurs_runtime.IntNegate(seed_2_1.IntVal)))
		refRd_st_50 := gopurs_runtime.AsEffectRef(negativeSaved_20_48)
		refRd_st_50.Mu.Lock()
		refRd_val_50 := refRd_st_50.Val
		refRd_st_50.Mu.Unlock()
		negativePartial_21_49 := refRd_val_50
		__local_var_22_51 := gopurs_runtime.Apply(negativePartial_21_49, gopurs_runtime.Int(int64(3)))
		_ = __local_var_22_51
		var __t53 bool
		{
			if __local_var_22_51.Type == 9 && __local_var_22_51.IntVal == 930809136 && __local_var_22_51.UnsafePtr == nil {
				__t53 = false
				goto end_branch_53
			}
		}
		{
			__t53 = (__local_var_22_51.Type == 9 && __local_var_22_51.IntVal == 930809136 && __local_var_22_51.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_22_51.UnsafePtr).V0.IntVal) == (int64(23)))
		}
	end_branch_53:
		result_23_52 := __t53
		_ = result_23_52
		var __t55 string
		{
			if __local_var_22_51.Type == 9 && __local_var_22_51.IntVal == 930809136 && __local_var_22_51.UnsafePtr != nil {
				__t55 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_22_51.UnsafePtr).V0.IntVal), ")")
				goto end_branch_55
			}
		}
		{
			if __local_var_22_51.Type == 9 && __local_var_22_51.IntVal == 930809136 && __local_var_22_51.UnsafePtr == nil {
				__t55 = "Nothing"
				goto end_branch_55
			}
		}
		{
			__t55 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_55:
		message_24_54 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(23)), ")\x0aActual:   ", __t55)
		__local_var_25_56 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_54))
		_ = __local_var_25_56
		var __t59 gopurs_runtime.Value
		if (result_23_52) != (true) {
			__t59 = gopurs_runtime.Apply(__local_var_25_56, gopurs_runtime.Value{})
		} else {
			__t59 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_58 := __t59
		_ = _dollar___unused_26_58
		__ffi_effect_arg_61 := message_24_54
		__ffi_effect_arg_62 := result_23_52
		_dollar___unused_26_57 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_61, __ffi_effect_arg_62)
		_ = _dollar___unused_26_57
		__ffi_effect_arg_64 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_64)
	})
}

func Call_Main_addMaybe(left_0 int64, right_1 int64) struct {
	V0 int64
	V1 bool
} {
	{
		if (right_1) < (int64(0)) {
			return struct {
				V0 int64
				V1 bool
			}{int64(0), false}
		}
	}
	{
		return struct {
			V0 int64
			V1 bool
		}{gopurs_runtime.IntAdd(left_0, right_1), true}
	}
}

func Call_Main_partialMaybe(left_0 int64) gopurs_runtime.Value {
	{
		if (left_0) < (int64(0)) {
			return gopurs_runtime.Apply(Get_Main_addMaybe(), gopurs_runtime.Int(gopurs_runtime.IntNegate(left_0)))
		}
	}
	{
		return gopurs_runtime.Apply(Get_Main_addMaybe(), gopurs_runtime.Int(left_0))
	}
}

func Rebox_Main_2818770644_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}
