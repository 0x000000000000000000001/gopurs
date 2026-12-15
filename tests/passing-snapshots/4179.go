package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3087288261 = struct {
	P_left  gopurs_runtime.Value
	P_right gopurs_runtime.Value
}

type GRec_Main_3103912477 = struct {
	P_a int64
	P_b int64
}

type GRec_Main_71318695 = struct {
	P_backref gopurs_runtime.Value
	P_x       int64
}

func Get_Main_identity1() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_identity1)
}

func Get_Main_identity2() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_identity2)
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
		return (x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr != nil) && ((y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(x_0.UnsafePtr).V0.StrVal()) == ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(y_1.UnsafePtr).V0.StrVal())))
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

var cache_Main_runtimeImport gopurs_runtime.Value
var once_Main_runtimeImport sync.Once

func Get_Main_runtimeImport() gopurs_runtime.Value {
	once_Main_runtimeImport.Do(func() {
		cache_Main_runtimeImport = gopurs_runtime.Apply2(Get_Main_runtimeImportImpl(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, Get_Data_Maybe_Just())
	})
	return cache_Main_runtimeImport
}

func Get_Main_runtimeImport__2128991624() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_runtimeImport__2128991624(__eta_norm_1_0_box.StrVal(), __eta_norm_0_1_box)
	})
}

func Get_Main_force() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_force)
}

func Get_Main_force__3600449186() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(f_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_force__3600449186(f_0_box))
	})
}

var cache_Main_bravo gopurs_runtime.Value = gopurs_runtime.Int(int64(1))

func Get_Main_bravo() gopurs_runtime.Value {
	return cache_Main_bravo
}

var cache_Main_alpha gopurs_runtime.Value
var once_Main_alpha sync.Once

func Get_Main_alpha() gopurs_runtime.Value {
	once_Main_alpha.Do(func() {
		cache_Main_alpha = BoxRec_Main_71318695(GRec_Main_71318695{gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(1))
		}), int64(1)})
	})
	return cache_Main_alpha
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_CustomAssert_assertThrowsImpl(), Get_Data_Unit_unit(), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var selfOwn_1_1_0 struct {
				P_a int64
				P_b int64
			}
			_ = selfOwn_1_1_0
			var selfOwn_1_1_0_cell *struct {
				P_a int64
				P_b int64
			}
			_ = selfOwn_1_1_0_cell
			// FALLBACK TCO: isLoop=false len=1
			selfOwn_1_1_0 = GRec_Main_3103912477{int64(1), (*selfOwn_1_1_0_cell).P_a}
			selfOwn_1_1_0_cell = &selfOwn_1_1_0
			return BoxRec_Main_3103912477(selfOwn_1_1_0)
		}))
		err_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_dollar___unused_2_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(((gopurs_runtime.Apply(Call_Data_String_CodeUnits_contains("interface conversion"), gopurs_runtime.NormalizeStringValue(err_1_2)).IntVal) != (0)) || (((gopurs_runtime.Apply(Call_Data_String_CodeUnits_contains("Attempt to read property"), gopurs_runtime.NormalizeStringValue(err_1_2)).IntVal) != (0)) || ((gopurs_runtime.Apply(Call_Data_String_CodeUnits_contains("nil pointer"), gopurs_runtime.NormalizeStringValue(err_1_2)).IntVal) != (0)))), gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		err2_3_4 := gopurs_runtime.Apply2(Get_CustomAssert_assertThrows(), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var j_4_5_1 gopurs_runtime.Value
			_ = j_4_5_1
			var j_4_5_1_cell *gopurs_runtime.Value
			_ = j_4_5_1_cell
			// FALLBACK TCO: isLoop=false len=4
			var h_4_6_2 gopurs_runtime.Value
			_ = h_4_6_2
			var h_4_6_2_cell *gopurs_runtime.Value
			_ = h_4_6_2_cell
			// FALLBACK TCO: isLoop=false len=4
			var g_4_7_3 gopurs_runtime.Value
			_ = g_4_7_3
			var g_4_7_3_cell *gopurs_runtime.Value
			_ = g_4_7_3_cell
			// FALLBACK TCO: isLoop=false len=4
			var f_4_8_4 struct {
				P_left  gopurs_runtime.Value
				P_right gopurs_runtime.Value
			}
			_ = f_4_8_4
			var f_4_8_4_cell *struct {
				P_left  gopurs_runtime.Value
				P_right gopurs_runtime.Value
			}
			_ = f_4_8_4_cell
			// FALLBACK TCO: isLoop=false len=4
			j_4_5_1 = gopurs_runtime.Func3(func(x_5 gopurs_runtime.Value, y_6 gopurs_runtime.Value, z_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Apply2(x_5, y_6, z_7), (*f_4_8_4_cell).P_left)
			})
			j_4_5_1_cell = &j_4_5_1
			h_4_6_2 = gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2((*j_4_5_1_cell), x_5, x_5)
			})
			h_4_6_2_cell = &h_4_6_2
			g_4_7_3 = gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.RecordGet(gopurs_runtime.Apply3((*j_4_5_1_cell), x_5, x_5, x_5), "right")
			})
			g_4_7_3_cell = &g_4_7_3
			f_4_8_4 = GRec_Main_3087288261{gopurs_runtime.Apply((*g_4_7_3_cell), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_5
			})), gopurs_runtime.Apply((*h_4_6_2_cell), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_5
			}))}
			f_4_8_4_cell = &f_4_8_4
			return BoxRec_Main_3087288261(f_4_8_4)
		}), gopurs_runtime.Value{})
		_dollar___unused_4_9 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(((gopurs_runtime.Apply(Call_Data_String_CodeUnits_contains("interface conversion"), gopurs_runtime.NormalizeStringValue(err2_3_4)).IntVal) != (0)) || (((gopurs_runtime.Apply(Call_Data_String_CodeUnits_contains("Attempt to read property"), gopurs_runtime.NormalizeStringValue(err2_3_4)).IntVal) != (0)) || ((gopurs_runtime.Apply(Call_Data_String_CodeUnits_contains("nil pointer"), gopurs_runtime.NormalizeStringValue(err2_3_4)).IntVal) != (0)))), gopurs_runtime.Value{})
		_ = _dollar___unused_4_9
		result_5_10 := (int64(1)) == (int64(1))
		_ = result_5_10
		message_6_11 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(1)))
		__local_var_7_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_11))
		_ = __local_var_7_12
		var __t15 gopurs_runtime.Value
		if (result_5_10) != (true) {
			__t15 = gopurs_runtime.Apply(__local_var_7_12, gopurs_runtime.Value{})
		} else {
			__t15 = Get_Data_Unit_unit()
		}
		_dollar___unused_8_14 := __t15
		_ = _dollar___unused_8_14
		__ffi_effect_arg_17 := message_6_11
		__ffi_effect_arg_18 := result_5_10
		_dollar___unused_8_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
		_ = _dollar___unused_8_13
		return gopurs_runtime.Apply(gopurs_runtime.Apply4(Get_Main_runtimeImportImpl(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, Get_Data_Maybe_Just(), gopurs_runtime.StrWithCodeUnits("InitializationError", 19), gopurs_runtime.Func(func(err3_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_10_19 := (err3_9.Type == 9 && err3_9.IntVal == 930809136 && err3_9.UnsafePtr == nil) != (true)
				_ = __local_var_10_19
				var __t21 string
				{
					if __local_var_10_19 {
						__t21 = "Expected: true\x0aActual:   true"
						goto end_branch_21
					}
				}
				{
					__t21 = "Expected: true\x0aActual:   false"
				}
			end_branch_21:
				message_11_20 := __t21
				__local_var_12_22 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_20))
				_ = __local_var_12_22
				var __t24 gopurs_runtime.Value
				if (__local_var_10_19) != (true) {
					__t24 = __local_var_12_22
				} else {
					__t24 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						return Get_Data_Unit_unit()
					})
				}
				__local_var_13_23 := __t24
				_dollar___unused_14_26 := gopurs_runtime.Apply(__local_var_13_23, gopurs_runtime.Value{})
				_ = _dollar___unused_14_26
				__ffi_effect_arg_28 := message_11_20
				__ffi_effect_arg_29 := __local_var_10_19
				_dollar___unused_14_25 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
				_ = _dollar___unused_14_25
				__ffi_effect_arg_31 := "Done"
				return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_31)
			})
		})), gopurs_runtime.Value{})
	})
}

func Call_Main_identity1(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_identity2(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_runtimeImport__2128991624(__eta_norm_1_0 string, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply4(Get_Main_runtimeImportImpl(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, Get_Data_Maybe_Just(), gopurs_runtime.Str(__eta_norm_1_0), __eta_norm_0_1)
}

func Call_Main_force(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(f_0, Get_Data_Unit_unit())
}

func Call_Main_force__3600449186(f_0 gopurs_runtime.Value) int64 {
	return gopurs_runtime.Apply(f_0, Get_Data_Unit_unit()).IntVal
}

func BoxRec_Main_3087288261(orig GRec_Main_3087288261) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, orig.P_left, orig.P_right)
}

func BoxRec_Main_3103912477(orig GRec_Main_3103912477) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_a), gopurs_runtime.Int(orig.P_b))
}

func BoxRec_Main_71318695(orig GRec_Main_71318695) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, orig.P_backref, gopurs_runtime.Int(orig.P_x))
}

func Get_Main_runtimeImportImpl() gopurs_runtime.Value {
	return _Gopurs_Main_RuntimeImportImpl
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("left", "right")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("a", "b")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("backref", "x")
