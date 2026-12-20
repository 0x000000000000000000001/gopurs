package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1914836579 = struct {
	P_a int64
	P_b int64
	P_c int64
}

type GRec_Main_3152293495 = struct {
	P_blackHeight int64
	P_size        int64
	P_valid       bool
}

var cache_Main_Crimson gopurs_runtime.Value
var once_Main_Crimson sync.Once

func Get_Main_Crimson() gopurs_runtime.Value {
	once_Main_Crimson.Do(func() {
		cache_Main_Crimson = gopurs_runtime.Value{Type: 9, IntVal: int64(2247809753), UnsafePtr: nil}
	})
	return cache_Main_Crimson
}

var cache_Main_Onyx gopurs_runtime.Value
var once_Main_Onyx sync.Once

func Get_Main_Onyx() gopurs_runtime.Value {
	once_Main_Onyx.Do(func() {
		cache_Main_Onyx = gopurs_runtime.Value{Type: 9, IntVal: int64(1685833310), UnsafePtr: nil}
	})
	return cache_Main_Onyx
}

var cache_Main_Tip gopurs_runtime.Value
var once_Main_Tip sync.Once

func Get_Main_Tip() gopurs_runtime.Value {
	once_Main_Tip.Do(func() {
		cache_Main_Tip = gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer((*Constructor_Main_Branch)(nil))}
	})
	return cache_Main_Tip
}

//go:noinline
func Get_Main_Branch() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(value3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer((&Constructor_Main_Branch{1, uint32(value0.IntVal), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](value1), value2.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](value3)}))}
				})
			})
		})
	})
}

func Get_Main_rebalance() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value, _dollar_clause3_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_rebalance(uint32(_dollar_clause0_0_box.IntVal), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](_dollar_clause1_1_box), _dollar_clause2_2_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](_dollar_clause3_3_box)))}
	})
}

func Get_Main_blacken() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_blacken(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](_dollar_clause0_0_box)))}
	})
}

func Get_Main_descend() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_descend(_dollar_clause0_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](_dollar_clause1_1_box)))}
	})
}

func Get_Main_put() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(value_0_box gopurs_runtime.Value, tree_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(value_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_1_box)))}
	})
}

func Get_Main_isRed() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_isRed(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](_dollar_clause0_0_box)))
	})
}

func Get_Main_render() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](_dollar_clause0_0_box)))
	})
}

func Get_Main_audit() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_3152293495(Call_Main_audit(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](_dollar_clause2_2_box)))
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(expectedSize_0_box gopurs_runtime.Value, tree_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(expectedSize_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_1_box))
	})
}

func Get_Main_three() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(a_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, c_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_three(a_0_box.IntVal, b_1_box.IntVal, c_2_box.IntVal)
	})
}

func Get_Main_build() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_build(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](_dollar_clause2_2_box)))}
	})
}

func Get_Main_mixed() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_mixed(_dollar_clause0_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](_dollar_clause1_1_box)))}
	})
}

func Get_Main_snapshots() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_snapshots(_dollar_clause0_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](_dollar_clause1_1_box))
	})
}

func Get_Main_leftChild() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_leftChild(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](_dollar_clause0_0_box)))}
	})
}

func Get_Main_graftAndPut() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(child_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_graftAndPut(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_0_box)))}
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_three(int64(3), int64(2), int64(1))
		_unused3_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused3_1_1
		_unused7_2_2 := gopurs_runtime.Apply(Call_Main_three(int64(3), int64(1), int64(2)), gopurs_runtime.Value{})
		_ = _unused7_2_2
		_unused11_3_3 := gopurs_runtime.Apply(Call_Main_three(int64(1), int64(3), int64(2)), gopurs_runtime.Value{})
		_ = _unused11_3_3
		_unused15_4_4 := gopurs_runtime.Apply(Call_Main_three(int64(1), int64(2), int64(3)), gopurs_runtime.Value{})
		_ = _unused15_4_4
		countRef_5_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(127)))
		refRd_st_7 := gopurs_runtime.AsEffectRef(countRef_5_5)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		count_6_6 := refRd_val_7
		ascRef_7_8 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main___gopurs_owned_build_0_fast(count_6_6.IntVal, int64(-1), (*Constructor_Main_Branch)(nil)))})
		descRef_8_9 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main___gopurs_owned_build_0_fast(count_6_6.IntVal, int64(1), (*Constructor_Main_Branch)(nil)))})
		mixRef_9_10 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_mixed(count_6_6.IntVal, (*Constructor_Main_Branch)(nil)))})
		refRd_st_12 := gopurs_runtime.AsEffectRef(ascRef_7_8)
		refRd_st_12.Mu.Lock()
		refRd_val_12 := refRd_st_12.Val
		refRd_st_12.Mu.Unlock()
		asc_10_11 := refRd_val_12
		refRd_st_14 := gopurs_runtime.AsEffectRef(descRef_8_9)
		refRd_st_14.Mu.Lock()
		refRd_val_14 := refRd_st_14.Val
		refRd_st_14.Mu.Unlock()
		desc_11_13 := refRd_val_14
		refRd_st_16 := gopurs_runtime.AsEffectRef(mixRef_9_10)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		shuffled_12_15 := refRd_val_16
		_unused51_13_17 := gopurs_runtime.Apply(Call_Main_check(count_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](asc_10_11)), gopurs_runtime.Value{})
		_ = _unused51_13_17
		_unused55_14_18 := gopurs_runtime.Apply(Call_Main_check(count_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](desc_11_13)), gopurs_runtime.Value{})
		_ = _unused55_14_18
		_unused59_15_19 := gopurs_runtime.Apply(Call_Main_check(count_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](shuffled_12_15)), gopurs_runtime.Value{})
		_ = _unused59_15_19
		expectedRef_16_20 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](shuffled_12_15))))
		refRd_st_22 := gopurs_runtime.AsEffectRef(expectedRef_16_20)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		expected_17_21 := refRd_val_22
		duplicateRef_18_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_mixed(count_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](shuffled_12_15)))})
		refRd_st_25 := gopurs_runtime.AsEffectRef(duplicateRef_18_23)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		duplicate_19_24 := refRd_val_25
		_unused79_20_26 := gopurs_runtime.Apply(Call_Main_check(count_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](duplicate_19_24)), gopurs_runtime.Value{})
		_ = _unused79_20_26
		__local_var_21_27 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](duplicate_19_24))
		message_22_28 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_17_21.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_21_27))
		result_23_29 := (__local_var_21_27) == (expected_17_21.StrVal())
		_ = result_23_29
		__local_var_24_30 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_28))
		_ = __local_var_24_30
		var __t33 gopurs_runtime.Value
		if (result_23_29) != (true) {
			__t33 = gopurs_runtime.Apply(__local_var_24_30, gopurs_runtime.Value{})
		} else {
			__t33 = Get_Data_Unit_unit()
		}
		_unused21_25_32 := __t33
		_ = _unused21_25_32
		__ffi_effect_arg_35 := message_22_28
		__ffi_effect_arg_36 := result_23_29
		_unused84_25_31 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_35, __ffi_effect_arg_36)
		_ = _unused84_25_31
		__local_var_26_37 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](shuffled_12_15))
		message_27_38 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_17_21.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_26_37))
		result_28_39 := (__local_var_26_37) == (expected_17_21.StrVal())
		_ = result_28_39
		__local_var_29_40 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_38))
		_ = __local_var_29_40
		var __t43 gopurs_runtime.Value
		if (result_28_39) != (true) {
			__t43 = gopurs_runtime.Apply(__local_var_29_40, gopurs_runtime.Value{})
		} else {
			__t43 = Get_Data_Unit_unit()
		}
		_unused21_30_42 := __t43
		_ = _unused21_30_42
		__ffi_effect_arg_45 := message_27_38
		__ffi_effect_arg_46 := result_28_39
		_unused89_30_41 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_45, __ffi_effect_arg_46)
		_ = _unused89_30_41
		_unused93_31_47 := Exec_Main_snapshots(int64(32), (*Constructor_Main_Branch)(nil))
		_ = _unused93_31_47
		rootRef_32_48 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer((&Constructor_Main_Branch{1, uint32(1685833310), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(10), (*Constructor_Main_Branch)(nil)}), int64(50), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(90), (*Constructor_Main_Branch)(nil)})}))})
		refRd_st_50 := gopurs_runtime.AsEffectRef(rootRef_32_48)
		refRd_st_50.Mu.Lock()
		refRd_val_50 := refRd_st_50.Val
		refRd_st_50.Mu.Unlock()
		root_33_49 := refRd_val_50
		_ = root_33_49
		var __t52 *Constructor_Main_Branch
		{
			if root_33_49.Type == 9 && root_33_49.IntVal == 2447690122 && root_33_49.UnsafePtr == nil {
				__t52 = (*Constructor_Main_Branch)(nil)
				goto end_branch_52
			}
		}
		{
			if root_33_49.Type == 9 && root_33_49.IntVal == 2447690122 && root_33_49.UnsafePtr != nil {
				__t52 = (*Constructor_Main_Branch)(root_33_49.UnsafePtr).V1
				goto end_branch_52
			}
		}
		{
			__t52 = gopurs_runtime.Fail[*Constructor_Main_Branch]("Failed pattern match")
		}
	end_branch_52:
		childRef_34_51 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(__t52)})
		refRd_st_54 := gopurs_runtime.AsEffectRef(childRef_34_51)
		refRd_st_54.Mu.Lock()
		refRd_val_54 := refRd_st_54.Val
		refRd_st_54.Mu.Unlock()
		child_35_53 := refRd_val_54
		rootTextRef_36_55 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_33_49))))
		childTextRef_37_56 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_35_53))))
		refRd_st_58 := gopurs_runtime.AsEffectRef(rootTextRef_36_55)
		refRd_st_58.Mu.Lock()
		refRd_val_58 := refRd_st_58.Val
		refRd_st_58.Mu.Unlock()
		rootText_38_57 := refRd_val_58
		refRd_st_60 := gopurs_runtime.AsEffectRef(childTextRef_37_56)
		refRd_st_60.Mu.Lock()
		refRd_val_60 := refRd_st_60.Val
		refRd_st_60.Mu.Unlock()
		childText_39_59 := refRd_val_60
		_ = childText_39_59
		updatedRef_40_61 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(int64(5), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_33_49)))})
		refRd_st_63 := gopurs_runtime.AsEffectRef(updatedRef_40_61)
		refRd_st_63.Mu.Lock()
		refRd_val_63 := refRd_st_63.Val
		refRd_st_63.Mu.Unlock()
		updated_41_62 := refRd_val_63
		_unused137_42_64 := gopurs_runtime.Apply(Call_Main_check(int64(4), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](updated_41_62)), gopurs_runtime.Value{})
		_ = _unused137_42_64
		__local_var_43_65 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_33_49))
		message_44_66 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(rootText_38_57.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_43_65))
		result_45_67 := (__local_var_43_65) == (rootText_38_57.StrVal())
		_ = result_45_67
		__local_var_46_68 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_66))
		_ = __local_var_46_68
		var __t71 gopurs_runtime.Value
		if (result_45_67) != (true) {
			__t71 = gopurs_runtime.Apply(__local_var_46_68, gopurs_runtime.Value{})
		} else {
			__t71 = Get_Data_Unit_unit()
		}
		_unused21_47_70 := __t71
		_ = _unused21_47_70
		__ffi_effect_arg_73 := message_44_66
		__ffi_effect_arg_74 := result_45_67
		_unused142_47_69 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_73, __ffi_effect_arg_74)
		_ = _unused142_47_69
		__local_var_48_75 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_35_53))
		message_49_76 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(childText_39_59.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_48_75))
		result_50_77 := (__local_var_48_75) == (childText_39_59.StrVal())
		_ = result_50_77
		__local_var_51_78 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_49_76))
		_ = __local_var_51_78
		var __t81 gopurs_runtime.Value
		if (result_50_77) != (true) {
			__t81 = gopurs_runtime.Apply(__local_var_51_78, gopurs_runtime.Value{})
		} else {
			__t81 = Get_Data_Unit_unit()
		}
		_unused21_52_80 := __t81
		_ = _unused21_52_80
		__ffi_effect_arg_83 := message_49_76
		__ffi_effect_arg_84 := result_50_77
		_unused147_52_79 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_83, __ffi_effect_arg_84)
		_ = _unused147_52_79
		graftedRef_53_85 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_graftAndPut(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_35_53)))})
		refRd_st_87 := gopurs_runtime.AsEffectRef(graftedRef_53_85)
		refRd_st_87.Mu.Lock()
		refRd_val_87 := refRd_st_87.Val
		refRd_st_87.Mu.Unlock()
		grafted_54_86 := refRd_val_87
		_unused159_55_88 := gopurs_runtime.Apply(Call_Main_check(int64(4), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](grafted_54_86)), gopurs_runtime.Value{})
		_ = _unused159_55_88
		__local_var_56_89 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_35_53))
		message_57_90 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(childText_39_59.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_56_89))
		result_58_91 := (__local_var_56_89) == (childText_39_59.StrVal())
		_ = result_58_91
		__local_var_59_92 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_57_90))
		_ = __local_var_59_92
		var __t95 gopurs_runtime.Value
		if (result_58_91) != (true) {
			__t95 = gopurs_runtime.Apply(__local_var_59_92, gopurs_runtime.Value{})
		} else {
			__t95 = Get_Data_Unit_unit()
		}
		_unused21_60_94 := __t95
		_ = _unused21_60_94
		__ffi_effect_arg_97 := message_57_90
		__ffi_effect_arg_98 := result_58_91
		_unused164_60_93 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_97, __ffi_effect_arg_98)
		_ = _unused164_60_93
		__local_var_61_99 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_33_49))
		message_62_100 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(rootText_38_57.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_61_99))
		result_63_101 := (__local_var_61_99) == (rootText_38_57.StrVal())
		_ = result_63_101
		__local_var_64_102 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_62_100))
		_ = __local_var_64_102
		var __t105 gopurs_runtime.Value
		if (result_63_101) != (true) {
			__t105 = gopurs_runtime.Apply(__local_var_64_102, gopurs_runtime.Value{})
		} else {
			__t105 = Get_Data_Unit_unit()
		}
		_unused21_65_104 := __t105
		_ = _unused21_65_104
		__ffi_effect_arg_107 := message_62_100
		__ffi_effect_arg_108 := result_63_101
		_unused169_65_103 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_107, __ffi_effect_arg_108)
		_ = _unused169_65_103
		__ffi_effect_arg_110 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_110)
	})
}

func Call_Main___gopurs_owned_blacken_0_consume(__arg0 *Constructor_Main_Branch, __donor *Constructor_Main_Branch) *Constructor_Main_Branch {
	if (__arg0) == (nil) {
		return nil
	} else {
		__scalar_0 := uint32(1685833310)
		__dead_4 := __arg0
		__dead_4.V0 = __scalar_0
		return __dead_4
	}
}

func Call_Main___gopurs_owned_blacken_0(__arg0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	return Call_Main___gopurs_owned_blacken_0_consume(__arg0, nil)
}

func Call_Main___gopurs_owned_build_0_consume(__arg0 int64, __arg1 int64, __arg2 *Constructor_Main_Branch, __donor *Constructor_Main_Branch) *Constructor_Main_Branch {
__owned_loop:
	for {
		if false {
			continue __owned_loop
		}
		if (__arg0) == (int64(0)) {
			__read_7 := __arg2
			return __read_7
		} else {
			__scalar_0 := int64((__arg0) - (int64(1)))
			__scalar_1 := int64(__arg1)
			__scalar_2 := int64((__arg0) * (__arg1))
			__read_3 := __arg2
			__donor_slot_4 := __donor
			__result_5 := Call_Main___gopurs_owned_put_0_consume(__scalar_2, __read_3, nil)
			__cell_6 := __donor_slot_4
			__donor_slot_4 = nil
			__arg0 = __scalar_0
			__arg1 = __scalar_1
			__arg2 = __result_5
			__donor = __cell_6
			continue __owned_loop
		}
	}
}

func Call_Main___gopurs_owned_build_0(__arg0 int64, __arg1 int64, __arg2 *Constructor_Main_Branch) *Constructor_Main_Branch {
	return Call_Main___gopurs_owned_build_0_consume(__arg0, __arg1, __arg2, nil)
}

func Call_Main___gopurs_owned_descend_0_consume(__arg0 int64, __arg1 *Constructor_Main_Branch, __donor *Constructor_Main_Branch) *Constructor_Main_Branch {
	var __owned_inline_node_rebalance *Constructor_Main_Branch
	if (__arg1) == (nil) {
		__scalar_14 := uint32(2247809753)
		__scalar_15 := int64(__arg0)
		__donor_slot_16 := __donor
		__cell_17 := __donor_slot_16
		__donor_slot_16 = nil
		if (__cell_17) == (nil) {
			__cell_17 = (&Constructor_Main_Branch{1, __scalar_14, nil, __scalar_15, nil})
		} else {
			__cell_17.V0 = __scalar_14
			__cell_17.V1 = nil
			__cell_17.V2 = __scalar_15
			__cell_17.V3 = nil
		}
		return __cell_17
	} else {
		if (__arg0) < (__arg1.V2) {
			__scalar_11 := int64(__arg0)
			__read_12 := __arg1.V1
			__result_13 := Call_Main___gopurs_owned_descend_0_consume(__scalar_11, __read_12, nil)
			__owned_inline_node_rebalance = __arg1
			if (__owned_inline_node_rebalance.V1) != (__result_13) {
				__owned_inline_node_rebalance.V1 = __result_13
			}
			goto __owned_inline_rebalance
		} else {
			if (__arg0) > (__arg1.V2) {
				__scalar_7 := int64(__arg0)
				__read_8 := __arg1.V3
				__result_9 := Call_Main___gopurs_owned_descend_0_consume(__scalar_7, __read_8, nil)
				__owned_inline_node_rebalance = __arg1
				if (__owned_inline_node_rebalance.V3) != (__result_9) {
					__owned_inline_node_rebalance.V3 = __result_9
				}
				goto __owned_inline_rebalance
			} else {
				__dead_4 := __arg1
				return __dead_4
			}
		}
	}
__owned_inline_rebalance:
	{
		if (__owned_inline_node_rebalance.V0) == (1685833310) {
			if (__owned_inline_node_rebalance.V1) != (nil) {
				if (__owned_inline_node_rebalance.V1.V0) == (2247809753) {
					if (__owned_inline_node_rebalance.V1.V1) != (nil) {
						if (__owned_inline_node_rebalance.V1.V1.V0) == (2247809753) {
							goto __owned_inline_rebalance_continuation_0
						} else {
							goto __owned_inline_rebalance_branch_0
						}
					} else {
						goto __owned_inline_rebalance_branch_0
					}
				} else {
					goto __owned_inline_rebalance_branch_2
				}
			} else {
				goto __owned_inline_rebalance_branch_2
			}
		} else {
			goto __owned_inline_rebalance_continuation_4
		}
	__owned_inline_rebalance_branch_0:
		{
			if (__owned_inline_node_rebalance.V1.V3) != (nil) {
				goto __owned_inline_rebalance_branch_1
			} else {
				goto __owned_inline_rebalance_branch_2
			}
		}
	__owned_inline_rebalance_branch_1:
		{
			if (__owned_inline_node_rebalance.V1.V3.V0) == (2247809753) {
				goto __owned_inline_rebalance_continuation_1
			} else {
				goto __owned_inline_rebalance_branch_2
			}
		}
	__owned_inline_rebalance_branch_2:
		{
			if ((__owned_inline_node_rebalance.V3) != (nil)) && ((__owned_inline_node_rebalance.V3.V0) == (2247809753)) {
				goto __owned_inline_rebalance_branch_3
			} else {
				goto __owned_inline_rebalance_continuation_4
			}
		}
	__owned_inline_rebalance_branch_3:
		{
			if (__owned_inline_node_rebalance.V3.V1) != (nil) {
				goto __owned_inline_rebalance_branch_4
			} else {
				if ((__owned_inline_node_rebalance.V3.V3) != (nil)) && ((__owned_inline_node_rebalance.V3.V3.V0) == (2247809753)) {
					goto __owned_inline_rebalance_continuation_3
				} else {
					goto __owned_inline_rebalance_continuation_4
				}
			}
		}
	__owned_inline_rebalance_branch_4:
		{
			if (__owned_inline_node_rebalance.V3.V1.V0) == (2247809753) {
				goto __owned_inline_rebalance_continuation_2
			} else {
				if ((__owned_inline_node_rebalance.V3.V3) != (nil)) && ((__owned_inline_node_rebalance.V3.V3.V0) == (2247809753)) {
					goto __owned_inline_rebalance_continuation_3
				} else {
					goto __owned_inline_rebalance_continuation_4
				}
			}
		}
	__owned_inline_rebalance_continuation_0:
		{
			__scalar_1 := uint32(1685833310)
			__read_7 := __owned_inline_node_rebalance.V1.V3
			__dead_10 := __owned_inline_node_rebalance
			__dead_11 := __owned_inline_node_rebalance.V1
			__dead_12 := __owned_inline_node_rebalance.V1.V1
			_ = __dead_12
			__dead_12.V0 = __scalar_1
			__dead_10.V1 = __read_7
			__dead_11.V3 = __dead_10
			return __dead_11
		}
	__owned_inline_rebalance_continuation_1:
		{
			__scalar_1 := uint32(1685833310)
			__read_4 := __owned_inline_node_rebalance.V1.V3.V1
			__read_7 := __owned_inline_node_rebalance.V1.V3.V3
			__dead_10 := __owned_inline_node_rebalance
			__dead_11 := __owned_inline_node_rebalance.V1
			__dead_12 := __owned_inline_node_rebalance.V1.V3
			__dead_11.V0 = __scalar_1
			__dead_11.V3 = __read_4
			__dead_10.V1 = __read_7
			__dead_12.V1 = __dead_11
			__dead_12.V3 = __dead_10
			return __dead_12
		}
	__owned_inline_rebalance_continuation_2:
		{
			__read_4 := __owned_inline_node_rebalance.V3.V1.V1
			__scalar_6 := uint32(1685833310)
			__read_7 := __owned_inline_node_rebalance.V3.V1.V3
			__dead_10 := __owned_inline_node_rebalance
			__dead_11 := __owned_inline_node_rebalance.V3
			__dead_12 := __owned_inline_node_rebalance.V3.V1
			__dead_10.V3 = __read_4
			__dead_11.V0 = __scalar_6
			__dead_11.V1 = __read_7
			__dead_12.V1 = __dead_10
			__dead_12.V3 = __dead_11
			return __dead_12
		}
	__owned_inline_rebalance_continuation_3:
		{
			__read_4 := __owned_inline_node_rebalance.V3.V1
			__scalar_6 := uint32(1685833310)
			__dead_10 := __owned_inline_node_rebalance
			__dead_11 := __owned_inline_node_rebalance.V3
			__dead_12 := __owned_inline_node_rebalance.V3.V3
			_ = __dead_12
			__dead_10.V3 = __read_4
			__dead_12.V0 = __scalar_6
			__dead_11.V1 = __dead_10
			return __dead_11
		}
	__owned_inline_rebalance_continuation_4:
		{
			__dead_4 := __owned_inline_node_rebalance
			return __dead_4
		}
	}
}

func Call_Main___gopurs_owned_descend_0(__arg0 int64, __arg1 *Constructor_Main_Branch) *Constructor_Main_Branch {
	return Call_Main___gopurs_owned_descend_0_consume(__arg0, __arg1, nil)
}

func Call_Main___gopurs_owned_graftAndPut_0_consume(__arg0 *Constructor_Main_Branch, __donor *Constructor_Main_Branch) *Constructor_Main_Branch {
	__scalar_0 := int64(int64(5))
	__scalar_1 := uint32(1685833310)
	__read_2 := __arg0
	__scalar_3 := int64(int64(50))
	__scalar_4 := uint32(1685833310)
	__scalar_5 := int64(int64(90))
	__donor_slot_6 := __donor
	__cell_7 := __donor_slot_6
	__donor_slot_6 = nil
	if (__cell_7) == (nil) {
		__cell_7 = (&Constructor_Main_Branch{1, __scalar_4, nil, __scalar_5, nil})
	} else {
		__cell_7.V0 = __scalar_4
		__cell_7.V1 = nil
		__cell_7.V2 = __scalar_5
		__cell_7.V3 = nil
	}
	__cell_8 := __donor_slot_6
	__donor_slot_6 = nil
	if (__cell_8) == (nil) {
		__cell_8 = (&Constructor_Main_Branch{1, __scalar_1, __read_2, __scalar_3, __cell_7})
	} else {
		__cell_8.V0 = __scalar_1
		__cell_8.V1 = __read_2
		__cell_8.V2 = __scalar_3
		__cell_8.V3 = __cell_7
	}
	__cell_9 := __donor_slot_6
	__donor_slot_6 = nil
	__result_10 := Call_Main___gopurs_owned_put_0_consume(__scalar_0, __cell_8, __cell_9)
	return __result_10
}

func Call_Main___gopurs_owned_graftAndPut_0(__arg0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	return Call_Main___gopurs_owned_graftAndPut_0_consume(__arg0, nil)
}

func Call_Main___gopurs_owned_leftChild_0_consume(__arg0 *Constructor_Main_Branch, __donor *Constructor_Main_Branch) *Constructor_Main_Branch {
	if (__arg0) == (nil) {
		return nil
	} else {
		__read_0 := __arg0.V1
		return __read_0
	}
}

func Call_Main___gopurs_owned_leftChild_0(__arg0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	return Call_Main___gopurs_owned_leftChild_0_consume(__arg0, nil)
}

func Call_Main___gopurs_owned_put_0_consume(__arg0 int64, __arg1 *Constructor_Main_Branch, __donor *Constructor_Main_Branch) *Constructor_Main_Branch {
	__scalar_0 := int64(__arg0)
	__read_1 := __arg1
	__donor_slot_2 := __donor
	__result_3 := Call_Main___gopurs_owned_descend_0_consume(__scalar_0, __read_1, nil)
	__cell_4 := __donor_slot_2
	__donor_slot_2 = nil
	__result_5 := Call_Main___gopurs_owned_blacken_0_consume(__result_3, __cell_4)
	return __result_5
}

func Call_Main___gopurs_owned_put_0(__arg0 int64, __arg1 *Constructor_Main_Branch) *Constructor_Main_Branch {
	return Call_Main___gopurs_owned_put_0_consume(__arg0, __arg1, nil)
}

func Call_Main___gopurs_owned_rebalance_0_consume(__arg0 uint32, __arg1 *Constructor_Main_Branch, __arg2 int64, __arg3 *Constructor_Main_Branch, __donor *Constructor_Main_Branch) *Constructor_Main_Branch {
	if (__arg0) == (1685833310) {
		if (__arg1) != (nil) {
			if (__arg1.V0) == (2247809753) {
				if (__arg1.V1) != (nil) {
					if (__arg1.V1.V0) == (2247809753) {
						goto __owned_continuation_0
					} else {
						goto __owned_branch_0
					}
				} else {
					goto __owned_branch_0
				}
			} else {
				goto __owned_branch_2
			}
		} else {
			goto __owned_branch_2
		}
	} else {
		goto __owned_continuation_4
	}
__owned_branch_0:
	{
		if (__arg1.V3) != (nil) {
			goto __owned_branch_1
		} else {
			goto __owned_branch_2
		}
	}
__owned_branch_1:
	{
		if (__arg1.V3.V0) == (2247809753) {
			goto __owned_continuation_1
		} else {
			goto __owned_branch_2
		}
	}
__owned_branch_2:
	{
		if ((__arg3) != (nil)) && ((__arg3.V0) == (2247809753)) {
			goto __owned_branch_3
		} else {
			goto __owned_continuation_4
		}
	}
__owned_branch_3:
	{
		if (__arg3.V1) != (nil) {
			goto __owned_branch_4
		} else {
			if ((__arg3.V3) != (nil)) && ((__arg3.V3.V0) == (2247809753)) {
				goto __owned_continuation_3
			} else {
				goto __owned_continuation_4
			}
		}
	}
__owned_branch_4:
	{
		if (__arg3.V1.V0) == (2247809753) {
			goto __owned_continuation_2
		} else {
			if ((__arg3.V3) != (nil)) && ((__arg3.V3.V0) == (2247809753)) {
				goto __owned_continuation_3
			} else {
				goto __owned_continuation_4
			}
		}
	}
__owned_continuation_0:
	{
		__scalar_0 := uint32(2247809753)
		__scalar_1 := uint32(1685833310)
		__scalar_5 := int64(__arg1.V2)
		__scalar_6 := uint32(1685833310)
		__read_7 := __arg1.V3
		__scalar_8 := int64(__arg2)
		__read_9 := __arg3
		__donor_slot_12 := __donor
		__dead_10 := __arg1
		__dead_11 := __arg1.V1
		__dead_11.V0 = __scalar_1
		__dead_10.V0 = __scalar_6
		__dead_10.V1 = __read_7
		__dead_10.V2 = __scalar_8
		__dead_10.V3 = __read_9
		__cell_13 := __donor_slot_12
		__donor_slot_12 = nil
		if (__cell_13) == (nil) {
			__cell_13 = (&Constructor_Main_Branch{1, __scalar_0, __dead_11, __scalar_5, __dead_10})
		} else {
			__cell_13.V0 = __scalar_0
			__cell_13.V1 = __dead_11
			__cell_13.V2 = __scalar_5
			__cell_13.V3 = __dead_10
		}
		return __cell_13
	}
__owned_continuation_1:
	{
		__scalar_0 := uint32(2247809753)
		__scalar_1 := uint32(1685833310)
		__read_4 := __arg1.V3.V1
		__scalar_5 := int64(__arg1.V3.V2)
		__scalar_6 := uint32(1685833310)
		__read_7 := __arg1.V3.V3
		__scalar_8 := int64(__arg2)
		__read_9 := __arg3
		__donor_slot_12 := __donor
		__dead_10 := __arg1
		__dead_11 := __arg1.V3
		__dead_10.V0 = __scalar_1
		__dead_10.V3 = __read_4
		__dead_11.V0 = __scalar_6
		__dead_11.V1 = __read_7
		__dead_11.V2 = __scalar_8
		__dead_11.V3 = __read_9
		__cell_13 := __donor_slot_12
		__donor_slot_12 = nil
		if (__cell_13) == (nil) {
			__cell_13 = (&Constructor_Main_Branch{1, __scalar_0, __dead_10, __scalar_5, __dead_11})
		} else {
			__cell_13.V0 = __scalar_0
			__cell_13.V1 = __dead_10
			__cell_13.V2 = __scalar_5
			__cell_13.V3 = __dead_11
		}
		return __cell_13
	}
__owned_continuation_2:
	{
		__scalar_0 := uint32(2247809753)
		__scalar_1 := uint32(1685833310)
		__read_2 := __arg1
		__scalar_3 := int64(__arg2)
		__read_4 := __arg3.V1.V1
		__scalar_5 := int64(__arg3.V1.V2)
		__scalar_6 := uint32(1685833310)
		__read_7 := __arg3.V1.V3
		__scalar_8 := int64(__arg3.V2)
		__read_9 := __arg3.V3
		__donor_slot_12 := __donor
		__dead_10 := __arg3
		__dead_11 := __arg3.V1
		__dead_10.V0 = __scalar_1
		__dead_10.V1 = __read_2
		__dead_10.V2 = __scalar_3
		__dead_10.V3 = __read_4
		__dead_11.V0 = __scalar_6
		__dead_11.V1 = __read_7
		__dead_11.V2 = __scalar_8
		__dead_11.V3 = __read_9
		__cell_13 := __donor_slot_12
		__donor_slot_12 = nil
		if (__cell_13) == (nil) {
			__cell_13 = (&Constructor_Main_Branch{1, __scalar_0, __dead_10, __scalar_5, __dead_11})
		} else {
			__cell_13.V0 = __scalar_0
			__cell_13.V1 = __dead_10
			__cell_13.V2 = __scalar_5
			__cell_13.V3 = __dead_11
		}
		return __cell_13
	}
__owned_continuation_3:
	{
		__scalar_0 := uint32(2247809753)
		__scalar_1 := uint32(1685833310)
		__read_2 := __arg1
		__scalar_3 := int64(__arg2)
		__read_4 := __arg3.V1
		__scalar_5 := int64(__arg3.V2)
		__scalar_6 := uint32(1685833310)
		__donor_slot_12 := __donor
		__dead_10 := __arg3
		__dead_11 := __arg3.V3
		__dead_10.V0 = __scalar_1
		__dead_10.V1 = __read_2
		__dead_10.V2 = __scalar_3
		__dead_10.V3 = __read_4
		__dead_11.V0 = __scalar_6
		__cell_13 := __donor_slot_12
		__donor_slot_12 = nil
		if (__cell_13) == (nil) {
			__cell_13 = (&Constructor_Main_Branch{1, __scalar_0, __dead_10, __scalar_5, __dead_11})
		} else {
			__cell_13.V0 = __scalar_0
			__cell_13.V1 = __dead_10
			__cell_13.V2 = __scalar_5
			__cell_13.V3 = __dead_11
		}
		return __cell_13
	}
__owned_continuation_4:
	{
		__scalar_0 := uint32(__arg0)
		__read_1 := __arg1
		__scalar_2 := int64(__arg2)
		__read_3 := __arg3
		__donor_slot_4 := __donor
		__cell_5 := __donor_slot_4
		__donor_slot_4 = nil
		if (__cell_5) == (nil) {
			__cell_5 = (&Constructor_Main_Branch{1, __scalar_0, __read_1, __scalar_2, __read_3})
		} else {
			__cell_5.V0 = __scalar_0
			__cell_5.V1 = __read_1
			__cell_5.V2 = __scalar_2
			__cell_5.V3 = __read_3
		}
		return __cell_5
	}
}

func Call_Main___gopurs_owned_rebalance_0(__arg0 uint32, __arg1 *Constructor_Main_Branch, __arg2 int64, __arg3 *Constructor_Main_Branch) *Constructor_Main_Branch {
	return Call_Main___gopurs_owned_rebalance_0_consume(__arg0, __arg1, __arg2, __arg3, nil)
}

func Call_Main___gopurs_owned_descend_0_fast_overflow(__arg0 int64, __cur *Constructor_Main_Branch, __path [64]*Constructor_Main_Branch, __dirMask uint64, __depth int) *Constructor_Main_Branch {
	__r := Call_Main___gopurs_owned_descend_0_consume(__arg0, __cur, nil)
	for __depth > 0 {
		__depth--
		__p := __path[__depth]
		if (__dirMask & 1) == 0 {
			if (__p.V1) != (__r) {
				__p.V1 = __r
			}
		} else {
			if (__p.V3) != (__r) {
				__p.V3 = __r
			}
		}
		__dirMask >>= 1
		__r = Call_Main___gopurs_owned_rebalance_0_consume(__p.V0, __p.V1, __p.V2, __p.V3, __p)
	}
	return __r
}

func Call_Main___gopurs_owned_descend_0_fast(__arg0 int64, __root *Constructor_Main_Branch, __slab *[]Constructor_Main_Branch, __pos *int) *Constructor_Main_Branch {
	var __path [64]*Constructor_Main_Branch
	var __dirMask uint64
	__depth := 0
	__cur := __root
	_ = __cur
	for __cur != nil {
		if uint(__depth) >= uint(len(__path)) {
			return Call_Main___gopurs_owned_descend_0_fast_overflow(__arg0, __cur, __path, __dirMask, __depth)
		}
		__path[__depth] = __cur
		__depth++
		__dirMask <<= 1
		if (__arg0) < (__cur.V2) {
			__cur = __cur.V1
		} else {
			if (__arg0) > (__cur.V2) {
				__dirMask |= 1
				__cur = __cur.V3
			} else {
				return __root
			}
		}
	}
	if *__pos == len(*__slab) {
		*__slab = make([]Constructor_Main_Branch, 512)
		*__pos = 0
	}
	__r := &(*__slab)[*__pos]
	*__pos++
	__r.Rc = 1
	__r.V0 = 2247809753
	__r.V2 = __arg0
	if __depth == 0 {
		return __r
	}
	__depth--
	__p := __path[__depth]
	if (__dirMask & 1) == 0 {
		__p.V1 = __r
	} else {
		__p.V3 = __r
	}
	__dirMask >>= 1
	if (__p.V0) == (1685833310) {
		return __root
	}
	__r = __p
	for __depth > 0 {
		__depth--
		__p = __path[__depth]
		__d := __dirMask & 1
		_ = __d
		__dirMask >>= 1
		if __d == 0 {
			if (__p.V1) != (__r) {
				__p.V1 = __r
			}
			if (__p.V0) == (1685833310) {
				if (__r.V0) == (2247809753) {
					if ((__r.V1) != (nil)) && ((__r.V1.V0) == (2247809753)) {
						__g := __r.V1
						_ = __g
						__rot_v1 := __r.V3
						__g.V0 = 1685833310
						__p.V1 = __rot_v1
						__r.V3 = __p
						continue
					}
					if ((__r.V3) != (nil)) && ((__r.V3.V0) == (2247809753)) {
						__g := __r.V3
						__rot_v1 := __g.V1
						__rot_v2 := __g.V3
						__r.V0 = 1685833310
						__r.V3 = __rot_v1
						__p.V1 = __rot_v2
						__g.V1 = __r
						__g.V3 = __p
						__r = __g
						continue
					}
				}
				return __root
			}
			__r = __p
		} else {
			if (__p.V3) != (__r) {
				__p.V3 = __r
			}
			if (__p.V0) == (1685833310) {
				if (__r.V0) == (2247809753) {
					if ((__r.V1) != (nil)) && ((__r.V1.V0) == (2247809753)) {
						__g := __r.V1
						__rot_v0 := __g.V1
						__rot_v2 := __g.V3
						__p.V3 = __rot_v0
						__r.V0 = 1685833310
						__r.V1 = __rot_v2
						__g.V1 = __p
						__g.V3 = __r
						__r = __g
						continue
					}
					if ((__r.V3) != (nil)) && ((__r.V3.V0) == (2247809753)) {
						__g := __r.V3
						_ = __g
						__rot_v0 := __r.V1
						__p.V3 = __rot_v0
						__g.V0 = 1685833310
						__r.V1 = __p
						continue
					}
				}
				return __root
			}
			__r = __p
		}
	}
	return __r
}

func Call_Main___gopurs_owned_build_0_fast(__arg0 int64, __arg1 int64, __tree *Constructor_Main_Branch) *Constructor_Main_Branch {
	if (__tree) != (nil) {
		return Call_Main___gopurs_owned_build_0(__arg0, __arg1, __tree)
	}
	var __slab []Constructor_Main_Branch
	var __pos int
	var __path [64]*Constructor_Main_Branch
	var __dirMask uint64
	var __depth int
	var __cur *Constructor_Main_Branch
	var __r *Constructor_Main_Branch
	var __p *Constructor_Main_Branch
	var __ins_arg_0 int64
	for {
		if (__arg0) == (int64(0)) {
			return __tree
		} else {
			__ins_arg_0 = (__arg0) * (__arg1)
			__depth = 0
			__dirMask = 0
			__cur = __tree
			for __cur != nil {
				if uint(__depth) >= uint(len(__path)) {
					__tree = Call_Main___gopurs_owned_descend_0_fast_overflow(__ins_arg_0, __cur, __path, __dirMask, __depth)
					goto __done_ins_0
				}
				__path[__depth] = __cur
				__depth++
				__dirMask <<= 1
				if (__ins_arg_0) < (__cur.V2) {
					__cur = __cur.V1
				} else {
					if (__ins_arg_0) > (__cur.V2) {
						__dirMask |= 1
						__cur = __cur.V3
					} else {
						goto __skip_norm_0
					}
				}
			}
			if __pos == len(__slab) {
				__slab = make([]Constructor_Main_Branch, 512)
				__pos = 0
			}
			__r = &__slab[__pos]
			__pos++
			__r.Rc = 1
			__r.V0 = 2247809753
			__r.V2 = __ins_arg_0
			if __depth == 0 {
				__tree = __r
				__tree.V0 = 1685833310
				goto __skip_norm_0
			}
			__depth--
			__p = __path[__depth]
			if (__dirMask & 1) == 0 {
				__p.V1 = __r
			} else {
				__p.V3 = __r
			}
			__dirMask >>= 1
			if (__p.V0) == (1685833310) {
				goto __skip_norm_0
			}
			__r = __p
			for __depth > 0 {
				__depth--
				__p = __path[__depth]
				__d := __dirMask & 1
				_ = __d
				__dirMask >>= 1
				if __d == 0 {
					if (__p.V1) != (__r) {
						__p.V1 = __r
					}
					if (__p.V0) == (1685833310) {
						if (__r.V0) == (2247809753) {
							if ((__r.V1) != (nil)) && ((__r.V1.V0) == (2247809753)) {
								__g := __r.V1
								_ = __g
								__rot_v1 := __r.V3
								__g.V0 = 1685833310
								__p.V1 = __rot_v1
								__r.V3 = __p
								continue
							}
							if ((__r.V3) != (nil)) && ((__r.V3.V0) == (2247809753)) {
								__g := __r.V3
								__rot_v1 := __g.V1
								__rot_v2 := __g.V3
								__r.V0 = 1685833310
								__r.V3 = __rot_v1
								__p.V1 = __rot_v2
								__g.V1 = __r
								__g.V3 = __p
								__r = __g
								continue
							}
						}
						goto __skip_norm_0
					}
					__r = __p
				} else {
					if (__p.V3) != (__r) {
						__p.V3 = __r
					}
					if (__p.V0) == (1685833310) {
						if (__r.V0) == (2247809753) {
							if ((__r.V1) != (nil)) && ((__r.V1.V0) == (2247809753)) {
								__g := __r.V1
								__rot_v0 := __g.V1
								__rot_v2 := __g.V3
								__p.V3 = __rot_v0
								__r.V0 = 1685833310
								__r.V1 = __rot_v2
								__g.V1 = __p
								__g.V3 = __r
								__r = __g
								continue
							}
							if ((__r.V3) != (nil)) && ((__r.V3.V0) == (2247809753)) {
								__g := __r.V3
								_ = __g
								__rot_v0 := __r.V1
								__p.V3 = __rot_v0
								__g.V0 = 1685833310
								__r.V1 = __p
								continue
							}
						}
						goto __skip_norm_0
					}
					__r = __p
				}
			}
			__tree = __r
		__done_ins_0:
			if (__tree) != (nil) {
				__tree.V0 = 1685833310
			}
		__skip_norm_0:
			__next_0 := (__arg0) - (int64(1))
			__next_1 := __arg1
			__arg0 = __next_0
			__arg1 = __next_1
		}
	}
}

type Constructor_Main_Crimson struct {
	Rc uint32
}

type Constructor_Main_Onyx struct {
	Rc uint32
}

type Constructor_Main_Tip struct {
	Rc uint32
}

type Constructor_Main_Branch struct {
	Rc uint32
	V0 uint32
	V1 *Constructor_Main_Branch
	V2 int64
	V3 *Constructor_Main_Branch
}

func Call_Main_rebalance___gopurs_rslab(_dollar_clause0_0 uint32, _dollar_clause1_1 *Constructor_Main_Branch, _dollar_clause2_2 int64, _dollar_clause3_3 *Constructor_Main_Branch, __rslab *struct {
	S0 []Constructor_Main_Branch
	I0 int
	C0 int
}) *Constructor_Main_Branch {
	{
		if _dollar_clause0_0 == 1685833310 {
			{
				if _dollar_clause1_1 != nil {
					{
						var __t_tag_0 uint32 = (_dollar_clause1_1).V0
						_ = __t_tag_0
						if uint32(__t_tag_0) == 2247809753 {
							{
								var __t_tag_1 *Constructor_Main_Branch = (_dollar_clause1_1).V1
								_ = __t_tag_1
								if __t_tag_1 != nil {
									{
										var __t_tag_2 uint32 = ((_dollar_clause1_1).V1).V0
										_ = __t_tag_2
										if uint32(__t_tag_2) == 2247809753 {
											var __slab_ptr_4 *Constructor_Main_Branch
											if (__rslab.I0) < (len(__rslab.S0)) {
												__slab_ptr_4 = &__rslab.S0[__rslab.I0]
												__rslab.I0++
											} else {
												if (__rslab.C0) == (1) {
													__slab_ptr_4 = new(Constructor_Main_Branch)
													__rslab.C0 = 4
												} else {
													__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
													__slab_ptr_4 = &__rslab.S0[0]
													__rslab.I0 = 1
													if __rslab.C0 < 4096 {
														__rslab.C0 <<= 1
													}
												}
											}
											__slab_ptr_4.Rc = 1
											__slab_ptr_4.V0 = uint32(2247809753)
											__slab_ptr_4.V1 = func() *Constructor_Main_Branch {
												var __slab_ptr_2 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_2 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_2 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_2 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_2.Rc = 1
												__slab_ptr_2.V0 = uint32(1685833310)
												__slab_ptr_2.V1 = ((_dollar_clause1_1).V1).V1
												__slab_ptr_2.V2 = ((_dollar_clause1_1).V1).V2
												__slab_ptr_2.V3 = ((_dollar_clause1_1).V1).V3
												return __slab_ptr_2
											}()
											__slab_ptr_4.V2 = (_dollar_clause1_1).V2
											__slab_ptr_4.V3 = func() *Constructor_Main_Branch {
												var __slab_ptr_3 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_3 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_3 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_3 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_3.Rc = 1
												__slab_ptr_3.V0 = uint32(1685833310)
												__slab_ptr_3.V1 = (_dollar_clause1_1).V3
												__slab_ptr_3.V2 = _dollar_clause2_2
												__slab_ptr_3.V3 = _dollar_clause3_3
												return __slab_ptr_3
											}()
											return __slab_ptr_4
										}
									}
									{
										var __t_tag_3 *Constructor_Main_Branch = (_dollar_clause1_1).V3
										_ = __t_tag_3
										if __t_tag_3 != nil {
											{
												var __t_tag_4 uint32 = ((_dollar_clause1_1).V3).V0
												_ = __t_tag_4
												if uint32(__t_tag_4) == 2247809753 {
													var __slab_ptr_7 *Constructor_Main_Branch
													if (__rslab.I0) < (len(__rslab.S0)) {
														__slab_ptr_7 = &__rslab.S0[__rslab.I0]
														__rslab.I0++
													} else {
														if (__rslab.C0) == (1) {
															__slab_ptr_7 = new(Constructor_Main_Branch)
															__rslab.C0 = 4
														} else {
															__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
															__slab_ptr_7 = &__rslab.S0[0]
															__rslab.I0 = 1
															if __rslab.C0 < 4096 {
																__rslab.C0 <<= 1
															}
														}
													}
													__slab_ptr_7.Rc = 1
													__slab_ptr_7.V0 = uint32(2247809753)
													__slab_ptr_7.V1 = func() *Constructor_Main_Branch {
														var __slab_ptr_5 *Constructor_Main_Branch
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_5 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_5 = new(Constructor_Main_Branch)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																__slab_ptr_5 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_5.Rc = 1
														__slab_ptr_5.V0 = uint32(1685833310)
														__slab_ptr_5.V1 = (_dollar_clause1_1).V1
														__slab_ptr_5.V2 = (_dollar_clause1_1).V2
														__slab_ptr_5.V3 = ((_dollar_clause1_1).V3).V1
														return __slab_ptr_5
													}()
													__slab_ptr_7.V2 = ((_dollar_clause1_1).V3).V2
													__slab_ptr_7.V3 = func() *Constructor_Main_Branch {
														var __slab_ptr_6 *Constructor_Main_Branch
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_6 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_6 = new(Constructor_Main_Branch)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																__slab_ptr_6 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_6.Rc = 1
														__slab_ptr_6.V0 = uint32(1685833310)
														__slab_ptr_6.V1 = ((_dollar_clause1_1).V3).V3
														__slab_ptr_6.V2 = _dollar_clause2_2
														__slab_ptr_6.V3 = _dollar_clause3_3
														return __slab_ptr_6
													}()
													return __slab_ptr_7
												}
											}
											{
												var __t_and_6 bool = false
												if _dollar_clause3_3 != nil {
													var __t_tag_5 uint32 = (_dollar_clause3_3).V0
													_ = __t_tag_5
													__t_and_6 = (uint32(__t_tag_5) == 2247809753)
												}
												if __t_and_6 {
													{
														var __t_tag_7 *Constructor_Main_Branch = (_dollar_clause3_3).V1
														_ = __t_tag_7
														if __t_tag_7 != nil {
															{
																var __t_tag_8 uint32 = ((_dollar_clause3_3).V1).V0
																_ = __t_tag_8
																if uint32(__t_tag_8) == 2247809753 {
																	var __slab_ptr_10 *Constructor_Main_Branch
																	if (__rslab.I0) < (len(__rslab.S0)) {
																		__slab_ptr_10 = &__rslab.S0[__rslab.I0]
																		__rslab.I0++
																	} else {
																		if (__rslab.C0) == (1) {
																			__slab_ptr_10 = new(Constructor_Main_Branch)
																			__rslab.C0 = 4
																		} else {
																			__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																			__slab_ptr_10 = &__rslab.S0[0]
																			__rslab.I0 = 1
																			if __rslab.C0 < 4096 {
																				__rslab.C0 <<= 1
																			}
																		}
																	}
																	__slab_ptr_10.Rc = 1
																	__slab_ptr_10.V0 = uint32(2247809753)
																	__slab_ptr_10.V1 = func() *Constructor_Main_Branch {
																		var __slab_ptr_8 *Constructor_Main_Branch
																		if (__rslab.I0) < (len(__rslab.S0)) {
																			__slab_ptr_8 = &__rslab.S0[__rslab.I0]
																			__rslab.I0++
																		} else {
																			if (__rslab.C0) == (1) {
																				__slab_ptr_8 = new(Constructor_Main_Branch)
																				__rslab.C0 = 4
																			} else {
																				__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																				__slab_ptr_8 = &__rslab.S0[0]
																				__rslab.I0 = 1
																				if __rslab.C0 < 4096 {
																					__rslab.C0 <<= 1
																				}
																			}
																		}
																		__slab_ptr_8.Rc = 1
																		__slab_ptr_8.V0 = uint32(1685833310)
																		__slab_ptr_8.V1 = _dollar_clause1_1
																		__slab_ptr_8.V2 = _dollar_clause2_2
																		__slab_ptr_8.V3 = ((_dollar_clause3_3).V1).V1
																		return __slab_ptr_8
																	}()
																	__slab_ptr_10.V2 = ((_dollar_clause3_3).V1).V2
																	__slab_ptr_10.V3 = func() *Constructor_Main_Branch {
																		var __slab_ptr_9 *Constructor_Main_Branch
																		if (__rslab.I0) < (len(__rslab.S0)) {
																			__slab_ptr_9 = &__rslab.S0[__rslab.I0]
																			__rslab.I0++
																		} else {
																			if (__rslab.C0) == (1) {
																				__slab_ptr_9 = new(Constructor_Main_Branch)
																				__rslab.C0 = 4
																			} else {
																				__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																				__slab_ptr_9 = &__rslab.S0[0]
																				__rslab.I0 = 1
																				if __rslab.C0 < 4096 {
																					__rslab.C0 <<= 1
																				}
																			}
																		}
																		__slab_ptr_9.Rc = 1
																		__slab_ptr_9.V0 = uint32(1685833310)
																		__slab_ptr_9.V1 = ((_dollar_clause3_3).V1).V3
																		__slab_ptr_9.V2 = (_dollar_clause3_3).V2
																		__slab_ptr_9.V3 = (_dollar_clause3_3).V3
																		return __slab_ptr_9
																	}()
																	return __slab_ptr_10
																}
															}
															{
																var __t_tag_9 *Constructor_Main_Branch = (_dollar_clause3_3).V3
																_ = __t_tag_9
																var __t_and_11 bool = false
																if __t_tag_9 != nil {
																	var __t_tag_10 uint32 = ((_dollar_clause3_3).V3).V0
																	_ = __t_tag_10
																	__t_and_11 = (uint32(__t_tag_10) == 2247809753)
																}
																if __t_and_11 {
																	var __slab_ptr_13 *Constructor_Main_Branch
																	if (__rslab.I0) < (len(__rslab.S0)) {
																		__slab_ptr_13 = &__rslab.S0[__rslab.I0]
																		__rslab.I0++
																	} else {
																		if (__rslab.C0) == (1) {
																			__slab_ptr_13 = new(Constructor_Main_Branch)
																			__rslab.C0 = 4
																		} else {
																			__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																			__slab_ptr_13 = &__rslab.S0[0]
																			__rslab.I0 = 1
																			if __rslab.C0 < 4096 {
																				__rslab.C0 <<= 1
																			}
																		}
																	}
																	__slab_ptr_13.Rc = 1
																	__slab_ptr_13.V0 = uint32(2247809753)
																	__slab_ptr_13.V1 = func() *Constructor_Main_Branch {
																		var __slab_ptr_11 *Constructor_Main_Branch
																		if (__rslab.I0) < (len(__rslab.S0)) {
																			__slab_ptr_11 = &__rslab.S0[__rslab.I0]
																			__rslab.I0++
																		} else {
																			if (__rslab.C0) == (1) {
																				__slab_ptr_11 = new(Constructor_Main_Branch)
																				__rslab.C0 = 4
																			} else {
																				__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																				__slab_ptr_11 = &__rslab.S0[0]
																				__rslab.I0 = 1
																				if __rslab.C0 < 4096 {
																					__rslab.C0 <<= 1
																				}
																			}
																		}
																		__slab_ptr_11.Rc = 1
																		__slab_ptr_11.V0 = uint32(1685833310)
																		__slab_ptr_11.V1 = _dollar_clause1_1
																		__slab_ptr_11.V2 = _dollar_clause2_2
																		__slab_ptr_11.V3 = (_dollar_clause3_3).V1
																		return __slab_ptr_11
																	}()
																	__slab_ptr_13.V2 = (_dollar_clause3_3).V2
																	__slab_ptr_13.V3 = func() *Constructor_Main_Branch {
																		var __slab_ptr_12 *Constructor_Main_Branch
																		if (__rslab.I0) < (len(__rslab.S0)) {
																			__slab_ptr_12 = &__rslab.S0[__rslab.I0]
																			__rslab.I0++
																		} else {
																			if (__rslab.C0) == (1) {
																				__slab_ptr_12 = new(Constructor_Main_Branch)
																				__rslab.C0 = 4
																			} else {
																				__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																				__slab_ptr_12 = &__rslab.S0[0]
																				__rslab.I0 = 1
																				if __rslab.C0 < 4096 {
																					__rslab.C0 <<= 1
																				}
																			}
																		}
																		__slab_ptr_12.Rc = 1
																		__slab_ptr_12.V0 = uint32(1685833310)
																		__slab_ptr_12.V1 = ((_dollar_clause3_3).V3).V1
																		__slab_ptr_12.V2 = ((_dollar_clause3_3).V3).V2
																		__slab_ptr_12.V3 = ((_dollar_clause3_3).V3).V3
																		return __slab_ptr_12
																	}()
																	return __slab_ptr_13
																}
															}
															{
																var __slab_ptr_14 *Constructor_Main_Branch
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_14 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_14 = new(Constructor_Main_Branch)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																		__slab_ptr_14 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_14.Rc = 1
																__slab_ptr_14.V0 = _dollar_clause0_0
																__slab_ptr_14.V1 = _dollar_clause1_1
																__slab_ptr_14.V2 = _dollar_clause2_2
																__slab_ptr_14.V3 = _dollar_clause3_3
																return __slab_ptr_14
															}
														}
													}
													{
														var __t_tag_13 *Constructor_Main_Branch = (_dollar_clause3_3).V3
														_ = __t_tag_13
														var __t_and_15 bool = false
														if __t_tag_13 != nil {
															var __t_tag_14 uint32 = ((_dollar_clause3_3).V3).V0
															_ = __t_tag_14
															__t_and_15 = (uint32(__t_tag_14) == 2247809753)
														}
														if __t_and_15 {
															var __slab_ptr_17 *Constructor_Main_Branch
															if (__rslab.I0) < (len(__rslab.S0)) {
																__slab_ptr_17 = &__rslab.S0[__rslab.I0]
																__rslab.I0++
															} else {
																if (__rslab.C0) == (1) {
																	__slab_ptr_17 = new(Constructor_Main_Branch)
																	__rslab.C0 = 4
																} else {
																	__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																	__slab_ptr_17 = &__rslab.S0[0]
																	__rslab.I0 = 1
																	if __rslab.C0 < 4096 {
																		__rslab.C0 <<= 1
																	}
																}
															}
															__slab_ptr_17.Rc = 1
															__slab_ptr_17.V0 = uint32(2247809753)
															__slab_ptr_17.V1 = func() *Constructor_Main_Branch {
																var __slab_ptr_15 *Constructor_Main_Branch
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_15 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_15 = new(Constructor_Main_Branch)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																		__slab_ptr_15 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_15.Rc = 1
																__slab_ptr_15.V0 = uint32(1685833310)
																__slab_ptr_15.V1 = _dollar_clause1_1
																__slab_ptr_15.V2 = _dollar_clause2_2
																__slab_ptr_15.V3 = (_dollar_clause3_3).V1
																return __slab_ptr_15
															}()
															__slab_ptr_17.V2 = (_dollar_clause3_3).V2
															__slab_ptr_17.V3 = func() *Constructor_Main_Branch {
																var __slab_ptr_16 *Constructor_Main_Branch
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_16 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_16 = new(Constructor_Main_Branch)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																		__slab_ptr_16 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_16.Rc = 1
																__slab_ptr_16.V0 = uint32(1685833310)
																__slab_ptr_16.V1 = ((_dollar_clause3_3).V3).V1
																__slab_ptr_16.V2 = ((_dollar_clause3_3).V3).V2
																__slab_ptr_16.V3 = ((_dollar_clause3_3).V3).V3
																return __slab_ptr_16
															}()
															return __slab_ptr_17
														}
													}
													{
														var __slab_ptr_18 *Constructor_Main_Branch
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_18 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_18 = new(Constructor_Main_Branch)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																__slab_ptr_18 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_18.Rc = 1
														__slab_ptr_18.V0 = _dollar_clause0_0
														__slab_ptr_18.V1 = _dollar_clause1_1
														__slab_ptr_18.V2 = _dollar_clause2_2
														__slab_ptr_18.V3 = _dollar_clause3_3
														return __slab_ptr_18
													}
												}
											}
											{
												var __slab_ptr_19 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_19 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_19 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_19 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_19.Rc = 1
												__slab_ptr_19.V0 = _dollar_clause0_0
												__slab_ptr_19.V1 = _dollar_clause1_1
												__slab_ptr_19.V2 = _dollar_clause2_2
												__slab_ptr_19.V3 = _dollar_clause3_3
												return __slab_ptr_19
											}
										}
									}
									{
										var __t_and_19 bool = false
										if _dollar_clause3_3 != nil {
											var __t_tag_18 uint32 = (_dollar_clause3_3).V0
											_ = __t_tag_18
											__t_and_19 = (uint32(__t_tag_18) == 2247809753)
										}
										if __t_and_19 {
											{
												var __t_tag_20 *Constructor_Main_Branch = (_dollar_clause3_3).V1
												_ = __t_tag_20
												if __t_tag_20 != nil {
													{
														var __t_tag_21 uint32 = ((_dollar_clause3_3).V1).V0
														_ = __t_tag_21
														if uint32(__t_tag_21) == 2247809753 {
															var __slab_ptr_22 *Constructor_Main_Branch
															if (__rslab.I0) < (len(__rslab.S0)) {
																__slab_ptr_22 = &__rslab.S0[__rslab.I0]
																__rslab.I0++
															} else {
																if (__rslab.C0) == (1) {
																	__slab_ptr_22 = new(Constructor_Main_Branch)
																	__rslab.C0 = 4
																} else {
																	__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																	__slab_ptr_22 = &__rslab.S0[0]
																	__rslab.I0 = 1
																	if __rslab.C0 < 4096 {
																		__rslab.C0 <<= 1
																	}
																}
															}
															__slab_ptr_22.Rc = 1
															__slab_ptr_22.V0 = uint32(2247809753)
															__slab_ptr_22.V1 = func() *Constructor_Main_Branch {
																var __slab_ptr_20 *Constructor_Main_Branch
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_20 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_20 = new(Constructor_Main_Branch)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																		__slab_ptr_20 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_20.Rc = 1
																__slab_ptr_20.V0 = uint32(1685833310)
																__slab_ptr_20.V1 = _dollar_clause1_1
																__slab_ptr_20.V2 = _dollar_clause2_2
																__slab_ptr_20.V3 = ((_dollar_clause3_3).V1).V1
																return __slab_ptr_20
															}()
															__slab_ptr_22.V2 = ((_dollar_clause3_3).V1).V2
															__slab_ptr_22.V3 = func() *Constructor_Main_Branch {
																var __slab_ptr_21 *Constructor_Main_Branch
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_21 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_21 = new(Constructor_Main_Branch)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																		__slab_ptr_21 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_21.Rc = 1
																__slab_ptr_21.V0 = uint32(1685833310)
																__slab_ptr_21.V1 = ((_dollar_clause3_3).V1).V3
																__slab_ptr_21.V2 = (_dollar_clause3_3).V2
																__slab_ptr_21.V3 = (_dollar_clause3_3).V3
																return __slab_ptr_21
															}()
															return __slab_ptr_22
														}
													}
													{
														var __t_tag_22 *Constructor_Main_Branch = (_dollar_clause3_3).V3
														_ = __t_tag_22
														var __t_and_24 bool = false
														if __t_tag_22 != nil {
															var __t_tag_23 uint32 = ((_dollar_clause3_3).V3).V0
															_ = __t_tag_23
															__t_and_24 = (uint32(__t_tag_23) == 2247809753)
														}
														if __t_and_24 {
															var __slab_ptr_25 *Constructor_Main_Branch
															if (__rslab.I0) < (len(__rslab.S0)) {
																__slab_ptr_25 = &__rslab.S0[__rslab.I0]
																__rslab.I0++
															} else {
																if (__rslab.C0) == (1) {
																	__slab_ptr_25 = new(Constructor_Main_Branch)
																	__rslab.C0 = 4
																} else {
																	__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																	__slab_ptr_25 = &__rslab.S0[0]
																	__rslab.I0 = 1
																	if __rslab.C0 < 4096 {
																		__rslab.C0 <<= 1
																	}
																}
															}
															__slab_ptr_25.Rc = 1
															__slab_ptr_25.V0 = uint32(2247809753)
															__slab_ptr_25.V1 = func() *Constructor_Main_Branch {
																var __slab_ptr_23 *Constructor_Main_Branch
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_23 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_23 = new(Constructor_Main_Branch)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																		__slab_ptr_23 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_23.Rc = 1
																__slab_ptr_23.V0 = uint32(1685833310)
																__slab_ptr_23.V1 = _dollar_clause1_1
																__slab_ptr_23.V2 = _dollar_clause2_2
																__slab_ptr_23.V3 = (_dollar_clause3_3).V1
																return __slab_ptr_23
															}()
															__slab_ptr_25.V2 = (_dollar_clause3_3).V2
															__slab_ptr_25.V3 = func() *Constructor_Main_Branch {
																var __slab_ptr_24 *Constructor_Main_Branch
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_24 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_24 = new(Constructor_Main_Branch)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																		__slab_ptr_24 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_24.Rc = 1
																__slab_ptr_24.V0 = uint32(1685833310)
																__slab_ptr_24.V1 = ((_dollar_clause3_3).V3).V1
																__slab_ptr_24.V2 = ((_dollar_clause3_3).V3).V2
																__slab_ptr_24.V3 = ((_dollar_clause3_3).V3).V3
																return __slab_ptr_24
															}()
															return __slab_ptr_25
														}
													}
													{
														var __slab_ptr_26 *Constructor_Main_Branch
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_26 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_26 = new(Constructor_Main_Branch)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																__slab_ptr_26 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_26.Rc = 1
														__slab_ptr_26.V0 = _dollar_clause0_0
														__slab_ptr_26.V1 = _dollar_clause1_1
														__slab_ptr_26.V2 = _dollar_clause2_2
														__slab_ptr_26.V3 = _dollar_clause3_3
														return __slab_ptr_26
													}
												}
											}
											{
												var __t_tag_26 *Constructor_Main_Branch = (_dollar_clause3_3).V3
												_ = __t_tag_26
												var __t_and_28 bool = false
												if __t_tag_26 != nil {
													var __t_tag_27 uint32 = ((_dollar_clause3_3).V3).V0
													_ = __t_tag_27
													__t_and_28 = (uint32(__t_tag_27) == 2247809753)
												}
												if __t_and_28 {
													var __slab_ptr_29 *Constructor_Main_Branch
													if (__rslab.I0) < (len(__rslab.S0)) {
														__slab_ptr_29 = &__rslab.S0[__rslab.I0]
														__rslab.I0++
													} else {
														if (__rslab.C0) == (1) {
															__slab_ptr_29 = new(Constructor_Main_Branch)
															__rslab.C0 = 4
														} else {
															__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
															__slab_ptr_29 = &__rslab.S0[0]
															__rslab.I0 = 1
															if __rslab.C0 < 4096 {
																__rslab.C0 <<= 1
															}
														}
													}
													__slab_ptr_29.Rc = 1
													__slab_ptr_29.V0 = uint32(2247809753)
													__slab_ptr_29.V1 = func() *Constructor_Main_Branch {
														var __slab_ptr_27 *Constructor_Main_Branch
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_27 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_27 = new(Constructor_Main_Branch)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																__slab_ptr_27 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_27.Rc = 1
														__slab_ptr_27.V0 = uint32(1685833310)
														__slab_ptr_27.V1 = _dollar_clause1_1
														__slab_ptr_27.V2 = _dollar_clause2_2
														__slab_ptr_27.V3 = (_dollar_clause3_3).V1
														return __slab_ptr_27
													}()
													__slab_ptr_29.V2 = (_dollar_clause3_3).V2
													__slab_ptr_29.V3 = func() *Constructor_Main_Branch {
														var __slab_ptr_28 *Constructor_Main_Branch
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_28 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_28 = new(Constructor_Main_Branch)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																__slab_ptr_28 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_28.Rc = 1
														__slab_ptr_28.V0 = uint32(1685833310)
														__slab_ptr_28.V1 = ((_dollar_clause3_3).V3).V1
														__slab_ptr_28.V2 = ((_dollar_clause3_3).V3).V2
														__slab_ptr_28.V3 = ((_dollar_clause3_3).V3).V3
														return __slab_ptr_28
													}()
													return __slab_ptr_29
												}
											}
											{
												var __slab_ptr_30 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_30 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_30 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_30 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_30.Rc = 1
												__slab_ptr_30.V0 = _dollar_clause0_0
												__slab_ptr_30.V1 = _dollar_clause1_1
												__slab_ptr_30.V2 = _dollar_clause2_2
												__slab_ptr_30.V3 = _dollar_clause3_3
												return __slab_ptr_30
											}
										}
									}
									{
										var __slab_ptr_31 *Constructor_Main_Branch
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_31 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_31 = new(Constructor_Main_Branch)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
												__slab_ptr_31 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_31.Rc = 1
										__slab_ptr_31.V0 = _dollar_clause0_0
										__slab_ptr_31.V1 = _dollar_clause1_1
										__slab_ptr_31.V2 = _dollar_clause2_2
										__slab_ptr_31.V3 = _dollar_clause3_3
										return __slab_ptr_31
									}
								}
							}
							{
								var __t_tag_31 *Constructor_Main_Branch = (_dollar_clause1_1).V3
								_ = __t_tag_31
								if __t_tag_31 != nil {
									{
										var __t_tag_32 uint32 = ((_dollar_clause1_1).V3).V0
										_ = __t_tag_32
										if uint32(__t_tag_32) == 2247809753 {
											var __slab_ptr_34 *Constructor_Main_Branch
											if (__rslab.I0) < (len(__rslab.S0)) {
												__slab_ptr_34 = &__rslab.S0[__rslab.I0]
												__rslab.I0++
											} else {
												if (__rslab.C0) == (1) {
													__slab_ptr_34 = new(Constructor_Main_Branch)
													__rslab.C0 = 4
												} else {
													__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
													__slab_ptr_34 = &__rslab.S0[0]
													__rslab.I0 = 1
													if __rslab.C0 < 4096 {
														__rslab.C0 <<= 1
													}
												}
											}
											__slab_ptr_34.Rc = 1
											__slab_ptr_34.V0 = uint32(2247809753)
											__slab_ptr_34.V1 = func() *Constructor_Main_Branch {
												var __slab_ptr_32 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_32 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_32 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_32 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_32.Rc = 1
												__slab_ptr_32.V0 = uint32(1685833310)
												__slab_ptr_32.V1 = (_dollar_clause1_1).V1
												__slab_ptr_32.V2 = (_dollar_clause1_1).V2
												__slab_ptr_32.V3 = ((_dollar_clause1_1).V3).V1
												return __slab_ptr_32
											}()
											__slab_ptr_34.V2 = ((_dollar_clause1_1).V3).V2
											__slab_ptr_34.V3 = func() *Constructor_Main_Branch {
												var __slab_ptr_33 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_33 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_33 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_33 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_33.Rc = 1
												__slab_ptr_33.V0 = uint32(1685833310)
												__slab_ptr_33.V1 = ((_dollar_clause1_1).V3).V3
												__slab_ptr_33.V2 = _dollar_clause2_2
												__slab_ptr_33.V3 = _dollar_clause3_3
												return __slab_ptr_33
											}()
											return __slab_ptr_34
										}
									}
									{
										var __t_and_34 bool = false
										if _dollar_clause3_3 != nil {
											var __t_tag_33 uint32 = (_dollar_clause3_3).V0
											_ = __t_tag_33
											__t_and_34 = (uint32(__t_tag_33) == 2247809753)
										}
										if __t_and_34 {
											{
												var __t_tag_35 *Constructor_Main_Branch = (_dollar_clause3_3).V1
												_ = __t_tag_35
												if __t_tag_35 != nil {
													{
														var __t_tag_36 uint32 = ((_dollar_clause3_3).V1).V0
														_ = __t_tag_36
														if uint32(__t_tag_36) == 2247809753 {
															var __slab_ptr_37 *Constructor_Main_Branch
															if (__rslab.I0) < (len(__rslab.S0)) {
																__slab_ptr_37 = &__rslab.S0[__rslab.I0]
																__rslab.I0++
															} else {
																if (__rslab.C0) == (1) {
																	__slab_ptr_37 = new(Constructor_Main_Branch)
																	__rslab.C0 = 4
																} else {
																	__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																	__slab_ptr_37 = &__rslab.S0[0]
																	__rslab.I0 = 1
																	if __rslab.C0 < 4096 {
																		__rslab.C0 <<= 1
																	}
																}
															}
															__slab_ptr_37.Rc = 1
															__slab_ptr_37.V0 = uint32(2247809753)
															__slab_ptr_37.V1 = func() *Constructor_Main_Branch {
																var __slab_ptr_35 *Constructor_Main_Branch
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_35 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_35 = new(Constructor_Main_Branch)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																		__slab_ptr_35 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_35.Rc = 1
																__slab_ptr_35.V0 = uint32(1685833310)
																__slab_ptr_35.V1 = _dollar_clause1_1
																__slab_ptr_35.V2 = _dollar_clause2_2
																__slab_ptr_35.V3 = ((_dollar_clause3_3).V1).V1
																return __slab_ptr_35
															}()
															__slab_ptr_37.V2 = ((_dollar_clause3_3).V1).V2
															__slab_ptr_37.V3 = func() *Constructor_Main_Branch {
																var __slab_ptr_36 *Constructor_Main_Branch
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_36 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_36 = new(Constructor_Main_Branch)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																		__slab_ptr_36 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_36.Rc = 1
																__slab_ptr_36.V0 = uint32(1685833310)
																__slab_ptr_36.V1 = ((_dollar_clause3_3).V1).V3
																__slab_ptr_36.V2 = (_dollar_clause3_3).V2
																__slab_ptr_36.V3 = (_dollar_clause3_3).V3
																return __slab_ptr_36
															}()
															return __slab_ptr_37
														}
													}
													{
														var __t_tag_37 *Constructor_Main_Branch = (_dollar_clause3_3).V3
														_ = __t_tag_37
														var __t_and_39 bool = false
														if __t_tag_37 != nil {
															var __t_tag_38 uint32 = ((_dollar_clause3_3).V3).V0
															_ = __t_tag_38
															__t_and_39 = (uint32(__t_tag_38) == 2247809753)
														}
														if __t_and_39 {
															var __slab_ptr_40 *Constructor_Main_Branch
															if (__rslab.I0) < (len(__rslab.S0)) {
																__slab_ptr_40 = &__rslab.S0[__rslab.I0]
																__rslab.I0++
															} else {
																if (__rslab.C0) == (1) {
																	__slab_ptr_40 = new(Constructor_Main_Branch)
																	__rslab.C0 = 4
																} else {
																	__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																	__slab_ptr_40 = &__rslab.S0[0]
																	__rslab.I0 = 1
																	if __rslab.C0 < 4096 {
																		__rslab.C0 <<= 1
																	}
																}
															}
															__slab_ptr_40.Rc = 1
															__slab_ptr_40.V0 = uint32(2247809753)
															__slab_ptr_40.V1 = func() *Constructor_Main_Branch {
																var __slab_ptr_38 *Constructor_Main_Branch
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_38 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_38 = new(Constructor_Main_Branch)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																		__slab_ptr_38 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_38.Rc = 1
																__slab_ptr_38.V0 = uint32(1685833310)
																__slab_ptr_38.V1 = _dollar_clause1_1
																__slab_ptr_38.V2 = _dollar_clause2_2
																__slab_ptr_38.V3 = (_dollar_clause3_3).V1
																return __slab_ptr_38
															}()
															__slab_ptr_40.V2 = (_dollar_clause3_3).V2
															__slab_ptr_40.V3 = func() *Constructor_Main_Branch {
																var __slab_ptr_39 *Constructor_Main_Branch
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_39 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_39 = new(Constructor_Main_Branch)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																		__slab_ptr_39 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_39.Rc = 1
																__slab_ptr_39.V0 = uint32(1685833310)
																__slab_ptr_39.V1 = ((_dollar_clause3_3).V3).V1
																__slab_ptr_39.V2 = ((_dollar_clause3_3).V3).V2
																__slab_ptr_39.V3 = ((_dollar_clause3_3).V3).V3
																return __slab_ptr_39
															}()
															return __slab_ptr_40
														}
													}
													{
														var __slab_ptr_41 *Constructor_Main_Branch
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_41 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_41 = new(Constructor_Main_Branch)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																__slab_ptr_41 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_41.Rc = 1
														__slab_ptr_41.V0 = _dollar_clause0_0
														__slab_ptr_41.V1 = _dollar_clause1_1
														__slab_ptr_41.V2 = _dollar_clause2_2
														__slab_ptr_41.V3 = _dollar_clause3_3
														return __slab_ptr_41
													}
												}
											}
											{
												var __t_tag_41 *Constructor_Main_Branch = (_dollar_clause3_3).V3
												_ = __t_tag_41
												var __t_and_43 bool = false
												if __t_tag_41 != nil {
													var __t_tag_42 uint32 = ((_dollar_clause3_3).V3).V0
													_ = __t_tag_42
													__t_and_43 = (uint32(__t_tag_42) == 2247809753)
												}
												if __t_and_43 {
													var __slab_ptr_44 *Constructor_Main_Branch
													if (__rslab.I0) < (len(__rslab.S0)) {
														__slab_ptr_44 = &__rslab.S0[__rslab.I0]
														__rslab.I0++
													} else {
														if (__rslab.C0) == (1) {
															__slab_ptr_44 = new(Constructor_Main_Branch)
															__rslab.C0 = 4
														} else {
															__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
															__slab_ptr_44 = &__rslab.S0[0]
															__rslab.I0 = 1
															if __rslab.C0 < 4096 {
																__rslab.C0 <<= 1
															}
														}
													}
													__slab_ptr_44.Rc = 1
													__slab_ptr_44.V0 = uint32(2247809753)
													__slab_ptr_44.V1 = func() *Constructor_Main_Branch {
														var __slab_ptr_42 *Constructor_Main_Branch
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_42 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_42 = new(Constructor_Main_Branch)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																__slab_ptr_42 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_42.Rc = 1
														__slab_ptr_42.V0 = uint32(1685833310)
														__slab_ptr_42.V1 = _dollar_clause1_1
														__slab_ptr_42.V2 = _dollar_clause2_2
														__slab_ptr_42.V3 = (_dollar_clause3_3).V1
														return __slab_ptr_42
													}()
													__slab_ptr_44.V2 = (_dollar_clause3_3).V2
													__slab_ptr_44.V3 = func() *Constructor_Main_Branch {
														var __slab_ptr_43 *Constructor_Main_Branch
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_43 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_43 = new(Constructor_Main_Branch)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																__slab_ptr_43 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_43.Rc = 1
														__slab_ptr_43.V0 = uint32(1685833310)
														__slab_ptr_43.V1 = ((_dollar_clause3_3).V3).V1
														__slab_ptr_43.V2 = ((_dollar_clause3_3).V3).V2
														__slab_ptr_43.V3 = ((_dollar_clause3_3).V3).V3
														return __slab_ptr_43
													}()
													return __slab_ptr_44
												}
											}
											{
												var __slab_ptr_45 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_45 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_45 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_45 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_45.Rc = 1
												__slab_ptr_45.V0 = _dollar_clause0_0
												__slab_ptr_45.V1 = _dollar_clause1_1
												__slab_ptr_45.V2 = _dollar_clause2_2
												__slab_ptr_45.V3 = _dollar_clause3_3
												return __slab_ptr_45
											}
										}
									}
									{
										var __slab_ptr_46 *Constructor_Main_Branch
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_46 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_46 = new(Constructor_Main_Branch)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
												__slab_ptr_46 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_46.Rc = 1
										__slab_ptr_46.V0 = _dollar_clause0_0
										__slab_ptr_46.V1 = _dollar_clause1_1
										__slab_ptr_46.V2 = _dollar_clause2_2
										__slab_ptr_46.V3 = _dollar_clause3_3
										return __slab_ptr_46
									}
								}
							}
							{
								var __t_and_47 bool = false
								if _dollar_clause3_3 != nil {
									var __t_tag_46 uint32 = (_dollar_clause3_3).V0
									_ = __t_tag_46
									__t_and_47 = (uint32(__t_tag_46) == 2247809753)
								}
								if __t_and_47 {
									{
										var __t_tag_48 *Constructor_Main_Branch = (_dollar_clause3_3).V1
										_ = __t_tag_48
										if __t_tag_48 != nil {
											{
												var __t_tag_49 uint32 = ((_dollar_clause3_3).V1).V0
												_ = __t_tag_49
												if uint32(__t_tag_49) == 2247809753 {
													var __slab_ptr_49 *Constructor_Main_Branch
													if (__rslab.I0) < (len(__rslab.S0)) {
														__slab_ptr_49 = &__rslab.S0[__rslab.I0]
														__rslab.I0++
													} else {
														if (__rslab.C0) == (1) {
															__slab_ptr_49 = new(Constructor_Main_Branch)
															__rslab.C0 = 4
														} else {
															__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
															__slab_ptr_49 = &__rslab.S0[0]
															__rslab.I0 = 1
															if __rslab.C0 < 4096 {
																__rslab.C0 <<= 1
															}
														}
													}
													__slab_ptr_49.Rc = 1
													__slab_ptr_49.V0 = uint32(2247809753)
													__slab_ptr_49.V1 = func() *Constructor_Main_Branch {
														var __slab_ptr_47 *Constructor_Main_Branch
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_47 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_47 = new(Constructor_Main_Branch)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																__slab_ptr_47 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_47.Rc = 1
														__slab_ptr_47.V0 = uint32(1685833310)
														__slab_ptr_47.V1 = _dollar_clause1_1
														__slab_ptr_47.V2 = _dollar_clause2_2
														__slab_ptr_47.V3 = ((_dollar_clause3_3).V1).V1
														return __slab_ptr_47
													}()
													__slab_ptr_49.V2 = ((_dollar_clause3_3).V1).V2
													__slab_ptr_49.V3 = func() *Constructor_Main_Branch {
														var __slab_ptr_48 *Constructor_Main_Branch
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_48 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_48 = new(Constructor_Main_Branch)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																__slab_ptr_48 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_48.Rc = 1
														__slab_ptr_48.V0 = uint32(1685833310)
														__slab_ptr_48.V1 = ((_dollar_clause3_3).V1).V3
														__slab_ptr_48.V2 = (_dollar_clause3_3).V2
														__slab_ptr_48.V3 = (_dollar_clause3_3).V3
														return __slab_ptr_48
													}()
													return __slab_ptr_49
												}
											}
											{
												var __t_tag_50 *Constructor_Main_Branch = (_dollar_clause3_3).V3
												_ = __t_tag_50
												var __t_and_52 bool = false
												if __t_tag_50 != nil {
													var __t_tag_51 uint32 = ((_dollar_clause3_3).V3).V0
													_ = __t_tag_51
													__t_and_52 = (uint32(__t_tag_51) == 2247809753)
												}
												if __t_and_52 {
													var __slab_ptr_52 *Constructor_Main_Branch
													if (__rslab.I0) < (len(__rslab.S0)) {
														__slab_ptr_52 = &__rslab.S0[__rslab.I0]
														__rslab.I0++
													} else {
														if (__rslab.C0) == (1) {
															__slab_ptr_52 = new(Constructor_Main_Branch)
															__rslab.C0 = 4
														} else {
															__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
															__slab_ptr_52 = &__rslab.S0[0]
															__rslab.I0 = 1
															if __rslab.C0 < 4096 {
																__rslab.C0 <<= 1
															}
														}
													}
													__slab_ptr_52.Rc = 1
													__slab_ptr_52.V0 = uint32(2247809753)
													__slab_ptr_52.V1 = func() *Constructor_Main_Branch {
														var __slab_ptr_50 *Constructor_Main_Branch
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_50 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_50 = new(Constructor_Main_Branch)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																__slab_ptr_50 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_50.Rc = 1
														__slab_ptr_50.V0 = uint32(1685833310)
														__slab_ptr_50.V1 = _dollar_clause1_1
														__slab_ptr_50.V2 = _dollar_clause2_2
														__slab_ptr_50.V3 = (_dollar_clause3_3).V1
														return __slab_ptr_50
													}()
													__slab_ptr_52.V2 = (_dollar_clause3_3).V2
													__slab_ptr_52.V3 = func() *Constructor_Main_Branch {
														var __slab_ptr_51 *Constructor_Main_Branch
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_51 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_51 = new(Constructor_Main_Branch)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
																__slab_ptr_51 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_51.Rc = 1
														__slab_ptr_51.V0 = uint32(1685833310)
														__slab_ptr_51.V1 = ((_dollar_clause3_3).V3).V1
														__slab_ptr_51.V2 = ((_dollar_clause3_3).V3).V2
														__slab_ptr_51.V3 = ((_dollar_clause3_3).V3).V3
														return __slab_ptr_51
													}()
													return __slab_ptr_52
												}
											}
											{
												var __slab_ptr_53 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_53 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_53 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_53 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_53.Rc = 1
												__slab_ptr_53.V0 = _dollar_clause0_0
												__slab_ptr_53.V1 = _dollar_clause1_1
												__slab_ptr_53.V2 = _dollar_clause2_2
												__slab_ptr_53.V3 = _dollar_clause3_3
												return __slab_ptr_53
											}
										}
									}
									{
										var __t_tag_54 *Constructor_Main_Branch = (_dollar_clause3_3).V3
										_ = __t_tag_54
										var __t_and_56 bool = false
										if __t_tag_54 != nil {
											var __t_tag_55 uint32 = ((_dollar_clause3_3).V3).V0
											_ = __t_tag_55
											__t_and_56 = (uint32(__t_tag_55) == 2247809753)
										}
										if __t_and_56 {
											var __slab_ptr_56 *Constructor_Main_Branch
											if (__rslab.I0) < (len(__rslab.S0)) {
												__slab_ptr_56 = &__rslab.S0[__rslab.I0]
												__rslab.I0++
											} else {
												if (__rslab.C0) == (1) {
													__slab_ptr_56 = new(Constructor_Main_Branch)
													__rslab.C0 = 4
												} else {
													__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
													__slab_ptr_56 = &__rslab.S0[0]
													__rslab.I0 = 1
													if __rslab.C0 < 4096 {
														__rslab.C0 <<= 1
													}
												}
											}
											__slab_ptr_56.Rc = 1
											__slab_ptr_56.V0 = uint32(2247809753)
											__slab_ptr_56.V1 = func() *Constructor_Main_Branch {
												var __slab_ptr_54 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_54 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_54 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_54 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_54.Rc = 1
												__slab_ptr_54.V0 = uint32(1685833310)
												__slab_ptr_54.V1 = _dollar_clause1_1
												__slab_ptr_54.V2 = _dollar_clause2_2
												__slab_ptr_54.V3 = (_dollar_clause3_3).V1
												return __slab_ptr_54
											}()
											__slab_ptr_56.V2 = (_dollar_clause3_3).V2
											__slab_ptr_56.V3 = func() *Constructor_Main_Branch {
												var __slab_ptr_55 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_55 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_55 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_55 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_55.Rc = 1
												__slab_ptr_55.V0 = uint32(1685833310)
												__slab_ptr_55.V1 = ((_dollar_clause3_3).V3).V1
												__slab_ptr_55.V2 = ((_dollar_clause3_3).V3).V2
												__slab_ptr_55.V3 = ((_dollar_clause3_3).V3).V3
												return __slab_ptr_55
											}()
											return __slab_ptr_56
										}
									}
									{
										var __slab_ptr_57 *Constructor_Main_Branch
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_57 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_57 = new(Constructor_Main_Branch)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
												__slab_ptr_57 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_57.Rc = 1
										__slab_ptr_57.V0 = _dollar_clause0_0
										__slab_ptr_57.V1 = _dollar_clause1_1
										__slab_ptr_57.V2 = _dollar_clause2_2
										__slab_ptr_57.V3 = _dollar_clause3_3
										return __slab_ptr_57
									}
								}
							}
							{
								var __slab_ptr_58 *Constructor_Main_Branch
								if (__rslab.I0) < (len(__rslab.S0)) {
									__slab_ptr_58 = &__rslab.S0[__rslab.I0]
									__rslab.I0++
								} else {
									if (__rslab.C0) == (1) {
										__slab_ptr_58 = new(Constructor_Main_Branch)
										__rslab.C0 = 4
									} else {
										__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
										__slab_ptr_58 = &__rslab.S0[0]
										__rslab.I0 = 1
										if __rslab.C0 < 4096 {
											__rslab.C0 <<= 1
										}
									}
								}
								__slab_ptr_58.Rc = 1
								__slab_ptr_58.V0 = _dollar_clause0_0
								__slab_ptr_58.V1 = _dollar_clause1_1
								__slab_ptr_58.V2 = _dollar_clause2_2
								__slab_ptr_58.V3 = _dollar_clause3_3
								return __slab_ptr_58
							}
						}
					}
					{
						var __t_and_60 bool = false
						if _dollar_clause3_3 != nil {
							var __t_tag_59 uint32 = (_dollar_clause3_3).V0
							_ = __t_tag_59
							__t_and_60 = (uint32(__t_tag_59) == 2247809753)
						}
						if __t_and_60 {
							{
								var __t_tag_61 *Constructor_Main_Branch = (_dollar_clause3_3).V1
								_ = __t_tag_61
								if __t_tag_61 != nil {
									{
										var __t_tag_62 uint32 = ((_dollar_clause3_3).V1).V0
										_ = __t_tag_62
										if uint32(__t_tag_62) == 2247809753 {
											var __slab_ptr_61 *Constructor_Main_Branch
											if (__rslab.I0) < (len(__rslab.S0)) {
												__slab_ptr_61 = &__rslab.S0[__rslab.I0]
												__rslab.I0++
											} else {
												if (__rslab.C0) == (1) {
													__slab_ptr_61 = new(Constructor_Main_Branch)
													__rslab.C0 = 4
												} else {
													__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
													__slab_ptr_61 = &__rslab.S0[0]
													__rslab.I0 = 1
													if __rslab.C0 < 4096 {
														__rslab.C0 <<= 1
													}
												}
											}
											__slab_ptr_61.Rc = 1
											__slab_ptr_61.V0 = uint32(2247809753)
											__slab_ptr_61.V1 = func() *Constructor_Main_Branch {
												var __slab_ptr_59 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_59 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_59 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_59 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_59.Rc = 1
												__slab_ptr_59.V0 = uint32(1685833310)
												__slab_ptr_59.V1 = _dollar_clause1_1
												__slab_ptr_59.V2 = _dollar_clause2_2
												__slab_ptr_59.V3 = ((_dollar_clause3_3).V1).V1
												return __slab_ptr_59
											}()
											__slab_ptr_61.V2 = ((_dollar_clause3_3).V1).V2
											__slab_ptr_61.V3 = func() *Constructor_Main_Branch {
												var __slab_ptr_60 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_60 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_60 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_60 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_60.Rc = 1
												__slab_ptr_60.V0 = uint32(1685833310)
												__slab_ptr_60.V1 = ((_dollar_clause3_3).V1).V3
												__slab_ptr_60.V2 = (_dollar_clause3_3).V2
												__slab_ptr_60.V3 = (_dollar_clause3_3).V3
												return __slab_ptr_60
											}()
											return __slab_ptr_61
										}
									}
									{
										var __t_tag_63 *Constructor_Main_Branch = (_dollar_clause3_3).V3
										_ = __t_tag_63
										var __t_and_65 bool = false
										if __t_tag_63 != nil {
											var __t_tag_64 uint32 = ((_dollar_clause3_3).V3).V0
											_ = __t_tag_64
											__t_and_65 = (uint32(__t_tag_64) == 2247809753)
										}
										if __t_and_65 {
											var __slab_ptr_64 *Constructor_Main_Branch
											if (__rslab.I0) < (len(__rslab.S0)) {
												__slab_ptr_64 = &__rslab.S0[__rslab.I0]
												__rslab.I0++
											} else {
												if (__rslab.C0) == (1) {
													__slab_ptr_64 = new(Constructor_Main_Branch)
													__rslab.C0 = 4
												} else {
													__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
													__slab_ptr_64 = &__rslab.S0[0]
													__rslab.I0 = 1
													if __rslab.C0 < 4096 {
														__rslab.C0 <<= 1
													}
												}
											}
											__slab_ptr_64.Rc = 1
											__slab_ptr_64.V0 = uint32(2247809753)
											__slab_ptr_64.V1 = func() *Constructor_Main_Branch {
												var __slab_ptr_62 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_62 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_62 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_62 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_62.Rc = 1
												__slab_ptr_62.V0 = uint32(1685833310)
												__slab_ptr_62.V1 = _dollar_clause1_1
												__slab_ptr_62.V2 = _dollar_clause2_2
												__slab_ptr_62.V3 = (_dollar_clause3_3).V1
												return __slab_ptr_62
											}()
											__slab_ptr_64.V2 = (_dollar_clause3_3).V2
											__slab_ptr_64.V3 = func() *Constructor_Main_Branch {
												var __slab_ptr_63 *Constructor_Main_Branch
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_63 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_63 = new(Constructor_Main_Branch)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
														__slab_ptr_63 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_63.Rc = 1
												__slab_ptr_63.V0 = uint32(1685833310)
												__slab_ptr_63.V1 = ((_dollar_clause3_3).V3).V1
												__slab_ptr_63.V2 = ((_dollar_clause3_3).V3).V2
												__slab_ptr_63.V3 = ((_dollar_clause3_3).V3).V3
												return __slab_ptr_63
											}()
											return __slab_ptr_64
										}
									}
									{
										var __slab_ptr_65 *Constructor_Main_Branch
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_65 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_65 = new(Constructor_Main_Branch)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
												__slab_ptr_65 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_65.Rc = 1
										__slab_ptr_65.V0 = _dollar_clause0_0
										__slab_ptr_65.V1 = _dollar_clause1_1
										__slab_ptr_65.V2 = _dollar_clause2_2
										__slab_ptr_65.V3 = _dollar_clause3_3
										return __slab_ptr_65
									}
								}
							}
							{
								var __t_tag_67 *Constructor_Main_Branch = (_dollar_clause3_3).V3
								_ = __t_tag_67
								var __t_and_69 bool = false
								if __t_tag_67 != nil {
									var __t_tag_68 uint32 = ((_dollar_clause3_3).V3).V0
									_ = __t_tag_68
									__t_and_69 = (uint32(__t_tag_68) == 2247809753)
								}
								if __t_and_69 {
									var __slab_ptr_68 *Constructor_Main_Branch
									if (__rslab.I0) < (len(__rslab.S0)) {
										__slab_ptr_68 = &__rslab.S0[__rslab.I0]
										__rslab.I0++
									} else {
										if (__rslab.C0) == (1) {
											__slab_ptr_68 = new(Constructor_Main_Branch)
											__rslab.C0 = 4
										} else {
											__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
											__slab_ptr_68 = &__rslab.S0[0]
											__rslab.I0 = 1
											if __rslab.C0 < 4096 {
												__rslab.C0 <<= 1
											}
										}
									}
									__slab_ptr_68.Rc = 1
									__slab_ptr_68.V0 = uint32(2247809753)
									__slab_ptr_68.V1 = func() *Constructor_Main_Branch {
										var __slab_ptr_66 *Constructor_Main_Branch
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_66 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_66 = new(Constructor_Main_Branch)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
												__slab_ptr_66 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_66.Rc = 1
										__slab_ptr_66.V0 = uint32(1685833310)
										__slab_ptr_66.V1 = _dollar_clause1_1
										__slab_ptr_66.V2 = _dollar_clause2_2
										__slab_ptr_66.V3 = (_dollar_clause3_3).V1
										return __slab_ptr_66
									}()
									__slab_ptr_68.V2 = (_dollar_clause3_3).V2
									__slab_ptr_68.V3 = func() *Constructor_Main_Branch {
										var __slab_ptr_67 *Constructor_Main_Branch
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_67 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_67 = new(Constructor_Main_Branch)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
												__slab_ptr_67 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_67.Rc = 1
										__slab_ptr_67.V0 = uint32(1685833310)
										__slab_ptr_67.V1 = ((_dollar_clause3_3).V3).V1
										__slab_ptr_67.V2 = ((_dollar_clause3_3).V3).V2
										__slab_ptr_67.V3 = ((_dollar_clause3_3).V3).V3
										return __slab_ptr_67
									}()
									return __slab_ptr_68
								}
							}
							{
								var __slab_ptr_69 *Constructor_Main_Branch
								if (__rslab.I0) < (len(__rslab.S0)) {
									__slab_ptr_69 = &__rslab.S0[__rslab.I0]
									__rslab.I0++
								} else {
									if (__rslab.C0) == (1) {
										__slab_ptr_69 = new(Constructor_Main_Branch)
										__rslab.C0 = 4
									} else {
										__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
										__slab_ptr_69 = &__rslab.S0[0]
										__rslab.I0 = 1
										if __rslab.C0 < 4096 {
											__rslab.C0 <<= 1
										}
									}
								}
								__slab_ptr_69.Rc = 1
								__slab_ptr_69.V0 = _dollar_clause0_0
								__slab_ptr_69.V1 = _dollar_clause1_1
								__slab_ptr_69.V2 = _dollar_clause2_2
								__slab_ptr_69.V3 = _dollar_clause3_3
								return __slab_ptr_69
							}
						}
					}
					{
						var __slab_ptr_70 *Constructor_Main_Branch
						if (__rslab.I0) < (len(__rslab.S0)) {
							__slab_ptr_70 = &__rslab.S0[__rslab.I0]
							__rslab.I0++
						} else {
							if (__rslab.C0) == (1) {
								__slab_ptr_70 = new(Constructor_Main_Branch)
								__rslab.C0 = 4
							} else {
								__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
								__slab_ptr_70 = &__rslab.S0[0]
								__rslab.I0 = 1
								if __rslab.C0 < 4096 {
									__rslab.C0 <<= 1
								}
							}
						}
						__slab_ptr_70.Rc = 1
						__slab_ptr_70.V0 = _dollar_clause0_0
						__slab_ptr_70.V1 = _dollar_clause1_1
						__slab_ptr_70.V2 = _dollar_clause2_2
						__slab_ptr_70.V3 = _dollar_clause3_3
						return __slab_ptr_70
					}
				}
			}
			{
				var __t_and_73 bool = false
				if _dollar_clause3_3 != nil {
					var __t_tag_72 uint32 = (_dollar_clause3_3).V0
					_ = __t_tag_72
					__t_and_73 = (uint32(__t_tag_72) == 2247809753)
				}
				if __t_and_73 {
					{
						var __t_tag_74 *Constructor_Main_Branch = (_dollar_clause3_3).V1
						_ = __t_tag_74
						if __t_tag_74 != nil {
							{
								var __t_tag_75 uint32 = ((_dollar_clause3_3).V1).V0
								_ = __t_tag_75
								if uint32(__t_tag_75) == 2247809753 {
									var __slab_ptr_73 *Constructor_Main_Branch
									if (__rslab.I0) < (len(__rslab.S0)) {
										__slab_ptr_73 = &__rslab.S0[__rslab.I0]
										__rslab.I0++
									} else {
										if (__rslab.C0) == (1) {
											__slab_ptr_73 = new(Constructor_Main_Branch)
											__rslab.C0 = 4
										} else {
											__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
											__slab_ptr_73 = &__rslab.S0[0]
											__rslab.I0 = 1
											if __rslab.C0 < 4096 {
												__rslab.C0 <<= 1
											}
										}
									}
									__slab_ptr_73.Rc = 1
									__slab_ptr_73.V0 = uint32(2247809753)
									__slab_ptr_73.V1 = func() *Constructor_Main_Branch {
										var __slab_ptr_71 *Constructor_Main_Branch
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_71 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_71 = new(Constructor_Main_Branch)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
												__slab_ptr_71 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_71.Rc = 1
										__slab_ptr_71.V0 = uint32(1685833310)
										__slab_ptr_71.V1 = _dollar_clause1_1
										__slab_ptr_71.V2 = _dollar_clause2_2
										__slab_ptr_71.V3 = ((_dollar_clause3_3).V1).V1
										return __slab_ptr_71
									}()
									__slab_ptr_73.V2 = ((_dollar_clause3_3).V1).V2
									__slab_ptr_73.V3 = func() *Constructor_Main_Branch {
										var __slab_ptr_72 *Constructor_Main_Branch
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_72 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_72 = new(Constructor_Main_Branch)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
												__slab_ptr_72 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_72.Rc = 1
										__slab_ptr_72.V0 = uint32(1685833310)
										__slab_ptr_72.V1 = ((_dollar_clause3_3).V1).V3
										__slab_ptr_72.V2 = (_dollar_clause3_3).V2
										__slab_ptr_72.V3 = (_dollar_clause3_3).V3
										return __slab_ptr_72
									}()
									return __slab_ptr_73
								}
							}
							{
								var __t_tag_76 *Constructor_Main_Branch = (_dollar_clause3_3).V3
								_ = __t_tag_76
								var __t_and_78 bool = false
								if __t_tag_76 != nil {
									var __t_tag_77 uint32 = ((_dollar_clause3_3).V3).V0
									_ = __t_tag_77
									__t_and_78 = (uint32(__t_tag_77) == 2247809753)
								}
								if __t_and_78 {
									var __slab_ptr_76 *Constructor_Main_Branch
									if (__rslab.I0) < (len(__rslab.S0)) {
										__slab_ptr_76 = &__rslab.S0[__rslab.I0]
										__rslab.I0++
									} else {
										if (__rslab.C0) == (1) {
											__slab_ptr_76 = new(Constructor_Main_Branch)
											__rslab.C0 = 4
										} else {
											__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
											__slab_ptr_76 = &__rslab.S0[0]
											__rslab.I0 = 1
											if __rslab.C0 < 4096 {
												__rslab.C0 <<= 1
											}
										}
									}
									__slab_ptr_76.Rc = 1
									__slab_ptr_76.V0 = uint32(2247809753)
									__slab_ptr_76.V1 = func() *Constructor_Main_Branch {
										var __slab_ptr_74 *Constructor_Main_Branch
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_74 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_74 = new(Constructor_Main_Branch)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
												__slab_ptr_74 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_74.Rc = 1
										__slab_ptr_74.V0 = uint32(1685833310)
										__slab_ptr_74.V1 = _dollar_clause1_1
										__slab_ptr_74.V2 = _dollar_clause2_2
										__slab_ptr_74.V3 = (_dollar_clause3_3).V1
										return __slab_ptr_74
									}()
									__slab_ptr_76.V2 = (_dollar_clause3_3).V2
									__slab_ptr_76.V3 = func() *Constructor_Main_Branch {
										var __slab_ptr_75 *Constructor_Main_Branch
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_75 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_75 = new(Constructor_Main_Branch)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
												__slab_ptr_75 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_75.Rc = 1
										__slab_ptr_75.V0 = uint32(1685833310)
										__slab_ptr_75.V1 = ((_dollar_clause3_3).V3).V1
										__slab_ptr_75.V2 = ((_dollar_clause3_3).V3).V2
										__slab_ptr_75.V3 = ((_dollar_clause3_3).V3).V3
										return __slab_ptr_75
									}()
									return __slab_ptr_76
								}
							}
							{
								var __slab_ptr_77 *Constructor_Main_Branch
								if (__rslab.I0) < (len(__rslab.S0)) {
									__slab_ptr_77 = &__rslab.S0[__rslab.I0]
									__rslab.I0++
								} else {
									if (__rslab.C0) == (1) {
										__slab_ptr_77 = new(Constructor_Main_Branch)
										__rslab.C0 = 4
									} else {
										__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
										__slab_ptr_77 = &__rslab.S0[0]
										__rslab.I0 = 1
										if __rslab.C0 < 4096 {
											__rslab.C0 <<= 1
										}
									}
								}
								__slab_ptr_77.Rc = 1
								__slab_ptr_77.V0 = _dollar_clause0_0
								__slab_ptr_77.V1 = _dollar_clause1_1
								__slab_ptr_77.V2 = _dollar_clause2_2
								__slab_ptr_77.V3 = _dollar_clause3_3
								return __slab_ptr_77
							}
						}
					}
					{
						var __t_tag_80 *Constructor_Main_Branch = (_dollar_clause3_3).V3
						_ = __t_tag_80
						var __t_and_82 bool = false
						if __t_tag_80 != nil {
							var __t_tag_81 uint32 = ((_dollar_clause3_3).V3).V0
							_ = __t_tag_81
							__t_and_82 = (uint32(__t_tag_81) == 2247809753)
						}
						if __t_and_82 {
							var __slab_ptr_80 *Constructor_Main_Branch
							if (__rslab.I0) < (len(__rslab.S0)) {
								__slab_ptr_80 = &__rslab.S0[__rslab.I0]
								__rslab.I0++
							} else {
								if (__rslab.C0) == (1) {
									__slab_ptr_80 = new(Constructor_Main_Branch)
									__rslab.C0 = 4
								} else {
									__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
									__slab_ptr_80 = &__rslab.S0[0]
									__rslab.I0 = 1
									if __rslab.C0 < 4096 {
										__rslab.C0 <<= 1
									}
								}
							}
							__slab_ptr_80.Rc = 1
							__slab_ptr_80.V0 = uint32(2247809753)
							__slab_ptr_80.V1 = func() *Constructor_Main_Branch {
								var __slab_ptr_78 *Constructor_Main_Branch
								if (__rslab.I0) < (len(__rslab.S0)) {
									__slab_ptr_78 = &__rslab.S0[__rslab.I0]
									__rslab.I0++
								} else {
									if (__rslab.C0) == (1) {
										__slab_ptr_78 = new(Constructor_Main_Branch)
										__rslab.C0 = 4
									} else {
										__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
										__slab_ptr_78 = &__rslab.S0[0]
										__rslab.I0 = 1
										if __rslab.C0 < 4096 {
											__rslab.C0 <<= 1
										}
									}
								}
								__slab_ptr_78.Rc = 1
								__slab_ptr_78.V0 = uint32(1685833310)
								__slab_ptr_78.V1 = _dollar_clause1_1
								__slab_ptr_78.V2 = _dollar_clause2_2
								__slab_ptr_78.V3 = (_dollar_clause3_3).V1
								return __slab_ptr_78
							}()
							__slab_ptr_80.V2 = (_dollar_clause3_3).V2
							__slab_ptr_80.V3 = func() *Constructor_Main_Branch {
								var __slab_ptr_79 *Constructor_Main_Branch
								if (__rslab.I0) < (len(__rslab.S0)) {
									__slab_ptr_79 = &__rslab.S0[__rslab.I0]
									__rslab.I0++
								} else {
									if (__rslab.C0) == (1) {
										__slab_ptr_79 = new(Constructor_Main_Branch)
										__rslab.C0 = 4
									} else {
										__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
										__slab_ptr_79 = &__rslab.S0[0]
										__rslab.I0 = 1
										if __rslab.C0 < 4096 {
											__rslab.C0 <<= 1
										}
									}
								}
								__slab_ptr_79.Rc = 1
								__slab_ptr_79.V0 = uint32(1685833310)
								__slab_ptr_79.V1 = ((_dollar_clause3_3).V3).V1
								__slab_ptr_79.V2 = ((_dollar_clause3_3).V3).V2
								__slab_ptr_79.V3 = ((_dollar_clause3_3).V3).V3
								return __slab_ptr_79
							}()
							return __slab_ptr_80
						}
					}
					{
						var __slab_ptr_81 *Constructor_Main_Branch
						if (__rslab.I0) < (len(__rslab.S0)) {
							__slab_ptr_81 = &__rslab.S0[__rslab.I0]
							__rslab.I0++
						} else {
							if (__rslab.C0) == (1) {
								__slab_ptr_81 = new(Constructor_Main_Branch)
								__rslab.C0 = 4
							} else {
								__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
								__slab_ptr_81 = &__rslab.S0[0]
								__rslab.I0 = 1
								if __rslab.C0 < 4096 {
									__rslab.C0 <<= 1
								}
							}
						}
						__slab_ptr_81.Rc = 1
						__slab_ptr_81.V0 = _dollar_clause0_0
						__slab_ptr_81.V1 = _dollar_clause1_1
						__slab_ptr_81.V2 = _dollar_clause2_2
						__slab_ptr_81.V3 = _dollar_clause3_3
						return __slab_ptr_81
					}
				}
			}
			{
				var __slab_ptr_82 *Constructor_Main_Branch
				if (__rslab.I0) < (len(__rslab.S0)) {
					__slab_ptr_82 = &__rslab.S0[__rslab.I0]
					__rslab.I0++
				} else {
					if (__rslab.C0) == (1) {
						__slab_ptr_82 = new(Constructor_Main_Branch)
						__rslab.C0 = 4
					} else {
						__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
						__slab_ptr_82 = &__rslab.S0[0]
						__rslab.I0 = 1
						if __rslab.C0 < 4096 {
							__rslab.C0 <<= 1
						}
					}
				}
				__slab_ptr_82.Rc = 1
				__slab_ptr_82.V0 = _dollar_clause0_0
				__slab_ptr_82.V1 = _dollar_clause1_1
				__slab_ptr_82.V2 = _dollar_clause2_2
				__slab_ptr_82.V3 = _dollar_clause3_3
				return __slab_ptr_82
			}
		}
	}
	{
		var __slab_ptr_83 *Constructor_Main_Branch
		if (__rslab.I0) < (len(__rslab.S0)) {
			__slab_ptr_83 = &__rslab.S0[__rslab.I0]
			__rslab.I0++
		} else {
			if (__rslab.C0) == (1) {
				__slab_ptr_83 = new(Constructor_Main_Branch)
				__rslab.C0 = 4
			} else {
				__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
				__slab_ptr_83 = &__rslab.S0[0]
				__rslab.I0 = 1
				if __rslab.C0 < 4096 {
					__rslab.C0 <<= 1
				}
			}
		}
		__slab_ptr_83.Rc = 1
		__slab_ptr_83.V0 = _dollar_clause0_0
		__slab_ptr_83.V1 = _dollar_clause1_1
		__slab_ptr_83.V2 = _dollar_clause2_2
		__slab_ptr_83.V3 = _dollar_clause3_3
		return __slab_ptr_83
	}
}

func Call_Main_rebalance(_dollar_clause0_0 uint32, _dollar_clause1_1 *Constructor_Main_Branch, _dollar_clause2_2 int64, _dollar_clause3_3 *Constructor_Main_Branch) *Constructor_Main_Branch {
	__rslab := struct {
		S0 []Constructor_Main_Branch
		I0 int
		C0 int
	}{C0: 1}
	return Call_Main_rebalance___gopurs_rslab(_dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3, &__rslab)
}

func Call_Main_blacken___gopurs_rslab(_dollar_clause0_0 *Constructor_Main_Branch, __rslab *struct {
	S0 []Constructor_Main_Branch
	I0 int
	C0 int
}) *Constructor_Main_Branch {
	if _dollar_clause0_0 == nil {
		return (*Constructor_Main_Branch)(nil)
	} else {
		var __reuse_0 *Constructor_Main_Branch
		if ((_dollar_clause0_0) != (nil)) && (((_dollar_clause0_0).V0) == (uint32(1685833310))) {
			__reuse_0 = _dollar_clause0_0
		} else {
			var __slab_ptr_0 *Constructor_Main_Branch
			if (__rslab.I0) < (len(__rslab.S0)) {
				__slab_ptr_0 = &__rslab.S0[__rslab.I0]
				__rslab.I0++
			} else {
				if (__rslab.C0) == (1) {
					__slab_ptr_0 = new(Constructor_Main_Branch)
					__rslab.C0 = 4
				} else {
					__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
					__slab_ptr_0 = &__rslab.S0[0]
					__rslab.I0 = 1
					if __rslab.C0 < 4096 {
						__rslab.C0 <<= 1
					}
				}
			}
			__slab_ptr_0.Rc = 1
			__slab_ptr_0.V0 = uint32(1685833310)
			__slab_ptr_0.V1 = (_dollar_clause0_0).V1
			__slab_ptr_0.V2 = (_dollar_clause0_0).V2
			__slab_ptr_0.V3 = (_dollar_clause0_0).V3
			__reuse_0 = __slab_ptr_0
		}
		return __reuse_0
	}
}

func Call_Main_blacken(_dollar_clause0_0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	__rslab := struct {
		S0 []Constructor_Main_Branch
		I0 int
		C0 int
	}{C0: 1}
	return Call_Main_blacken___gopurs_rslab(_dollar_clause0_0, &__rslab)
}

func Call_Main_descend___gopurs_rslab(_dollar_clause0_0 int64, _dollar_clause1_1 *Constructor_Main_Branch, __rslab *struct {
	S0 []Constructor_Main_Branch
	I0 int
	C0 int
}) *Constructor_Main_Branch {
	if _dollar_clause1_1 == nil {
		var __slab_ptr_1 *Constructor_Main_Branch
		if (__rslab.I0) < (len(__rslab.S0)) {
			__slab_ptr_1 = &__rslab.S0[__rslab.I0]
			__rslab.I0++
		} else {
			if (__rslab.C0) == (1) {
				__slab_ptr_1 = new(Constructor_Main_Branch)
				__rslab.C0 = 4
			} else {
				__rslab.S0 = make([]Constructor_Main_Branch, __rslab.C0)
				__slab_ptr_1 = &__rslab.S0[0]
				__rslab.I0 = 1
				if __rslab.C0 < 4096 {
					__rslab.C0 <<= 1
				}
			}
		}
		__slab_ptr_1.Rc = 1
		__slab_ptr_1.V0 = uint32(2247809753)
		__slab_ptr_1.V1 = (*Constructor_Main_Branch)(nil)
		__slab_ptr_1.V2 = _dollar_clause0_0
		__slab_ptr_1.V3 = (*Constructor_Main_Branch)(nil)
		return __slab_ptr_1
	} else {
		{
			if (_dollar_clause0_0) < ((_dollar_clause1_1).V2) {
				return Call_Main_rebalance___gopurs_rslab((_dollar_clause1_1).V0, Call_Main_descend___gopurs_rslab(_dollar_clause0_0, (_dollar_clause1_1).V1, __rslab), (_dollar_clause1_1).V2, (_dollar_clause1_1).V3, __rslab)
			}
		}
		{
			if (_dollar_clause0_0) > ((_dollar_clause1_1).V2) {
				return Call_Main_rebalance___gopurs_rslab((_dollar_clause1_1).V0, (_dollar_clause1_1).V1, (_dollar_clause1_1).V2, Call_Main_descend___gopurs_rslab(_dollar_clause0_0, (_dollar_clause1_1).V3, __rslab), __rslab)
			}
		}
		{
			return _dollar_clause1_1
		}
	}
}

func Call_Main_descend(_dollar_clause0_0 int64, _dollar_clause1_1 *Constructor_Main_Branch) *Constructor_Main_Branch {
	__rslab := struct {
		S0 []Constructor_Main_Branch
		I0 int
		C0 int
	}{C0: 1}
	return Call_Main_descend___gopurs_rslab(_dollar_clause0_0, _dollar_clause1_1, &__rslab)
}

func Call_Main_put___gopurs_rslab(value_0 int64, tree_1 *Constructor_Main_Branch, __rslab *struct {
	S0 []Constructor_Main_Branch
	I0 int
	C0 int
}) *Constructor_Main_Branch {
	return Call_Main_blacken___gopurs_rslab(Call_Main_descend___gopurs_rslab(value_0, tree_1, __rslab), __rslab)
}

func Call_Main_put(value_0 int64, tree_1 *Constructor_Main_Branch) *Constructor_Main_Branch {
	__rslab := struct {
		S0 []Constructor_Main_Branch
		I0 int
		C0 int
	}{C0: 1}
	return Call_Main_put___gopurs_rslab(value_0, tree_1, &__rslab)
}

func Call_Main_isRed(_dollar_clause0_0 *Constructor_Main_Branch) bool {
	var __t_and_1 bool = false
	if _dollar_clause0_0 != nil {
		var __t_tag_0 uint32 = (_dollar_clause0_0).V0
		_ = __t_tag_0
		__t_and_1 = (uint32(__t_tag_0) == 2247809753)
	}
	return __t_and_1
}

func Write_Main_render(__wsb *gopurs_runtime.StringBuilder, _dollar_clause0_0 *Constructor_Main_Branch) {
	if _dollar_clause0_0 == nil {
		__wsb.WriteByte(byte(69))
		return
	} else {
		var __t2 string
		{
			var __t_tag_0 uint32 = (_dollar_clause0_0).V0
			_ = __t_tag_0
			if uint32(__t_tag_0) == 2247809753 {
				__t2 = "R"
				goto end_branch_2
			}
		}
		{
			var __t_tag_1 uint32 = (_dollar_clause0_0).V0
			_ = __t_tag_1
			if uint32(__t_tag_1) == 1685833310 {
				__t2 = "B"
				goto end_branch_2
			}
		}
		{
			__t2 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_2:
		__wsb.WriteString(__t2)
		__wsb.WriteInt((_dollar_clause0_0).V2)
		__wsb.WriteByte(byte(40))
		Write_Main_render(__wsb, (_dollar_clause0_0).V1)
		__wsb.WriteString(")(")
		Write_Main_render(__wsb, (_dollar_clause0_0).V3)
		__wsb.WriteByte(byte(41))
		return
	}
}

func Call_Main_render(_dollar_clause0_0 *Constructor_Main_Branch) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_render(&__wsb, _dollar_clause0_0)
	return __wsb.Finish()
}

func Call_Main_audit(_dollar_clause0_0 int64, _dollar_clause1_1 int64, _dollar_clause2_2 *Constructor_Main_Branch) GRec_Main_3152293495 {
	if _dollar_clause2_2 == nil {
		return GRec_Main_3152293495{int64(1), int64(0), true}
	} else {
		l_3_0 := Call_Main_audit(_dollar_clause0_0, (_dollar_clause2_2).V2, (_dollar_clause2_2).V1)
		_ = l_3_0
		r_4_1 := Call_Main_audit((_dollar_clause2_2).V2, _dollar_clause1_1, (_dollar_clause2_2).V3)
		_ = r_4_1
		var __t4 int64
		{
			var __t_tag_2 uint32 = (_dollar_clause2_2).V0
			_ = __t_tag_2
			if uint32(__t_tag_2) == 1685833310 {
				__t4 = gopurs_runtime.IntAdd(l_3_0.P_blackHeight, int64(1))
				goto end_branch_4
			}
		}
		{
			var __t_tag_3 uint32 = (_dollar_clause2_2).V0
			_ = __t_tag_3
			if uint32(__t_tag_3) == 2247809753 {
				__t4 = gopurs_runtime.IntAdd(l_3_0.P_blackHeight, int64(0))
				goto end_branch_4
			}
		}
		{
			__t4 = gopurs_runtime.Fail[int64]("Failed pattern match")
		}
	end_branch_4:
		var __t_and_19 bool = false
		if l_3_0.P_valid {
			var __t_and_18 bool = false
			if r_4_1.P_valid {
				var __t_and_17 bool = false
				if (_dollar_clause0_0) < ((_dollar_clause2_2).V2) {
					var __t_and_16 bool = false
					if ((_dollar_clause2_2).V2) < (_dollar_clause1_1) {
						var __t_and_15 bool = false
						if (l_3_0.P_blackHeight) == (r_4_1.P_blackHeight) {
							var __t_and_6 bool = false
							if _dollar_clause2_2 != nil {
								var __t_tag_5 uint32 = (_dollar_clause2_2).V0
								_ = __t_tag_5
								__t_and_6 = (uint32(__t_tag_5) == 2247809753)
							}
							var __t_or_14 bool = true
							if !((__t_and_6) != (true)) {
								var __t_tag_7 *Constructor_Main_Branch = (_dollar_clause2_2).V1
								_ = __t_tag_7
								var __t_and_9 bool = false
								if __t_tag_7 != nil {
									var __t_tag_8 uint32 = ((_dollar_clause2_2).V1).V0
									_ = __t_tag_8
									__t_and_9 = (uint32(__t_tag_8) == 2247809753)
								}
								var __t_and_13 bool = false
								if (__t_and_9) != (true) {
									var __t_tag_10 *Constructor_Main_Branch = (_dollar_clause2_2).V3
									_ = __t_tag_10
									var __t_and_12 bool = false
									if __t_tag_10 != nil {
										var __t_tag_11 uint32 = ((_dollar_clause2_2).V3).V0
										_ = __t_tag_11
										__t_and_12 = (uint32(__t_tag_11) == 2247809753)
									}
									__t_and_13 = (__t_and_12) != (true)
								}
								__t_or_14 = __t_and_13
							}
							__t_and_15 = __t_or_14
						}
						__t_and_16 = __t_and_15
					}
					__t_and_17 = __t_and_16
				}
				__t_and_18 = __t_and_17
			}
			__t_and_19 = __t_and_18
		}
		return GRec_Main_3152293495{__t4, int64(((int32(l_3_0.P_size)) + (int32(r_4_1.P_size))) + (int32(1))), __t_and_19}
	}
}

//go:noinline
func Call_Main_check(expectedSize_0 int64, tree_1 *Constructor_Main_Branch) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		result_2_0 := Call_Main_audit(int64(-1000000), int64(1000000), tree_1)
		__local_var_3_1 := result_2_0.P_valid
		_ = __local_var_3_1
		var __t3 string
		{
			if __local_var_3_1 {
				__t3 = "Expected: true\x0aActual:   true"
				goto end_branch_3
			}
		}
		{
			__t3 = "Expected: true\x0aActual:   false"
		}
	end_branch_3:
		message_4_2 := __t3
		__local_var_5_4 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_2))
		_ = __local_var_5_4
		var __t6 gopurs_runtime.Value
		if (__local_var_3_1) != (true) {
			__t6 = __local_var_5_4
		} else {
			__t6 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_5 := __t6
		_unused21_7_8 := gopurs_runtime.Apply(__local_var_6_5, gopurs_runtime.Value{})
		_ = _unused21_7_8
		__ffi_effect_arg_10 := message_4_2
		__ffi_effect_arg_11 := __local_var_3_1
		_unused7_7_7 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_10, __ffi_effect_arg_11)
		_ = _unused7_7_7
		var __t_and_14 bool = false
		if tree_1 != nil {
			var __t_tag_13 uint32 = (tree_1).V0
			_ = __t_tag_13
			__t_and_14 = (uint32(__t_tag_13) == 2247809753)
		}
		__local_var_8_12 := __t_and_14
		_ = __local_var_8_12
		var __t16 string
		{
			if __local_var_8_12 {
				__t16 = "Expected: false\x0aActual:   true"
				goto end_branch_16
			}
		}
		{
			__t16 = "Expected: false\x0aActual:   false"
		}
	end_branch_16:
		message_9_15 := __t16
		result_10_17 := (__local_var_8_12) != (true)
		_ = result_10_17
		__local_var_11_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_15))
		_ = __local_var_11_18
		var __t21 gopurs_runtime.Value
		if (result_10_17) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_11_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_unused21_12_20 := __t21
		_ = _unused21_12_20
		__ffi_effect_arg_23 := message_9_15
		__ffi_effect_arg_24 := result_10_17
		_unused12_12_19 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_23, __ffi_effect_arg_24)
		_ = _unused12_12_19
		message_13_25 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(expectedSize_0), "\x0aActual:   ", Data_Show_ShowIntImpl(result_2_0.P_size))
		result_14_26 := (result_2_0.P_size) == (expectedSize_0)
		_ = result_14_26
		__local_var_15_27 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_25))
		_ = __local_var_15_27
		var __t29 gopurs_runtime.Value
		if (result_14_26) != (true) {
			__t29 = gopurs_runtime.Apply(__local_var_15_27, gopurs_runtime.Value{})
		} else {
			__t29 = Get_Data_Unit_unit()
		}
		_unused21_16_28 := __t29
		_ = _unused21_16_28
		__ffi_effect_arg_31 := message_13_25
		__ffi_effect_arg_32 := result_14_26
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_31, __ffi_effect_arg_32)
	})
}

func Call_Main_three(a_0 int64, b_1 int64, c_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		input_4_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_1914836579(GRec_Main_1914836579{a_0, b_1, c_2}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_4_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		values_5_1 := refRd_val_2
		output_6_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(gopurs_runtime.RecordGet(values_5_1, "c").IntVal, Call_Main_put(gopurs_runtime.RecordGet(values_5_1, "b").IntVal, Call_Main___gopurs_owned_put_0(gopurs_runtime.RecordGet(values_5_1, "a").IntVal, (*Constructor_Main_Branch)(nil)))))})
		refRd_st_5 := gopurs_runtime.AsEffectRef(output_6_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		tree_7_4 := refRd_val_5
		_unused25_8_6 := gopurs_runtime.Apply(Call_Main_check(int64(3), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_4)), gopurs_runtime.Value{})
		_ = _unused25_8_6
		__local_var_9_7 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_4))
		message_10_8 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("B2(B1(E)(E))(B3(E)(E))"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_9_7))
		result_11_9 := (__local_var_9_7) == ("B2(B1(E)(E))(B3(E)(E))")
		_ = result_11_9
		__local_var_12_10 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_8))
		_ = __local_var_12_10
		var __t12 gopurs_runtime.Value
		if (result_11_9) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_12_10, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_unused21_13_11 := __t12
		_ = _unused21_13_11
		__ffi_effect_arg_14 := message_10_8
		__ffi_effect_arg_15 := result_11_9
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
	})
}

func Call_Main_build(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop *Constructor_Main_Branch) *Constructor_Main_Branch {
	__rslab_h_0 := struct {
		S0 []Constructor_Main_Branch
		I0 int
		C0 int
	}{C0: 16}
build:
	for {
		if false {
			continue build
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		var _dollar_clause2_2 *Constructor_Main_Branch = _dollar_clause2_2_loop
		_ = _dollar_clause2_2
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause2_2
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = _dollar_clause1_1
			_dollar_clause2_2_loop = Call_Main_put___gopurs_rslab(gopurs_runtime.IntMul(_dollar_clause0_0, _dollar_clause1_1), _dollar_clause2_2, &__rslab_h_0)
			continue build
		}
	}
}

func Call_Main_mixed(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop *Constructor_Main_Branch) *Constructor_Main_Branch {
	__rslab_h_0 := struct {
		S0 []Constructor_Main_Branch
		I0 int
		C0 int
	}{C0: 16}
mixed:
	for {
		if false {
			continue mixed
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 *Constructor_Main_Branch = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = Call_Main_put___gopurs_rslab(gopurs_runtime.IntModPos64(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (47)))) <= ((uint64(2)) << (47)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(_dollar_clause0_0, int64(37)), int64(127)), _dollar_clause1_1, &__rslab_h_0)
			continue mixed
		}
	}
}

func Exec_Main_snapshots___gopurs_rslab(_dollar_clause0_0 int64, _dollar_clause1_1 *Constructor_Main_Branch, __rslab *struct {
	S0 []Constructor_Main_Branch
	I0 int
	C0 int
}) gopurs_runtime.Value {
	{
		if (_dollar_clause0_0) == (int64(0)) {
			return gopurs_runtime.Apply(Call_Main_check(int64(32), _dollar_clause1_1), gopurs_runtime.Value{})
		}
	}
	{
		oldRef_3_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(_dollar_clause1_1)})
		refRd_st_2 := gopurs_runtime.AsEffectRef(oldRef_3_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		old_4_1 := refRd_val_2
		expectedRef_5_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1))))
		refRd_st_5 := gopurs_runtime.AsEffectRef(expectedRef_5_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		expected_6_4 := refRd_val_5
		nextRef_7_6 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put___gopurs_rslab(_dollar_clause0_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1), __rslab))})
		refRd_st_8 := gopurs_runtime.AsEffectRef(nextRef_7_6)
		refRd_st_8.Mu.Lock()
		refRd_val_8 := refRd_st_8.Val
		refRd_st_8.Mu.Unlock()
		next_8_7 := refRd_val_8
		_unused29_9_9 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.IntSub(int64(33), _dollar_clause0_0), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](next_8_7)), gopurs_runtime.Value{})
		_ = _unused29_9_9
		_unused34_10_10 := Exec_Main_snapshots___gopurs_rslab(gopurs_runtime.IntSub(_dollar_clause0_0, int64(1)), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](next_8_7), __rslab)
		_ = _unused34_10_10
		__local_var_11_11 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1))
		message_12_12 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_6_4.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_11_11))
		result_13_13 := (__local_var_11_11) == (expected_6_4.StrVal())
		_ = result_13_13
		__local_var_14_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_12))
		_ = __local_var_14_14
		var __t16 gopurs_runtime.Value
		if (result_13_13) != (true) {
			__t16 = gopurs_runtime.Apply(__local_var_14_14, gopurs_runtime.Value{})
		} else {
			__t16 = Get_Data_Unit_unit()
		}
		_unused21_15_15 := __t16
		_ = _unused21_15_15
		__ffi_effect_arg_18 := message_12_12
		__ffi_effect_arg_19 := result_13_13
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_18, __ffi_effect_arg_19)
	}
}

func Exec_Main_snapshots(_dollar_clause0_0 int64, _dollar_clause1_1 *Constructor_Main_Branch) gopurs_runtime.Value {
	__rslab := struct {
		S0 []Constructor_Main_Branch
		I0 int
		C0 int
	}{C0: 1}
	return Exec_Main_snapshots___gopurs_rslab(_dollar_clause0_0, _dollar_clause1_1, &__rslab)
}

func Call_Main_snapshots(_dollar_clause0_0 int64, _dollar_clause1_1 *Constructor_Main_Branch) gopurs_runtime.Value {
	{
		if (_dollar_clause0_0) == (int64(0)) {
			return Call_Main_check(int64(32), _dollar_clause1_1)
		}
	}
	{
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			oldRef_3_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(_dollar_clause1_1)})
			refRd_st_2 := gopurs_runtime.AsEffectRef(oldRef_3_0)
			refRd_st_2.Mu.Lock()
			refRd_val_2 := refRd_st_2.Val
			refRd_st_2.Mu.Unlock()
			old_4_1 := refRd_val_2
			expectedRef_5_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1))))
			refRd_st_5 := gopurs_runtime.AsEffectRef(expectedRef_5_3)
			refRd_st_5.Mu.Lock()
			refRd_val_5 := refRd_st_5.Val
			refRd_st_5.Mu.Unlock()
			expected_6_4 := refRd_val_5
			nextRef_7_6 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(_dollar_clause0_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1)))})
			refRd_st_8 := gopurs_runtime.AsEffectRef(nextRef_7_6)
			refRd_st_8.Mu.Lock()
			refRd_val_8 := refRd_st_8.Val
			refRd_st_8.Mu.Unlock()
			next_8_7 := refRd_val_8
			_unused29_9_9 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.IntSub(int64(33), _dollar_clause0_0), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](next_8_7)), gopurs_runtime.Value{})
			_ = _unused29_9_9
			_unused34_10_10 := Exec_Main_snapshots(gopurs_runtime.IntSub(_dollar_clause0_0, int64(1)), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](next_8_7))
			_ = _unused34_10_10
			__local_var_11_11 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1))
			message_12_12 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_6_4.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_11_11))
			result_13_13 := (__local_var_11_11) == (expected_6_4.StrVal())
			_ = result_13_13
			__local_var_14_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_12))
			_ = __local_var_14_14
			var __t16 gopurs_runtime.Value
			if (result_13_13) != (true) {
				__t16 = gopurs_runtime.Apply(__local_var_14_14, gopurs_runtime.Value{})
			} else {
				__t16 = Get_Data_Unit_unit()
			}
			_unused21_15_15 := __t16
			_ = _unused21_15_15
			__ffi_effect_arg_18 := message_12_12
			__ffi_effect_arg_19 := result_13_13
			return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_18, __ffi_effect_arg_19)
		})
	}
}

func Call_Main_leftChild(_dollar_clause0_0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	if _dollar_clause0_0 == nil {
		return (*Constructor_Main_Branch)(nil)
	} else {
		return (_dollar_clause0_0).V1
	}
}

func Call_Main_graftAndPut___gopurs_rslab(child_0 *Constructor_Main_Branch, __rslab *struct {
	S0 []Constructor_Main_Branch
	I0 int
	C0 int
}) *Constructor_Main_Branch {
	return Call_Main_put___gopurs_rslab(int64(5), (&Constructor_Main_Branch{1, uint32(1685833310), child_0, int64(50), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(90), (*Constructor_Main_Branch)(nil)})}), __rslab)
}

func Call_Main_graftAndPut(child_0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	return Call_Main_put(int64(5), (&Constructor_Main_Branch{1, uint32(1685833310), child_0, int64(50), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(90), (*Constructor_Main_Branch)(nil)})}))
}

func BoxRec_Main_1914836579(orig GRec_Main_1914836579) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_a), gopurs_runtime.Int(orig.P_b), gopurs_runtime.Int(orig.P_c))
}

func BoxRec_Main_3152293495(orig GRec_Main_3152293495) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_blackHeight), gopurs_runtime.Int(orig.P_size), gopurs_runtime.Bool(orig.P_valid))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys3("a", "b", "c")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys3("blackHeight", "size", "valid")
