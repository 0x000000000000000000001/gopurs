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

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
}

type GRec_Main_71318695 = struct {
	P_backref gopurs_runtime.Value
	P_x       int64
}

var cache_Main_runtimeImport gopurs_runtime.Value
var once_Main_runtimeImport sync.Once

func Get_Main_runtimeImport() gopurs_runtime.Value {
	once_Main_runtimeImport.Do(func() {
		cache_Main_runtimeImport = gopurs_runtime.Apply2(Get_Main_runtimeImportImpl(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, Get_Data_Maybe_Just())
	})
	return cache_Main_runtimeImport
}

func Get_Main_force() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_force)
}

var cache_Main_bravo gopurs_runtime.Value
var once_Main_bravo sync.Once

func Get_Main_bravo() gopurs_runtime.Value {
	once_Main_bravo.Do(func() {
		cache_Main_bravo = gopurs_runtime.Int(Call_Main_force(gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(UnboxRec_Main_71318695(Get_Main_alpha()).P_x)
		})).IntVal)
	})
	return cache_Main_bravo
}

var cache_Main_alpha gopurs_runtime.Value
var once_Main_alpha sync.Once

func Get_Main_alpha() gopurs_runtime.Value {
	once_Main_alpha.Do(func() {
		cache_Main_alpha = BoxRec_Main_71318695(GRec_Main_71318695{gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Get_Main_bravo().IntVal)
		}), int64(1)})
	})
	return cache_Main_alpha
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_CustomAssert_assertThrows(), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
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
			selfOwn_1_1_0 = GRec_Main_3103912477{int64(1), Call_Main_force(gopurs_runtime.Func(func(v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int((*selfOwn_1_1_0_cell).P_a)
			})).IntVal}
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
				return gopurs_runtime.RecordDict2("left", "right", gopurs_runtime.Apply2(x_5, y_6, z_7), (*f_4_8_4_cell).P_left)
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
		_dollar___unused_5_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Get_Main_bravo().IntVal, int64(1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_10
		return gopurs_runtime.Apply3(Get_Main_runtimeImport(), gopurs_runtime.StrWithCodeUnits("InitializationError", 19), gopurs_runtime.Func(func(err3_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_7_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), BoxRec_Main_4106090606(GRec_Main_4106090606{((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Maybe_eqMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), err3_6, gopurs_runtime.Value{Type: 9, IntVal: 930809136}).IntVal) != (0)) != (true), true}))
				_dollar___unused_8_12 := gopurs_runtime.Apply(__local_var_7_11, gopurs_runtime.Value{})
				_ = _dollar___unused_8_12
				return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
			})
		}), gopurs_runtime.Value{})
	})
}

func Call_Main_force(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(f_0, Get_Data_Unit_unit())
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2737952170(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[bool])(unsafe.Pointer(in))
}

func UnboxRec_Main_71318695(orig gopurs_runtime.Value) GRec_Main_71318695 {
	_ = orig
	clone := struct {
		P_backref gopurs_runtime.Value
		P_x       int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "backref" && recordProjection_keys.K1 == "x" {
			clone.P_backref = recordProjection_value0
			clone.P_x = recordProjection_value1.IntVal
			return clone
		}
	}
	clone.P_backref = gopurs_runtime.RecordGet(orig, "backref")
	clone.P_x = gopurs_runtime.RecordGet(orig, "x").IntVal
	return clone
}

func BoxRec_Main_3087288261(orig GRec_Main_3087288261) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("left", "right", orig.P_left, orig.P_right)
}

func BoxRec_Main_3103912477(orig GRec_Main_3103912477) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("a", "b", gopurs_runtime.Int(orig.P_a), gopurs_runtime.Int(orig.P_b))
}

func BoxRec_Main_3451133678(orig GRec_Main_3451133678) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(orig.P_actual), gopurs_runtime.Int(orig.P_expected))
}

func BoxRec_Main_4106090606(orig GRec_Main_4106090606) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(orig.P_actual), gopurs_runtime.Bool(orig.P_expected))
}

func BoxRec_Main_71318695(orig GRec_Main_71318695) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("backref", "x", orig.P_backref, gopurs_runtime.Int(orig.P_x))
}

func Get_Main_runtimeImportImpl() gopurs_runtime.Value {
	return _Gopurs_Main_RuntimeImportImpl
}
