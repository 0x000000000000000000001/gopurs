package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1761247651 = struct {
	P_retained string
}

type GRec_Main_2694069982 = struct {
	P_active bool
	P_before float64
	P_id     int64
	P_name   string
	P_nested GRec_Main_1761247651
}

type GRec_Main_2767016185 = struct {
	P_active bool
	P_extra  int64
	P_id     int64
	P_name   string
}

type GRec_Main_2892032524 = struct {
	P_active bool
	P_id     int64
	P_name   string
	P_tail   bool
	P_values []int64
	P_z      string
}

var cache_Main__dollar_cse_0 gopurs_runtime.Value
var once_Main__dollar_cse_0 sync.Once

func Get_Main__dollar_cse_0() gopurs_runtime.Value {
	once_Main__dollar_cse_0.Do(func() {
		cache_Main__dollar_cse_0 = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_0
}

var cache_Main__dollar_cse_7 gopurs_runtime.Value
var once_Main__dollar_cse_7 sync.Once

func Get_Main__dollar_cse_7() gopurs_runtime.Value {
	once_Main__dollar_cse_7.Do(func() {
		cache_Main__dollar_cse_7 = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_7
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("name", 4)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_cse_64 gopurs_runtime.Value
var once_Main__dollar_cse_64 sync.Once

func Get_Main__dollar_cse_64() gopurs_runtime.Value {
	once_Main__dollar_cse_64.Do(func() {
		cache_Main__dollar_cse_64 = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))})
	})
	return cache_Main__dollar_cse_64
}

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("id", 2)
		})}))}
	})
	return cache_Main__dollar_dict_2
}

var cache_Main__dollar_cse_32 gopurs_runtime.Value
var once_Main__dollar_cse_32 sync.Once

func Get_Main__dollar_cse_32() gopurs_runtime.Value {
	once_Main__dollar_cse_32.Do(func() {
		cache_Main__dollar_cse_32 = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))})
	})
	return cache_Main__dollar_cse_32
}

var cache_Main__dollar_dict_4 gopurs_runtime.Value
var once_Main__dollar_dict_4 sync.Once

func Get_Main__dollar_dict_4() gopurs_runtime.Value {
	once_Main__dollar_dict_4.Do(func() {
		cache_Main__dollar_dict_4 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("extra", 5)
		})}))}
	})
	return cache_Main__dollar_dict_4
}

var cache_Main__dollar_dict_6 gopurs_runtime.Value
var once_Main__dollar_dict_6 sync.Once

func Get_Main__dollar_dict_6() gopurs_runtime.Value {
	once_Main__dollar_dict_6.Do(func() {
		cache_Main__dollar_dict_6 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("active", 6)
		})}))}
	})
	return cache_Main__dollar_dict_6
}

func Call_Main__dollar_cse_29___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (((gopurs_runtime.RecordGet(ra_0, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_1, "active").IntVal) != (0))) && (((gopurs_runtime.RecordGet(ra_0, "extra").IntVal) == (gopurs_runtime.RecordGet(rb_1, "extra").IntVal)) && (((gopurs_runtime.RecordGet(ra_0, "id").IntVal) == (gopurs_runtime.RecordGet(rb_1, "id").IntVal)) && ((gopurs_runtime.RecordGet(ra_0, "name").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "name").StrVal()))))
}

var cache_Main__dollar_cse_29 gopurs_runtime.Value
var once_Main__dollar_cse_29 sync.Once

func Get_Main__dollar_cse_29() gopurs_runtime.Value {
	once_Main__dollar_cse_29.Do(func() {
		cache_Main__dollar_cse_29 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_cse_29___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_cse_29
}

var cache_Main__dollar_cse_30 gopurs_runtime.Value
var once_Main__dollar_cse_30 sync.Once

func Get_Main__dollar_cse_30() gopurs_runtime.Value {
	once_Main__dollar_cse_30.Do(func() {
		cache_Main__dollar_cse_30 = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))})
	})
	return cache_Main__dollar_cse_30
}

var cache_Main__dollar_cse_41 gopurs_runtime.Value
var once_Main__dollar_cse_41 sync.Once

func Get_Main__dollar_cse_41() gopurs_runtime.Value {
	once_Main__dollar_cse_41.Do(func() {
		cache_Main__dollar_cse_41 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_0())
	})
	return cache_Main__dollar_cse_41
}

var cache_Main__dollar_dict_14 gopurs_runtime.Value
var once_Main__dollar_dict_14 sync.Once

func Get_Main__dollar_dict_14() gopurs_runtime.Value {
	once_Main__dollar_dict_14.Do(func() {
		cache_Main__dollar_dict_14 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("nested", 6)
		})}))}
	})
	return cache_Main__dollar_dict_14
}

var cache_Main__dollar_dict_15 gopurs_runtime.Value
var once_Main__dollar_dict_15 sync.Once

func Get_Main__dollar_dict_15() gopurs_runtime.Value {
	once_Main__dollar_dict_15.Do(func() {
		cache_Main__dollar_dict_15 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("retained", 8)
		})}))}
	})
	return cache_Main__dollar_dict_15
}

func Call_Main__dollar_dict_17___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (gopurs_runtime.RecordGet(ra_0, "retained").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "retained").StrVal())
}

var cache_Main__dollar_dict_17 gopurs_runtime.Value
var once_Main__dollar_dict_17 sync.Once

func Get_Main__dollar_dict_17() gopurs_runtime.Value {
	once_Main__dollar_dict_17.Do(func() {
		cache_Main__dollar_dict_17 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_dict_17___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_dict_17
}

var cache_Main__dollar_dict_21 gopurs_runtime.Value
var once_Main__dollar_dict_21 sync.Once

func Get_Main__dollar_dict_21() gopurs_runtime.Value {
	once_Main__dollar_dict_21.Do(func() {
		cache_Main__dollar_dict_21 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("before", 6)
		})}))}
	})
	return cache_Main__dollar_dict_21
}

func Call_Main__dollar_cse_62___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (((gopurs_runtime.RecordGet(ra_0, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_1, "active").IntVal) != (0))) && (((gopurs_runtime.RecordGet(ra_0, "before").FloatVal()) == (gopurs_runtime.RecordGet(rb_1, "before").FloatVal())) && (((gopurs_runtime.RecordGet(ra_0, "id").IntVal) == (gopurs_runtime.RecordGet(rb_1, "id").IntVal)) && (((gopurs_runtime.RecordGet(ra_0, "name").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "name").StrVal())) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "nested"), "retained").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "nested"), "retained").StrVal())))))
}

var cache_Main__dollar_cse_62 gopurs_runtime.Value
var once_Main__dollar_cse_62 sync.Once

func Get_Main__dollar_cse_62() gopurs_runtime.Value {
	once_Main__dollar_cse_62.Do(func() {
		cache_Main__dollar_cse_62 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_cse_62___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_cse_62
}

var cache_Main__dollar_dict_26 gopurs_runtime.Value
var once_Main__dollar_dict_26 sync.Once

func Get_Main__dollar_dict_26() gopurs_runtime.Value {
	once_Main__dollar_dict_26.Do(func() {
		cache_Main__dollar_dict_26 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_1())
	})
	return cache_Main__dollar_dict_26
}

var cache_Main__dollar_cse_75 gopurs_runtime.Value
var once_Main__dollar_cse_75 sync.Once

func Get_Main__dollar_cse_75() gopurs_runtime.Value {
	once_Main__dollar_cse_75.Do(func() {
		cache_Main__dollar_cse_75 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_2())
	})
	return cache_Main__dollar_cse_75
}

var cache_Main__dollar_dict_33 gopurs_runtime.Value
var once_Main__dollar_dict_33 sync.Once

func Get_Main__dollar_dict_33() gopurs_runtime.Value {
	once_Main__dollar_dict_33.Do(func() {
		cache_Main__dollar_dict_33 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("z", 1)
		})}))}
	})
	return cache_Main__dollar_dict_33
}

var cache_Main__dollar_dict_35 gopurs_runtime.Value
var once_Main__dollar_dict_35 sync.Once

func Get_Main__dollar_dict_35() gopurs_runtime.Value {
	once_Main__dollar_dict_35.Do(func() {
		cache_Main__dollar_dict_35 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("values", 6)
		})}))}
	})
	return cache_Main__dollar_dict_35
}

var cache_Main__dollar_dict_36 gopurs_runtime.Value
var once_Main__dollar_dict_36 sync.Once

func Get_Main__dollar_dict_36() gopurs_runtime.Value {
	once_Main__dollar_dict_36.Do(func() {
		cache_Main__dollar_dict_36 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main__dollar_dict_36
}

var cache_Main__dollar_dict_38 gopurs_runtime.Value
var once_Main__dollar_dict_38 sync.Once

func Get_Main__dollar_dict_38() gopurs_runtime.Value {
	once_Main__dollar_dict_38.Do(func() {
		cache_Main__dollar_dict_38 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("tail", 4)
		})}))}
	})
	return cache_Main__dollar_dict_38
}

var cache_Main__dollar_cse_100 gopurs_runtime.Value
var once_Main__dollar_cse_100 sync.Once

func Get_Main__dollar_cse_100() gopurs_runtime.Value {
	once_Main__dollar_cse_100.Do(func() {
		cache_Main__dollar_cse_100 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2207458605_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_2892032524]{1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_1, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "active").IntVal) != (0))) && (((gopurs_runtime.RecordGet(ra_1, "id").IntVal) == (gopurs_runtime.RecordGet(rb_2, "id").IntVal)) && (((gopurs_runtime.RecordGet(ra_1, "name").StrVal()) == (gopurs_runtime.RecordGet(rb_2, "name").StrVal())) && ((((gopurs_runtime.RecordGet(ra_1, "tail").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "tail").IntVal) != (0))) && (((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(ra_1, "values"), gopurs_runtime.RecordGet(rb_2, "values")).IntVal) != (0)) && ((gopurs_runtime.RecordGet(ra_1, "z").StrVal()) == (gopurs_runtime.RecordGet(rb_2, "z").StrVal())))))))
			})})))}
		}()
	})
	return cache_Main__dollar_cse_100
}

var cache_Main__dollar_dict_45 gopurs_runtime.Value
var once_Main__dollar_dict_45 sync.Once

func Get_Main__dollar_dict_45() gopurs_runtime.Value {
	once_Main__dollar_dict_45.Do(func() {
		cache_Main__dollar_dict_45 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main__dollar_dict_45
}

var cache_Main__dollar_cse_115 gopurs_runtime.Value
var once_Main__dollar_cse_115 sync.Once

func Get_Main__dollar_cse_115() gopurs_runtime.Value {
	once_Main__dollar_cse_115.Do(func() {
		cache_Main__dollar_cse_115 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_4())
	})
	return cache_Main__dollar_cse_115
}

func Get_Main_makeA() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2767016185(Call_Main_makeA(n_0_box.IntVal))
	})
}

func Get_Main_makeB() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2694069982(Call_Main_makeB(n_0_box.IntVal))
	})
}

func Get_Main_makeC() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2892032524(Call_Main_makeC(n_0_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(5)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		aRef_3_3 := gopurs_runtime.NewEffectRef(BoxRec_Main_2767016185(Call_Main_makeA(seed_2_1.IntVal)))
		bRef_4_4 := gopurs_runtime.NewEffectRef(BoxRec_Main_2694069982(Call_Main_makeB(seed_2_1.IntVal)))
		cRef_5_5 := gopurs_runtime.NewEffectRef(BoxRec_Main_2892032524(Call_Main_makeC(seed_2_1.IntVal)))
		refRd_st_7 := gopurs_runtime.AsEffectRef(aRef_3_3)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		a_6_6 := refRd_val_7
		refRd_st_9 := gopurs_runtime.AsEffectRef(bRef_4_4)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		b_7_8 := refRd_val_9
		_ = b_7_8
		refRd_st_11 := gopurs_runtime.AsEffectRef(cRef_5_5)
		refRd_st_11.Mu.Lock()
		refRd_val_11 := refRd_st_11.Val
		refRd_st_11.Mu.Unlock()
		c_8_10 := refRd_val_11
		_ = c_8_10
		__local_var_9_12 := Call_Worker_score(UnboxRec_Main_1632667294(a_6_6))
		message_10_13 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2851)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_9_12))
		result_11_14 := (__local_var_9_12) == (int64(2851))
		_ = result_11_14
		__local_var_12_15 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_13))
		_ = __local_var_12_15
		var __t18 gopurs_runtime.Value
		if (result_11_14) != (true) {
			__t18 = gopurs_runtime.Apply(__local_var_12_15, gopurs_runtime.Value{})
		} else {
			__t18 = Get_Data_Unit_unit()
		}
		_unused21_13_17 := __t18
		_ = _unused21_13_17
		__ffi_effect_arg_20 := message_10_13
		__ffi_effect_arg_21 := result_11_14
		_unused37_13_16 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_20, __ffi_effect_arg_21)
		_ = _unused37_13_16
		__local_var_14_22 := Call_Worker_score(UnboxRec_Main_1632667294(b_7_8))
		message_15_23 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-195)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_14_22))
		result_16_24 := (__local_var_14_22) == (int64(-195))
		_ = result_16_24
		__local_var_17_25 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_23))
		_ = __local_var_17_25
		var __t28 gopurs_runtime.Value
		if (result_16_24) != (true) {
			__t28 = gopurs_runtime.Apply(__local_var_17_25, gopurs_runtime.Value{})
		} else {
			__t28 = Get_Data_Unit_unit()
		}
		_unused21_18_27 := __t28
		_ = _unused21_18_27
		__ffi_effect_arg_30 := message_15_23
		__ffi_effect_arg_31 := result_16_24
		_unused43_18_26 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_30, __ffi_effect_arg_31)
		_ = _unused43_18_26
		__local_var_19_32 := Call_Worker_score(UnboxRec_Main_1632667294(c_8_10))
		message_20_33 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2851)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_19_32))
		result_21_34 := (__local_var_19_32) == (int64(2851))
		_ = result_21_34
		__local_var_22_35 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_33))
		_ = __local_var_22_35
		var __t38 gopurs_runtime.Value
		if (result_21_34) != (true) {
			__t38 = gopurs_runtime.Apply(__local_var_22_35, gopurs_runtime.Value{})
		} else {
			__t38 = Get_Data_Unit_unit()
		}
		_unused21_23_37 := __t38
		_ = _unused21_23_37
		__ffi_effect_arg_40 := message_20_33
		__ffi_effect_arg_41 := result_21_34
		_unused49_23_36 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_40, __ffi_effect_arg_41)
		_ = _unused49_23_36
		a2_24_42 := gopurs_runtime.RecordUpdate1(a_6_6, "id", gopurs_runtime.Int(int64(9)))
		b2_25_43 := gopurs_runtime.RecordUpdate1(b_7_8, "name", gopurs_runtime.StrWithCodeUnits("alpha", 5))
		_ = b2_25_43
		c2_26_44 := gopurs_runtime.RecordUpdate1(c_8_10, "active", gopurs_runtime.Bool(false))
		_ = c2_26_44
		__local_var_27_45 := Call_Worker_score(UnboxRec_Main_1632667294(a2_24_42))
		message_28_46 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(4435)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_27_45))
		result_29_47 := (__local_var_27_45) == (int64(4435))
		_ = result_29_47
		__local_var_30_48 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_46))
		_ = __local_var_30_48
		var __t51 gopurs_runtime.Value
		if (result_29_47) != (true) {
			__t51 = gopurs_runtime.Apply(__local_var_30_48, gopurs_runtime.Value{})
		} else {
			__t51 = Get_Data_Unit_unit()
		}
		_unused21_31_50 := __t51
		_ = _unused21_31_50
		__ffi_effect_arg_53 := message_28_46
		__ffi_effect_arg_54 := result_29_47
		_unused64_31_49 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_53, __ffi_effect_arg_54)
		_ = _unused64_31_49
		__local_var_32_55 := Call_Worker_score(UnboxRec_Main_1632667294(b2_25_43))
		message_33_56 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1057)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_32_55))
		result_34_57 := (__local_var_32_55) == (int64(1057))
		_ = result_34_57
		__local_var_35_58 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_56))
		_ = __local_var_35_58
		var __t61 gopurs_runtime.Value
		if (result_34_57) != (true) {
			__t61 = gopurs_runtime.Apply(__local_var_35_58, gopurs_runtime.Value{})
		} else {
			__t61 = Get_Data_Unit_unit()
		}
		_unused21_36_60 := __t61
		_ = _unused21_36_60
		__ffi_effect_arg_63 := message_33_56
		__ffi_effect_arg_64 := result_34_57
		_unused70_36_59 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_63, __ffi_effect_arg_64)
		_ = _unused70_36_59
		__local_var_37_65 := Call_Worker_score(UnboxRec_Main_1632667294(c2_26_44))
		message_38_66 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1057)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_37_65))
		result_39_67 := (__local_var_37_65) == (int64(1057))
		_ = result_39_67
		__local_var_40_68 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_66))
		_ = __local_var_40_68
		var __t71 gopurs_runtime.Value
		if (result_39_67) != (true) {
			__t71 = gopurs_runtime.Apply(__local_var_40_68, gopurs_runtime.Value{})
		} else {
			__t71 = Get_Data_Unit_unit()
		}
		_unused21_41_70 := __t71
		_ = _unused21_41_70
		__ffi_effect_arg_73 := message_38_66
		__ffi_effect_arg_74 := result_39_67
		_unused76_41_69 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_73, __ffi_effect_arg_74)
		_ = _unused76_41_69
		refRd_st_76 := gopurs_runtime.AsEffectRef(aRef_3_3)
		refRd_st_76.Mu.Lock()
		refRd_val_76 := refRd_st_76.Val
		refRd_st_76.Mu.Unlock()
		savedA_42_75 := refRd_val_76
		refRd_st_78 := gopurs_runtime.AsEffectRef(bRef_4_4)
		refRd_st_78.Mu.Lock()
		refRd_val_78 := refRd_st_78.Val
		refRd_st_78.Mu.Unlock()
		savedB_43_77 := refRd_val_78
		_ = savedB_43_77
		refRd_st_80 := gopurs_runtime.AsEffectRef(cRef_5_5)
		refRd_st_80.Mu.Lock()
		refRd_val_80 := refRd_st_80.Val
		refRd_st_80.Mu.Unlock()
		savedC_44_79 := refRd_val_80
		_ = savedC_44_79
		__callback_fn_82 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_83 := a_6_6
		__callback_fn_84 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_85 := savedA_42_75
		message_45_81 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_82, __callback_arg_83).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_84, __callback_arg_85).StrVal())
		result_46_86 := (((gopurs_runtime.RecordGet(savedA_42_75, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(a_6_6, "active").IntVal) != (0))) && (((gopurs_runtime.RecordGet(savedA_42_75, "extra").IntVal) == (gopurs_runtime.RecordGet(a_6_6, "extra").IntVal)) && (((gopurs_runtime.RecordGet(savedA_42_75, "id").IntVal) == (gopurs_runtime.RecordGet(a_6_6, "id").IntVal)) && ((gopurs_runtime.RecordGet(savedA_42_75, "name").StrVal()) == (gopurs_runtime.RecordGet(a_6_6, "name").StrVal()))))
		_ = result_46_86
		__local_var_47_87 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_81))
		_ = __local_var_47_87
		var __t90 gopurs_runtime.Value
		if (result_46_86) != (true) {
			__t90 = gopurs_runtime.Apply(__local_var_47_87, gopurs_runtime.Value{})
		} else {
			__t90 = Get_Data_Unit_unit()
		}
		_unused21_48_89 := __t90
		_ = _unused21_48_89
		__ffi_effect_arg_92 := message_45_81
		__ffi_effect_arg_93 := result_46_86
		_unused93_48_88 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_92, __ffi_effect_arg_93)
		_ = _unused93_48_88
		__callback_fn_95 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_21()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_14()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_15()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_96 := b_7_8
		__callback_fn_97 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_21()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_14()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_15()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_98 := savedB_43_77
		message_49_94 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_95, __callback_arg_96).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_97, __callback_arg_98).StrVal())
		result_50_99 := (((gopurs_runtime.RecordGet(savedB_43_77, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(b_7_8, "active").IntVal) != (0))) && (((gopurs_runtime.RecordGet(savedB_43_77, "before").FloatVal()) == (gopurs_runtime.RecordGet(b_7_8, "before").FloatVal())) && (((gopurs_runtime.RecordGet(savedB_43_77, "id").IntVal) == (gopurs_runtime.RecordGet(b_7_8, "id").IntVal)) && (((gopurs_runtime.RecordGet(savedB_43_77, "name").StrVal()) == (gopurs_runtime.RecordGet(b_7_8, "name").StrVal())) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(savedB_43_77, "nested"), "retained").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(b_7_8, "nested"), "retained").StrVal())))))
		_ = result_50_99
		__local_var_51_100 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_49_94))
		_ = __local_var_51_100
		var __t103 gopurs_runtime.Value
		if (result_50_99) != (true) {
			__t103 = gopurs_runtime.Apply(__local_var_51_100, gopurs_runtime.Value{})
		} else {
			__t103 = Get_Data_Unit_unit()
		}
		_unused21_52_102 := __t103
		_ = _unused21_52_102
		__ffi_effect_arg_105 := message_49_94
		__ffi_effect_arg_106 := result_50_99
		_unused98_52_101 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_105, __ffi_effect_arg_106)
		_ = _unused98_52_101
		__callback_fn_108 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_38()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_35()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_45()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_109 := c_8_10
		__callback_fn_110 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_38()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_35()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_45()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_111 := savedC_44_79
		message_53_107 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_108, __callback_arg_109).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_110, __callback_arg_111).StrVal())
		_ = message_53_107
		var __t_and_118 bool = false
		if ((gopurs_runtime.RecordGet(savedC_44_79, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(c_8_10, "active").IntVal) != (0)) {
			var __t_and_117 bool = false
			if (gopurs_runtime.RecordGet(savedC_44_79, "id").IntVal) == (gopurs_runtime.RecordGet(c_8_10, "id").IntVal) {
				var __t_and_116 bool = false
				if (gopurs_runtime.RecordGet(savedC_44_79, "name").StrVal()) == (gopurs_runtime.RecordGet(c_8_10, "name").StrVal()) {
					var __t_and_115 bool = false
					if ((gopurs_runtime.RecordGet(savedC_44_79, "tail").IntVal) != (0)) == ((gopurs_runtime.RecordGet(c_8_10, "tail").IntVal) != (0)) {
						arrayEq_arg_113 := gopurs_runtime.RecordGet(savedC_44_79, "values")
						_ = arrayEq_arg_113
						arrayEq_arg_114 := gopurs_runtime.RecordGet(c_8_10, "values")
						_ = arrayEq_arg_114
						__t_and_115 = (func() bool {
							arrayEq_leftValue := arrayEq_arg_113
							arrayEq_rightValue := arrayEq_arg_114
							if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
								return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
							} else {
								return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							}
							return true
						}()) && ((gopurs_runtime.RecordGet(savedC_44_79, "z").StrVal()) == (gopurs_runtime.RecordGet(c_8_10, "z").StrVal()))
					}
					__t_and_116 = __t_and_115
				}
				__t_and_117 = __t_and_116
			}
			__t_and_118 = __t_and_117
		}
		result_54_112 := __t_and_118
		_ = result_54_112
		__local_var_55_119 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_107))
		_ = __local_var_55_119
		var __t122 gopurs_runtime.Value
		if (result_54_112) != (true) {
			__t122 = gopurs_runtime.Apply(__local_var_55_119, gopurs_runtime.Value{})
		} else {
			__t122 = Get_Data_Unit_unit()
		}
		_unused21_56_121 := __t122
		_ = _unused21_56_121
		__ffi_effect_arg_124 := message_53_107
		__ffi_effect_arg_125 := result_54_112
		_unused103_56_120 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_124, __ffi_effect_arg_125)
		_ = _unused103_56_120
		message_57_126 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "extra")
		}(a2_24_42).IntVal))
		result_58_127 := (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "extra")
		}(a2_24_42).IntVal) == (int64(42))
		_ = result_58_127
		__local_var_59_128 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_57_126))
		_ = __local_var_59_128
		var __t131 gopurs_runtime.Value
		if (result_58_127) != (true) {
			__t131 = gopurs_runtime.Apply(__local_var_59_128, gopurs_runtime.Value{})
		} else {
			__t131 = Get_Data_Unit_unit()
		}
		_unused21_60_130 := __t131
		_ = _unused21_60_130
		__ffi_effect_arg_133 := message_57_126
		__ffi_effect_arg_134 := result_58_127
		_unused110_60_129 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_133, __ffi_effect_arg_134)
		_ = _unused110_60_129
		__local_var_61_135 := GRec_Main_1761247651{"keep"}
		__callback_fn_137 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_15()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show")
		__callback_arg_138 := __local_var_61_135
		__callback_fn_139 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_15()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show")
		__callback_arg_140 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord5 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData5)(_rec.UnsafePtr)
				if (_d.RecordKeys5) == (Get___gopurs_record_keys_Main_1()) {
					return _d.V4
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}(b2_25_43)
		message_62_136 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1761247651) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_138)
			}
			return gopurs_runtime.Apply(__callback_fn_137, func() gopurs_runtime.Value {
				orig := __callback_arg_138
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_retained))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_1761247651) gopurs_runtime.Value](__callback_fn_137)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_139, __callback_arg_140).StrVal())
		result_63_141 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord5 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData5)(_rec.UnsafePtr)
				if (_d.RecordKeys5) == (Get___gopurs_record_keys_Main_1()) {
					return _d.V4
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}(b2_25_43), "retained").StrVal()) == (__local_var_61_135.P_retained)
		_ = result_63_141
		__local_var_64_142 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_62_136))
		_ = __local_var_64_142
		var __t145 gopurs_runtime.Value
		if (result_63_141) != (true) {
			__t145 = gopurs_runtime.Apply(__local_var_64_142, gopurs_runtime.Value{})
		} else {
			__t145 = Get_Data_Unit_unit()
		}
		_unused21_65_144 := __t145
		_ = _unused21_65_144
		__ffi_effect_arg_147 := message_62_136
		__ffi_effect_arg_148 := result_63_141
		_unused117_65_143 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_147, __ffi_effect_arg_148)
		_ = _unused117_65_143
		__local_var_66_149 := []int64{int64(1), int64(2), int64(3)}
		message_67_150 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_66_149)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (4 < len(_d.Vals)) {
					return (_d.Vals)[4]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "values")
		}(c2_26_44)).StrVal())
		arrayEq_arg_152 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (4 < len(_d.Vals)) {
					return (_d.Vals)[4]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "values")
		}(c2_26_44)
		_ = arrayEq_arg_152
		arrayEq_arg_153 := __local_var_66_149
		_ = arrayEq_arg_153
		result_68_151 := func() bool {
			arrayEq_leftValue := arrayEq_arg_152
			arrayEq_rightValue := arrayEq_arg_153
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_68_151
		__local_var_69_154 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_67_150))
		_ = __local_var_69_154
		var __t157 gopurs_runtime.Value
		if (result_68_151) != (true) {
			__t157 = gopurs_runtime.Apply(__local_var_69_154, gopurs_runtime.Value{})
		} else {
			__t157 = Get_Data_Unit_unit()
		}
		_unused21_70_156 := __t157
		_ = _unused21_70_156
		__ffi_effect_arg_159 := message_67_150
		__ffi_effect_arg_160 := result_68_151
		_unused125_70_155 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_159, __ffi_effect_arg_160)
		_ = _unused125_70_155
		var __t162 string
		{
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
					if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (3 < len(_d.Vals)) {
						return (_d.Vals)[3]
					}
				}
				return gopurs_runtime.RecordGet(_rec, "tail")
			}(c2_26_44).IntVal) != (0) {
				__t162 = "Expected: false\x0aActual:   true"
				goto end_branch_162
			}
		}
		{
			__t162 = "Expected: false\x0aActual:   false"
		}
	end_branch_162:
		message_71_161 := __t162
		result_72_163 := ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (3 < len(_d.Vals)) {
					return (_d.Vals)[3]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "tail")
		}(c2_26_44).IntVal) != (0)) != (true)
		_ = result_72_163
		__local_var_73_164 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_71_161))
		_ = __local_var_73_164
		var __t167 gopurs_runtime.Value
		if (result_72_163) != (true) {
			__t167 = gopurs_runtime.Apply(__local_var_73_164, gopurs_runtime.Value{})
		} else {
			__t167 = Get_Data_Unit_unit()
		}
		_unused21_74_166 := __t167
		_ = _unused21_74_166
		__ffi_effect_arg_169 := message_71_161
		__ffi_effect_arg_170 := result_72_163
		_unused132_74_165 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_169, __ffi_effect_arg_170)
		_ = _unused132_74_165
		message_75_171 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("last"), "\x0aActual:   ", Data_Show_ShowStringImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (5 < len(_d.Vals)) {
					return (_d.Vals)[5]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "z")
		}(c2_26_44).StrVal()))
		result_76_172 := (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (5 < len(_d.Vals)) {
					return (_d.Vals)[5]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "z")
		}(c2_26_44).StrVal()) == ("last")
		_ = result_76_172
		__local_var_77_173 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_171))
		_ = __local_var_77_173
		var __t176 gopurs_runtime.Value
		if (result_76_172) != (true) {
			__t176 = gopurs_runtime.Apply(__local_var_77_173, gopurs_runtime.Value{})
		} else {
			__t176 = Get_Data_Unit_unit()
		}
		_unused21_78_175 := __t176
		_ = _unused21_78_175
		__ffi_effect_arg_178 := message_75_171
		__ffi_effect_arg_179 := result_76_172
		_unused139_78_174 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_178, __ffi_effect_arg_179)
		_ = _unused139_78_174
		__ffi_effect_arg_181 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_181)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_15()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_21()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_14()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_15()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_38()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_35()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_45()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})
	})
	return cache_Main___cached_dict_4
}

func Call_Main_makeA(n_0 int64) GRec_Main_2767016185 {
	return GRec_Main_2767016185{true, int64(42), n_0, "alpha"}
}

func Call_Main_makeB(n_0 int64) GRec_Main_2694069982 {
	return GRec_Main_2694069982{false, 1.25, n_0, "beta", GRec_Main_1761247651{"keep"}}
}

func Call_Main_makeC(n_0 int64) GRec_Main_2892032524 {
	return GRec_Main_2892032524{true, n_0, "alpha", false, []int64{int64(1), int64(2), int64(3)}, "last"}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("active", "extra", "id", "name")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys5 = gopurs_runtime.InternRecordKeys5("active", "before", "id", "name", "nested")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys5 {
	return cache___gopurs_record_keys_Main_1
}

var cache___gopurs_record_shape_Main_2 *gopurs_runtime.RecordShape = gopurs_runtime.InternRecordShape("active", "id", "name", "tail", "values", "z")

func Get___gopurs_record_shape_Main_2() *gopurs_runtime.RecordShape {
	return cache___gopurs_record_shape_Main_2
}

var cache___gopurs_record_keys_Main_3 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("active", "id", "name")

func Get___gopurs_record_keys_Main_3() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_3
}

func Rebox_Main_1386611502_1469227923(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]int64])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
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

func Rebox_Main_1386611502_3263178038(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[float64])(unsafe.Pointer(in))
}

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2207458605_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_2892032524]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_378698611(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]int64])(unsafe.Pointer(in))
}

func UnboxRec_Main_1632667294(orig gopurs_runtime.Value) struct {
	P_active bool
	P_id     int64
	P_name   string
} {
	_ = orig
	clone := struct {
		P_active bool
		P_id     int64
		P_name   string
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 == Get___gopurs_record_keys_Main_3() || (recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "active" && recordProjection_data.RecordKeys3.K1 == "id" && recordProjection_data.RecordKeys3.K2 == "name") {
			clone.P_active = (recordProjection_data.V0.IntVal) != (0)
			clone.P_id = recordProjection_data.V1.IntVal
			clone.P_name = recordProjection_data.V2.StrVal()
			return clone
		}
	}
	clone.P_active = (gopurs_runtime.RecordGet(orig, "active").IntVal) != (0)
	clone.P_id = gopurs_runtime.RecordGet(orig, "id").IntVal
	clone.P_name = gopurs_runtime.RecordGet(orig, "name").StrVal()
	return clone
}

func BoxRec_Main_2694069982(orig GRec_Main_2694069982) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape5(GopursRecordKeys_4d61696e_1, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Float(orig.P_before), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name), func() gopurs_runtime.Value {
		orig := orig.P_nested
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_retained))
	}())
}

func BoxRec_Main_2767016185(orig GRec_Main_2767016185) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_extra), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name))
}

func BoxRec_Main_2892032524(orig GRec_Main_2892032524) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name), gopurs_runtime.Bool(orig.P_tail), gopurs_runtime.IntArray(orig.P_values), gopurs_runtime.Str(orig.P_z)})
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("retained")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys5("active", "before", "id", "name", "nested")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys4("active", "extra", "id", "name")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("active", "id", "name", "tail", "values", "z")
