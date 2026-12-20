package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Call_Main__dollar_dict_0___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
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

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_dict_0___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_0 gopurs_runtime.Value) gopurs_runtime.Value {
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
	return cache_Main__dollar_dict_1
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
		var __t8 string
		{
			if __local_var_5_6.Type == 9 && __local_var_5_6.IntVal == 930809136 && __local_var_5_6.UnsafePtr != nil {
				__t8 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_5_6.UnsafePtr).V0.IntVal), ")")
				goto end_branch_8
			}
		}
		{
			if __local_var_5_6.Type == 9 && __local_var_5_6.IntVal == 930809136 && __local_var_5_6.UnsafePtr == nil {
				__t8 = "Nothing"
				goto end_branch_8
			}
		}
		{
			__t8 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_8:
		message_6_7 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(42)), ")\x0aActual:   ", __t8)
		_ = message_6_7
		var __t10 bool
		{
			if __local_var_5_6.Type == 9 && __local_var_5_6.IntVal == 930809136 && __local_var_5_6.UnsafePtr == nil {
				__t10 = false
				goto end_branch_10
			}
		}
		{
			__t10 = (__local_var_5_6.Type == 9 && __local_var_5_6.IntVal == 930809136 && __local_var_5_6.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_5_6.UnsafePtr).V0.IntVal) == (int64(42)))
		}
	end_branch_10:
		result_7_9 := __t10
		_ = result_7_9
		__local_var_8_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_7))
		_ = __local_var_8_11
		var __t14 gopurs_runtime.Value
		if (result_7_9) != (true) {
			__t14 = gopurs_runtime.Apply(__local_var_8_11, gopurs_runtime.Value{})
		} else {
			__t14 = Get_Data_Unit_unit()
		}
		_unused21_9_13 := __t14
		_ = _unused21_9_13
		__ffi_effect_arg_16 := message_6_7
		__ffi_effect_arg_17 := result_7_9
		_unused21_9_12 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		_ = _unused21_9_12
		__local_var_10_18 := gopurs_runtime.Apply(partial_4_4, gopurs_runtime.Int(int64(0)))
		_ = __local_var_10_18
		var __t20 string
		{
			if __local_var_10_18.Type == 9 && __local_var_10_18.IntVal == 930809136 && __local_var_10_18.UnsafePtr != nil {
				__t20 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_10_18.UnsafePtr).V0.IntVal), ")")
				goto end_branch_20
			}
		}
		{
			if __local_var_10_18.Type == 9 && __local_var_10_18.IntVal == 930809136 && __local_var_10_18.UnsafePtr == nil {
				__t20 = "Nothing"
				goto end_branch_20
			}
		}
		{
			__t20 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_20:
		message_11_19 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(20)), ")\x0aActual:   ", __t20)
		_ = message_11_19
		var __t22 bool
		{
			if __local_var_10_18.Type == 9 && __local_var_10_18.IntVal == 930809136 && __local_var_10_18.UnsafePtr == nil {
				__t22 = false
				goto end_branch_22
			}
		}
		{
			__t22 = (__local_var_10_18.Type == 9 && __local_var_10_18.IntVal == 930809136 && __local_var_10_18.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_10_18.UnsafePtr).V0.IntVal) == (int64(20)))
		}
	end_branch_22:
		result_12_21 := __t22
		_ = result_12_21
		__local_var_13_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_19))
		_ = __local_var_13_23
		var __t26 gopurs_runtime.Value
		if (result_12_21) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_13_23, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_unused21_14_25 := __t26
		_ = _unused21_14_25
		__ffi_effect_arg_28 := message_11_19
		__ffi_effect_arg_29 := result_12_21
		_unused27_14_24 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _unused27_14_24
		__local_var_15_30 := gopurs_runtime.Apply(partial_4_4, gopurs_runtime.Int(int64(-1)))
		_ = __local_var_15_30
		var __t32 string
		{
			if __local_var_15_30.Type == 9 && __local_var_15_30.IntVal == 930809136 && __local_var_15_30.UnsafePtr != nil {
				__t32 = gopurs_runtime.ConcatString3("Expected: Nothing\x0aActual:   (Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_15_30.UnsafePtr).V0.IntVal), ")")
				goto end_branch_32
			}
		}
		{
			if __local_var_15_30.Type == 9 && __local_var_15_30.IntVal == 930809136 && __local_var_15_30.UnsafePtr == nil {
				__t32 = "Expected: Nothing\x0aActual:   Nothing"
				goto end_branch_32
			}
		}
		{
			__t32 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_32:
		message_16_31 := __t32
		result_17_33 := (__local_var_15_30.Type == 9 && __local_var_15_30.IntVal == 930809136 && __local_var_15_30.UnsafePtr == nil)
		_ = result_17_33
		__local_var_18_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_31))
		_ = __local_var_18_34
		var __t37 gopurs_runtime.Value
		if (result_17_33) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_18_34, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_unused21_19_36 := __t37
		_ = _unused21_19_36
		__ffi_effect_arg_39 := message_16_31
		__ffi_effect_arg_40 := result_17_33
		_unused33_19_35 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_39, __ffi_effect_arg_40)
		_ = _unused33_19_35
		negativeSaved_20_41 := gopurs_runtime.NewEffectRef(Call_Main_partialMaybe(gopurs_runtime.IntNegate(seed_2_1.IntVal)))
		refRd_st_43 := gopurs_runtime.AsEffectRef(negativeSaved_20_41)
		refRd_st_43.Mu.Lock()
		refRd_val_43 := refRd_st_43.Val
		refRd_st_43.Mu.Unlock()
		negativePartial_21_42 := refRd_val_43
		__local_var_22_44 := gopurs_runtime.Apply(negativePartial_21_42, gopurs_runtime.Int(int64(3)))
		_ = __local_var_22_44
		var __t46 string
		{
			if __local_var_22_44.Type == 9 && __local_var_22_44.IntVal == 930809136 && __local_var_22_44.UnsafePtr != nil {
				__t46 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_22_44.UnsafePtr).V0.IntVal), ")")
				goto end_branch_46
			}
		}
		{
			if __local_var_22_44.Type == 9 && __local_var_22_44.IntVal == 930809136 && __local_var_22_44.UnsafePtr == nil {
				__t46 = "Nothing"
				goto end_branch_46
			}
		}
		{
			__t46 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_46:
		message_23_45 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(23)), ")\x0aActual:   ", __t46)
		_ = message_23_45
		var __t48 bool
		{
			if __local_var_22_44.Type == 9 && __local_var_22_44.IntVal == 930809136 && __local_var_22_44.UnsafePtr == nil {
				__t48 = false
				goto end_branch_48
			}
		}
		{
			__t48 = (__local_var_22_44.Type == 9 && __local_var_22_44.IntVal == 930809136 && __local_var_22_44.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_22_44.UnsafePtr).V0.IntVal) == (int64(23)))
		}
	end_branch_48:
		result_24_47 := __t48
		_ = result_24_47
		__local_var_25_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_45))
		_ = __local_var_25_49
		var __t52 gopurs_runtime.Value
		if (result_24_47) != (true) {
			__t52 = gopurs_runtime.Apply(__local_var_25_49, gopurs_runtime.Value{})
		} else {
			__t52 = Get_Data_Unit_unit()
		}
		_unused21_26_51 := __t52
		_ = _unused21_26_51
		__ffi_effect_arg_54 := message_23_45
		__ffi_effect_arg_55 := result_24_47
		_unused48_26_50 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_54, __ffi_effect_arg_55)
		_ = _unused48_26_50
		__ffi_effect_arg_57 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_57)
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
