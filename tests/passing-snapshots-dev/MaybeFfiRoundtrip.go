package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main__dollar_dict_2
}

func Get_Main_makeMaybe() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(present_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_makeMaybe((present_0_box.IntVal) != (0), value_1_box.IntVal)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_checkMaybe() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkMaybe(label_0_box.StrVal(), expected_1_box.StrVal(), gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](value_2_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__inlEff_label_0_1 := "Nothing roundtrip"
		__inlEff_expected_1_2 := "Nothing"
		__inlEff_value_2_3 := (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil)
		saved_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__inlEff_value_2_3)})
		refRd_st_6 := gopurs_runtime.AsEffectRef(saved_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		actual_5_5 := refRd_val_6
		_unused13_6_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_5), gopurs_runtime.Str(__inlEff_expected_1_2)), gopurs_runtime.Value{})
		_ = _unused13_6_7
		__ffi_effect_arg_9 := __inlEff_label_0_1
		_unused4_1_0 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_9)
		_ = _unused4_1_0
		__inlEff_label_0_11 := "Just zero roundtrip"
		__inlEff_expected_1_12 := "(Just 0)"
		__inlEff_value_2_13 := (&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(0))})
		saved_4_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__inlEff_value_2_13)})
		refRd_st_16 := gopurs_runtime.AsEffectRef(saved_4_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		actual_5_15 := refRd_val_16
		_unused13_6_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_15), gopurs_runtime.Str(__inlEff_expected_1_12)), gopurs_runtime.Value{})
		_ = _unused13_6_17
		__ffi_effect_arg_19 := __inlEff_label_0_11
		_unused9_2_10 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_19)
		_ = _unused9_2_10
		__inlEff_label_0_21 := "Just payload roundtrip"
		__inlEff_expected_1_22 := "(Just 7)"
		__inlEff_value_2_23 := (&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(7))})
		saved_4_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__inlEff_value_2_23)})
		refRd_st_26 := gopurs_runtime.AsEffectRef(saved_4_24)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		actual_5_25 := refRd_val_26
		_unused13_6_27 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_25), gopurs_runtime.Str(__inlEff_expected_1_22)), gopurs_runtime.Value{})
		_ = _unused13_6_27
		__ffi_effect_arg_29 := __inlEff_label_0_21
		_unused14_3_20 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_29)
		_ = _unused14_3_20
		savedCases_4_30 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict4("absent", "payload", "present", "zero", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(7)), gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(0))))
		refRd_st_32 := gopurs_runtime.AsEffectRef(savedCases_4_30)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		cases_5_31 := refRd_val_32
		_ = cases_5_31
		__inlEff_label_0_34 := "constructed Nothing"
		__inlEff_expected_1_35 := "Nothing"
		__inlEff_value_2_36 := func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_31, "absent").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_31, "payload").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()
		saved_4_37 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__inlEff_value_2_36)})
		refRd_st_39 := gopurs_runtime.AsEffectRef(saved_4_37)
		refRd_st_39.Mu.Lock()
		refRd_val_39 := refRd_st_39.Val
		refRd_st_39.Mu.Unlock()
		actual_5_38 := refRd_val_39
		_unused13_6_40 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_38), gopurs_runtime.Str(__inlEff_expected_1_35)), gopurs_runtime.Value{})
		_ = _unused13_6_40
		__ffi_effect_arg_42 := __inlEff_label_0_34
		_unused30_6_33 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_42)
		_ = _unused30_6_33
		__inlEff_label_0_44 := "constructed Just zero"
		__inlEff_expected_1_45 := "(Just 0)"
		__inlEff_value_2_46 := func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_31, "present").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_31, "zero").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()
		saved_4_47 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__inlEff_value_2_46)})
		refRd_st_49 := gopurs_runtime.AsEffectRef(saved_4_47)
		refRd_st_49.Mu.Lock()
		refRd_val_49 := refRd_st_49.Val
		refRd_st_49.Mu.Unlock()
		actual_5_48 := refRd_val_49
		_unused13_6_50 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_48), gopurs_runtime.Str(__inlEff_expected_1_45)), gopurs_runtime.Value{})
		_ = _unused13_6_50
		__ffi_effect_arg_52 := __inlEff_label_0_44
		_unused38_7_43 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_52)
		_ = _unused38_7_43
		__inlEff_label_0_54 := "constructed Just payload"
		__inlEff_expected_1_55 := "(Just 7)"
		__inlEff_value_2_56 := func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_31, "present").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_31, "payload").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()
		saved_4_57 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__inlEff_value_2_56)})
		refRd_st_59 := gopurs_runtime.AsEffectRef(saved_4_57)
		refRd_st_59.Mu.Lock()
		refRd_val_59 := refRd_st_59.Val
		refRd_st_59.Mu.Unlock()
		actual_5_58 := refRd_val_59
		_unused13_6_60 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_58), gopurs_runtime.Str(__inlEff_expected_1_55)), gopurs_runtime.Value{})
		_ = _unused13_6_60
		__ffi_effect_arg_62 := __inlEff_label_0_54
		_unused46_8_53 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_62)
		_ = _unused46_8_53
		saved_9_64 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_66 := gopurs_runtime.AsEffectRef(saved_9_64)
		refRd_st_66.Mu.Lock()
		refRd_val_66 := refRd_st_66.Val
		refRd_st_66.Mu.Unlock()
		input_10_65 := refRd_val_66
		_ = input_10_65
		__inlEff_label_0_67 := "empty, false"
		__inlEff_expected_1_68 := "Nothing"
		__inlEff_value_2_69 := func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Data_Array_findIndex(gopurs_runtime.Func(func(_unused50_11 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(false)
			}), gopurs_runtime.ArrayValues(input_10_65))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()
		saved_4_70 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__inlEff_value_2_69)})
		refRd_st_72 := gopurs_runtime.AsEffectRef(saved_4_70)
		refRd_st_72.Mu.Lock()
		refRd_val_72 := refRd_st_72.Val
		refRd_st_72.Mu.Unlock()
		actual_5_71 := refRd_val_72
		_unused13_6_73 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_71), gopurs_runtime.Str(__inlEff_expected_1_68)), gopurs_runtime.Value{})
		_ = _unused13_6_73
		__ffi_effect_arg_75 := __inlEff_label_0_67
		_unused52_9_63 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_75)
		_ = _unused52_9_63
		saved_10_77 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_79 := gopurs_runtime.AsEffectRef(saved_10_77)
		refRd_st_79.Mu.Lock()
		refRd_val_79 := refRd_st_79.Val
		refRd_st_79.Mu.Unlock()
		input_11_78 := refRd_val_79
		_ = input_11_78
		__inlEff_label_0_80 := "empty, true"
		__inlEff_expected_1_81 := "Nothing"
		__inlEff_value_2_82 := func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Data_Array_findIndex(gopurs_runtime.Func(func(_unused56_12 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(true)
			}), gopurs_runtime.ArrayValues(input_11_78))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()
		saved_4_83 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__inlEff_value_2_82)})
		refRd_st_85 := gopurs_runtime.AsEffectRef(saved_4_83)
		refRd_st_85.Mu.Lock()
		refRd_val_85 := refRd_st_85.Val
		refRd_st_85.Mu.Unlock()
		actual_5_84 := refRd_val_85
		_unused13_6_86 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_84), gopurs_runtime.Str(__inlEff_expected_1_81)), gopurs_runtime.Value{})
		_ = _unused13_6_86
		__ffi_effect_arg_88 := __inlEff_label_0_80
		_unused58_10_76 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_88)
		_ = _unused58_10_76
		saved_11_90 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(0)}))
		refRd_st_92 := gopurs_runtime.AsEffectRef(saved_11_90)
		refRd_st_92.Mu.Lock()
		refRd_val_92 := refRd_st_92.Val
		refRd_st_92.Mu.Unlock()
		input_12_91 := refRd_val_92
		_ = input_12_91
		__inlEff_label_0_93 := "singleton, false"
		__inlEff_expected_1_94 := "Nothing"
		__inlEff_value_2_95 := func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Data_Array_findIndex(gopurs_runtime.Func(func(_unused62_13 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(false)
			}), gopurs_runtime.ArrayValues(input_12_91))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()
		saved_4_96 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__inlEff_value_2_95)})
		refRd_st_98 := gopurs_runtime.AsEffectRef(saved_4_96)
		refRd_st_98.Mu.Lock()
		refRd_val_98 := refRd_st_98.Val
		refRd_st_98.Mu.Unlock()
		actual_5_97 := refRd_val_98
		_unused13_6_99 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_97), gopurs_runtime.Str(__inlEff_expected_1_94)), gopurs_runtime.Value{})
		_ = _unused13_6_99
		__ffi_effect_arg_101 := __inlEff_label_0_93
		_unused64_11_89 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_101)
		_ = _unused64_11_89
		saved_12_103 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(0)}))
		refRd_st_105 := gopurs_runtime.AsEffectRef(saved_12_103)
		refRd_st_105.Mu.Lock()
		refRd_val_105 := refRd_st_105.Val
		refRd_st_105.Mu.Unlock()
		input_13_104 := refRd_val_105
		_ = input_13_104
		__inlEff_label_0_106 := "singleton, true"
		__inlEff_expected_1_107 := "(Just 0)"
		__inlEff_value_2_108 := func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Data_Array_findIndex(gopurs_runtime.Func(func(_unused68_14 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(true)
			}), gopurs_runtime.ArrayValues(input_13_104))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()
		saved_4_109 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__inlEff_value_2_108)})
		refRd_st_111 := gopurs_runtime.AsEffectRef(saved_4_109)
		refRd_st_111.Mu.Lock()
		refRd_val_111 := refRd_st_111.Val
		refRd_st_111.Mu.Unlock()
		actual_5_110 := refRd_val_111
		_unused13_6_112 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_110), gopurs_runtime.Str(__inlEff_expected_1_107)), gopurs_runtime.Value{})
		_ = _unused13_6_112
		__ffi_effect_arg_114 := __inlEff_label_0_106
		_unused70_12_102 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_114)
		_ = _unused70_12_102
		saved_13_116 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_118 := gopurs_runtime.AsEffectRef(saved_13_116)
		refRd_st_118.Mu.Lock()
		refRd_val_118 := refRd_st_118.Val
		refRd_st_118.Mu.Unlock()
		input_14_117 := refRd_val_118
		_ = input_14_117
		__inlEff_label_0_119 := "later match"
		__inlEff_expected_1_120 := "(Just 2)"
		__inlEff_value_2_121 := func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Data_Array_findIndex(gopurs_runtime.Func(func(_dollar_w0_15 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((_dollar_w0_15.IntVal) == (int64(3)))
			}), gopurs_runtime.ArrayValues(input_14_117))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()
		saved_4_122 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__inlEff_value_2_121)})
		refRd_st_124 := gopurs_runtime.AsEffectRef(saved_4_122)
		refRd_st_124.Mu.Lock()
		refRd_val_124 := refRd_st_124.Val
		refRd_st_124.Mu.Unlock()
		actual_5_123 := refRd_val_124
		_unused13_6_125 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_123), gopurs_runtime.Str(__inlEff_expected_1_120)), gopurs_runtime.Value{})
		_ = _unused13_6_125
		__ffi_effect_arg_127 := __inlEff_label_0_119
		_unused76_13_115 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_127)
		_ = _unused76_13_115
		saved_14_129 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_131 := gopurs_runtime.AsEffectRef(saved_14_129)
		refRd_st_131.Mu.Lock()
		refRd_val_131 := refRd_st_131.Val
		refRd_st_131.Mu.Unlock()
		input_15_130 := refRd_val_131
		_ = input_15_130
		__inlEff_label_0_132 := "no match"
		__inlEff_expected_1_133 := "Nothing"
		__inlEff_value_2_134 := func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Data_Array_findIndex(gopurs_runtime.Func(func(_dollar_w0_16 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((_dollar_w0_16.IntVal) == (int64(4)))
			}), gopurs_runtime.ArrayValues(input_15_130))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()
		saved_4_135 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__inlEff_value_2_134)})
		refRd_st_137 := gopurs_runtime.AsEffectRef(saved_4_135)
		refRd_st_137.Mu.Lock()
		refRd_val_137 := refRd_st_137.Val
		refRd_st_137.Mu.Unlock()
		actual_5_136 := refRd_val_137
		_unused13_6_138 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_136), gopurs_runtime.Str(__inlEff_expected_1_133)), gopurs_runtime.Value{})
		_ = _unused13_6_138
		__ffi_effect_arg_140 := __inlEff_label_0_132
		_unused82_14_128 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_140)
		_ = _unused82_14_128
		saved_15_142 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_144 := gopurs_runtime.AsEffectRef(saved_15_142)
		refRd_st_144.Mu.Lock()
		refRd_val_144 := refRd_st_144.Val
		refRd_st_144.Mu.Unlock()
		input_16_143 := refRd_val_144
		actual_17_145 := Call_Data_Array_span(gopurs_runtime.Func(func(_unused86_17 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), gopurs_runtime.ArrayValues(input_16_143))
		_unused16_18_146 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "init")
		}(actual_17_145), gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _unused16_18_146
		_unused23_19_147 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "rest")
		}(actual_17_145), gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _unused23_19_147
		__ffi_effect_arg_149 := "span empty"
		_unused90_15_141 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_149)
		_ = _unused90_15_141
		saved_16_151 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1)}))
		refRd_st_153 := gopurs_runtime.AsEffectRef(saved_16_151)
		refRd_st_153.Mu.Lock()
		refRd_val_153 := refRd_st_153.Val
		refRd_st_153.Mu.Unlock()
		input_17_152 := refRd_val_153
		actual_18_154 := Call_Data_Array_span(gopurs_runtime.Func(func(_unused94_18 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), gopurs_runtime.ArrayValues(input_17_152))
		_unused16_19_155 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "init")
		}(actual_18_154), gopurs_runtime.IntArray([]int64{int64(1)})), gopurs_runtime.Value{})
		_ = _unused16_19_155
		_unused23_20_156 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "rest")
		}(actual_18_154), gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _unused23_20_156
		__ffi_effect_arg_158 := "span singleton all"
		_unused98_16_150 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_158)
		_ = _unused98_16_150
		saved_17_160 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1)}))
		refRd_st_162 := gopurs_runtime.AsEffectRef(saved_17_160)
		refRd_st_162.Mu.Lock()
		refRd_val_162 := refRd_st_162.Val
		refRd_st_162.Mu.Unlock()
		input_18_161 := refRd_val_162
		actual_19_163 := Call_Data_Array_span(gopurs_runtime.Func(func(_unused102_19 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), gopurs_runtime.ArrayValues(input_18_161))
		_unused16_20_164 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "init")
		}(actual_19_163), gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _unused16_20_164
		_unused23_21_165 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "rest")
		}(actual_19_163), gopurs_runtime.IntArray([]int64{int64(1)})), gopurs_runtime.Value{})
		_ = _unused23_21_165
		__ffi_effect_arg_167 := "span singleton none"
		_unused106_17_159 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_167)
		_ = _unused106_17_159
		saved_18_169 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_171 := gopurs_runtime.AsEffectRef(saved_18_169)
		refRd_st_171.Mu.Lock()
		refRd_val_171 := refRd_st_171.Val
		refRd_st_171.Mu.Unlock()
		input_19_170 := refRd_val_171
		actual_20_172 := Call_Data_Array_span(gopurs_runtime.Func(func(_unused110_20 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), gopurs_runtime.ArrayValues(input_19_170))
		_unused16_21_173 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "init")
		}(actual_20_172), gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)})), gopurs_runtime.Value{})
		_ = _unused16_21_173
		_unused23_22_174 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "rest")
		}(actual_20_172), gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _unused23_22_174
		__ffi_effect_arg_176 := "span all"
		_unused114_18_168 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_176)
		_ = _unused114_18_168
		saved_19_178 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_180 := gopurs_runtime.AsEffectRef(saved_19_178)
		refRd_st_180.Mu.Lock()
		refRd_val_180 := refRd_st_180.Val
		refRd_st_180.Mu.Unlock()
		input_20_179 := refRd_val_180
		actual_21_181 := Call_Data_Array_span(gopurs_runtime.Func(func(_dollar_w0_21 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_21.IntVal) < (int64(3)))
		}), gopurs_runtime.ArrayValues(input_20_179))
		_unused16_22_182 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "init")
		}(actual_21_181), gopurs_runtime.IntArray([]int64{int64(1), int64(2)})), gopurs_runtime.Value{})
		_ = _unused16_22_182
		_unused23_23_183 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "rest")
		}(actual_21_181), gopurs_runtime.IntArray([]int64{int64(3)})), gopurs_runtime.Value{})
		_ = _unused23_23_183
		__ffi_effect_arg_185 := "span prefix"
		_unused122_19_177 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_185)
		_ = _unused122_19_177
		saved_20_186 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(Call_Data_Array_go__range(int64(1), int64(10000))))
		refRd_st_188 := gopurs_runtime.AsEffectRef(saved_20_186)
		refRd_st_188.Mu.Lock()
		refRd_val_188 := refRd_st_188.Val
		refRd_st_188.Mu.Unlock()
		input_21_187 := refRd_val_188
		result_22_189 := Call_Data_Array_span(gopurs_runtime.Func(func(_unused133_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), gopurs_runtime.ArrayValues(input_21_187))
		_unused141_23_190 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "init")
		}(result_22_189)))), gopurs_runtime.Int(int64(10000))), gopurs_runtime.Value{})
		_ = _unused141_23_190
		_unused149_24_191 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "rest")
		}(result_22_189)))), gopurs_runtime.Int(int64(0))), gopurs_runtime.Value{})
		_ = _unused149_24_191
		__ffi_effect_arg_193 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_193)
	})
}

func Call_Main_makeMaybe(present_0 bool, value_1 int64) struct {
	V0 int64
	V1 bool
} {
	{
		if present_0 {
			return struct {
				V0 int64
				V1 bool
			}{value_1, true}
		}
	}
	{
		return struct {
			V0 int64
			V1 bool
		}{int64(0), false}
	}
}

func Exec_Main_checkMaybe(label_0 string, expected_1 string, value_2 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
	saved_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(value_2)})
	refRd_st_2 := gopurs_runtime.AsEffectRef(saved_4_0)
	refRd_st_2.Mu.Lock()
	refRd_val_2 := refRd_st_2.Val
	refRd_st_2.Mu.Unlock()
	actual_5_1 := refRd_val_2
	_unused13_6_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_1), gopurs_runtime.Str(expected_1)), gopurs_runtime.Value{})
	_ = _unused13_6_3
	__ffi_effect_arg_5 := label_0
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
}

func Call_Main_checkMaybe(label_0 string, expected_1 string, value_2 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkMaybe(label_0, expected_1, value_2)
	})
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("init", "rest")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}
