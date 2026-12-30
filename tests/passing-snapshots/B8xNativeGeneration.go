package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

//go:noinline
func Get_Main_sumEleven() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(b_1_box gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(c_2_box gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(d_3_box gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Func(func(e_4_box gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Func(func(f_5_box gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Func(func(g_6_box gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Func(func(h_7_box gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.Func(func(i_8_box gopurs_runtime.Value) gopurs_runtime.Value {
										return gopurs_runtime.Func(func(j_9_box gopurs_runtime.Value) gopurs_runtime.Value {
											return gopurs_runtime.Func(func(k_10_box gopurs_runtime.Value) gopurs_runtime.Value {
												return gopurs_runtime.Int(Call_Main_sumEleven(a_0_box.IntVal, b_1_box.IntVal, c_2_box.IntVal, d_3_box.IntVal, e_4_box.IntVal, f_5_box.IntVal, g_6_box.IntVal, h_7_box.IntVal, i_8_box.IntVal, j_9_box.IntVal, k_10_box.IntVal))
											})
										})
									})
								})
							})
						})
					})
				})
			})
		})
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		input_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(1)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		first_2_1 := refRd_val_2
		__local_var_3_3 := Call_Main_sumEleven(first_2_1.IntVal, int64(2), int64(3), int64(4), int64(5), int64(6), int64(7), int64(8), int64(9), int64(10), int64(11))
		message_4_4 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(66)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_3_3))
		result_5_5 := (__local_var_3_3) == (int64(66))
		_ = result_5_5
		__local_var_6_6 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_4))
		_ = __local_var_6_6
		var __t9 gopurs_runtime.Value
		if (result_5_5) != (true) {
			__t9 = gopurs_runtime.Apply(__local_var_6_6, gopurs_runtime.Value{})
		} else {
			__t9 = Get_Data_Unit_unit()
		}
		_unused21_7_8 := __t9
		_ = _unused21_7_8
		__ffi_effect_arg_11 := message_4_4
		__ffi_effect_arg_12 := result_5_5
		_unused12_7_7 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_11, __ffi_effect_arg_12)
		_ = _unused12_7_7
		fnRef_8_13 := gopurs_runtime.NewEffectRef(Get_Main_sumEleven())
		refRd_st_15 := gopurs_runtime.AsEffectRef(fnRef_8_13)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		fn_9_14 := refRd_val_15
		__local_var_10_16 := gopurs_runtime.Apply(gopurs_runtime.Apply10(fn_9_14, gopurs_runtime.Int(first_2_1.IntVal), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6)), gopurs_runtime.Int(int64(7)), gopurs_runtime.Int(int64(8)), gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(10))), gopurs_runtime.Int(int64(11))).IntVal
		message_11_17 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(66)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_10_16))
		result_12_18 := (__local_var_10_16) == (int64(66))
		_ = result_12_18
		__local_var_13_19 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_17))
		_ = __local_var_13_19
		var __t22 gopurs_runtime.Value
		if (result_12_18) != (true) {
			__t22 = gopurs_runtime.Apply(__local_var_13_19, gopurs_runtime.Value{})
		} else {
			__t22 = Get_Data_Unit_unit()
		}
		_unused21_14_21 := __t22
		_ = _unused21_14_21
		__ffi_effect_arg_24 := message_11_17
		__ffi_effect_arg_25 := result_12_18
		_unused25_14_20 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_24, __ffi_effect_arg_25)
		_ = _unused25_14_20
		__ffi_effect_arg_27 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(44)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(44)))
		__ffi_effect_arg_28 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_27, __ffi_effect_arg_28)
		__ffi_effect_arg_30 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_30)
	})
}

type Constructor_Main_Packed[T_a any, T_b any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_a
}

type Constructor_Main_Marker[T_a any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d00610072006b00650072
func init() {
	gopurs_runtime.RegisterValueDict(185911708, "Constructor_Main_Marker")
}

func Call_Main_sumEleven(a_0 int64, b_1 int64, c_2 int64, d_3 int64, e_4 int64, f_5 int64, g_6 int64, h_7 int64, i_8 int64, j_9 int64, k_10 int64) int64 {
	return int64(((((((((((int32(a_0)) + (int32(b_1))) + (int32(c_2))) + (int32(d_3))) + (int32(e_4))) + (int32(f_5))) + (int32(g_6))) + (int32(h_7))) + (int32(i_8))) + (int32(j_9))) + (int32(k_10)))
}
