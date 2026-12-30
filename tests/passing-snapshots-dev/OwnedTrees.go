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

func Get_Main_graftAndPut() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(child_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_graftAndPut(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_0_box)))}
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__inlEff_a_0_1 := int64(3)
		__inlEff_b_1_2 := int64(2)
		__inlEff_c_2_3 := int64(1)
		input_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict3("a", "b", "c", gopurs_runtime.Int(__inlEff_a_0_1), gopurs_runtime.Int(__inlEff_b_1_2), gopurs_runtime.Int(__inlEff_c_2_3)))
		refRd_st_6 := gopurs_runtime.AsEffectRef(input_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		values_5_5 := refRd_val_6
		output_6_7 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(gopurs_runtime.RecordGet(values_5_5, "c").IntVal, Call_Main_put(gopurs_runtime.RecordGet(values_5_5, "b").IntVal, Call_Main_put(gopurs_runtime.RecordGet(values_5_5, "a").IntVal, (*Constructor_Main_Branch)(nil)))))})
		refRd_st_9 := gopurs_runtime.AsEffectRef(output_6_7)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		tree_7_8 := refRd_val_9
		__inlEff_expectedSize_0_11 := int64(3)
		_ = __inlEff_expectedSize_0_11
		__inlEff_tree_1_12 := gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_8)
		result_2_13 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_12)
		__local_var_3_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "valid")
		}(result_2_13), gopurs_runtime.Bool(true)))
		_unused7_4_15 := gopurs_runtime.Apply(__local_var_3_14, gopurs_runtime.Value{})
		_ = _unused7_4_15
		var __t_and_18 bool = false
		if __inlEff_tree_1_12 != nil {
			var __t_tag_17 uint32 = (__inlEff_tree_1_12).V0
			_ = __t_tag_17
			__t_and_18 = (uint32(__t_tag_17) == 2247809753)
		}
		_unused12_5_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_18), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused12_5_16
		_unused25_8_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(result_2_13), gopurs_runtime.Int(__inlEff_expectedSize_0_11)), gopurs_runtime.Value{})
		_ = _unused25_8_10
		_unused3_1_0 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_8))), gopurs_runtime.StrWithCodeUnits("B2(B1(E)(E))(B3(E)(E))", 22)), gopurs_runtime.Value{})
		_ = _unused3_1_0
		__inlEff_a_0_20 := int64(3)
		__inlEff_b_1_21 := int64(1)
		__inlEff_c_2_22 := int64(2)
		input_4_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict3("a", "b", "c", gopurs_runtime.Int(__inlEff_a_0_20), gopurs_runtime.Int(__inlEff_b_1_21), gopurs_runtime.Int(__inlEff_c_2_22)))
		refRd_st_25 := gopurs_runtime.AsEffectRef(input_4_23)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		values_5_24 := refRd_val_25
		output_6_26 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(gopurs_runtime.RecordGet(values_5_24, "c").IntVal, Call_Main_put(gopurs_runtime.RecordGet(values_5_24, "b").IntVal, Call_Main_put(gopurs_runtime.RecordGet(values_5_24, "a").IntVal, (*Constructor_Main_Branch)(nil)))))})
		refRd_st_28 := gopurs_runtime.AsEffectRef(output_6_26)
		refRd_st_28.Mu.Lock()
		refRd_val_28 := refRd_st_28.Val
		refRd_st_28.Mu.Unlock()
		tree_7_27 := refRd_val_28
		__inlEff_expectedSize_0_30 := int64(3)
		_ = __inlEff_expectedSize_0_30
		__inlEff_tree_1_31 := gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_27)
		result_2_32 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_31)
		__local_var_3_33 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "valid")
		}(result_2_32), gopurs_runtime.Bool(true)))
		_unused7_4_34 := gopurs_runtime.Apply(__local_var_3_33, gopurs_runtime.Value{})
		_ = _unused7_4_34
		var __t_and_37 bool = false
		if __inlEff_tree_1_31 != nil {
			var __t_tag_36 uint32 = (__inlEff_tree_1_31).V0
			_ = __t_tag_36
			__t_and_37 = (uint32(__t_tag_36) == 2247809753)
		}
		_unused12_5_35 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_37), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused12_5_35
		_unused25_8_29 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(result_2_32), gopurs_runtime.Int(__inlEff_expectedSize_0_30)), gopurs_runtime.Value{})
		_ = _unused25_8_29
		_unused7_2_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_27))), gopurs_runtime.StrWithCodeUnits("B2(B1(E)(E))(B3(E)(E))", 22)), gopurs_runtime.Value{})
		_ = _unused7_2_19
		__inlEff_a_0_39 := int64(1)
		__inlEff_b_1_40 := int64(3)
		__inlEff_c_2_41 := int64(2)
		input_4_42 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict3("a", "b", "c", gopurs_runtime.Int(__inlEff_a_0_39), gopurs_runtime.Int(__inlEff_b_1_40), gopurs_runtime.Int(__inlEff_c_2_41)))
		refRd_st_44 := gopurs_runtime.AsEffectRef(input_4_42)
		refRd_st_44.Mu.Lock()
		refRd_val_44 := refRd_st_44.Val
		refRd_st_44.Mu.Unlock()
		values_5_43 := refRd_val_44
		output_6_45 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(gopurs_runtime.RecordGet(values_5_43, "c").IntVal, Call_Main_put(gopurs_runtime.RecordGet(values_5_43, "b").IntVal, Call_Main_put(gopurs_runtime.RecordGet(values_5_43, "a").IntVal, (*Constructor_Main_Branch)(nil)))))})
		refRd_st_47 := gopurs_runtime.AsEffectRef(output_6_45)
		refRd_st_47.Mu.Lock()
		refRd_val_47 := refRd_st_47.Val
		refRd_st_47.Mu.Unlock()
		tree_7_46 := refRd_val_47
		__inlEff_expectedSize_0_49 := int64(3)
		_ = __inlEff_expectedSize_0_49
		__inlEff_tree_1_50 := gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_46)
		result_2_51 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_50)
		__local_var_3_52 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "valid")
		}(result_2_51), gopurs_runtime.Bool(true)))
		_unused7_4_53 := gopurs_runtime.Apply(__local_var_3_52, gopurs_runtime.Value{})
		_ = _unused7_4_53
		var __t_and_56 bool = false
		if __inlEff_tree_1_50 != nil {
			var __t_tag_55 uint32 = (__inlEff_tree_1_50).V0
			_ = __t_tag_55
			__t_and_56 = (uint32(__t_tag_55) == 2247809753)
		}
		_unused12_5_54 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_56), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused12_5_54
		_unused25_8_48 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(result_2_51), gopurs_runtime.Int(__inlEff_expectedSize_0_49)), gopurs_runtime.Value{})
		_ = _unused25_8_48
		_unused11_3_38 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_46))), gopurs_runtime.StrWithCodeUnits("B2(B1(E)(E))(B3(E)(E))", 22)), gopurs_runtime.Value{})
		_ = _unused11_3_38
		__inlEff_a_0_58 := int64(1)
		__inlEff_b_1_59 := int64(2)
		__inlEff_c_2_60 := int64(3)
		input_4_61 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict3("a", "b", "c", gopurs_runtime.Int(__inlEff_a_0_58), gopurs_runtime.Int(__inlEff_b_1_59), gopurs_runtime.Int(__inlEff_c_2_60)))
		refRd_st_63 := gopurs_runtime.AsEffectRef(input_4_61)
		refRd_st_63.Mu.Lock()
		refRd_val_63 := refRd_st_63.Val
		refRd_st_63.Mu.Unlock()
		values_5_62 := refRd_val_63
		output_6_64 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(gopurs_runtime.RecordGet(values_5_62, "c").IntVal, Call_Main_put(gopurs_runtime.RecordGet(values_5_62, "b").IntVal, Call_Main_put(gopurs_runtime.RecordGet(values_5_62, "a").IntVal, (*Constructor_Main_Branch)(nil)))))})
		refRd_st_66 := gopurs_runtime.AsEffectRef(output_6_64)
		refRd_st_66.Mu.Lock()
		refRd_val_66 := refRd_st_66.Val
		refRd_st_66.Mu.Unlock()
		tree_7_65 := refRd_val_66
		__inlEff_expectedSize_0_68 := int64(3)
		_ = __inlEff_expectedSize_0_68
		__inlEff_tree_1_69 := gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_65)
		result_2_70 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_69)
		__local_var_3_71 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "valid")
		}(result_2_70), gopurs_runtime.Bool(true)))
		_unused7_4_72 := gopurs_runtime.Apply(__local_var_3_71, gopurs_runtime.Value{})
		_ = _unused7_4_72
		var __t_and_75 bool = false
		if __inlEff_tree_1_69 != nil {
			var __t_tag_74 uint32 = (__inlEff_tree_1_69).V0
			_ = __t_tag_74
			__t_and_75 = (uint32(__t_tag_74) == 2247809753)
		}
		_unused12_5_73 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_75), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused12_5_73
		_unused25_8_67 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(result_2_70), gopurs_runtime.Int(__inlEff_expectedSize_0_68)), gopurs_runtime.Value{})
		_ = _unused25_8_67
		_unused15_4_57 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_65))), gopurs_runtime.StrWithCodeUnits("B2(B1(E)(E))(B3(E)(E))", 22)), gopurs_runtime.Value{})
		_ = _unused15_4_57
		countRef_5_76 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(127)))
		refRd_st_78 := gopurs_runtime.AsEffectRef(countRef_5_76)
		refRd_st_78.Mu.Lock()
		refRd_val_78 := refRd_st_78.Val
		refRd_st_78.Mu.Unlock()
		count_6_77 := refRd_val_78
		ascRef_7_79 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_build(count_6_77.IntVal, int64(-1), (*Constructor_Main_Branch)(nil)))})
		descRef_8_80 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_build(count_6_77.IntVal, int64(1), (*Constructor_Main_Branch)(nil)))})
		mixRef_9_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_mixed(count_6_77.IntVal, (*Constructor_Main_Branch)(nil)))})
		refRd_st_83 := gopurs_runtime.AsEffectRef(ascRef_7_79)
		refRd_st_83.Mu.Lock()
		refRd_val_83 := refRd_st_83.Val
		refRd_st_83.Mu.Unlock()
		asc_10_82 := refRd_val_83
		refRd_st_85 := gopurs_runtime.AsEffectRef(descRef_8_80)
		refRd_st_85.Mu.Lock()
		refRd_val_85 := refRd_st_85.Val
		refRd_st_85.Mu.Unlock()
		desc_11_84 := refRd_val_85
		_ = desc_11_84
		refRd_st_87 := gopurs_runtime.AsEffectRef(mixRef_9_81)
		refRd_st_87.Mu.Lock()
		refRd_val_87 := refRd_st_87.Val
		refRd_st_87.Mu.Unlock()
		shuffled_12_86 := refRd_val_87
		_ = shuffled_12_86
		__inlEff_expectedSize_0_89 := count_6_77.IntVal
		_ = __inlEff_expectedSize_0_89
		__inlEff_tree_1_90 := gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](asc_10_82)
		result_2_91 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_90)
		__local_var_3_92 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "valid")
		}(result_2_91), gopurs_runtime.Bool(true)))
		_unused7_4_93 := gopurs_runtime.Apply(__local_var_3_92, gopurs_runtime.Value{})
		_ = _unused7_4_93
		var __t_and_96 bool = false
		if __inlEff_tree_1_90 != nil {
			var __t_tag_95 uint32 = (__inlEff_tree_1_90).V0
			_ = __t_tag_95
			__t_and_96 = (uint32(__t_tag_95) == 2247809753)
		}
		_unused12_5_94 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_96), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused12_5_94
		_unused51_13_88 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(result_2_91), gopurs_runtime.Int(__inlEff_expectedSize_0_89)), gopurs_runtime.Value{})
		_ = _unused51_13_88
		__inlEff_expectedSize_0_98 := count_6_77.IntVal
		_ = __inlEff_expectedSize_0_98
		__inlEff_tree_1_99 := gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](desc_11_84)
		result_2_100 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_99)
		__local_var_3_101 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "valid")
		}(result_2_100), gopurs_runtime.Bool(true)))
		_unused7_4_102 := gopurs_runtime.Apply(__local_var_3_101, gopurs_runtime.Value{})
		_ = _unused7_4_102
		var __t_and_105 bool = false
		if __inlEff_tree_1_99 != nil {
			var __t_tag_104 uint32 = (__inlEff_tree_1_99).V0
			_ = __t_tag_104
			__t_and_105 = (uint32(__t_tag_104) == 2247809753)
		}
		_unused12_5_103 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_105), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused12_5_103
		_unused55_14_97 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(result_2_100), gopurs_runtime.Int(__inlEff_expectedSize_0_98)), gopurs_runtime.Value{})
		_ = _unused55_14_97
		__inlEff_expectedSize_0_107 := count_6_77.IntVal
		_ = __inlEff_expectedSize_0_107
		__inlEff_tree_1_108 := gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](shuffled_12_86)
		result_2_109 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_108)
		__local_var_3_110 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "valid")
		}(result_2_109), gopurs_runtime.Bool(true)))
		_unused7_4_111 := gopurs_runtime.Apply(__local_var_3_110, gopurs_runtime.Value{})
		_ = _unused7_4_111
		var __t_and_114 bool = false
		if __inlEff_tree_1_108 != nil {
			var __t_tag_113 uint32 = (__inlEff_tree_1_108).V0
			_ = __t_tag_113
			__t_and_114 = (uint32(__t_tag_113) == 2247809753)
		}
		_unused12_5_112 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_114), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused12_5_112
		_unused59_15_106 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(result_2_109), gopurs_runtime.Int(__inlEff_expectedSize_0_107)), gopurs_runtime.Value{})
		_ = _unused59_15_106
		expectedRef_16_115 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](shuffled_12_86))))
		refRd_st_117 := gopurs_runtime.AsEffectRef(expectedRef_16_115)
		refRd_st_117.Mu.Lock()
		refRd_val_117 := refRd_st_117.Val
		refRd_st_117.Mu.Unlock()
		expected_17_116 := refRd_val_117
		_ = expected_17_116
		duplicateRef_18_118 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_mixed(count_6_77.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](shuffled_12_86)))})
		refRd_st_120 := gopurs_runtime.AsEffectRef(duplicateRef_18_118)
		refRd_st_120.Mu.Lock()
		refRd_val_120 := refRd_st_120.Val
		refRd_st_120.Mu.Unlock()
		duplicate_19_119 := refRd_val_120
		__inlEff_expectedSize_0_122 := count_6_77.IntVal
		_ = __inlEff_expectedSize_0_122
		__inlEff_tree_1_123 := gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](duplicate_19_119)
		result_2_124 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_123)
		__local_var_3_125 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "valid")
		}(result_2_124), gopurs_runtime.Bool(true)))
		_unused7_4_126 := gopurs_runtime.Apply(__local_var_3_125, gopurs_runtime.Value{})
		_ = _unused7_4_126
		var __t_and_129 bool = false
		if __inlEff_tree_1_123 != nil {
			var __t_tag_128 uint32 = (__inlEff_tree_1_123).V0
			_ = __t_tag_128
			__t_and_129 = (uint32(__t_tag_128) == 2247809753)
		}
		_unused12_5_127 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_129), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused12_5_127
		_unused79_20_121 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(result_2_124), gopurs_runtime.Int(__inlEff_expectedSize_0_122)), gopurs_runtime.Value{})
		_ = _unused79_20_121
		_unused84_21_130 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](duplicate_19_119))), expected_17_116), gopurs_runtime.Value{})
		_ = _unused84_21_130
		_unused89_22_131 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](shuffled_12_86))), expected_17_116), gopurs_runtime.Value{})
		_ = _unused89_22_131
		_unused93_23_132 := Exec_Main_snapshots(int64(32), (*Constructor_Main_Branch)(nil))
		_ = _unused93_23_132
		rootRef_24_133 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer((&Constructor_Main_Branch{1, uint32(1685833310), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(10), (*Constructor_Main_Branch)(nil)}), int64(50), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(90), (*Constructor_Main_Branch)(nil)})}))})
		refRd_st_135 := gopurs_runtime.AsEffectRef(rootRef_24_133)
		refRd_st_135.Mu.Lock()
		refRd_val_135 := refRd_st_135.Val
		refRd_st_135.Mu.Unlock()
		root_25_134 := refRd_val_135
		_ = root_25_134
		var __t137 *Constructor_Main_Branch
		{
			if root_25_134.Type == 9 && root_25_134.IntVal == 2447690122 && root_25_134.UnsafePtr == nil {
				__t137 = (*Constructor_Main_Branch)(nil)
				goto end_branch_137
			}
		}
		{
			if root_25_134.Type == 9 && root_25_134.IntVal == 2447690122 && root_25_134.UnsafePtr != nil {
				__t137 = (*Constructor_Main_Branch)(root_25_134.UnsafePtr).V1
				goto end_branch_137
			}
		}
		{
			__t137 = gopurs_runtime.Fail[*Constructor_Main_Branch]("Failed pattern match")
		}
	end_branch_137:
		childRef_26_136 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(__t137)})
		refRd_st_139 := gopurs_runtime.AsEffectRef(childRef_26_136)
		refRd_st_139.Mu.Lock()
		refRd_val_139 := refRd_st_139.Val
		refRd_st_139.Mu.Unlock()
		child_27_138 := refRd_val_139
		rootTextRef_28_140 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_25_134))))
		childTextRef_29_141 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_27_138))))
		refRd_st_143 := gopurs_runtime.AsEffectRef(rootTextRef_28_140)
		refRd_st_143.Mu.Lock()
		refRd_val_143 := refRd_st_143.Val
		refRd_st_143.Mu.Unlock()
		rootText_30_142 := refRd_val_143
		_ = rootText_30_142
		refRd_st_145 := gopurs_runtime.AsEffectRef(childTextRef_29_141)
		refRd_st_145.Mu.Lock()
		refRd_val_145 := refRd_st_145.Val
		refRd_st_145.Mu.Unlock()
		childText_31_144 := refRd_val_145
		_ = childText_31_144
		updatedRef_32_146 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(int64(5), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_25_134)))})
		refRd_st_148 := gopurs_runtime.AsEffectRef(updatedRef_32_146)
		refRd_st_148.Mu.Lock()
		refRd_val_148 := refRd_st_148.Val
		refRd_st_148.Mu.Unlock()
		updated_33_147 := refRd_val_148
		__inlEff_expectedSize_0_150 := int64(4)
		_ = __inlEff_expectedSize_0_150
		__inlEff_tree_1_151 := gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](updated_33_147)
		result_2_152 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_151)
		__local_var_3_153 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "valid")
		}(result_2_152), gopurs_runtime.Bool(true)))
		_unused7_4_154 := gopurs_runtime.Apply(__local_var_3_153, gopurs_runtime.Value{})
		_ = _unused7_4_154
		var __t_and_157 bool = false
		if __inlEff_tree_1_151 != nil {
			var __t_tag_156 uint32 = (__inlEff_tree_1_151).V0
			_ = __t_tag_156
			__t_and_157 = (uint32(__t_tag_156) == 2247809753)
		}
		_unused12_5_155 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_157), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused12_5_155
		_unused137_34_149 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(result_2_152), gopurs_runtime.Int(__inlEff_expectedSize_0_150)), gopurs_runtime.Value{})
		_ = _unused137_34_149
		_unused142_35_158 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_25_134))), rootText_30_142), gopurs_runtime.Value{})
		_ = _unused142_35_158
		_unused147_36_159 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_27_138))), childText_31_144), gopurs_runtime.Value{})
		_ = _unused147_36_159
		graftedRef_37_160 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_graftAndPut(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_27_138)))})
		refRd_st_162 := gopurs_runtime.AsEffectRef(graftedRef_37_160)
		refRd_st_162.Mu.Lock()
		refRd_val_162 := refRd_st_162.Val
		refRd_st_162.Mu.Unlock()
		grafted_38_161 := refRd_val_162
		__inlEff_expectedSize_0_164 := int64(4)
		_ = __inlEff_expectedSize_0_164
		__inlEff_tree_1_165 := gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](grafted_38_161)
		result_2_166 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_165)
		__local_var_3_167 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "valid")
		}(result_2_166), gopurs_runtime.Bool(true)))
		_unused7_4_168 := gopurs_runtime.Apply(__local_var_3_167, gopurs_runtime.Value{})
		_ = _unused7_4_168
		var __t_and_171 bool = false
		if __inlEff_tree_1_165 != nil {
			var __t_tag_170 uint32 = (__inlEff_tree_1_165).V0
			_ = __t_tag_170
			__t_and_171 = (uint32(__t_tag_170) == 2247809753)
		}
		_unused12_5_169 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_171), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused12_5_169
		_unused159_39_163 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(result_2_166), gopurs_runtime.Int(__inlEff_expectedSize_0_164)), gopurs_runtime.Value{})
		_ = _unused159_39_163
		_unused164_40_172 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](child_27_138))), childText_31_144), gopurs_runtime.Value{})
		_ = _unused164_40_172
		_unused169_41_173 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](root_25_134))), rootText_30_142), gopurs_runtime.Value{})
		_ = _unused169_41_173
		__ffi_effect_arg_175 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_175)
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

func Exec_Main_check(expectedSize_0 int64, tree_1 *Constructor_Main_Branch) gopurs_runtime.Value {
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
}

func Call_Main_check(expectedSize_0 int64, tree_1 *Constructor_Main_Branch) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_check(expectedSize_0, tree_1)
	})
}

func Exec_Main_three(a_0 int64, b_1 int64, c_2 int64) gopurs_runtime.Value {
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
	__inlEff_expectedSize_0_7 := int64(3)
	_ = __inlEff_expectedSize_0_7
	__inlEff_tree_1_8 := gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_4)
	result_2_9 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_8)
	__local_var_3_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
			_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
			if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
				return _d.V2
			}
		}
		return gopurs_runtime.RecordGet(_rec, "valid")
	}(result_2_9), gopurs_runtime.Bool(true)))
	_unused7_4_11 := gopurs_runtime.Apply(__local_var_3_10, gopurs_runtime.Value{})
	_ = _unused7_4_11
	var __t_and_14 bool = false
	if __inlEff_tree_1_8 != nil {
		var __t_tag_13 uint32 = (__inlEff_tree_1_8).V0
		_ = __t_tag_13
		__t_and_14 = (uint32(__t_tag_13) == 2247809753)
	}
	_unused12_5_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_14), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
	_ = _unused12_5_12
	_unused25_8_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
			_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
			if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
				return _d.V1
			}
		}
		return gopurs_runtime.RecordGet(_rec, "size")
	}(result_2_9), gopurs_runtime.Int(__inlEff_expectedSize_0_7)), gopurs_runtime.Value{})
	_ = _unused25_8_6
	return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](tree_7_4))), gopurs_runtime.StrWithCodeUnits("B2(B1(E)(E))(B3(E)(E))", 22)), gopurs_runtime.Value{})
}

func Call_Main_three(a_0 int64, b_1 int64, c_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_three(a_0, b_1, c_2)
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
			_dollar_clause1_1_loop = Call_Main_put(gopurs_runtime.IntModPos64(gopurs_runtime.IntMulGuardedLeft(_dollar_clause0_0, int64(37), (int64(1))<<(47)), int64(127)), _dollar_clause1_1)
			continue mixed
		}
	}
}

func Exec_Main_snapshots(_dollar_clause0_0 int64, _dollar_clause1_1 *Constructor_Main_Branch) gopurs_runtime.Value {
	{
		if (_dollar_clause0_0) == (int64(0)) {
			__inlEff_expectedSize_0_0 := int64(32)
			_ = __inlEff_expectedSize_0_0
			__inlEff_tree_1_1 := _dollar_clause1_1
			result_2_2 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_1)
			__local_var_3_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V2
					}
				}
				return gopurs_runtime.RecordGet(_rec, "valid")
			}(result_2_2), gopurs_runtime.Bool(true)))
			_unused7_4_4 := gopurs_runtime.Apply(__local_var_3_3, gopurs_runtime.Value{})
			_ = _unused7_4_4
			var __t_and_7 bool = false
			if __inlEff_tree_1_1 != nil {
				var __t_tag_6 uint32 = (__inlEff_tree_1_1).V0
				_ = __t_tag_6
				__t_and_7 = (uint32(__t_tag_6) == 2247809753)
			}
			_unused12_5_5 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_7), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
			_ = _unused12_5_5
			return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "size")
			}(result_2_2), gopurs_runtime.Int(__inlEff_expectedSize_0_0)), gopurs_runtime.Value{})
		}
	}
	{
		oldRef_3_8 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(_dollar_clause1_1)})
		refRd_st_10 := gopurs_runtime.AsEffectRef(oldRef_3_8)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		old_4_9 := refRd_val_10
		expectedRef_5_11 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_9))))
		refRd_st_13 := gopurs_runtime.AsEffectRef(expectedRef_5_11)
		refRd_st_13.Mu.Lock()
		refRd_val_13 := refRd_st_13.Val
		refRd_st_13.Mu.Unlock()
		expected_6_12 := refRd_val_13
		_ = expected_6_12
		nextRef_7_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(_dollar_clause0_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_9)))})
		refRd_st_16 := gopurs_runtime.AsEffectRef(nextRef_7_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		next_8_15 := refRd_val_16
		__inlEff_expectedSize_0_18 := gopurs_runtime.IntSub(int64(33), _dollar_clause0_0)
		_ = __inlEff_expectedSize_0_18
		__inlEff_tree_1_19 := gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](next_8_15)
		result_2_20 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_19)
		__local_var_3_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "valid")
		}(result_2_20), gopurs_runtime.Bool(true)))
		_unused7_4_22 := gopurs_runtime.Apply(__local_var_3_21, gopurs_runtime.Value{})
		_ = _unused7_4_22
		var __t_and_25 bool = false
		if __inlEff_tree_1_19 != nil {
			var __t_tag_24 uint32 = (__inlEff_tree_1_19).V0
			_ = __t_tag_24
			__t_and_25 = (uint32(__t_tag_24) == 2247809753)
		}
		_unused12_5_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_25), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused12_5_23
		_unused29_9_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "size")
		}(result_2_20), gopurs_runtime.Int(__inlEff_expectedSize_0_18)), gopurs_runtime.Value{})
		_ = _unused29_9_17
		_unused34_10_26 := Exec_Main_snapshots(gopurs_runtime.IntSub(_dollar_clause0_0, int64(1)), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](next_8_15))
		_ = _unused34_10_26
		return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_9))), expected_6_12), gopurs_runtime.Value{})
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
			_ = expected_6_4
			nextRef_7_6 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(_dollar_clause0_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1)))})
			refRd_st_8 := gopurs_runtime.AsEffectRef(nextRef_7_6)
			refRd_st_8.Mu.Lock()
			refRd_val_8 := refRd_st_8.Val
			refRd_st_8.Mu.Unlock()
			next_8_7 := refRd_val_8
			__inlEff_expectedSize_0_10 := gopurs_runtime.IntSub(int64(33), _dollar_clause0_0)
			_ = __inlEff_expectedSize_0_10
			__inlEff_tree_1_11 := gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](next_8_7)
			result_2_12 := Call_Main_audit(int64(-1000000), int64(1000000), __inlEff_tree_1_11)
			__local_var_3_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V2
					}
				}
				return gopurs_runtime.RecordGet(_rec, "valid")
			}(result_2_12), gopurs_runtime.Bool(true)))
			_unused7_4_14 := gopurs_runtime.Apply(__local_var_3_13, gopurs_runtime.Value{})
			_ = _unused7_4_14
			var __t_and_17 bool = false
			if __inlEff_tree_1_11 != nil {
				var __t_tag_16 uint32 = (__inlEff_tree_1_11).V0
				_ = __t_tag_16
				__t_and_17 = (uint32(__t_tag_16) == 2247809753)
			}
			_unused12_5_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(__t_and_17), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
			_ = _unused12_5_15
			_unused29_9_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "size")
			}(result_2_12), gopurs_runtime.Int(__inlEff_expectedSize_0_10)), gopurs_runtime.Value{})
			_ = _unused29_9_9
			_unused34_10_18 := Exec_Main_snapshots(gopurs_runtime.IntSub(_dollar_clause0_0, int64(1)), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](next_8_7))
			_ = _unused34_10_18
			return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](old_4_1))), expected_6_4), gopurs_runtime.Value{})
		})
	}
}

func Call_Main_graftAndPut(child_0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	return Call_Main_put(int64(5), (&Constructor_Main_Branch{1, uint32(1685833310), child_0, int64(50), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(90), (*Constructor_Main_Branch)(nil)})}))
}
