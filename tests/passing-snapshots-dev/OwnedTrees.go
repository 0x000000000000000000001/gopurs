package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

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
		return Call_Main_audit(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](_dollar_clause2_2_box))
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
		ascRef_7_8 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_build(count_6_6.IntVal, int64(-1), (*Constructor_Main_Branch)(nil)))})
		descRef_8_9 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_build(count_6_6.IntVal, int64(1), (*Constructor_Main_Branch)(nil)))})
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
		_unused84_21_27 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](duplicate_19_24))), expected_17_21), gopurs_runtime.Value{})
		_ = _unused84_21_27
		_unused89_22_28 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](shuffled_12_15))), expected_17_21), gopurs_runtime.Value{})
		_ = _unused89_22_28
		_unused93_23_29 := Exec_Main_snapshots(int64(32), (*Constructor_Main_Branch)(nil))
		_ = _unused93_23_29
		rootRef_24_30 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer((&Constructor_Main_Branch{1, uint32(1685833310), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(10), (*Constructor_Main_Branch)(nil)}), int64(50), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(90), (*Constructor_Main_Branch)(nil)})}))})
		refRd_st_32 := gopurs_runtime.AsEffectRef(rootRef_24_30)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		root_25_31 := refRd_val_32
		_ = root_25_31
		var __t34 *Constructor_Main_Branch
		{
			if root_25_31.Type == 9 && root_25_31.IntVal == 2447690122 && root_25_31.UnsafePtr == nil {
				__t34 = (*Constructor_Main_Branch)(nil)
				goto end_branch_34
			}
		}
		{
			if root_25_31.Type == 9 && root_25_31.IntVal == 2447690122 && root_25_31.UnsafePtr != nil {
				__t34 = (*Constructor_Main_Branch)(root_25_31.UnsafePtr).V1
				goto end_branch_34
			}
		}
		{
			__t34 = gopurs_runtime.Fail[*Constructor_Main_Branch]("Failed pattern match")
		}
	end_branch_34:
		childRef_26_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(__t34)})
		refRd_st_36 := gopurs_runtime.AsEffectRef(childRef_26_33)
		refRd_st_36.Mu.Lock()
		refRd_val_36 := refRd_st_36.Val
		refRd_st_36.Mu.Unlock()
		child_27_35 := refRd_val_36
		rootTextRef_28_37 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_25_31))))
		childTextRef_29_38 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_27_35))))
		refRd_st_40 := gopurs_runtime.AsEffectRef(rootTextRef_28_37)
		refRd_st_40.Mu.Lock()
		refRd_val_40 := refRd_st_40.Val
		refRd_st_40.Mu.Unlock()
		rootText_30_39 := refRd_val_40
		refRd_st_42 := gopurs_runtime.AsEffectRef(childTextRef_29_38)
		refRd_st_42.Mu.Lock()
		refRd_val_42 := refRd_st_42.Val
		refRd_st_42.Mu.Unlock()
		childText_31_41 := refRd_val_42
		updatedRef_32_43 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(int64(5), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_25_31)))})
		refRd_st_45 := gopurs_runtime.AsEffectRef(updatedRef_32_43)
		refRd_st_45.Mu.Lock()
		refRd_val_45 := refRd_st_45.Val
		refRd_st_45.Mu.Unlock()
		updated_33_44 := refRd_val_45
		_unused137_34_46 := gopurs_runtime.Apply(Call_Main_check(int64(4), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](updated_33_44)), gopurs_runtime.Value{})
		_ = _unused137_34_46
		_unused142_35_47 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_25_31))), rootText_30_39), gopurs_runtime.Value{})
		_ = _unused142_35_47
		_unused147_36_48 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_27_35))), childText_31_41), gopurs_runtime.Value{})
		_ = _unused147_36_48
		graftedRef_37_49 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_graftAndPut(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_27_35)))})
		refRd_st_51 := gopurs_runtime.AsEffectRef(graftedRef_37_49)
		refRd_st_51.Mu.Lock()
		refRd_val_51 := refRd_st_51.Val
		refRd_st_51.Mu.Unlock()
		grafted_38_50 := refRd_val_51
		_unused159_39_52 := gopurs_runtime.Apply(Call_Main_check(int64(4), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](grafted_38_50)), gopurs_runtime.Value{})
		_ = _unused159_39_52
		_unused164_40_53 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_27_35))), childText_31_41), gopurs_runtime.Value{})
		_ = _unused164_40_53
		_unused169_41_54 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_25_31))), rootText_30_39), gopurs_runtime.Value{})
		_ = _unused169_41_54
		__ffi_effect_arg_56 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_56)
	})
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

func Call_Main_rebalance(_dollar_clause0_0 uint32, _dollar_clause1_1 *Constructor_Main_Branch, _dollar_clause2_2 int64, _dollar_clause3_3 *Constructor_Main_Branch) *Constructor_Main_Branch {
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
											return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause1_1).V1).V1, ((_dollar_clause1_1).V1).V2, ((_dollar_clause1_1).V1).V3}), (_dollar_clause1_1).V2, (&Constructor_Main_Branch{1, uint32(1685833310), (_dollar_clause1_1).V3, _dollar_clause2_2, _dollar_clause3_3})})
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
													return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), (_dollar_clause1_1).V1, (_dollar_clause1_1).V2, ((_dollar_clause1_1).V3).V1}), ((_dollar_clause1_1).V3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause1_1).V3).V3, _dollar_clause2_2, _dollar_clause3_3})})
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
																	return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, ((_dollar_clause3_3).V1).V1}), ((_dollar_clause3_3).V1).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V1).V3, (_dollar_clause3_3).V2, (_dollar_clause3_3).V3})})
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
																	return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
																}
															}
															{
																return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
															return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
														}
													}
													{
														return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
													}
												}
											}
											{
												return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
															return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, ((_dollar_clause3_3).V1).V1}), ((_dollar_clause3_3).V1).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V1).V3, (_dollar_clause3_3).V2, (_dollar_clause3_3).V3})})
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
															return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
														}
													}
													{
														return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
													return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
												}
											}
											{
												return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
											}
										}
									}
									{
										return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
											return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), (_dollar_clause1_1).V1, (_dollar_clause1_1).V2, ((_dollar_clause1_1).V3).V1}), ((_dollar_clause1_1).V3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause1_1).V3).V3, _dollar_clause2_2, _dollar_clause3_3})})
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
															return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, ((_dollar_clause3_3).V1).V1}), ((_dollar_clause3_3).V1).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V1).V3, (_dollar_clause3_3).V2, (_dollar_clause3_3).V3})})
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
															return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
														}
													}
													{
														return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
													return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
												}
											}
											{
												return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
											}
										}
									}
									{
										return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
													return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, ((_dollar_clause3_3).V1).V1}), ((_dollar_clause3_3).V1).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V1).V3, (_dollar_clause3_3).V2, (_dollar_clause3_3).V3})})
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
													return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
												}
											}
											{
												return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
											return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
										}
									}
									{
										return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
									}
								}
							}
							{
								return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
											return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, ((_dollar_clause3_3).V1).V1}), ((_dollar_clause3_3).V1).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V1).V3, (_dollar_clause3_3).V2, (_dollar_clause3_3).V3})})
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
											return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
										}
									}
									{
										return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
									return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
								}
							}
							{
								return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
							}
						}
					}
					{
						return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
									return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, ((_dollar_clause3_3).V1).V1}), ((_dollar_clause3_3).V1).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V1).V3, (_dollar_clause3_3).V2, (_dollar_clause3_3).V3})})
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
									return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
								}
							}
							{
								return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
							return (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_Branch{1, uint32(1685833310), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
						}
					}
					{
						return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
					}
				}
			}
			{
				return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
			}
		}
	}
	{
		return (&Constructor_Main_Branch{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
	}
}

func Call_Main_blacken(_dollar_clause0_0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	if _dollar_clause0_0 == nil {
		return (*Constructor_Main_Branch)(nil)
	} else {
		var __reuse_0 *Constructor_Main_Branch
		if ((_dollar_clause0_0) != (nil)) && (((_dollar_clause0_0).V0) == (uint32(1685833310))) {
			__reuse_0 = _dollar_clause0_0
		} else {
			__reuse_0 = (&Constructor_Main_Branch{1, uint32(1685833310), (_dollar_clause0_0).V1, (_dollar_clause0_0).V2, (_dollar_clause0_0).V3})
		}
		return __reuse_0
	}
}

func Call_Main_descend(_dollar_clause0_0 int64, _dollar_clause1_1 *Constructor_Main_Branch) *Constructor_Main_Branch {
	if _dollar_clause1_1 == nil {
		return (&Constructor_Main_Branch{1, uint32(2247809753), (*Constructor_Main_Branch)(nil), _dollar_clause0_0, (*Constructor_Main_Branch)(nil)})
	} else {
		{
			if (_dollar_clause0_0) < ((_dollar_clause1_1).V2) {
				return Call_Main_rebalance((_dollar_clause1_1).V0, Call_Main_descend(_dollar_clause0_0, (_dollar_clause1_1).V1), (_dollar_clause1_1).V2, (_dollar_clause1_1).V3)
			}
		}
		{
			if (_dollar_clause0_0) > ((_dollar_clause1_1).V2) {
				return Call_Main_rebalance((_dollar_clause1_1).V0, (_dollar_clause1_1).V1, (_dollar_clause1_1).V2, Call_Main_descend(_dollar_clause0_0, (_dollar_clause1_1).V3))
			}
		}
		{
			return _dollar_clause1_1
		}
	}
}

func Call_Main_put(value_0 int64, tree_1 *Constructor_Main_Branch) *Constructor_Main_Branch {
	return Call_Main_blacken(Call_Main_descend(value_0, tree_1))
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

func Call_Main_render(_dollar_clause0_0 *Constructor_Main_Branch) string {
	if _dollar_clause0_0 == nil {
		return "E"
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
		return gopurs_runtime.ConcatString4(gopurs_runtime.ConcatString4(__t2, Data_Show_ShowIntImpl((_dollar_clause0_0).V2), "(", Call_Main_render((_dollar_clause0_0).V1)), ")(", Call_Main_render((_dollar_clause0_0).V3), ")")
	}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("blackHeight", "size", "valid")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_0
}

func Call_Main_audit(_dollar_clause0_0 int64, _dollar_clause1_1 int64, _dollar_clause2_2 *Constructor_Main_Branch) gopurs_runtime.Value {
	if _dollar_clause2_2 == nil {
		return gopurs_runtime.RecordDict3("blackHeight", "size", "valid", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(0)), gopurs_runtime.Bool(true))
	} else {
		l_3_0 := Call_Main_audit(_dollar_clause0_0, (_dollar_clause2_2).V2, (_dollar_clause2_2).V1)
		_ = l_3_0
		r_4_1 := Call_Main_audit((_dollar_clause2_2).V2, _dollar_clause1_1, (_dollar_clause2_2).V3)
		_ = r_4_1
		var __t4 gopurs_runtime.Value
		{
			var __t_tag_2 uint32 = (_dollar_clause2_2).V0
			_ = __t_tag_2
			if uint32(__t_tag_2) == 1685833310 {
				__t4 = gopurs_runtime.Int(gopurs_runtime.IntAdd(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
						if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V0
						}
					}
					return gopurs_runtime.RecordGet(_rec, "blackHeight")
				}(l_3_0).IntVal, int64(1)))
				goto end_branch_4
			}
		}
		{
			var __t_tag_3 uint32 = (_dollar_clause2_2).V0
			_ = __t_tag_3
			if uint32(__t_tag_3) == 2247809753 {
				__t4 = gopurs_runtime.Int(gopurs_runtime.IntAdd(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
						if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V0
						}
					}
					return gopurs_runtime.RecordGet(_rec, "blackHeight")
				}(l_3_0).IntVal, int64(0)))
				goto end_branch_4
			}
		}
		{
			__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_4:
		var __t_and_19 bool = false
		if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "valid")
		}(l_3_0).IntVal) != (0) {
			var __t_and_18 bool = false
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V2
					}
				}
				return gopurs_runtime.RecordGet(_rec, "valid")
			}(r_4_1).IntVal) != (0) {
				var __t_and_17 bool = false
				if (_dollar_clause0_0) < ((_dollar_clause2_2).V2) {
					var __t_and_16 bool = false
					if ((_dollar_clause2_2).V2) < (_dollar_clause1_1) {
						var __t_and_15 bool = false
						if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
							if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
								_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
								if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
									return _d.V0
								}
							}
							return gopurs_runtime.RecordGet(_rec, "blackHeight")
						}(l_3_0).IntVal) == (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
							if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
								_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
								if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
									return _d.V0
								}
							}
							return gopurs_runtime.RecordGet(_rec, "blackHeight")
						}(r_4_1).IntVal) {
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
		return gopurs_runtime.RecordDict3("blackHeight", "size", "valid", __t4, gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(l_3_0).IntVal, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(r_4_1).IntVal), int64(1))), gopurs_runtime.Bool(__t_and_19))
	}
}

//go:noinline
func Call_Main_check(expectedSize_0 int64, tree_1 *Constructor_Main_Branch) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		result_2_0 := Call_Main_audit(int64(-1000000), int64(1000000), tree_1)
		__local_var_3_1 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "valid")
		}(result_2_0), gopurs_runtime.Bool(true)))
		_unused7_4_2 := gopurs_runtime.Apply(__local_var_3_1, gopurs_runtime.Value{})
		_ = _unused7_4_2
		var __t_and_5 bool = false
		if tree_1 != nil {
			var __t_tag_4 uint32 = (tree_1).V0
			_ = __t_tag_4
			__t_and_5 = (uint32(__t_tag_4) == 2247809753)
		}
		_unused12_5_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_5), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused12_5_3
		return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(result_2_0), gopurs_runtime.Int(expectedSize_0)), gopurs_runtime.Value{})
	})
}

func Call_Main_three(a_0 int64, b_1 int64, c_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		input_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict3("a", "b", "c", gopurs_runtime.Int(a_0), gopurs_runtime.Int(b_1), gopurs_runtime.Int(c_2)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_4_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		values_5_1 := refRd_val_2
		output_6_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(gopurs_runtime.RecordGet(values_5_1, "c").IntVal, Call_Main_put(gopurs_runtime.RecordGet(values_5_1, "b").IntVal, Call_Main_put(gopurs_runtime.RecordGet(values_5_1, "a").IntVal, (*Constructor_Main_Branch)(nil)))))})
		refRd_st_5 := gopurs_runtime.AsEffectRef(output_6_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		tree_7_4 := refRd_val_5
		_unused25_8_6 := gopurs_runtime.Apply(Call_Main_check(int64(3), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_4)), gopurs_runtime.Value{})
		_ = _unused25_8_6
		return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_4))), gopurs_runtime.StrWithCodeUnits("B2(B1(E)(E))(B3(E)(E))", 22)), gopurs_runtime.Value{})
	})
}

func Call_Main_build(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop *Constructor_Main_Branch) *Constructor_Main_Branch {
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
			_dollar_clause2_2_loop = Call_Main_put(gopurs_runtime.IntMul(_dollar_clause0_0, _dollar_clause1_1), _dollar_clause2_2)
			continue build
		}
	}
}

func Call_Main_mixed(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop *Constructor_Main_Branch) *Constructor_Main_Branch {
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
			_dollar_clause1_1_loop = Call_Main_put(gopurs_runtime.IntModPos64(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (47)))) <= ((uint64(2)) << (47)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(_dollar_clause0_0, int64(37)), int64(127)), _dollar_clause1_1)
			continue mixed
		}
	}
}

func Exec_Main_snapshots(_dollar_clause0_0 int64, _dollar_clause1_1 *Constructor_Main_Branch) gopurs_runtime.Value {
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
		return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1))), expected_6_4), gopurs_runtime.Value{})
	}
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
			return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1))), expected_6_4), gopurs_runtime.Value{})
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

func Call_Main_graftAndPut(child_0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	return Call_Main_put(int64(5), (&Constructor_Main_Branch{1, uint32(1685833310), child_0, int64(50), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(90), (*Constructor_Main_Branch)(nil)})}))
}
