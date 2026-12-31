package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main__dollar_cse_1 gopurs_runtime.Value
var once_Main__dollar_cse_1 sync.Once

func Get_Main__dollar_cse_1() gopurs_runtime.Value {
	once_Main__dollar_cse_1.Do(func() {
		cache_Main__dollar_cse_1 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main__dollar_cse_1
}

var cache_Main__dollar_cse_2 gopurs_runtime.Value
var once_Main__dollar_cse_2 sync.Once

func Get_Main__dollar_cse_2() gopurs_runtime.Value {
	once_Main__dollar_cse_2.Do(func() {
		cache_Main__dollar_cse_2 = Call_Data_Maybe_eqMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main__dollar_cse_2
}

var cache_Main__dollar_cse_3 gopurs_runtime.Value
var once_Main__dollar_cse_3 sync.Once

func Get_Main__dollar_cse_3() gopurs_runtime.Value {
	once_Main__dollar_cse_3.Do(func() {
		cache_Main__dollar_cse_3 = Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main__dollar_cse_3
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused3_0_0 := gopurs_runtime.Apply(Get_Main_resetTrace(), gopurs_runtime.Value{})
		_ = _unused3_0_0
		__ffi_effect_arg_2 := "Go"
		sMono_1_1 := Main_IdentityMono_runEffectWorker(__ffi_effect_arg_2)
		__ffi_effect_arg_4 := gopurs_runtime.StrWithCodeUnits("Go", 2)
		sGen_2_3 := Main_IdentityGeneric_runEffectWorker(__ffi_effect_arg_4)
		__ffi_effect_arg_6 := gopurs_runtime.StrWithCodeUnits("Conc", 4)
		sConc_3_5 := Main_IdentityGenericConcrete_runEffectWorker(__ffi_effect_arg_6)
		_unused18_4_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(sMono_1_1), gopurs_runtime.StrWithCodeUnits("Go", 2)), gopurs_runtime.Value{})
		_ = _unused18_4_7
		_unused23_5_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", sGen_2_3, gopurs_runtime.StrWithCodeUnits("Go", 2)), gopurs_runtime.Value{})
		_ = _unused23_5_8
		_unused28_6_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", sConc_3_5, gopurs_runtime.StrWithCodeUnits("Conc", 4)), gopurs_runtime.Value{})
		_ = _unused28_6_9
		__ffi_effect_arg_11 := gopurs_runtime.Int(int64(42))
		n_7_10 := Main_IdentityGeneric_runEffectWorker(__ffi_effect_arg_11)
		__ffi_effect_arg_13 := gopurs_runtime.RecordDict2("count", "tag", gopurs_runtime.Int(int64(7)), gopurs_runtime.StrWithCodeUnits("ok", 2))
		r_8_12 := Main_IdentityGeneric_runEffectWorker(__ffi_effect_arg_13)
		__ffi_effect_arg_15 := gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)})
		arr_9_14 := Main_IdentityGeneric_runEffectWorker(__ffi_effect_arg_15)
		__ffi_effect_arg_17 := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("present", 7)}))}
		mb_10_16 := Main_IdentityGeneric_runEffectWorker(__ffi_effect_arg_17)
		__ffi_effect_arg_19 := gopurs_runtime.Int(int64(99))
		__ffi_effect_arg_20 := gopurs_runtime.Bool(true)
		picked_11_18 := Main_PickSecondGeneric_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		_unused56_12_21 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", n_7_10, gopurs_runtime.Int(int64(42))), gopurs_runtime.Value{})
		_ = _unused56_12_21
		_unused63_13_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(r_8_12, "tag"), gopurs_runtime.StrWithCodeUnits("ok", 2)), gopurs_runtime.Value{})
		_ = _unused63_13_22
		_unused70_14_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(r_8_12, "count"), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{})
		_ = _unused70_14_23
		_unused76_15_24 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_cse_1())), gopurs_runtime.RecordDict2("actual", "expected", arr_9_14, gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)})), gopurs_runtime.Value{})
		_ = _unused76_15_24
		_unused82_16_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_cse_2()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_cse_3())), gopurs_runtime.RecordDict2("actual", "expected", mb_10_16, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("present", 7)}))}), gopurs_runtime.Value{})
		_ = _unused82_16_25
		_unused87_17_26 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", picked_11_18, gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _unused87_17_26
		t1_18_27 := gopurs_runtime.Apply(Get_Main_readTrace(), gopurs_runtime.Value{})
		_unused95_19_28 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", t1_18_27, gopurs_runtime.StrWithCodeUnits("MGCGGGGP", 8)), gopurs_runtime.Value{})
		_ = _unused95_19_28
		_unused99_20_29 := gopurs_runtime.Apply(Get_Main_resetTrace(), gopurs_runtime.Value{})
		_ = _unused99_20_29
		savedGen_21_30 := gopurs_runtime.Apply(Get_Main_identityGeneric(), gopurs_runtime.StrWithCodeUnits("lazy", 4))
		savedFac_22_31 := gopurs_runtime.Apply(Get_Main_manualFactoryGeneric(), gopurs_runtime.Int(int64(77)))
		tBefore_23_32 := gopurs_runtime.Apply(Get_Main_readTrace(), gopurs_runtime.Value{})
		_unused111_24_33 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", tBefore_23_32, gopurs_runtime.StrWithCodeUnits("F", 1)), gopurs_runtime.Value{})
		_ = _unused111_24_33
		_unused3_25_34 := gopurs_runtime.Apply(savedGen_21_30, gopurs_runtime.Value{})
		_ = _unused3_25_34
		vGen_26_35 := gopurs_runtime.Apply(savedGen_21_30, gopurs_runtime.Value{})
		_unused3_27_36 := gopurs_runtime.Apply(savedFac_22_31, gopurs_runtime.Value{})
		_ = _unused3_27_36
		vFac_28_37 := gopurs_runtime.Apply(savedFac_22_31, gopurs_runtime.Value{})
		_unused124_29_38 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", vGen_26_35, gopurs_runtime.StrWithCodeUnits("lazy", 4)), gopurs_runtime.Value{})
		_ = _unused124_29_38
		_unused129_30_39 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", vFac_28_37, gopurs_runtime.Int(int64(77))), gopurs_runtime.Value{})
		_ = _unused129_30_39
		tAfter_31_40 := gopurs_runtime.Apply(Get_Main_readTrace(), gopurs_runtime.Value{})
		_unused137_32_41 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", tAfter_31_40, gopurs_runtime.StrWithCodeUnits("FGGEE", 5)), gopurs_runtime.Value{})
		_ = _unused137_32_41
		__ffi_effect_arg_43 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_43)
	})
}

func Get_Main_identityGeneric() gopurs_runtime.Value {
	return _Gopurs_Main_IdentityGeneric
}

func Get_Main_identityGenericConcrete() gopurs_runtime.Value {
	return _Gopurs_Main_IdentityGenericConcrete
}

func Get_Main_identityMono() gopurs_runtime.Value {
	return _Gopurs_Main_IdentityMono
}

func Get_Main_manualFactoryGeneric() gopurs_runtime.Value {
	return _Gopurs_Main_ManualFactoryGeneric
}

func Get_Main_pickSecondGeneric() gopurs_runtime.Value {
	return _Gopurs_Main_PickSecondGeneric
}

func Get_Main_readTrace() gopurs_runtime.Value {
	return _Gopurs_Main_ReadTrace
}

func Get_Main_resetTrace() gopurs_runtime.Value {
	return _Gopurs_Main_ResetTrace
}
