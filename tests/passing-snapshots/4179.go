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

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_disj() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolDisj()
}

func Get_Main_identity2() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_identity2)
}

func Get_Main_identity3() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_identity3)
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2867988789()
}

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2127306453()
}

func Get_Main_notEq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_notEq(Rebox_Main_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](x_0_box)), Rebox_Main_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](y_1_box))))
	})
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
		err_0_0 := gopurs_runtime.Apply3(Get_CustomAssert_assertThrowsImpl(), Get_Data_Unit_unit(), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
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
		_dollar___unused_1_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((Call_Data_Maybe_isJust(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply2(Get_Data_String_CodeUnits_indexOf(), gopurs_runtime.StrWithCodeUnits("interface conversion", 20), gopurs_runtime.NormalizeStringValue(err_0_0))))) || ((Call_Data_Maybe_isJust(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply2(Get_Data_String_CodeUnits_indexOf(), gopurs_runtime.StrWithCodeUnits("Attempt to read property", 24), gopurs_runtime.NormalizeStringValue(err_0_0))))) || (Call_Data_Maybe_isJust(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply2(Get_Data_String_CodeUnits_indexOf(), gopurs_runtime.StrWithCodeUnits("nil pointer", 11), gopurs_runtime.NormalizeStringValue(err_0_0))))))), gopurs_runtime.Value{})
		_ = _dollar___unused_1_2
		err2_2_3 := gopurs_runtime.Apply2(Get_CustomAssert_assertThrows(), gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var j_3_4_1 gopurs_runtime.Value
			_ = j_3_4_1
			var j_3_4_1_cell *gopurs_runtime.Value
			_ = j_3_4_1_cell
			// FALLBACK TCO: isLoop=false len=4
			var h_3_5_2 gopurs_runtime.Value
			_ = h_3_5_2
			var h_3_5_2_cell *gopurs_runtime.Value
			_ = h_3_5_2_cell
			// FALLBACK TCO: isLoop=false len=4
			var g_3_6_3 gopurs_runtime.Value
			_ = g_3_6_3
			var g_3_6_3_cell *gopurs_runtime.Value
			_ = g_3_6_3_cell
			// FALLBACK TCO: isLoop=false len=4
			var f_3_7_4 struct {
				P_left  gopurs_runtime.Value
				P_right gopurs_runtime.Value
			}
			_ = f_3_7_4
			var f_3_7_4_cell *struct {
				P_left  gopurs_runtime.Value
				P_right gopurs_runtime.Value
			}
			_ = f_3_7_4_cell
			// FALLBACK TCO: isLoop=false len=4
			j_3_4_1 = gopurs_runtime.Func3(func(x_4 gopurs_runtime.Value, y_5 gopurs_runtime.Value, z_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Apply2(x_4, y_5, z_6), (*f_3_7_4_cell).P_left)
			})
			j_3_4_1_cell = &j_3_4_1
			h_3_5_2 = gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2((*j_3_4_1_cell), x_4, x_4)
			})
			h_3_5_2_cell = &h_3_5_2
			g_3_6_3 = gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.RecordGet(gopurs_runtime.Apply3((*j_3_4_1_cell), x_4, x_4, x_4), "right")
			})
			g_3_6_3_cell = &g_3_6_3
			f_3_7_4 = GRec_Main_3087288261{gopurs_runtime.Apply((*g_3_6_3_cell), gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_4
			})), gopurs_runtime.Apply((*h_3_5_2_cell), gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_4
			}))}
			f_3_7_4_cell = &f_3_7_4
			return BoxRec_Main_3087288261(f_3_7_4)
		}), gopurs_runtime.Value{})
		_dollar___unused_3_8 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((Call_Data_Maybe_isJust(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply2(Get_Data_String_CodeUnits_indexOf(), gopurs_runtime.StrWithCodeUnits("interface conversion", 20), gopurs_runtime.NormalizeStringValue(err2_2_3))))) || ((Call_Data_Maybe_isJust(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply2(Get_Data_String_CodeUnits_indexOf(), gopurs_runtime.StrWithCodeUnits("Attempt to read property", 24), gopurs_runtime.NormalizeStringValue(err2_2_3))))) || (Call_Data_Maybe_isJust(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply2(Get_Data_String_CodeUnits_indexOf(), gopurs_runtime.StrWithCodeUnits("nil pointer", 11), gopurs_runtime.NormalizeStringValue(err2_2_3))))))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_8
		_dollar___unused_4_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", struct {
			P_actual   int64
			P_expected int64
		}{int64(1), int64(1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_9
		return gopurs_runtime.Apply(gopurs_runtime.Apply4(Get_Main_runtimeImportImpl(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, Get_Data_Maybe_Just(), gopurs_runtime.StrWithCodeUnits("InitializationError", 19), gopurs_runtime.Func(func(err3_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				_dollar___unused_6_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", struct {
					P_actual   bool
					P_expected bool
				}{(err3_5.Type == 9 && err3_5.IntVal == 930809136 && err3_5.UnsafePtr == nil) != (true), true}), gopurs_runtime.Value{})
				_ = _dollar___unused_6_10
				return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
			})
		})), gopurs_runtime.Value{})
	})
}

func Call_Main_identity2(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_identity3(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_notEq(x_0 *Constructor_Data_Maybe_Just[string], y_1 *Constructor_Data_Maybe_Just[string]) bool {
	{
		if x_0 == nil {
			return (y_1 == nil) != (true)
		}
	}
	{
		return ((x_0 != nil) && ((y_1 != nil) && (((x_0).V0) == ((y_1).V0)))) != (true)
	}
}

func Exec_Main_runtimeImport__2128991624(__eta_norm_1_0 string, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.Apply4(Get_Main_runtimeImportImpl(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, Get_Data_Maybe_Just(), gopurs_runtime.Str(__eta_norm_1_0), __eta_norm_0_1), gopurs_runtime.Value{})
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

func Rebox_Main_3094389156_742090555(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[string]{}
	out.V0 = in.V0.StrVal()
	return out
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
