package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_alpha gopurs_runtime.Value
var once_Main_alpha sync.Once

func Get_Main_alpha() gopurs_runtime.Value {
	once_Main_alpha.Do(func() {
		cache_Main_alpha = gopurs_runtime.RecordDict2("backref", "x", gopurs_runtime.Func(func(_unused8_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Get_Main_bravo().IntVal)
		}), gopurs_runtime.Int(int64(1)))
	})
	return cache_Main_alpha
}

var cache_Main_bravo gopurs_runtime.Value
var once_Main_bravo sync.Once

func Get_Main_bravo() gopurs_runtime.Value {
	once_Main_bravo.Do(func() {
		cache_Main_bravo = gopurs_runtime.Int(gopurs_runtime.RecordGet(Get_Main_alpha(), "x").IntVal)
	})
	return cache_Main_bravo
}

var cache_Main_runtimeImport gopurs_runtime.Value
var once_Main_runtimeImport sync.Once

func Get_Main_runtimeImport() gopurs_runtime.Value {
	once_Main_runtimeImport.Do(func() {
		cache_Main_runtimeImport = gopurs_runtime.Apply2(Get_Main_runtimeImportImpl(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, Get_Data_Maybe_Just())
	})
	return cache_Main_runtimeImport
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_CustomAssert_assertThrows(), gopurs_runtime.Func(func(_unused5_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var selfOwn_1_1_0 gopurs_runtime.Value
			_ = selfOwn_1_1_0
			var selfOwn_1_1_0_cell *gopurs_runtime.Value
			_ = selfOwn_1_1_0_cell
			// FALLBACK TCO: isLoop=false len=1
			selfOwn_1_1_0 = gopurs_runtime.RecordDict2("a", "b", gopurs_runtime.Int(int64(1)), gopurs_runtime.RecordGet((*selfOwn_1_1_0_cell), "a"))
			selfOwn_1_1_0_cell = &selfOwn_1_1_0
			return selfOwn_1_1_0
		}))
		err_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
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
			var f_4_8_4 gopurs_runtime.Value
			_ = f_4_8_4
			var f_4_8_4_cell *gopurs_runtime.Value
			_ = f_4_8_4_cell
			// FALLBACK TCO: isLoop=false len=4
			h_4_5_1 = gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2((*j_4_6_2_cell), x_5, x_5)
			})
			h_4_5_1_cell = &h_4_5_1
			j_4_6_2 = gopurs_runtime.Func3(func(x_5 gopurs_runtime.Value, y_6 gopurs_runtime.Value, z_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.RecordDict2("left", "right", gopurs_runtime.Apply2(x_5, y_6, z_7), gopurs_runtime.RecordGet((*f_4_8_4_cell), "left"))
			})
			j_4_6_2_cell = &j_4_6_2
			g_4_7_3 = gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.RecordGet(gopurs_runtime.Apply3((*j_4_6_2_cell), x_5, x_5, x_5), "right")
			})
			g_4_7_3_cell = &g_4_7_3
			f_4_8_4 = gopurs_runtime.RecordDict2("left", "right", gopurs_runtime.Apply((*g_4_7_3_cell), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_5
			})), gopurs_runtime.Apply((*h_4_5_1_cell), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_5
			})))
			f_4_8_4_cell = &f_4_8_4
			return f_4_8_4
		}), gopurs_runtime.Value{})
		_unused65_4_9 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.StringContainsCU("interface conversion", err2_3_4.StrVal())) || ((gopurs_runtime.StringContainsCU("Attempt to read property", err2_3_4.StrVal())) || (gopurs_runtime.StringContainsCU("nil pointer", err2_3_4.StrVal())))), gopurs_runtime.Value{})
		_ = _unused65_4_9
		_unused70_5_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(Get_Main_alpha(), "x"), gopurs_runtime.Int(int64(1))), gopurs_runtime.Value{})
		_ = _unused70_5_10
		return gopurs_runtime.Apply3(Get_Main_runtimeImport(), gopurs_runtime.StrWithCodeUnits("InitializationError", 19), gopurs_runtime.Func(func(err3_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_7_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Maybe_eqMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), err3_6, gopurs_runtime.Value{Type: 9, IntVal: 930809136}).IntVal) != (0)) != (true)), gopurs_runtime.Bool(true)))
				_unused78_8_12 := gopurs_runtime.Apply(__local_var_7_11, gopurs_runtime.Value{})
				_ = _unused78_8_12
				__ffi_effect_arg_14 := "Done"
				return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_14)
			})
		}), gopurs_runtime.Value{})
	})
}

func Get_Main_runtimeImportImpl() gopurs_runtime.Value {
	return _Gopurs_Main_RuntimeImportImpl
}
