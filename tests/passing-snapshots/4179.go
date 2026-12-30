package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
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

var cache_Main_alpha gopurs_runtime.Value
var once_Main_alpha sync.Once

func Get_Main_alpha() gopurs_runtime.Value {
	once_Main_alpha.Do(func() {
		cache_Main_alpha = BoxRec_Main_71318695(GRec_Main_71318695{gopurs_runtime.Func(func(_unused8_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(1))
		}), int64(1)})
	})
	return cache_Main_alpha
}

var cache_Main_bravo gopurs_runtime.Value = gopurs_runtime.Int(int64(1))

func Get_Main_bravo() gopurs_runtime.Value {
	return cache_Main_bravo
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		err_1_2 := gopurs_runtime.Apply3(Get_CustomAssert_assertThrowsImpl(), Get_Data_Unit_unit(), gopurs_runtime.Func(func(_unused5_0 gopurs_runtime.Value) gopurs_runtime.Value {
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
		}), gopurs_runtime.Value{})
		_unused19_2_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.StringContainsCU("interface conversion", err_1_2.StrVal())) || ((gopurs_runtime.StringContainsCU("Attempt to read property", err_1_2.StrVal())) || (gopurs_runtime.StringContainsCU("nil pointer", err_1_2.StrVal())))), gopurs_runtime.Value{})
		_ = _unused19_2_3
		err2_3_4 := gopurs_runtime.Apply2(Get_CustomAssert_assertThrows(), gopurs_runtime.Func(func(_unused24_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var h_4_5_1 gopurs_runtime.Value
			_ = h_4_5_1
			var h_4_5_1_cell *gopurs_runtime.Value
			_ = h_4_5_1_cell
			// FALLBACK TCO: isLoop=false len=4
			var j_4_6_2 gopurs_runtime.Value
			_ = j_4_6_2
			var j_4_6_2_cell *gopurs_runtime.Value
			_ = j_4_6_2_cell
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
			h_4_5_1 = gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2((*j_4_6_2_cell), x_5, x_5)
			})
			h_4_5_1_cell = &h_4_5_1
			__unboxed_fn_9 := func(x_5 gopurs_runtime.Value, y_6 gopurs_runtime.Value, z_7 gopurs_runtime.Value) GRec_Main_3087288261 {
				return GRec_Main_3087288261{gopurs_runtime.Apply2(x_5, y_6, z_7), (*f_4_8_4_cell).P_left}
			}
			j_4_6_2 = gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(x_5 gopurs_runtime.Value, y_6 gopurs_runtime.Value, z_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return BoxRec_Main_3087288261(__unboxed_fn_9(x_5, y_6, z_7))
			}), __unboxed_fn_9)
			j_4_6_2_cell = &j_4_6_2
			g_4_7_3 = gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.RecordGet(gopurs_runtime.Apply3((*j_4_6_2_cell), x_5, x_5, x_5), "right")
			})
			g_4_7_3_cell = &g_4_7_3
			f_4_8_4 = GRec_Main_3087288261{gopurs_runtime.Apply((*g_4_7_3_cell), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_5
			})), gopurs_runtime.Apply((*h_4_5_1_cell), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_5
			}))}
			f_4_8_4_cell = &f_4_8_4
			return BoxRec_Main_3087288261(f_4_8_4)
		}), gopurs_runtime.Value{})
		_unused65_4_10 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.StringContainsCU("interface conversion", err2_3_4.StrVal())) || ((gopurs_runtime.StringContainsCU("Attempt to read property", err2_3_4.StrVal())) || (gopurs_runtime.StringContainsCU("nil pointer", err2_3_4.StrVal())))), gopurs_runtime.Value{})
		_ = _unused65_4_10
		message_5_11 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(1)))
		result_6_12 := (int64(1)) == (int64(1))
		_ = result_6_12
		__local_var_7_13 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_11))
		_ = __local_var_7_13
		var __t16 gopurs_runtime.Value
		if (result_6_12) != (true) {
			__t16 = gopurs_runtime.Apply(__local_var_7_13, gopurs_runtime.Value{})
		} else {
			__t16 = Get_Data_Unit_unit()
		}
		_unused21_8_15 := __t16
		_ = _unused21_8_15
		__ffi_effect_arg_18 := message_5_11
		__ffi_effect_arg_19 := result_6_12
		_unused70_8_14 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_18, __ffi_effect_arg_19)
		_ = _unused70_8_14
		return gopurs_runtime.Apply(gopurs_runtime.Apply4(Get_Main_runtimeImportImpl(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, Get_Data_Maybe_Just(), gopurs_runtime.StrWithCodeUnits("InitializationError", 19), gopurs_runtime.Func(func(err3_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_10_20 := (err3_9.Type == 9 && err3_9.IntVal == 930809136 && err3_9.UnsafePtr == nil) != (true)
				_ = __local_var_10_20
				var __t22 string
				{
					if __local_var_10_20 {
						__t22 = "Expected: true\x0aActual:   true"
						goto end_branch_22
					}
				}
				{
					__t22 = "Expected: true\x0aActual:   false"
				}
			end_branch_22:
				message_11_21 := __t22
				__local_var_12_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_21))
				_ = __local_var_12_23
				var __t25 gopurs_runtime.Value
				if (__local_var_10_20) != (true) {
					__t25 = __local_var_12_23
				} else {
					__t25 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						return Get_Data_Unit_unit()
					})
				}
				__local_var_13_24 := __t25
				_unused21_14_27 := gopurs_runtime.Apply(__local_var_13_24, gopurs_runtime.Value{})
				_ = _unused21_14_27
				__ffi_effect_arg_29 := message_11_21
				__ffi_effect_arg_30 := __local_var_10_20
				_unused78_14_26 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_29, __ffi_effect_arg_30)
				_ = _unused78_14_26
				__ffi_effect_arg_32 := "Done"
				return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_32)
			})
		})), gopurs_runtime.Value{})
	})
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
