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
		_dollar___unused_9_12 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_7_9), gopurs_runtime.Bool(result_6_7), gopurs_runtime.Value{})
		_ = _dollar___unused_9_12
		__local_var_10_15 := gopurs_runtime.Apply(partial_4_4, gopurs_runtime.Int(int64(0)))
		_ = __local_var_10_15
		var __t17 bool
		{
			if __local_var_10_15.Type == 9 && __local_var_10_15.IntVal == 930809136 && __local_var_10_15.UnsafePtr == nil {
				__t17 = false
				goto end_branch_17
			}
		}
		{
			__t17 = (__local_var_10_15.Type == 9 && __local_var_10_15.IntVal == 930809136 && __local_var_10_15.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_10_15.UnsafePtr).V0.IntVal) == (int64(20)))
		}
	end_branch_17:
		result_11_16 := __t17
		_ = result_11_16
		var __t19 string
		{
			if __local_var_10_15.Type == 9 && __local_var_10_15.IntVal == 930809136 && __local_var_10_15.UnsafePtr != nil {
				__t19 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_10_15.UnsafePtr).V0.IntVal), ")")
				goto end_branch_19
			}
		}
		{
			if __local_var_10_15.Type == 9 && __local_var_10_15.IntVal == 930809136 && __local_var_10_15.UnsafePtr == nil {
				__t19 = "Nothing"
				goto end_branch_19
			}
		}
		{
			__t19 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_19:
		message_12_18 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(20)), ")\x0aActual:   ", __t19)
		__local_var_13_20 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_18))
		_ = __local_var_13_20
		var __t23 gopurs_runtime.Value
		if (result_11_16) != (true) {
			__t23 = gopurs_runtime.Apply(__local_var_13_20, gopurs_runtime.Value{})
		} else {
			__t23 = Get_Data_Unit_unit()
		}
		_dollar___unused_14_22 := __t23
		_ = _dollar___unused_14_22
		_dollar___unused_14_21 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_12_18), gopurs_runtime.Bool(result_11_16), gopurs_runtime.Value{})
		_ = _dollar___unused_14_21
		__local_var_15_24 := gopurs_runtime.Apply(partial_4_4, gopurs_runtime.Int(int64(-1)))
		_ = __local_var_15_24
		var __t29 bool
		{
			if __local_var_15_24.Type == 9 && __local_var_15_24.IntVal == 930809136 && __local_var_15_24.UnsafePtr == nil {
				var __t_tag_28 struct {
					V0 int64
					V1 bool
				} = struct {
					V0 int64
					V1 bool
				}{int64(0), false}
				_ = __t_tag_28
				__t29 = !(__t_tag_28.V1)
				goto end_branch_29
			}
		}
		{
			var __t_and_27 bool = false
			if __local_var_15_24.Type == 9 && __local_var_15_24.IntVal == 930809136 && __local_var_15_24.UnsafePtr != nil {
				var __t_tag_26 struct {
					V0 int64
					V1 bool
				} = struct {
					V0 int64
					V1 bool
				}{int64(0), false}
				_ = __t_tag_26
				__t_and_27 = (__t_tag_26.V1) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_15_24.UnsafePtr).V0.IntVal) == (struct {
					V0 gopurs_runtime.Value
					V1 bool
				}{gopurs_runtime.Value{}, false}.V0.IntVal))
			}
			__t29 = __t_and_27
		}
	end_branch_29:
		result_16_25 := __t29
		_ = result_16_25
		var __t33 string
		{
			var __t_tag_31 struct {
				V0 int64
				V1 bool
			} = struct {
				V0 int64
				V1 bool
			}{int64(0), false}
			_ = __t_tag_31
			if __t_tag_31.V1 {
				__t33 = gopurs_runtime.ConcatString3("Expected: (Just ", Data_Show_ShowIntImpl(struct {
					V0 gopurs_runtime.Value
					V1 bool
				}{gopurs_runtime.Value{}, false}.V0.IntVal), ")\x0aActual:   ")
				goto end_branch_33
			}
		}
		{
			var __t_tag_32 struct {
				V0 int64
				V1 bool
			} = struct {
				V0 int64
				V1 bool
			}{int64(0), false}
			_ = __t_tag_32
			if !(__t_tag_32.V1) {
				__t33 = "Expected: Nothing\x0aActual:   "
				goto end_branch_33
			}
		}
		{
			__t33 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").StrVal()
		}
	end_branch_33:
		var __t34 string
		{
			if __local_var_15_24.Type == 9 && __local_var_15_24.IntVal == 930809136 && __local_var_15_24.UnsafePtr != nil {
				__t34 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_15_24.UnsafePtr).V0.IntVal), ")")
				goto end_branch_34
			}
		}
		{
			if __local_var_15_24.Type == 9 && __local_var_15_24.IntVal == 930809136 && __local_var_15_24.UnsafePtr == nil {
				__t34 = "Nothing"
				goto end_branch_34
			}
		}
		{
			__t34 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").StrVal()
		}
	end_branch_34:
		message_17_30 := gopurs_runtime.ConcatString(__t33, __t34)
		__local_var_18_35 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_30))
		_ = __local_var_18_35
		var __t38 gopurs_runtime.Value
		if (result_16_25) != (true) {
			__t38 = gopurs_runtime.Apply(__local_var_18_35, gopurs_runtime.Value{})
		} else {
			__t38 = Get_Data_Unit_unit()
		}
		_dollar___unused_19_37 := __t38
		_ = _dollar___unused_19_37
		_dollar___unused_19_36 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_17_30), gopurs_runtime.Bool(result_16_25), gopurs_runtime.Value{})
		_ = _dollar___unused_19_36
		negativeSaved_20_39 := gopurs_runtime.NewEffectRef(Call_Main_partialMaybe(gopurs_runtime.IntNegate(seed_2_1.IntVal)))
		refRd_st_41 := gopurs_runtime.AsEffectRef(negativeSaved_20_39)
		refRd_st_41.Mu.Lock()
		refRd_val_41 := refRd_st_41.Val
		refRd_st_41.Mu.Unlock()
		negativePartial_21_40 := refRd_val_41
		__local_var_22_42 := gopurs_runtime.Apply(negativePartial_21_40, gopurs_runtime.Int(int64(3)))
		_ = __local_var_22_42
		var __t44 bool
		{
			if __local_var_22_42.Type == 9 && __local_var_22_42.IntVal == 930809136 && __local_var_22_42.UnsafePtr == nil {
				__t44 = false
				goto end_branch_44
			}
		}
		{
			__t44 = (__local_var_22_42.Type == 9 && __local_var_22_42.IntVal == 930809136 && __local_var_22_42.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_22_42.UnsafePtr).V0.IntVal) == (int64(23)))
		}
	end_branch_44:
		result_23_43 := __t44
		_ = result_23_43
		var __t46 string
		{
			if __local_var_22_42.Type == 9 && __local_var_22_42.IntVal == 930809136 && __local_var_22_42.UnsafePtr != nil {
				__t46 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_22_42.UnsafePtr).V0.IntVal), ")")
				goto end_branch_46
			}
		}
		{
			if __local_var_22_42.Type == 9 && __local_var_22_42.IntVal == 930809136 && __local_var_22_42.UnsafePtr == nil {
				__t46 = "Nothing"
				goto end_branch_46
			}
		}
		{
			__t46 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_46:
		message_24_45 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(23)), ")\x0aActual:   ", __t46)
		__local_var_25_47 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_45))
		_ = __local_var_25_47
		var __t50 gopurs_runtime.Value
		if (result_23_43) != (true) {
			__t50 = gopurs_runtime.Apply(__local_var_25_47, gopurs_runtime.Value{})
		} else {
			__t50 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_49 := __t50
		_ = _dollar___unused_26_49
		_dollar___unused_26_48 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_24_45), gopurs_runtime.Bool(result_23_43), gopurs_runtime.Value{})
		_ = _dollar___unused_26_48
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
