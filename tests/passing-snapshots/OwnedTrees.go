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

func Get_Main_render() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](v_0_box)))
	})
}

func Get_Main_rebalance() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value, v3_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_rebalance(uint32(v_0_box.IntVal), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](v1_1_box), v2_2_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](v3_3_box)))}
	})
}

func Get_Main_leftChild() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_leftChild(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](v_0_box)))}
	})
}

func Get_Main_isRed() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_isRed(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](v_0_box)))
	})
}

func Get_Main_descend() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_descend(v_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](v1_1_box)))}
	})
}

func Get_Main_blacken() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_blacken(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](v_0_box)))}
	})
}

func Get_Main_put() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(value_0_box gopurs_runtime.Value, tree_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(value_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_1_box)))}
	})
}

func Get_Main_build() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_build(v_0_box.IntVal, v1_1_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](v2_2_box)))}
	})
}

func Get_Main_graftAndPut() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(child_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_graftAndPut(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_0_box)))}
	})
}

func Get_Main_mixed() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_mixed(v_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](v1_1_box)))}
	})
}

func Get_Main_audit() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_3152293495(Call_Main_audit(v_0_box.IntVal, v1_1_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](v2_2_box)))
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(expectedSize_0_box gopurs_runtime.Value, tree_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(expectedSize_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_1_box))
	})
}

func Get_Main_snapshots() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_snapshots(v_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](v1_1_box))
	})
}

func Get_Main_three() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(a_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, c_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_three(a_0_box.IntVal, b_1_box.IntVal, c_2_box.IntVal)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_three(int64(3), int64(2), int64(1))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Main_three(int64(3), int64(1), int64(2)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Main_three(int64(1), int64(3), int64(2)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Call_Main_three(int64(1), int64(2), int64(3)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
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
		_dollar___unused_13_17 := gopurs_runtime.Apply(Call_Main_check(count_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](asc_10_11)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_17
		_dollar___unused_14_18 := gopurs_runtime.Apply(Call_Main_check(count_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](desc_11_13)), gopurs_runtime.Value{})
		_ = _dollar___unused_14_18
		_dollar___unused_15_19 := gopurs_runtime.Apply(Call_Main_check(count_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](shuffled_12_15)), gopurs_runtime.Value{})
		_ = _dollar___unused_15_19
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
		_dollar___unused_20_26 := gopurs_runtime.Apply(Call_Main_check(count_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](duplicate_19_24)), gopurs_runtime.Value{})
		_ = _dollar___unused_20_26
		__local_var_21_27 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](duplicate_19_24))
		result_22_28 := (__local_var_21_27) == (expected_17_21.StrVal())
		_ = result_22_28
		message_23_29 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_17_21.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_21_27))
		__local_var_24_30 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_29))
		_ = __local_var_24_30
		var __t33 gopurs_runtime.Value
		if (result_22_28) != (true) {
			__t33 = gopurs_runtime.Apply(__local_var_24_30, gopurs_runtime.Value{})
		} else {
			__t33 = Get_Data_Unit_unit()
		}
		_dollar___unused_25_32 := __t33
		_ = _dollar___unused_25_32
		_dollar___unused_25_31 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_23_29), gopurs_runtime.Bool(result_22_28), gopurs_runtime.Value{})
		_ = _dollar___unused_25_31
		__local_var_26_34 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](shuffled_12_15))
		result_27_35 := (__local_var_26_34) == (expected_17_21.StrVal())
		_ = result_27_35
		message_28_36 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_17_21.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_26_34))
		__local_var_29_37 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_36))
		_ = __local_var_29_37
		var __t40 gopurs_runtime.Value
		if (result_27_35) != (true) {
			__t40 = gopurs_runtime.Apply(__local_var_29_37, gopurs_runtime.Value{})
		} else {
			__t40 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_39 := __t40
		_ = _dollar___unused_30_39
		_dollar___unused_30_38 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_36), gopurs_runtime.Bool(result_27_35), gopurs_runtime.Value{})
		_ = _dollar___unused_30_38
		_dollar___unused_31_41 := Exec_Main_snapshots(int64(32), (*Constructor_Main_Branch)(nil))
		_ = _dollar___unused_31_41
		rootRef_32_42 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer((&Constructor_Main_Branch{1, uint32(1685833310), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(10), (*Constructor_Main_Branch)(nil)}), int64(50), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(90), (*Constructor_Main_Branch)(nil)})}))})
		refRd_st_44 := gopurs_runtime.AsEffectRef(rootRef_32_42)
		refRd_st_44.Mu.Lock()
		refRd_val_44 := refRd_st_44.Val
		refRd_st_44.Mu.Unlock()
		root_33_43 := refRd_val_44
		_ = root_33_43
		var __t46 *Constructor_Main_Branch
		{
			if root_33_43.Type == 9 && root_33_43.IntVal == 2447690122 && root_33_43.UnsafePtr == nil {
				__t46 = (*Constructor_Main_Branch)(nil)
				goto end_branch_46
			}
		}
		{
			if root_33_43.Type == 9 && root_33_43.IntVal == 2447690122 && root_33_43.UnsafePtr != nil {
				__t46 = (*Constructor_Main_Branch)(root_33_43.UnsafePtr).V1
				goto end_branch_46
			}
		}
		{
			__t46 = gopurs_runtime.Fail[*Constructor_Main_Branch]("Failed pattern match")
		}
	end_branch_46:
		childRef_34_45 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(__t46)})
		refRd_st_48 := gopurs_runtime.AsEffectRef(childRef_34_45)
		refRd_st_48.Mu.Lock()
		refRd_val_48 := refRd_st_48.Val
		refRd_st_48.Mu.Unlock()
		child_35_47 := refRd_val_48
		rootTextRef_36_49 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_33_43))))
		childTextRef_37_50 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_35_47))))
		refRd_st_52 := gopurs_runtime.AsEffectRef(rootTextRef_36_49)
		refRd_st_52.Mu.Lock()
		refRd_val_52 := refRd_st_52.Val
		refRd_st_52.Mu.Unlock()
		rootText_38_51 := refRd_val_52
		refRd_st_54 := gopurs_runtime.AsEffectRef(childTextRef_37_50)
		refRd_st_54.Mu.Lock()
		refRd_val_54 := refRd_st_54.Val
		refRd_st_54.Mu.Unlock()
		childText_39_53 := refRd_val_54
		_ = childText_39_53
		updatedRef_40_55 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(int64(5), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_33_43)))})
		refRd_st_57 := gopurs_runtime.AsEffectRef(updatedRef_40_55)
		refRd_st_57.Mu.Lock()
		refRd_val_57 := refRd_st_57.Val
		refRd_st_57.Mu.Unlock()
		updated_41_56 := refRd_val_57
		_dollar___unused_42_58 := gopurs_runtime.Apply(Call_Main_check(int64(4), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](updated_41_56)), gopurs_runtime.Value{})
		_ = _dollar___unused_42_58
		__local_var_43_59 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_33_43))
		result_44_60 := (__local_var_43_59) == (rootText_38_51.StrVal())
		_ = result_44_60
		message_45_61 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(rootText_38_51.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_43_59))
		__local_var_46_62 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_61))
		_ = __local_var_46_62
		var __t65 gopurs_runtime.Value
		if (result_44_60) != (true) {
			__t65 = gopurs_runtime.Apply(__local_var_46_62, gopurs_runtime.Value{})
		} else {
			__t65 = Get_Data_Unit_unit()
		}
		_dollar___unused_47_64 := __t65
		_ = _dollar___unused_47_64
		_dollar___unused_47_63 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_45_61), gopurs_runtime.Bool(result_44_60), gopurs_runtime.Value{})
		_ = _dollar___unused_47_63
		__local_var_48_66 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_35_47))
		result_49_67 := (__local_var_48_66) == (childText_39_53.StrVal())
		_ = result_49_67
		message_50_68 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(childText_39_53.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_48_66))
		__local_var_51_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_68))
		_ = __local_var_51_69
		var __t72 gopurs_runtime.Value
		if (result_49_67) != (true) {
			__t72 = gopurs_runtime.Apply(__local_var_51_69, gopurs_runtime.Value{})
		} else {
			__t72 = Get_Data_Unit_unit()
		}
		_dollar___unused_52_71 := __t72
		_ = _dollar___unused_52_71
		_dollar___unused_52_70 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_50_68), gopurs_runtime.Bool(result_49_67), gopurs_runtime.Value{})
		_ = _dollar___unused_52_70
		graftedRef_53_73 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_graftAndPut(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_35_47)))})
		refRd_st_75 := gopurs_runtime.AsEffectRef(graftedRef_53_73)
		refRd_st_75.Mu.Lock()
		refRd_val_75 := refRd_st_75.Val
		refRd_st_75.Mu.Unlock()
		grafted_54_74 := refRd_val_75
		_dollar___unused_55_76 := gopurs_runtime.Apply(Call_Main_check(int64(4), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](grafted_54_74)), gopurs_runtime.Value{})
		_ = _dollar___unused_55_76
		__local_var_56_77 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_35_47))
		result_57_78 := (__local_var_56_77) == (childText_39_53.StrVal())
		_ = result_57_78
		message_58_79 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(childText_39_53.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_56_77))
		__local_var_59_80 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_79))
		_ = __local_var_59_80
		var __t83 gopurs_runtime.Value
		if (result_57_78) != (true) {
			__t83 = gopurs_runtime.Apply(__local_var_59_80, gopurs_runtime.Value{})
		} else {
			__t83 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_82 := __t83
		_ = _dollar___unused_60_82
		_dollar___unused_60_81 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_58_79), gopurs_runtime.Bool(result_57_78), gopurs_runtime.Value{})
		_ = _dollar___unused_60_81
		__local_var_61_84 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_33_43))
		result_62_85 := (__local_var_61_84) == (rootText_38_51.StrVal())
		_ = result_62_85
		message_63_86 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(rootText_38_51.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_61_84))
		__local_var_64_87 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_63_86))
		_ = __local_var_64_87
		var __t90 gopurs_runtime.Value
		if (result_62_85) != (true) {
			__t90 = gopurs_runtime.Apply(__local_var_64_87, gopurs_runtime.Value{})
		} else {
			__t90 = Get_Data_Unit_unit()
		}
		_dollar___unused_65_89 := __t90
		_ = _dollar___unused_65_89
		_dollar___unused_65_88 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_63_86), gopurs_runtime.Bool(result_62_85), gopurs_runtime.Value{})
		_ = _dollar___unused_65_88
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
			__scalar_4 := uint32(1685833310)
			__read_10 := __owned_inline_node_rebalance.V1.V3
			__dead_13 := __owned_inline_node_rebalance
			__dead_14 := __owned_inline_node_rebalance.V1
			__dead_15 := __owned_inline_node_rebalance.V1.V1
			_ = __dead_15
			__dead_15.V0 = __scalar_4
			__dead_13.V1 = __read_10
			__dead_14.V3 = __dead_13
			return __dead_14
		}
	__owned_inline_rebalance_continuation_1:
		{
			__scalar_4 := uint32(1685833310)
			__read_7 := __owned_inline_node_rebalance.V1.V3.V1
			__read_10 := __owned_inline_node_rebalance.V1.V3.V3
			__dead_13 := __owned_inline_node_rebalance
			__dead_14 := __owned_inline_node_rebalance.V1
			__dead_15 := __owned_inline_node_rebalance.V1.V3
			__dead_14.V0 = __scalar_4
			__dead_14.V3 = __read_7
			__dead_13.V1 = __read_10
			__dead_15.V1 = __dead_14
			__dead_15.V3 = __dead_13
			return __dead_15
		}
	__owned_inline_rebalance_continuation_2:
		{
			__read_7 := __owned_inline_node_rebalance.V3.V1.V1
			__scalar_9 := uint32(1685833310)
			__read_10 := __owned_inline_node_rebalance.V3.V1.V3
			__dead_13 := __owned_inline_node_rebalance
			__dead_14 := __owned_inline_node_rebalance.V3
			__dead_15 := __owned_inline_node_rebalance.V3.V1
			__dead_13.V3 = __read_7
			__dead_14.V0 = __scalar_9
			__dead_14.V1 = __read_10
			__dead_15.V1 = __dead_13
			__dead_15.V3 = __dead_14
			return __dead_15
		}
	__owned_inline_rebalance_continuation_3:
		{
			__read_7 := __owned_inline_node_rebalance.V3.V1
			__scalar_9 := uint32(1685833310)
			__dead_13 := __owned_inline_node_rebalance
			__dead_14 := __owned_inline_node_rebalance.V3
			__dead_15 := __owned_inline_node_rebalance.V3.V3
			_ = __dead_15
			__dead_13.V3 = __read_7
			__dead_15.V0 = __scalar_9
			__dead_14.V1 = __dead_13
			return __dead_14
		}
	__owned_inline_rebalance_continuation_4:
		{
			__dead_6 := __owned_inline_node_rebalance
			return __dead_6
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
		__let_scalar_1 := int64(__arg1.V2)
		__let_scalar_2 := int64(__arg2)
		__scalar_3 := uint32(2247809753)
		__scalar_4 := uint32(1685833310)
		__scalar_8 := int64(__let_scalar_1)
		__scalar_9 := uint32(1685833310)
		__read_10 := __arg1.V3
		__scalar_11 := int64(__let_scalar_2)
		__read_12 := __arg3
		__donor_slot_15 := __donor
		__dead_13 := __arg1
		__dead_14 := __arg1.V1
		__dead_14.V0 = __scalar_4
		__dead_13.V0 = __scalar_9
		__dead_13.V1 = __read_10
		__dead_13.V2 = __scalar_11
		__dead_13.V3 = __read_12
		__cell_16 := __donor_slot_15
		__donor_slot_15 = nil
		if (__cell_16) == (nil) {
			__cell_16 = (&Constructor_Main_Branch{1, __scalar_3, __dead_14, __scalar_8, __dead_13})
		} else {
			__cell_16.V0 = __scalar_3
			__cell_16.V1 = __dead_14
			__cell_16.V2 = __scalar_8
			__cell_16.V3 = __dead_13
		}
		return __cell_16
	}
__owned_continuation_1:
	{
		__let_scalar_1 := int64(__arg1.V3.V2)
		__let_scalar_2 := int64(__arg2)
		__scalar_3 := uint32(2247809753)
		__scalar_4 := uint32(1685833310)
		__read_7 := __arg1.V3.V1
		__scalar_8 := int64(__let_scalar_1)
		__scalar_9 := uint32(1685833310)
		__read_10 := __arg1.V3.V3
		__scalar_11 := int64(__let_scalar_2)
		__read_12 := __arg3
		__donor_slot_15 := __donor
		__dead_13 := __arg1
		__dead_14 := __arg1.V3
		__dead_13.V0 = __scalar_4
		__dead_13.V3 = __read_7
		__dead_14.V0 = __scalar_9
		__dead_14.V1 = __read_10
		__dead_14.V2 = __scalar_11
		__dead_14.V3 = __read_12
		__cell_16 := __donor_slot_15
		__donor_slot_15 = nil
		if (__cell_16) == (nil) {
			__cell_16 = (&Constructor_Main_Branch{1, __scalar_3, __dead_13, __scalar_8, __dead_14})
		} else {
			__cell_16.V0 = __scalar_3
			__cell_16.V1 = __dead_13
			__cell_16.V2 = __scalar_8
			__cell_16.V3 = __dead_14
		}
		return __cell_16
	}
__owned_continuation_2:
	{
		__let_scalar_0 := int64(__arg2)
		__let_scalar_1 := int64(__arg3.V1.V2)
		__let_scalar_2 := int64(__arg3.V2)
		__scalar_3 := uint32(2247809753)
		__scalar_4 := uint32(1685833310)
		__read_5 := __arg1
		__scalar_6 := int64(__let_scalar_0)
		__read_7 := __arg3.V1.V1
		__scalar_8 := int64(__let_scalar_1)
		__scalar_9 := uint32(1685833310)
		__read_10 := __arg3.V1.V3
		__scalar_11 := int64(__let_scalar_2)
		__read_12 := __arg3.V3
		__donor_slot_15 := __donor
		__dead_13 := __arg3
		__dead_14 := __arg3.V1
		__dead_13.V0 = __scalar_4
		__dead_13.V1 = __read_5
		__dead_13.V2 = __scalar_6
		__dead_13.V3 = __read_7
		__dead_14.V0 = __scalar_9
		__dead_14.V1 = __read_10
		__dead_14.V2 = __scalar_11
		__dead_14.V3 = __read_12
		__cell_16 := __donor_slot_15
		__donor_slot_15 = nil
		if (__cell_16) == (nil) {
			__cell_16 = (&Constructor_Main_Branch{1, __scalar_3, __dead_13, __scalar_8, __dead_14})
		} else {
			__cell_16.V0 = __scalar_3
			__cell_16.V1 = __dead_13
			__cell_16.V2 = __scalar_8
			__cell_16.V3 = __dead_14
		}
		return __cell_16
	}
__owned_continuation_3:
	{
		__let_scalar_0 := int64(__arg2)
		__let_scalar_1 := int64(__arg3.V2)
		__scalar_3 := uint32(2247809753)
		__scalar_4 := uint32(1685833310)
		__read_5 := __arg1
		__scalar_6 := int64(__let_scalar_0)
		__read_7 := __arg3.V1
		__scalar_8 := int64(__let_scalar_1)
		__scalar_9 := uint32(1685833310)
		__donor_slot_15 := __donor
		__dead_13 := __arg3
		__dead_14 := __arg3.V3
		__dead_13.V0 = __scalar_4
		__dead_13.V1 = __read_5
		__dead_13.V2 = __scalar_6
		__dead_13.V3 = __read_7
		__dead_14.V0 = __scalar_9
		__cell_16 := __donor_slot_15
		__donor_slot_15 = nil
		if (__cell_16) == (nil) {
			__cell_16 = (&Constructor_Main_Branch{1, __scalar_3, __dead_13, __scalar_8, __dead_14})
		} else {
			__cell_16.V0 = __scalar_3
			__cell_16.V1 = __dead_13
			__cell_16.V2 = __scalar_8
			__cell_16.V3 = __dead_14
		}
		return __cell_16
	}
__owned_continuation_4:
	{
		__let_scalar_0 := uint32(__arg0)
		__let_scalar_1 := int64(__arg2)
		__scalar_2 := uint32(__let_scalar_0)
		__read_3 := __arg1
		__scalar_4 := int64(__let_scalar_1)
		__read_5 := __arg3
		__donor_slot_6 := __donor
		__cell_7 := __donor_slot_6
		__donor_slot_6 = nil
		if (__cell_7) == (nil) {
			__cell_7 = (&Constructor_Main_Branch{1, __scalar_2, __read_3, __scalar_4, __read_5})
		} else {
			__cell_7.V0 = __scalar_2
			__cell_7.V1 = __read_3
			__cell_7.V2 = __scalar_4
			__cell_7.V3 = __read_5
		}
		return __cell_7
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

func Write_Main_render(__wsb *gopurs_runtime.StringBuilder, v_0 *Constructor_Main_Branch) {
	if v_0 == nil {
		__wsb.WriteByte(byte(69))
		return
	} else {
		var __t2 string
		{
			var __t_tag_0 uint32 = (v_0).V0
			_ = __t_tag_0
			if uint32(__t_tag_0) == 2247809753 {
				__t2 = "R"
				goto end_branch_2
			}
		}
		{
			var __t_tag_1 uint32 = (v_0).V0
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
		__wsb.WriteInt((v_0).V2)
		__wsb.WriteByte(byte(40))
		Write_Main_render(__wsb, (v_0).V1)
		__wsb.WriteString(")(")
		Write_Main_render(__wsb, (v_0).V3)
		__wsb.WriteByte(byte(41))
		return
	}
}

func Call_Main_render(v_0 *Constructor_Main_Branch) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_render(&__wsb, v_0)
	return __wsb.Finish()
}

func Call_Main_rebalance___gopurs_rslab(v_0 uint32, v1_1 *Constructor_Main_Branch, v2_2 int64, v3_3 *Constructor_Main_Branch, __rslab *struct {
	S0 []Constructor_Main_Branch
	I0 int
	C0 int
}) *Constructor_Main_Branch {
	{
		if v_0 == 1685833310 {
			{
				if v1_1 != nil {
					{
						var __t_tag_12 uint32 = (v1_1).V0
						_ = __t_tag_12
						if uint32(__t_tag_12) == 2247809753 {
							{
								var __t_tag_17 *Constructor_Main_Branch = (v1_1).V1
								_ = __t_tag_17
								if __t_tag_17 != nil {
									{
										var __t_tag_22 uint32 = ((v1_1).V1).V0
										_ = __t_tag_22
										if uint32(__t_tag_22) == 2247809753 {
											__local_var_4_23 := ((v1_1).V1).V1
											_ = __local_var_4_23
											__local_var_5_24 := ((v1_1).V1).V3
											_ = __local_var_5_24
											__local_var_6_25 := (v1_1).V3
											_ = __local_var_6_25
											__local_var_7_26 := v3_3
											_ = __local_var_7_26
											__local_var_8_27 := ((v1_1).V1).V2
											_ = __local_var_8_27
											__local_var_9_28 := (v1_1).V2
											_ = __local_var_9_28
											__local_var_10_29 := v2_2
											_ = __local_var_10_29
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
												__slab_ptr_2.V1 = __local_var_4_23
												__slab_ptr_2.V2 = __local_var_8_27
												__slab_ptr_2.V3 = __local_var_5_24
												return __slab_ptr_2
											}()
											__slab_ptr_4.V2 = __local_var_9_28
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
												__slab_ptr_3.V1 = __local_var_6_25
												__slab_ptr_3.V2 = __local_var_10_29
												__slab_ptr_3.V3 = __local_var_7_26
												return __slab_ptr_3
											}()
											return __slab_ptr_4
										}
									}
									{
										var __t_tag_30 *Constructor_Main_Branch = (v1_1).V3
										_ = __t_tag_30
										if __t_tag_30 != nil {
											{
												var __t_tag_35 uint32 = ((v1_1).V3).V0
												_ = __t_tag_35
												if uint32(__t_tag_35) == 2247809753 {
													__local_var_4_36 := (v1_1).V1
													_ = __local_var_4_36
													__local_var_5_37 := ((v1_1).V3).V1
													_ = __local_var_5_37
													__local_var_6_38 := ((v1_1).V3).V3
													_ = __local_var_6_38
													__local_var_7_39 := v3_3
													_ = __local_var_7_39
													__local_var_8_40 := (v1_1).V2
													_ = __local_var_8_40
													__local_var_9_41 := ((v1_1).V3).V2
													_ = __local_var_9_41
													__local_var_10_42 := v2_2
													_ = __local_var_10_42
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
														__slab_ptr_5.V1 = __local_var_4_36
														__slab_ptr_5.V2 = __local_var_8_40
														__slab_ptr_5.V3 = __local_var_5_37
														return __slab_ptr_5
													}()
													__slab_ptr_7.V2 = __local_var_9_41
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
														__slab_ptr_6.V1 = __local_var_6_38
														__slab_ptr_6.V2 = __local_var_10_42
														__slab_ptr_6.V3 = __local_var_7_39
														return __slab_ptr_6
													}()
													return __slab_ptr_7
												}
											}
											{
												var __t_and_44 bool = false
												if v3_3 != nil {
													var __t_tag_43 uint32 = (v3_3).V0
													_ = __t_tag_43
													__t_and_44 = (uint32(__t_tag_43) == 2247809753)
												}
												if __t_and_44 {
													{
														var __t_tag_49 *Constructor_Main_Branch = (v3_3).V1
														_ = __t_tag_49
														if __t_tag_49 != nil {
															{
																var __t_tag_54 uint32 = ((v3_3).V1).V0
																_ = __t_tag_54
																if uint32(__t_tag_54) == 2247809753 {
																	__local_var_4_55 := v1_1
																	_ = __local_var_4_55
																	__local_var_5_56 := ((v3_3).V1).V1
																	_ = __local_var_5_56
																	__local_var_6_57 := ((v3_3).V1).V3
																	_ = __local_var_6_57
																	__local_var_7_58 := (v3_3).V3
																	_ = __local_var_7_58
																	__local_var_8_59 := v2_2
																	_ = __local_var_8_59
																	__local_var_9_60 := ((v3_3).V1).V2
																	_ = __local_var_9_60
																	__local_var_10_61 := (v3_3).V2
																	_ = __local_var_10_61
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
																		__slab_ptr_8.V1 = __local_var_4_55
																		__slab_ptr_8.V2 = __local_var_8_59
																		__slab_ptr_8.V3 = __local_var_5_56
																		return __slab_ptr_8
																	}()
																	__slab_ptr_10.V2 = __local_var_9_60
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
																		__slab_ptr_9.V1 = __local_var_6_57
																		__slab_ptr_9.V2 = __local_var_10_61
																		__slab_ptr_9.V3 = __local_var_7_58
																		return __slab_ptr_9
																	}()
																	return __slab_ptr_10
																}
															}
															{
																var __t_tag_62 *Constructor_Main_Branch = (v3_3).V3
																_ = __t_tag_62
																var __t_and_64 bool = false
																if __t_tag_62 != nil {
																	var __t_tag_63 uint32 = ((v3_3).V3).V0
																	_ = __t_tag_63
																	__t_and_64 = (uint32(__t_tag_63) == 2247809753)
																}
																if __t_and_64 {
																	__local_var_4_65 := v1_1
																	_ = __local_var_4_65
																	__local_var_5_66 := (v3_3).V1
																	_ = __local_var_5_66
																	__local_var_6_67 := ((v3_3).V3).V1
																	_ = __local_var_6_67
																	__local_var_7_68 := ((v3_3).V3).V3
																	_ = __local_var_7_68
																	__local_var_8_69 := v2_2
																	_ = __local_var_8_69
																	__local_var_9_70 := (v3_3).V2
																	_ = __local_var_9_70
																	__local_var_10_71 := ((v3_3).V3).V2
																	_ = __local_var_10_71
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
																		__slab_ptr_11.V1 = __local_var_4_65
																		__slab_ptr_11.V2 = __local_var_8_69
																		__slab_ptr_11.V3 = __local_var_5_66
																		return __slab_ptr_11
																	}()
																	__slab_ptr_13.V2 = __local_var_9_70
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
																		__slab_ptr_12.V1 = __local_var_6_67
																		__slab_ptr_12.V2 = __local_var_10_71
																		__slab_ptr_12.V3 = __local_var_7_68
																		return __slab_ptr_12
																	}()
																	return __slab_ptr_13
																}
															}
															{
																__local_var_4_50 := v1_1
																_ = __local_var_4_50
																__local_var_5_51 := v3_3
																_ = __local_var_5_51
																__local_var_6_52 := v_0
																_ = __local_var_6_52
																__local_var_7_53 := v2_2
																_ = __local_var_7_53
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
																__slab_ptr_14.V0 = __local_var_6_52
																__slab_ptr_14.V1 = __local_var_4_50
																__slab_ptr_14.V2 = __local_var_7_53
																__slab_ptr_14.V3 = __local_var_5_51
																return __slab_ptr_14
															}
														}
													}
													{
														var __t_tag_73 *Constructor_Main_Branch = (v3_3).V3
														_ = __t_tag_73
														var __t_and_75 bool = false
														if __t_tag_73 != nil {
															var __t_tag_74 uint32 = ((v3_3).V3).V0
															_ = __t_tag_74
															__t_and_75 = (uint32(__t_tag_74) == 2247809753)
														}
														if __t_and_75 {
															__local_var_4_76 := v1_1
															_ = __local_var_4_76
															__local_var_5_77 := (v3_3).V1
															_ = __local_var_5_77
															__local_var_6_78 := ((v3_3).V3).V1
															_ = __local_var_6_78
															__local_var_7_79 := ((v3_3).V3).V3
															_ = __local_var_7_79
															__local_var_8_80 := v2_2
															_ = __local_var_8_80
															__local_var_9_81 := (v3_3).V2
															_ = __local_var_9_81
															__local_var_10_82 := ((v3_3).V3).V2
															_ = __local_var_10_82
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
																__slab_ptr_15.V1 = __local_var_4_76
																__slab_ptr_15.V2 = __local_var_8_80
																__slab_ptr_15.V3 = __local_var_5_77
																return __slab_ptr_15
															}()
															__slab_ptr_17.V2 = __local_var_9_81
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
																__slab_ptr_16.V1 = __local_var_6_78
																__slab_ptr_16.V2 = __local_var_10_82
																__slab_ptr_16.V3 = __local_var_7_79
																return __slab_ptr_16
															}()
															return __slab_ptr_17
														}
													}
													{
														__local_var_4_45 := v1_1
														_ = __local_var_4_45
														__local_var_5_46 := v3_3
														_ = __local_var_5_46
														__local_var_6_47 := v_0
														_ = __local_var_6_47
														__local_var_7_48 := v2_2
														_ = __local_var_7_48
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
														__slab_ptr_18.V0 = __local_var_6_47
														__slab_ptr_18.V1 = __local_var_4_45
														__slab_ptr_18.V2 = __local_var_7_48
														__slab_ptr_18.V3 = __local_var_5_46
														return __slab_ptr_18
													}
												}
											}
											{
												__local_var_4_31 := v1_1
												_ = __local_var_4_31
												__local_var_5_32 := v3_3
												_ = __local_var_5_32
												__local_var_6_33 := v_0
												_ = __local_var_6_33
												__local_var_7_34 := v2_2
												_ = __local_var_7_34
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
												__slab_ptr_19.V0 = __local_var_6_33
												__slab_ptr_19.V1 = __local_var_4_31
												__slab_ptr_19.V2 = __local_var_7_34
												__slab_ptr_19.V3 = __local_var_5_32
												return __slab_ptr_19
											}
										}
									}
									{
										var __t_and_86 bool = false
										if v3_3 != nil {
											var __t_tag_85 uint32 = (v3_3).V0
											_ = __t_tag_85
											__t_and_86 = (uint32(__t_tag_85) == 2247809753)
										}
										if __t_and_86 {
											{
												var __t_tag_91 *Constructor_Main_Branch = (v3_3).V1
												_ = __t_tag_91
												if __t_tag_91 != nil {
													{
														var __t_tag_96 uint32 = ((v3_3).V1).V0
														_ = __t_tag_96
														if uint32(__t_tag_96) == 2247809753 {
															__local_var_4_97 := v1_1
															_ = __local_var_4_97
															__local_var_5_98 := ((v3_3).V1).V1
															_ = __local_var_5_98
															__local_var_6_99 := ((v3_3).V1).V3
															_ = __local_var_6_99
															__local_var_7_100 := (v3_3).V3
															_ = __local_var_7_100
															__local_var_8_101 := v2_2
															_ = __local_var_8_101
															__local_var_9_102 := ((v3_3).V1).V2
															_ = __local_var_9_102
															__local_var_10_103 := (v3_3).V2
															_ = __local_var_10_103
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
																__slab_ptr_20.V1 = __local_var_4_97
																__slab_ptr_20.V2 = __local_var_8_101
																__slab_ptr_20.V3 = __local_var_5_98
																return __slab_ptr_20
															}()
															__slab_ptr_22.V2 = __local_var_9_102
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
																__slab_ptr_21.V1 = __local_var_6_99
																__slab_ptr_21.V2 = __local_var_10_103
																__slab_ptr_21.V3 = __local_var_7_100
																return __slab_ptr_21
															}()
															return __slab_ptr_22
														}
													}
													{
														var __t_tag_104 *Constructor_Main_Branch = (v3_3).V3
														_ = __t_tag_104
														var __t_and_106 bool = false
														if __t_tag_104 != nil {
															var __t_tag_105 uint32 = ((v3_3).V3).V0
															_ = __t_tag_105
															__t_and_106 = (uint32(__t_tag_105) == 2247809753)
														}
														if __t_and_106 {
															__local_var_4_107 := v1_1
															_ = __local_var_4_107
															__local_var_5_108 := (v3_3).V1
															_ = __local_var_5_108
															__local_var_6_109 := ((v3_3).V3).V1
															_ = __local_var_6_109
															__local_var_7_110 := ((v3_3).V3).V3
															_ = __local_var_7_110
															__local_var_8_111 := v2_2
															_ = __local_var_8_111
															__local_var_9_112 := (v3_3).V2
															_ = __local_var_9_112
															__local_var_10_113 := ((v3_3).V3).V2
															_ = __local_var_10_113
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
																__slab_ptr_23.V1 = __local_var_4_107
																__slab_ptr_23.V2 = __local_var_8_111
																__slab_ptr_23.V3 = __local_var_5_108
																return __slab_ptr_23
															}()
															__slab_ptr_25.V2 = __local_var_9_112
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
																__slab_ptr_24.V1 = __local_var_6_109
																__slab_ptr_24.V2 = __local_var_10_113
																__slab_ptr_24.V3 = __local_var_7_110
																return __slab_ptr_24
															}()
															return __slab_ptr_25
														}
													}
													{
														__local_var_4_92 := v1_1
														_ = __local_var_4_92
														__local_var_5_93 := v3_3
														_ = __local_var_5_93
														__local_var_6_94 := v_0
														_ = __local_var_6_94
														__local_var_7_95 := v2_2
														_ = __local_var_7_95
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
														__slab_ptr_26.V0 = __local_var_6_94
														__slab_ptr_26.V1 = __local_var_4_92
														__slab_ptr_26.V2 = __local_var_7_95
														__slab_ptr_26.V3 = __local_var_5_93
														return __slab_ptr_26
													}
												}
											}
											{
												var __t_tag_115 *Constructor_Main_Branch = (v3_3).V3
												_ = __t_tag_115
												var __t_and_117 bool = false
												if __t_tag_115 != nil {
													var __t_tag_116 uint32 = ((v3_3).V3).V0
													_ = __t_tag_116
													__t_and_117 = (uint32(__t_tag_116) == 2247809753)
												}
												if __t_and_117 {
													__local_var_4_118 := v1_1
													_ = __local_var_4_118
													__local_var_5_119 := (v3_3).V1
													_ = __local_var_5_119
													__local_var_6_120 := ((v3_3).V3).V1
													_ = __local_var_6_120
													__local_var_7_121 := ((v3_3).V3).V3
													_ = __local_var_7_121
													__local_var_8_122 := v2_2
													_ = __local_var_8_122
													__local_var_9_123 := (v3_3).V2
													_ = __local_var_9_123
													__local_var_10_124 := ((v3_3).V3).V2
													_ = __local_var_10_124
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
														__slab_ptr_27.V1 = __local_var_4_118
														__slab_ptr_27.V2 = __local_var_8_122
														__slab_ptr_27.V3 = __local_var_5_119
														return __slab_ptr_27
													}()
													__slab_ptr_29.V2 = __local_var_9_123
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
														__slab_ptr_28.V1 = __local_var_6_120
														__slab_ptr_28.V2 = __local_var_10_124
														__slab_ptr_28.V3 = __local_var_7_121
														return __slab_ptr_28
													}()
													return __slab_ptr_29
												}
											}
											{
												__local_var_4_87 := v1_1
												_ = __local_var_4_87
												__local_var_5_88 := v3_3
												_ = __local_var_5_88
												__local_var_6_89 := v_0
												_ = __local_var_6_89
												__local_var_7_90 := v2_2
												_ = __local_var_7_90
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
												__slab_ptr_30.V0 = __local_var_6_89
												__slab_ptr_30.V1 = __local_var_4_87
												__slab_ptr_30.V2 = __local_var_7_90
												__slab_ptr_30.V3 = __local_var_5_88
												return __slab_ptr_30
											}
										}
									}
									{
										__local_var_4_18 := v1_1
										_ = __local_var_4_18
										__local_var_5_19 := v3_3
										_ = __local_var_5_19
										__local_var_6_20 := v_0
										_ = __local_var_6_20
										__local_var_7_21 := v2_2
										_ = __local_var_7_21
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
										__slab_ptr_31.V0 = __local_var_6_20
										__slab_ptr_31.V1 = __local_var_4_18
										__slab_ptr_31.V2 = __local_var_7_21
										__slab_ptr_31.V3 = __local_var_5_19
										return __slab_ptr_31
									}
								}
							}
							{
								var __t_tag_127 *Constructor_Main_Branch = (v1_1).V3
								_ = __t_tag_127
								if __t_tag_127 != nil {
									{
										var __t_tag_132 uint32 = ((v1_1).V3).V0
										_ = __t_tag_132
										if uint32(__t_tag_132) == 2247809753 {
											__local_var_4_133 := (v1_1).V1
											_ = __local_var_4_133
											__local_var_5_134 := ((v1_1).V3).V1
											_ = __local_var_5_134
											__local_var_6_135 := ((v1_1).V3).V3
											_ = __local_var_6_135
											__local_var_7_136 := v3_3
											_ = __local_var_7_136
											__local_var_8_137 := (v1_1).V2
											_ = __local_var_8_137
											__local_var_9_138 := ((v1_1).V3).V2
											_ = __local_var_9_138
											__local_var_10_139 := v2_2
											_ = __local_var_10_139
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
												__slab_ptr_32.V1 = __local_var_4_133
												__slab_ptr_32.V2 = __local_var_8_137
												__slab_ptr_32.V3 = __local_var_5_134
												return __slab_ptr_32
											}()
											__slab_ptr_34.V2 = __local_var_9_138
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
												__slab_ptr_33.V1 = __local_var_6_135
												__slab_ptr_33.V2 = __local_var_10_139
												__slab_ptr_33.V3 = __local_var_7_136
												return __slab_ptr_33
											}()
											return __slab_ptr_34
										}
									}
									{
										var __t_and_141 bool = false
										if v3_3 != nil {
											var __t_tag_140 uint32 = (v3_3).V0
											_ = __t_tag_140
											__t_and_141 = (uint32(__t_tag_140) == 2247809753)
										}
										if __t_and_141 {
											{
												var __t_tag_146 *Constructor_Main_Branch = (v3_3).V1
												_ = __t_tag_146
												if __t_tag_146 != nil {
													{
														var __t_tag_151 uint32 = ((v3_3).V1).V0
														_ = __t_tag_151
														if uint32(__t_tag_151) == 2247809753 {
															__local_var_4_152 := v1_1
															_ = __local_var_4_152
															__local_var_5_153 := ((v3_3).V1).V1
															_ = __local_var_5_153
															__local_var_6_154 := ((v3_3).V1).V3
															_ = __local_var_6_154
															__local_var_7_155 := (v3_3).V3
															_ = __local_var_7_155
															__local_var_8_156 := v2_2
															_ = __local_var_8_156
															__local_var_9_157 := ((v3_3).V1).V2
															_ = __local_var_9_157
															__local_var_10_158 := (v3_3).V2
															_ = __local_var_10_158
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
																__slab_ptr_35.V1 = __local_var_4_152
																__slab_ptr_35.V2 = __local_var_8_156
																__slab_ptr_35.V3 = __local_var_5_153
																return __slab_ptr_35
															}()
															__slab_ptr_37.V2 = __local_var_9_157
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
																__slab_ptr_36.V1 = __local_var_6_154
																__slab_ptr_36.V2 = __local_var_10_158
																__slab_ptr_36.V3 = __local_var_7_155
																return __slab_ptr_36
															}()
															return __slab_ptr_37
														}
													}
													{
														var __t_tag_159 *Constructor_Main_Branch = (v3_3).V3
														_ = __t_tag_159
														var __t_and_161 bool = false
														if __t_tag_159 != nil {
															var __t_tag_160 uint32 = ((v3_3).V3).V0
															_ = __t_tag_160
															__t_and_161 = (uint32(__t_tag_160) == 2247809753)
														}
														if __t_and_161 {
															__local_var_4_162 := v1_1
															_ = __local_var_4_162
															__local_var_5_163 := (v3_3).V1
															_ = __local_var_5_163
															__local_var_6_164 := ((v3_3).V3).V1
															_ = __local_var_6_164
															__local_var_7_165 := ((v3_3).V3).V3
															_ = __local_var_7_165
															__local_var_8_166 := v2_2
															_ = __local_var_8_166
															__local_var_9_167 := (v3_3).V2
															_ = __local_var_9_167
															__local_var_10_168 := ((v3_3).V3).V2
															_ = __local_var_10_168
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
																__slab_ptr_38.V1 = __local_var_4_162
																__slab_ptr_38.V2 = __local_var_8_166
																__slab_ptr_38.V3 = __local_var_5_163
																return __slab_ptr_38
															}()
															__slab_ptr_40.V2 = __local_var_9_167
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
																__slab_ptr_39.V1 = __local_var_6_164
																__slab_ptr_39.V2 = __local_var_10_168
																__slab_ptr_39.V3 = __local_var_7_165
																return __slab_ptr_39
															}()
															return __slab_ptr_40
														}
													}
													{
														__local_var_4_147 := v1_1
														_ = __local_var_4_147
														__local_var_5_148 := v3_3
														_ = __local_var_5_148
														__local_var_6_149 := v_0
														_ = __local_var_6_149
														__local_var_7_150 := v2_2
														_ = __local_var_7_150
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
														__slab_ptr_41.V0 = __local_var_6_149
														__slab_ptr_41.V1 = __local_var_4_147
														__slab_ptr_41.V2 = __local_var_7_150
														__slab_ptr_41.V3 = __local_var_5_148
														return __slab_ptr_41
													}
												}
											}
											{
												var __t_tag_170 *Constructor_Main_Branch = (v3_3).V3
												_ = __t_tag_170
												var __t_and_172 bool = false
												if __t_tag_170 != nil {
													var __t_tag_171 uint32 = ((v3_3).V3).V0
													_ = __t_tag_171
													__t_and_172 = (uint32(__t_tag_171) == 2247809753)
												}
												if __t_and_172 {
													__local_var_4_173 := v1_1
													_ = __local_var_4_173
													__local_var_5_174 := (v3_3).V1
													_ = __local_var_5_174
													__local_var_6_175 := ((v3_3).V3).V1
													_ = __local_var_6_175
													__local_var_7_176 := ((v3_3).V3).V3
													_ = __local_var_7_176
													__local_var_8_177 := v2_2
													_ = __local_var_8_177
													__local_var_9_178 := (v3_3).V2
													_ = __local_var_9_178
													__local_var_10_179 := ((v3_3).V3).V2
													_ = __local_var_10_179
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
														__slab_ptr_42.V1 = __local_var_4_173
														__slab_ptr_42.V2 = __local_var_8_177
														__slab_ptr_42.V3 = __local_var_5_174
														return __slab_ptr_42
													}()
													__slab_ptr_44.V2 = __local_var_9_178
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
														__slab_ptr_43.V1 = __local_var_6_175
														__slab_ptr_43.V2 = __local_var_10_179
														__slab_ptr_43.V3 = __local_var_7_176
														return __slab_ptr_43
													}()
													return __slab_ptr_44
												}
											}
											{
												__local_var_4_142 := v1_1
												_ = __local_var_4_142
												__local_var_5_143 := v3_3
												_ = __local_var_5_143
												__local_var_6_144 := v_0
												_ = __local_var_6_144
												__local_var_7_145 := v2_2
												_ = __local_var_7_145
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
												__slab_ptr_45.V0 = __local_var_6_144
												__slab_ptr_45.V1 = __local_var_4_142
												__slab_ptr_45.V2 = __local_var_7_145
												__slab_ptr_45.V3 = __local_var_5_143
												return __slab_ptr_45
											}
										}
									}
									{
										__local_var_4_128 := v1_1
										_ = __local_var_4_128
										__local_var_5_129 := v3_3
										_ = __local_var_5_129
										__local_var_6_130 := v_0
										_ = __local_var_6_130
										__local_var_7_131 := v2_2
										_ = __local_var_7_131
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
										__slab_ptr_46.V0 = __local_var_6_130
										__slab_ptr_46.V1 = __local_var_4_128
										__slab_ptr_46.V2 = __local_var_7_131
										__slab_ptr_46.V3 = __local_var_5_129
										return __slab_ptr_46
									}
								}
							}
							{
								var __t_and_183 bool = false
								if v3_3 != nil {
									var __t_tag_182 uint32 = (v3_3).V0
									_ = __t_tag_182
									__t_and_183 = (uint32(__t_tag_182) == 2247809753)
								}
								if __t_and_183 {
									{
										var __t_tag_188 *Constructor_Main_Branch = (v3_3).V1
										_ = __t_tag_188
										if __t_tag_188 != nil {
											{
												var __t_tag_193 uint32 = ((v3_3).V1).V0
												_ = __t_tag_193
												if uint32(__t_tag_193) == 2247809753 {
													__local_var_4_194 := v1_1
													_ = __local_var_4_194
													__local_var_5_195 := ((v3_3).V1).V1
													_ = __local_var_5_195
													__local_var_6_196 := ((v3_3).V1).V3
													_ = __local_var_6_196
													__local_var_7_197 := (v3_3).V3
													_ = __local_var_7_197
													__local_var_8_198 := v2_2
													_ = __local_var_8_198
													__local_var_9_199 := ((v3_3).V1).V2
													_ = __local_var_9_199
													__local_var_10_200 := (v3_3).V2
													_ = __local_var_10_200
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
														__slab_ptr_47.V1 = __local_var_4_194
														__slab_ptr_47.V2 = __local_var_8_198
														__slab_ptr_47.V3 = __local_var_5_195
														return __slab_ptr_47
													}()
													__slab_ptr_49.V2 = __local_var_9_199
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
														__slab_ptr_48.V1 = __local_var_6_196
														__slab_ptr_48.V2 = __local_var_10_200
														__slab_ptr_48.V3 = __local_var_7_197
														return __slab_ptr_48
													}()
													return __slab_ptr_49
												}
											}
											{
												var __t_tag_201 *Constructor_Main_Branch = (v3_3).V3
												_ = __t_tag_201
												var __t_and_203 bool = false
												if __t_tag_201 != nil {
													var __t_tag_202 uint32 = ((v3_3).V3).V0
													_ = __t_tag_202
													__t_and_203 = (uint32(__t_tag_202) == 2247809753)
												}
												if __t_and_203 {
													__local_var_4_204 := v1_1
													_ = __local_var_4_204
													__local_var_5_205 := (v3_3).V1
													_ = __local_var_5_205
													__local_var_6_206 := ((v3_3).V3).V1
													_ = __local_var_6_206
													__local_var_7_207 := ((v3_3).V3).V3
													_ = __local_var_7_207
													__local_var_8_208 := v2_2
													_ = __local_var_8_208
													__local_var_9_209 := (v3_3).V2
													_ = __local_var_9_209
													__local_var_10_210 := ((v3_3).V3).V2
													_ = __local_var_10_210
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
														__slab_ptr_50.V1 = __local_var_4_204
														__slab_ptr_50.V2 = __local_var_8_208
														__slab_ptr_50.V3 = __local_var_5_205
														return __slab_ptr_50
													}()
													__slab_ptr_52.V2 = __local_var_9_209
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
														__slab_ptr_51.V1 = __local_var_6_206
														__slab_ptr_51.V2 = __local_var_10_210
														__slab_ptr_51.V3 = __local_var_7_207
														return __slab_ptr_51
													}()
													return __slab_ptr_52
												}
											}
											{
												__local_var_4_189 := v1_1
												_ = __local_var_4_189
												__local_var_5_190 := v3_3
												_ = __local_var_5_190
												__local_var_6_191 := v_0
												_ = __local_var_6_191
												__local_var_7_192 := v2_2
												_ = __local_var_7_192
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
												__slab_ptr_53.V0 = __local_var_6_191
												__slab_ptr_53.V1 = __local_var_4_189
												__slab_ptr_53.V2 = __local_var_7_192
												__slab_ptr_53.V3 = __local_var_5_190
												return __slab_ptr_53
											}
										}
									}
									{
										var __t_tag_212 *Constructor_Main_Branch = (v3_3).V3
										_ = __t_tag_212
										var __t_and_214 bool = false
										if __t_tag_212 != nil {
											var __t_tag_213 uint32 = ((v3_3).V3).V0
											_ = __t_tag_213
											__t_and_214 = (uint32(__t_tag_213) == 2247809753)
										}
										if __t_and_214 {
											__local_var_4_215 := v1_1
											_ = __local_var_4_215
											__local_var_5_216 := (v3_3).V1
											_ = __local_var_5_216
											__local_var_6_217 := ((v3_3).V3).V1
											_ = __local_var_6_217
											__local_var_7_218 := ((v3_3).V3).V3
											_ = __local_var_7_218
											__local_var_8_219 := v2_2
											_ = __local_var_8_219
											__local_var_9_220 := (v3_3).V2
											_ = __local_var_9_220
											__local_var_10_221 := ((v3_3).V3).V2
											_ = __local_var_10_221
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
												__slab_ptr_54.V1 = __local_var_4_215
												__slab_ptr_54.V2 = __local_var_8_219
												__slab_ptr_54.V3 = __local_var_5_216
												return __slab_ptr_54
											}()
											__slab_ptr_56.V2 = __local_var_9_220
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
												__slab_ptr_55.V1 = __local_var_6_217
												__slab_ptr_55.V2 = __local_var_10_221
												__slab_ptr_55.V3 = __local_var_7_218
												return __slab_ptr_55
											}()
											return __slab_ptr_56
										}
									}
									{
										__local_var_4_184 := v1_1
										_ = __local_var_4_184
										__local_var_5_185 := v3_3
										_ = __local_var_5_185
										__local_var_6_186 := v_0
										_ = __local_var_6_186
										__local_var_7_187 := v2_2
										_ = __local_var_7_187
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
										__slab_ptr_57.V0 = __local_var_6_186
										__slab_ptr_57.V1 = __local_var_4_184
										__slab_ptr_57.V2 = __local_var_7_187
										__slab_ptr_57.V3 = __local_var_5_185
										return __slab_ptr_57
									}
								}
							}
							{
								__local_var_4_13 := v1_1
								_ = __local_var_4_13
								__local_var_5_14 := v3_3
								_ = __local_var_5_14
								__local_var_6_15 := v_0
								_ = __local_var_6_15
								__local_var_7_16 := v2_2
								_ = __local_var_7_16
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
								__slab_ptr_58.V0 = __local_var_6_15
								__slab_ptr_58.V1 = __local_var_4_13
								__slab_ptr_58.V2 = __local_var_7_16
								__slab_ptr_58.V3 = __local_var_5_14
								return __slab_ptr_58
							}
						}
					}
					{
						var __t_and_225 bool = false
						if v3_3 != nil {
							var __t_tag_224 uint32 = (v3_3).V0
							_ = __t_tag_224
							__t_and_225 = (uint32(__t_tag_224) == 2247809753)
						}
						if __t_and_225 {
							{
								var __t_tag_230 *Constructor_Main_Branch = (v3_3).V1
								_ = __t_tag_230
								if __t_tag_230 != nil {
									{
										var __t_tag_235 uint32 = ((v3_3).V1).V0
										_ = __t_tag_235
										if uint32(__t_tag_235) == 2247809753 {
											__local_var_4_236 := v1_1
											_ = __local_var_4_236
											__local_var_5_237 := ((v3_3).V1).V1
											_ = __local_var_5_237
											__local_var_6_238 := ((v3_3).V1).V3
											_ = __local_var_6_238
											__local_var_7_239 := (v3_3).V3
											_ = __local_var_7_239
											__local_var_8_240 := v2_2
											_ = __local_var_8_240
											__local_var_9_241 := ((v3_3).V1).V2
											_ = __local_var_9_241
											__local_var_10_242 := (v3_3).V2
											_ = __local_var_10_242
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
												__slab_ptr_59.V1 = __local_var_4_236
												__slab_ptr_59.V2 = __local_var_8_240
												__slab_ptr_59.V3 = __local_var_5_237
												return __slab_ptr_59
											}()
											__slab_ptr_61.V2 = __local_var_9_241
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
												__slab_ptr_60.V1 = __local_var_6_238
												__slab_ptr_60.V2 = __local_var_10_242
												__slab_ptr_60.V3 = __local_var_7_239
												return __slab_ptr_60
											}()
											return __slab_ptr_61
										}
									}
									{
										var __t_tag_243 *Constructor_Main_Branch = (v3_3).V3
										_ = __t_tag_243
										var __t_and_245 bool = false
										if __t_tag_243 != nil {
											var __t_tag_244 uint32 = ((v3_3).V3).V0
											_ = __t_tag_244
											__t_and_245 = (uint32(__t_tag_244) == 2247809753)
										}
										if __t_and_245 {
											__local_var_4_246 := v1_1
											_ = __local_var_4_246
											__local_var_5_247 := (v3_3).V1
											_ = __local_var_5_247
											__local_var_6_248 := ((v3_3).V3).V1
											_ = __local_var_6_248
											__local_var_7_249 := ((v3_3).V3).V3
											_ = __local_var_7_249
											__local_var_8_250 := v2_2
											_ = __local_var_8_250
											__local_var_9_251 := (v3_3).V2
											_ = __local_var_9_251
											__local_var_10_252 := ((v3_3).V3).V2
											_ = __local_var_10_252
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
												__slab_ptr_62.V1 = __local_var_4_246
												__slab_ptr_62.V2 = __local_var_8_250
												__slab_ptr_62.V3 = __local_var_5_247
												return __slab_ptr_62
											}()
											__slab_ptr_64.V2 = __local_var_9_251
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
												__slab_ptr_63.V1 = __local_var_6_248
												__slab_ptr_63.V2 = __local_var_10_252
												__slab_ptr_63.V3 = __local_var_7_249
												return __slab_ptr_63
											}()
											return __slab_ptr_64
										}
									}
									{
										__local_var_4_231 := v1_1
										_ = __local_var_4_231
										__local_var_5_232 := v3_3
										_ = __local_var_5_232
										__local_var_6_233 := v_0
										_ = __local_var_6_233
										__local_var_7_234 := v2_2
										_ = __local_var_7_234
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
										__slab_ptr_65.V0 = __local_var_6_233
										__slab_ptr_65.V1 = __local_var_4_231
										__slab_ptr_65.V2 = __local_var_7_234
										__slab_ptr_65.V3 = __local_var_5_232
										return __slab_ptr_65
									}
								}
							}
							{
								var __t_tag_254 *Constructor_Main_Branch = (v3_3).V3
								_ = __t_tag_254
								var __t_and_256 bool = false
								if __t_tag_254 != nil {
									var __t_tag_255 uint32 = ((v3_3).V3).V0
									_ = __t_tag_255
									__t_and_256 = (uint32(__t_tag_255) == 2247809753)
								}
								if __t_and_256 {
									__local_var_4_257 := v1_1
									_ = __local_var_4_257
									__local_var_5_258 := (v3_3).V1
									_ = __local_var_5_258
									__local_var_6_259 := ((v3_3).V3).V1
									_ = __local_var_6_259
									__local_var_7_260 := ((v3_3).V3).V3
									_ = __local_var_7_260
									__local_var_8_261 := v2_2
									_ = __local_var_8_261
									__local_var_9_262 := (v3_3).V2
									_ = __local_var_9_262
									__local_var_10_263 := ((v3_3).V3).V2
									_ = __local_var_10_263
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
										__slab_ptr_66.V1 = __local_var_4_257
										__slab_ptr_66.V2 = __local_var_8_261
										__slab_ptr_66.V3 = __local_var_5_258
										return __slab_ptr_66
									}()
									__slab_ptr_68.V2 = __local_var_9_262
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
										__slab_ptr_67.V1 = __local_var_6_259
										__slab_ptr_67.V2 = __local_var_10_263
										__slab_ptr_67.V3 = __local_var_7_260
										return __slab_ptr_67
									}()
									return __slab_ptr_68
								}
							}
							{
								__local_var_4_226 := v1_1
								_ = __local_var_4_226
								__local_var_5_227 := v3_3
								_ = __local_var_5_227
								__local_var_6_228 := v_0
								_ = __local_var_6_228
								__local_var_7_229 := v2_2
								_ = __local_var_7_229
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
								__slab_ptr_69.V0 = __local_var_6_228
								__slab_ptr_69.V1 = __local_var_4_226
								__slab_ptr_69.V2 = __local_var_7_229
								__slab_ptr_69.V3 = __local_var_5_227
								return __slab_ptr_69
							}
						}
					}
					{
						__local_var_4_8 := v1_1
						_ = __local_var_4_8
						__local_var_5_9 := v3_3
						_ = __local_var_5_9
						__local_var_6_10 := v_0
						_ = __local_var_6_10
						__local_var_7_11 := v2_2
						_ = __local_var_7_11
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
						__slab_ptr_70.V0 = __local_var_6_10
						__slab_ptr_70.V1 = __local_var_4_8
						__slab_ptr_70.V2 = __local_var_7_11
						__slab_ptr_70.V3 = __local_var_5_9
						return __slab_ptr_70
					}
				}
			}
			{
				var __t_and_267 bool = false
				if v3_3 != nil {
					var __t_tag_266 uint32 = (v3_3).V0
					_ = __t_tag_266
					__t_and_267 = (uint32(__t_tag_266) == 2247809753)
				}
				if __t_and_267 {
					{
						var __t_tag_272 *Constructor_Main_Branch = (v3_3).V1
						_ = __t_tag_272
						if __t_tag_272 != nil {
							{
								var __t_tag_277 uint32 = ((v3_3).V1).V0
								_ = __t_tag_277
								if uint32(__t_tag_277) == 2247809753 {
									__local_var_4_278 := v1_1
									_ = __local_var_4_278
									__local_var_5_279 := ((v3_3).V1).V1
									_ = __local_var_5_279
									__local_var_6_280 := ((v3_3).V1).V3
									_ = __local_var_6_280
									__local_var_7_281 := (v3_3).V3
									_ = __local_var_7_281
									__local_var_8_282 := v2_2
									_ = __local_var_8_282
									__local_var_9_283 := ((v3_3).V1).V2
									_ = __local_var_9_283
									__local_var_10_284 := (v3_3).V2
									_ = __local_var_10_284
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
										__slab_ptr_71.V1 = __local_var_4_278
										__slab_ptr_71.V2 = __local_var_8_282
										__slab_ptr_71.V3 = __local_var_5_279
										return __slab_ptr_71
									}()
									__slab_ptr_73.V2 = __local_var_9_283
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
										__slab_ptr_72.V1 = __local_var_6_280
										__slab_ptr_72.V2 = __local_var_10_284
										__slab_ptr_72.V3 = __local_var_7_281
										return __slab_ptr_72
									}()
									return __slab_ptr_73
								}
							}
							{
								var __t_tag_285 *Constructor_Main_Branch = (v3_3).V3
								_ = __t_tag_285
								var __t_and_287 bool = false
								if __t_tag_285 != nil {
									var __t_tag_286 uint32 = ((v3_3).V3).V0
									_ = __t_tag_286
									__t_and_287 = (uint32(__t_tag_286) == 2247809753)
								}
								if __t_and_287 {
									__local_var_4_288 := v1_1
									_ = __local_var_4_288
									__local_var_5_289 := (v3_3).V1
									_ = __local_var_5_289
									__local_var_6_290 := ((v3_3).V3).V1
									_ = __local_var_6_290
									__local_var_7_291 := ((v3_3).V3).V3
									_ = __local_var_7_291
									__local_var_8_292 := v2_2
									_ = __local_var_8_292
									__local_var_9_293 := (v3_3).V2
									_ = __local_var_9_293
									__local_var_10_294 := ((v3_3).V3).V2
									_ = __local_var_10_294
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
										__slab_ptr_74.V1 = __local_var_4_288
										__slab_ptr_74.V2 = __local_var_8_292
										__slab_ptr_74.V3 = __local_var_5_289
										return __slab_ptr_74
									}()
									__slab_ptr_76.V2 = __local_var_9_293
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
										__slab_ptr_75.V1 = __local_var_6_290
										__slab_ptr_75.V2 = __local_var_10_294
										__slab_ptr_75.V3 = __local_var_7_291
										return __slab_ptr_75
									}()
									return __slab_ptr_76
								}
							}
							{
								__local_var_4_273 := v1_1
								_ = __local_var_4_273
								__local_var_5_274 := v3_3
								_ = __local_var_5_274
								__local_var_6_275 := v_0
								_ = __local_var_6_275
								__local_var_7_276 := v2_2
								_ = __local_var_7_276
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
								__slab_ptr_77.V0 = __local_var_6_275
								__slab_ptr_77.V1 = __local_var_4_273
								__slab_ptr_77.V2 = __local_var_7_276
								__slab_ptr_77.V3 = __local_var_5_274
								return __slab_ptr_77
							}
						}
					}
					{
						var __t_tag_296 *Constructor_Main_Branch = (v3_3).V3
						_ = __t_tag_296
						var __t_and_298 bool = false
						if __t_tag_296 != nil {
							var __t_tag_297 uint32 = ((v3_3).V3).V0
							_ = __t_tag_297
							__t_and_298 = (uint32(__t_tag_297) == 2247809753)
						}
						if __t_and_298 {
							__local_var_4_299 := v1_1
							_ = __local_var_4_299
							__local_var_5_300 := (v3_3).V1
							_ = __local_var_5_300
							__local_var_6_301 := ((v3_3).V3).V1
							_ = __local_var_6_301
							__local_var_7_302 := ((v3_3).V3).V3
							_ = __local_var_7_302
							__local_var_8_303 := v2_2
							_ = __local_var_8_303
							__local_var_9_304 := (v3_3).V2
							_ = __local_var_9_304
							__local_var_10_305 := ((v3_3).V3).V2
							_ = __local_var_10_305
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
								__slab_ptr_78.V1 = __local_var_4_299
								__slab_ptr_78.V2 = __local_var_8_303
								__slab_ptr_78.V3 = __local_var_5_300
								return __slab_ptr_78
							}()
							__slab_ptr_80.V2 = __local_var_9_304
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
								__slab_ptr_79.V1 = __local_var_6_301
								__slab_ptr_79.V2 = __local_var_10_305
								__slab_ptr_79.V3 = __local_var_7_302
								return __slab_ptr_79
							}()
							return __slab_ptr_80
						}
					}
					{
						__local_var_4_268 := v1_1
						_ = __local_var_4_268
						__local_var_5_269 := v3_3
						_ = __local_var_5_269
						__local_var_6_270 := v_0
						_ = __local_var_6_270
						__local_var_7_271 := v2_2
						_ = __local_var_7_271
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
						__slab_ptr_81.V0 = __local_var_6_270
						__slab_ptr_81.V1 = __local_var_4_268
						__slab_ptr_81.V2 = __local_var_7_271
						__slab_ptr_81.V3 = __local_var_5_269
						return __slab_ptr_81
					}
				}
			}
			{
				__local_var_4_4 := v1_1
				_ = __local_var_4_4
				__local_var_5_5 := v3_3
				_ = __local_var_5_5
				__local_var_6_6 := v_0
				_ = __local_var_6_6
				__local_var_7_7 := v2_2
				_ = __local_var_7_7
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
				__slab_ptr_82.V0 = __local_var_6_6
				__slab_ptr_82.V1 = __local_var_4_4
				__slab_ptr_82.V2 = __local_var_7_7
				__slab_ptr_82.V3 = __local_var_5_5
				return __slab_ptr_82
			}
		}
	}
	{
		__local_var_4_0 := v1_1
		_ = __local_var_4_0
		__local_var_5_1 := v3_3
		_ = __local_var_5_1
		__local_var_6_2 := v_0
		_ = __local_var_6_2
		__local_var_7_3 := v2_2
		_ = __local_var_7_3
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
		__slab_ptr_83.V0 = __local_var_6_2
		__slab_ptr_83.V1 = __local_var_4_0
		__slab_ptr_83.V2 = __local_var_7_3
		__slab_ptr_83.V3 = __local_var_5_1
		return __slab_ptr_83
	}
}

func Call_Main_rebalance(v_0 uint32, v1_1 *Constructor_Main_Branch, v2_2 int64, v3_3 *Constructor_Main_Branch) *Constructor_Main_Branch {
	__rslab := struct {
		S0 []Constructor_Main_Branch
		I0 int
		C0 int
	}{C0: 1}
	return Call_Main_rebalance___gopurs_rslab(v_0, v1_1, v2_2, v3_3, &__rslab)
}

func Call_Main_leftChild(v_0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	if v_0 == nil {
		return (*Constructor_Main_Branch)(nil)
	} else {
		return (v_0).V1
	}
}

func Call_Main_isRed(v_0 *Constructor_Main_Branch) bool {
	var __t_and_1 bool = false
	if v_0 != nil {
		var __t_tag_0 uint32 = (v_0).V0
		_ = __t_tag_0
		__t_and_1 = (uint32(__t_tag_0) == 2247809753)
	}
	return __t_and_1
}

func Call_Main_descend___gopurs_rslab(v_0 int64, v1_1 *Constructor_Main_Branch, __rslab *struct {
	S0 []Constructor_Main_Branch
	I0 int
	C0 int
}) *Constructor_Main_Branch {
	if v1_1 == nil {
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
		__slab_ptr_1.V2 = v_0
		__slab_ptr_1.V3 = (*Constructor_Main_Branch)(nil)
		return __slab_ptr_1
	} else {
		{
			if (v_0) < ((v1_1).V2) {
				return Call_Main_rebalance___gopurs_rslab((v1_1).V0, Call_Main_descend___gopurs_rslab(v_0, (v1_1).V1, __rslab), (v1_1).V2, (v1_1).V3, __rslab)
			}
		}
		{
			if (v_0) > ((v1_1).V2) {
				return Call_Main_rebalance___gopurs_rslab((v1_1).V0, (v1_1).V1, (v1_1).V2, Call_Main_descend___gopurs_rslab(v_0, (v1_1).V3, __rslab), __rslab)
			}
		}
		{
			return v1_1
		}
	}
}

func Call_Main_descend(v_0 int64, v1_1 *Constructor_Main_Branch) *Constructor_Main_Branch {
	__rslab := struct {
		S0 []Constructor_Main_Branch
		I0 int
		C0 int
	}{C0: 1}
	return Call_Main_descend___gopurs_rslab(v_0, v1_1, &__rslab)
}

func Call_Main_blacken___gopurs_rslab(v_0 *Constructor_Main_Branch, __rslab *struct {
	S0 []Constructor_Main_Branch
	I0 int
	C0 int
}) *Constructor_Main_Branch {
	if v_0 == nil {
		return (*Constructor_Main_Branch)(nil)
	} else {
		var __reuse_0 *Constructor_Main_Branch
		if ((v_0) != (nil)) && (((v_0).V0) == (uint32(1685833310))) {
			__reuse_0 = v_0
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
			__slab_ptr_0.V1 = (v_0).V1
			__slab_ptr_0.V2 = (v_0).V2
			__slab_ptr_0.V3 = (v_0).V3
			__reuse_0 = __slab_ptr_0
		}
		return __reuse_0
	}
}

func Call_Main_blacken(v_0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	__rslab := struct {
		S0 []Constructor_Main_Branch
		I0 int
		C0 int
	}{C0: 1}
	return Call_Main_blacken___gopurs_rslab(v_0, &__rslab)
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

func Call_Main_build(v_0_loop int64, v1_1_loop int64, v2_2_loop *Constructor_Main_Branch) *Constructor_Main_Branch {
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
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		var v2_2 *Constructor_Main_Branch = v2_2_loop
		_ = v2_2
		{
			if (v_0) == (int64(0)) {
				return v2_2
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = v1_1
			v2_2_loop = Call_Main_put___gopurs_rslab(gopurs_runtime.IntMul(v_0, v1_1), v2_2, &__rslab_h_0)
			continue build
		}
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

func Call_Main_mixed(v_0_loop int64, v1_1_loop *Constructor_Main_Branch) *Constructor_Main_Branch {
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
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 *Constructor_Main_Branch = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = Call_Main_put___gopurs_rslab(gopurs_runtime.IntModPos64(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (47)))) <= ((uint64(2)) << (47)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(v_0, int64(37)), int64(127)), v1_1, &__rslab_h_0)
			continue mixed
		}
	}
}

func Call_Main_audit(v_0 int64, v1_1 int64, v2_2 *Constructor_Main_Branch) GRec_Main_3152293495 {
	if v2_2 == nil {
		return GRec_Main_3152293495{int64(1), int64(0), true}
	} else {
		r_3_0 := Call_Main_audit((v2_2).V2, v1_1, (v2_2).V3)
		_ = r_3_0
		l_4_1 := Call_Main_audit(v_0, (v2_2).V2, (v2_2).V1)
		_ = l_4_1
		var __t4 int64
		{
			var __t_tag_2 uint32 = (v2_2).V0
			_ = __t_tag_2
			if uint32(__t_tag_2) == 1685833310 {
				__t4 = gopurs_runtime.IntAdd(l_4_1.P_blackHeight, int64(1))
				goto end_branch_4
			}
		}
		{
			var __t_tag_3 uint32 = (v2_2).V0
			_ = __t_tag_3
			if uint32(__t_tag_3) == 2247809753 {
				__t4 = gopurs_runtime.IntAdd(l_4_1.P_blackHeight, int64(0))
				goto end_branch_4
			}
		}
		{
			__t4 = gopurs_runtime.Fail[int64]("Failed pattern match")
		}
	end_branch_4:
		var __t_and_19 bool = false
		if l_4_1.P_valid {
			var __t_and_18 bool = false
			if r_3_0.P_valid {
				var __t_and_17 bool = false
				if (v_0) < ((v2_2).V2) {
					var __t_and_16 bool = false
					if ((v2_2).V2) < (v1_1) {
						var __t_and_15 bool = false
						if (l_4_1.P_blackHeight) == (r_3_0.P_blackHeight) {
							var __t_and_6 bool = false
							if v2_2 != nil {
								var __t_tag_5 uint32 = (v2_2).V0
								_ = __t_tag_5
								__t_and_6 = (uint32(__t_tag_5) == 2247809753)
							}
							var __t_or_14 bool = true
							if !((__t_and_6) != (true)) {
								var __t_tag_7 *Constructor_Main_Branch = (v2_2).V1
								_ = __t_tag_7
								var __t_and_9 bool = false
								if __t_tag_7 != nil {
									var __t_tag_8 uint32 = ((v2_2).V1).V0
									_ = __t_tag_8
									__t_and_9 = (uint32(__t_tag_8) == 2247809753)
								}
								var __t_and_13 bool = false
								if (__t_and_9) != (true) {
									var __t_tag_10 *Constructor_Main_Branch = (v2_2).V3
									_ = __t_tag_10
									var __t_and_12 bool = false
									if __t_tag_10 != nil {
										var __t_tag_11 uint32 = ((v2_2).V3).V0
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
		return GRec_Main_3152293495{__t4, int64(((int32(l_4_1.P_size)) + (int32(r_3_0.P_size))) + (int32(1))), __t_and_19}
	}
}

//go:noinline
func Call_Main_check(expectedSize_0 int64, tree_1 *Constructor_Main_Branch) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		result_2_0 := Call_Main_audit(int64(-1000000), int64(1000000), tree_1)
		_ = result_2_0
		var __t2 string
		{
			if result_2_0.P_valid {
				__t2 = "Expected: true\x0aActual:   true"
				goto end_branch_2
			}
		}
		{
			__t2 = "Expected: true\x0aActual:   false"
		}
	end_branch_2:
		message_3_1 := __t2
		__local_var_4_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_1))
		_ = __local_var_4_3
		var __t5 gopurs_runtime.Value
		if (result_2_0.P_valid) != (true) {
			__t5 = __local_var_4_3
		} else {
			__t5 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_5_4 := __t5
		_dollar___unused_6_7 := gopurs_runtime.Apply(__local_var_5_4, gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_6_6 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_3_1), gopurs_runtime.Bool(result_2_0.P_valid), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		var __t_and_10 bool = false
		if tree_1 != nil {
			var __t_tag_9 uint32 = (tree_1).V0
			_ = __t_tag_9
			__t_and_10 = (uint32(__t_tag_9) == 2247809753)
		}
		__local_var_7_8 := __t_and_10
		result_8_11 := (__local_var_7_8) != (true)
		_ = result_8_11
		var __t13 string
		{
			if __local_var_7_8 {
				__t13 = "Expected: false\x0aActual:   true"
				goto end_branch_13
			}
		}
		{
			__t13 = "Expected: false\x0aActual:   false"
		}
	end_branch_13:
		message_9_12 := __t13
		__local_var_10_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_12))
		_ = __local_var_10_14
		var __t17 gopurs_runtime.Value
		if (result_8_11) != (true) {
			__t17 = gopurs_runtime.Apply(__local_var_10_14, gopurs_runtime.Value{})
		} else {
			__t17 = Get_Data_Unit_unit()
		}
		_dollar___unused_11_16 := __t17
		_ = _dollar___unused_11_16
		_dollar___unused_11_15 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_9_12), gopurs_runtime.Bool(result_8_11), gopurs_runtime.Value{})
		_ = _dollar___unused_11_15
		result_12_18 := (result_2_0.P_size) == (expectedSize_0)
		_ = result_12_18
		message_13_19 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(expectedSize_0), "\x0aActual:   ", Data_Show_ShowIntImpl(result_2_0.P_size))
		__local_var_14_20 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_19))
		_ = __local_var_14_20
		var __t22 gopurs_runtime.Value
		if (result_12_18) != (true) {
			__t22 = gopurs_runtime.Apply(__local_var_14_20, gopurs_runtime.Value{})
		} else {
			__t22 = Get_Data_Unit_unit()
		}
		_dollar___unused_15_21 := __t22
		_ = _dollar___unused_15_21
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_13_19), gopurs_runtime.Bool(result_12_18), gopurs_runtime.Value{})
	})
}

func Exec_Main_snapshots___gopurs_rslab(v_0 int64, v1_1 *Constructor_Main_Branch, __rslab *struct {
	S0 []Constructor_Main_Branch
	I0 int
	C0 int
}) gopurs_runtime.Value {
	{
		if (v_0) == (int64(0)) {
			return gopurs_runtime.Apply(Call_Main_check(int64(32), v1_1), gopurs_runtime.Value{})
		}
	}
	{
		oldRef_3_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(v1_1)})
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
		nextRef_7_6 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put___gopurs_rslab(v_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1), __rslab))})
		refRd_st_8 := gopurs_runtime.AsEffectRef(nextRef_7_6)
		refRd_st_8.Mu.Lock()
		refRd_val_8 := refRd_st_8.Val
		refRd_st_8.Mu.Unlock()
		next_8_7 := refRd_val_8
		_dollar___unused_9_9 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.IntSub(int64(33), v_0), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](next_8_7)), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := Exec_Main_snapshots___gopurs_rslab(gopurs_runtime.IntSub(v_0, int64(1)), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](next_8_7), __rslab)
		_ = _dollar___unused_10_10
		__local_var_11_11 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1))
		result_12_12 := (__local_var_11_11) == (expected_6_4.StrVal())
		_ = result_12_12
		message_13_13 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_6_4.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_11_11))
		__local_var_14_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_13))
		_ = __local_var_14_14
		var __t16 gopurs_runtime.Value
		if (result_12_12) != (true) {
			__t16 = gopurs_runtime.Apply(__local_var_14_14, gopurs_runtime.Value{})
		} else {
			__t16 = Get_Data_Unit_unit()
		}
		_dollar___unused_15_15 := __t16
		_ = _dollar___unused_15_15
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_13_13), gopurs_runtime.Bool(result_12_12), gopurs_runtime.Value{})
	}
}

func Exec_Main_snapshots(v_0 int64, v1_1 *Constructor_Main_Branch) gopurs_runtime.Value {
	__rslab := struct {
		S0 []Constructor_Main_Branch
		I0 int
		C0 int
	}{C0: 1}
	return Exec_Main_snapshots___gopurs_rslab(v_0, v1_1, &__rslab)
}

func Call_Main_snapshots(v_0 int64, v1_1 *Constructor_Main_Branch) gopurs_runtime.Value {
	{
		if (v_0) == (int64(0)) {
			return Call_Main_check(int64(32), v1_1)
		}
	}
	{
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			oldRef_3_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(v1_1)})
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
			nextRef_7_6 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(v_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1)))})
			refRd_st_8 := gopurs_runtime.AsEffectRef(nextRef_7_6)
			refRd_st_8.Mu.Lock()
			refRd_val_8 := refRd_st_8.Val
			refRd_st_8.Mu.Unlock()
			next_8_7 := refRd_val_8
			_dollar___unused_9_9 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.IntSub(int64(33), v_0), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](next_8_7)), gopurs_runtime.Value{})
			_ = _dollar___unused_9_9
			_dollar___unused_10_10 := Exec_Main_snapshots(gopurs_runtime.IntSub(v_0, int64(1)), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](next_8_7))
			_ = _dollar___unused_10_10
			__local_var_11_11 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1))
			result_12_12 := (__local_var_11_11) == (expected_6_4.StrVal())
			_ = result_12_12
			message_13_13 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_6_4.StrVal()), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_11_11))
			__local_var_14_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_13))
			_ = __local_var_14_14
			var __t16 gopurs_runtime.Value
			if (result_12_12) != (true) {
				__t16 = gopurs_runtime.Apply(__local_var_14_14, gopurs_runtime.Value{})
			} else {
				__t16 = Get_Data_Unit_unit()
			}
			_dollar___unused_15_15 := __t16
			_ = _dollar___unused_15_15
			return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_13_13), gopurs_runtime.Bool(result_12_12), gopurs_runtime.Value{})
		})
	}
}

func Call_Main_three(a_0 int64, b_1 int64, c_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		input_3_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_1914836579(GRec_Main_1914836579{a_0, b_1, c_2}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_3_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		values_4_1 := refRd_val_2
		output_5_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(gopurs_runtime.RecordGet(values_4_1, "c").IntVal, Call_Main_put(gopurs_runtime.RecordGet(values_4_1, "b").IntVal, Call_Main___gopurs_owned_put_0(gopurs_runtime.RecordGet(values_4_1, "a").IntVal, (*Constructor_Main_Branch)(nil)))))})
		refRd_st_5 := gopurs_runtime.AsEffectRef(output_5_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		tree_6_4 := refRd_val_5
		_dollar___unused_7_6 := gopurs_runtime.Apply(Call_Main_check(int64(3), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_6_4)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_6
		__local_var_8_7 := Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_6_4))
		result_9_8 := (__local_var_8_7) == ("B2(B1(E)(E))(B3(E)(E))")
		_ = result_9_8
		message_10_9 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("B2(B1(E)(E))(B3(E)(E))"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_8_7))
		__local_var_11_10 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_9))
		_ = __local_var_11_10
		var __t12 gopurs_runtime.Value
		if (result_9_8) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_11_10, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_dollar___unused_12_11 := __t12
		_ = _dollar___unused_12_11
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_10_9), gopurs_runtime.Bool(result_9_8), gopurs_runtime.Value{})
	})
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
