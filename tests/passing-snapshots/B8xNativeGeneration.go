package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

//go:noinline
func Get_Main_Packed() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 214700806, UnsafePtr: unsafe.Pointer((&Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

func Get_Main_unpack() gopurs_runtime.Value {
	return Get_Unsafe_Coerce_unsafeCoerce()
}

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

func Get_Main_runErased() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_runErased)
}

func Get_Main_runErased__2704168187() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runErased__2704168187(__eta_norm_0_0_box))
	})
}

func Get_Main_pack() gopurs_runtime.Value {
	return Get_Unsafe_Coerce_unsafeCoerce()
}

func Get_Main_pack__3800196234() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_pack__3800196234(Rebox_Main_1106105172_3409422644(gopurs_runtime.CoerceToStruct[Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value]](__eta_norm_0_0_box)))
	})
}

func Get_Main_mapErased() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_mapErased)
}

//go:noinline
func Get_Main_mapErased__4236014793() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_mapErased__4236014793(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(f_0_box), __eta_norm_0_1_box)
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
		result_4_4 := (__local_var_3_3) == (int64(66))
		_ = result_4_4
		message_5_5 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(66)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_3_3))
		__local_var_6_6 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_5))
		_ = __local_var_6_6
		var __t9 gopurs_runtime.Value
		if (result_4_4) != (true) {
			__t9 = gopurs_runtime.Apply(__local_var_6_6, gopurs_runtime.Value{})
		} else {
			__t9 = Get_Data_Unit_unit()
		}
		_dollar___unused_7_8 := __t9
		_ = _dollar___unused_7_8
		__ffi_effect_arg_11 := message_5_5
		__ffi_effect_arg_12 := result_4_4
		_dollar___unused_7_7 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_11, __ffi_effect_arg_12)
		_ = _dollar___unused_7_7
		fnRef_8_13 := gopurs_runtime.NewEffectRef(Get_Main_sumEleven())
		refRd_st_15 := gopurs_runtime.AsEffectRef(fnRef_8_13)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		fn_9_14 := refRd_val_15
		__local_var_10_16 := gopurs_runtime.Apply(gopurs_runtime.Apply10(fn_9_14, gopurs_runtime.Int(first_2_1.IntVal), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6)), gopurs_runtime.Int(int64(7)), gopurs_runtime.Int(int64(8)), gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(10))), gopurs_runtime.Int(int64(11))).IntVal
		result_11_17 := (__local_var_10_16) == (int64(66))
		_ = result_11_17
		message_12_18 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(66)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_10_16))
		__local_var_13_19 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_18))
		_ = __local_var_13_19
		var __t22 gopurs_runtime.Value
		if (result_11_17) != (true) {
			__t22 = gopurs_runtime.Apply(__local_var_13_19, gopurs_runtime.Value{})
		} else {
			__t22 = Get_Data_Unit_unit()
		}
		_dollar___unused_14_21 := __t22
		_ = _dollar___unused_14_21
		__ffi_effect_arg_24 := message_12_18
		__ffi_effect_arg_25 := result_11_17
		_dollar___unused_14_20 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_24, __ffi_effect_arg_25)
		_ = _dollar___unused_14_20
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

func Call_Main_runErased(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply((*Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0, (*Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V1)
}

func Call_Main_runErased__2704168187(__eta_norm_0_0 gopurs_runtime.Value) int64 {
	return gopurs_runtime.Apply((*Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value])(__eta_norm_0_0.UnsafePtr).V0, (*Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value])(__eta_norm_0_0.UnsafePtr).V1).IntVal
}

func Call_Main_pack__3800196234(__eta_norm_0_0 *Constructor_Main_Packed[int64, int64]) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 214700806, UnsafePtr: unsafe.Pointer(Rebox_Main_3409422644_1106105172(__eta_norm_0_0))}
}

func Call_Main_mapErased(f_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 214700806, UnsafePtr: unsafe.Pointer((&Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(f_0, gopurs_runtime.Apply((*Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0, x_2))
	}), (*Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V1}))}
}

func Call_Main_mapErased__4236014793(f_0 func(int64) int64, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 214700806, UnsafePtr: unsafe.Pointer((&Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(f_0(gopurs_runtime.Apply((*Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value])(__eta_norm_0_1.UnsafePtr).V0, x_2).IntVal))
	}), (*Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value])(__eta_norm_0_1.UnsafePtr).V1}))}
}

func Rebox_Main_1106105172_3409422644(in *Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Main_Packed[int64, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Packed[int64, int64]{}
	out.V0 = in.V0
	out.V1 = in.V1.IntVal
	return out
}

func Rebox_Main_3409422644_1106105172(in *Constructor_Main_Packed[int64, int64]) *Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Packed[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = in.V0
	out.V1 = gopurs_runtime.Int(in.V1)
	return out
}
