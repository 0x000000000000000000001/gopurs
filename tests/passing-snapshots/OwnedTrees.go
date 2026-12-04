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

type GRec_Main_220637390 = struct {
	P_actual   string
	P_expected string
}

type GRec_Main_3152293495 = struct {
	P_blackHeight int64
	P_size        int64
	P_valid       bool
}

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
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
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply(Call_Main_three(int64(3), int64(1), int64(2)), gopurs_runtime.Value{})
		_ = __local_var_2_2
		__local_var_3_3 := gopurs_runtime.Apply(Call_Main_three(int64(1), int64(3), int64(2)), gopurs_runtime.Value{})
		_ = __local_var_3_3
		__local_var_4_4 := gopurs_runtime.Apply(Call_Main_three(int64(1), int64(2), int64(3)), gopurs_runtime.Value{})
		_ = __local_var_4_4
		__local_var_5_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(127)))
		refRd_st_7 := gopurs_runtime.AsEffectRef(__local_var_5_5)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		__local_var_6_6 := refRd_val_7
		__local_var_7_8 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main___gopurs_owned_build_0_fast(__local_var_6_6.IntVal, int64(-1), (*Constructor_Main_Branch)(nil)))})
		__local_var_8_9 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main___gopurs_owned_build_0_fast(__local_var_6_6.IntVal, int64(1), (*Constructor_Main_Branch)(nil)))})
		__local_var_9_10 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_mixed(__local_var_6_6.IntVal, (*Constructor_Main_Branch)(nil)))})
		refRd_st_12 := gopurs_runtime.AsEffectRef(__local_var_7_8)
		refRd_st_12.Mu.Lock()
		refRd_val_12 := refRd_st_12.Val
		refRd_st_12.Mu.Unlock()
		__local_var_10_11 := refRd_val_12
		refRd_st_14 := gopurs_runtime.AsEffectRef(__local_var_8_9)
		refRd_st_14.Mu.Lock()
		refRd_val_14 := refRd_st_14.Val
		refRd_st_14.Mu.Unlock()
		__local_var_11_13 := refRd_val_14
		refRd_st_16 := gopurs_runtime.AsEffectRef(__local_var_9_10)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		__local_var_12_15 := refRd_val_16
		__local_var_13_17 := gopurs_runtime.Apply(Call_Main_check(__local_var_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_10_11)), gopurs_runtime.Value{})
		_ = __local_var_13_17
		__local_var_14_18 := gopurs_runtime.Apply(Call_Main_check(__local_var_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_11_13)), gopurs_runtime.Value{})
		_ = __local_var_14_18
		__local_var_15_19 := gopurs_runtime.Apply(Call_Main_check(__local_var_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_12_15)), gopurs_runtime.Value{})
		_ = __local_var_15_19
		__local_var_16_20 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_12_15))))
		refRd_st_22 := gopurs_runtime.AsEffectRef(__local_var_16_20)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		__local_var_17_21 := refRd_val_22
		__local_var_18_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_mixed(__local_var_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_12_15)))})
		refRd_st_25 := gopurs_runtime.AsEffectRef(__local_var_18_23)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		__local_var_19_24 := refRd_val_25
		__local_var_20_26 := gopurs_runtime.Apply(Call_Main_check(__local_var_6_6.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_19_24)), gopurs_runtime.Value{})
		_ = __local_var_20_26
		__local_var_21_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_19_24)), __local_var_17_21.StrVal()}), gopurs_runtime.Value{})
		_ = __local_var_21_27
		__local_var_22_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_12_15)), __local_var_17_21.StrVal()}), gopurs_runtime.Value{})
		_ = __local_var_22_28
		__local_var_23_29 := gopurs_runtime.Apply(Call_Main_snapshots(int64(32), (*Constructor_Main_Branch)(nil)), gopurs_runtime.Value{})
		_ = __local_var_23_29
		__local_var_24_30 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer((&Constructor_Main_Branch{1, uint32(1685833310), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(10), (*Constructor_Main_Branch)(nil)}), int64(50), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(90), (*Constructor_Main_Branch)(nil)})}))})
		refRd_st_32 := gopurs_runtime.AsEffectRef(__local_var_24_30)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		__local_var_25_31 := refRd_val_32
		_ = __local_var_25_31
		var __t34 *Constructor_Main_Branch
		{
			if __local_var_25_31.Type == 9 && __local_var_25_31.IntVal == 2447690122 && __local_var_25_31.UnsafePtr == nil {
				__t34 = (*Constructor_Main_Branch)(nil)
				goto end_branch_34
			}
		}
		{
			if __local_var_25_31.Type == 9 && __local_var_25_31.IntVal == 2447690122 && __local_var_25_31.UnsafePtr != nil {
				__t34 = (*Constructor_Main_Branch)(__local_var_25_31.UnsafePtr).V1
				goto end_branch_34
			}
		}
		{
			__t34 = gopurs_runtime.Fail[*Constructor_Main_Branch]("Failed pattern match")
		}
	end_branch_34:
		__local_var_26_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(__t34)})
		refRd_st_36 := gopurs_runtime.AsEffectRef(__local_var_26_33)
		refRd_st_36.Mu.Lock()
		refRd_val_36 := refRd_st_36.Val
		refRd_st_36.Mu.Unlock()
		__local_var_27_35 := refRd_val_36
		__local_var_28_37 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_25_31))))
		__local_var_29_38 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_27_35))))
		refRd_st_40 := gopurs_runtime.AsEffectRef(__local_var_28_37)
		refRd_st_40.Mu.Lock()
		refRd_val_40 := refRd_st_40.Val
		refRd_st_40.Mu.Unlock()
		__local_var_30_39 := refRd_val_40
		refRd_st_42 := gopurs_runtime.AsEffectRef(__local_var_29_38)
		refRd_st_42.Mu.Lock()
		refRd_val_42 := refRd_st_42.Val
		refRd_st_42.Mu.Unlock()
		__local_var_31_41 := refRd_val_42
		__local_var_32_43 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(int64(5), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_25_31)))})
		refRd_st_45 := gopurs_runtime.AsEffectRef(__local_var_32_43)
		refRd_st_45.Mu.Lock()
		refRd_val_45 := refRd_st_45.Val
		refRd_st_45.Mu.Unlock()
		__local_var_33_44 := refRd_val_45
		__local_var_34_46 := gopurs_runtime.Apply(Call_Main_check(int64(4), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_33_44)), gopurs_runtime.Value{})
		_ = __local_var_34_46
		__local_var_35_47 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_25_31)), __local_var_30_39.StrVal()}), gopurs_runtime.Value{})
		_ = __local_var_35_47
		__local_var_36_48 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_27_35)), __local_var_31_41.StrVal()}), gopurs_runtime.Value{})
		_ = __local_var_36_48
		__local_var_37_49 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_graftAndPut(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_27_35)))})
		refRd_st_51 := gopurs_runtime.AsEffectRef(__local_var_37_49)
		refRd_st_51.Mu.Lock()
		refRd_val_51 := refRd_st_51.Val
		refRd_st_51.Mu.Unlock()
		__local_var_38_50 := refRd_val_51
		__local_var_39_52 := gopurs_runtime.Apply(Call_Main_check(int64(4), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_38_50)), gopurs_runtime.Value{})
		_ = __local_var_39_52
		__local_var_40_53 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_27_35)), __local_var_31_41.StrVal()}), gopurs_runtime.Value{})
		_ = __local_var_40_53
		__local_var_41_54 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_25_31)), __local_var_30_39.StrVal()}), gopurs_runtime.Value{})
		_ = __local_var_41_54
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

func Call_Main_render(v_0 *Constructor_Main_Branch) string {
	var __t3 string
	{
		if v_0 == nil {
			__t3 = "E"
			goto end_branch_3
		}
	}
	{
		if v_0 != nil {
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
			__t3 = gopurs_runtime.ConcatString4(gopurs_runtime.ConcatString4(__t2, Data_Show_ShowIntImpl((v_0).V2), "(", Call_Main_render((v_0).V1)), ")(", Call_Main_render((v_0).V3), ")")
			goto end_branch_3
		}
	}
	{
		__t3 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_3:
	return __t3
}

func Call_Main_rebalance(v_0 uint32, v1_1 *Constructor_Main_Branch, v2_2 int64, v3_3 *Constructor_Main_Branch) *Constructor_Main_Branch {
	var __t308 *Constructor_Main_Branch
	{
		if v_0 == 1685833310 {
			var __t307 *Constructor_Main_Branch
			{
				if v1_1 != nil {
					var __t265 *Constructor_Main_Branch
					{
						var __t_tag_12 uint32 = (v1_1).V0
						_ = __t_tag_12
						if uint32(__t_tag_12) == 2247809753 {
							var __t223 *Constructor_Main_Branch
							{
								var __t_tag_17 *Constructor_Main_Branch = (v1_1).V1
								_ = __t_tag_17
								if __t_tag_17 != nil {
									var __t126 *Constructor_Main_Branch
									{
										var __t_tag_22 uint32 = ((v1_1).V1).V0
										_ = __t_tag_22
										if uint32(__t_tag_22) == 2247809753 {
											__local_var_4_23 := ((v1_1).V1).V1
											__local_var_5_24 := ((v1_1).V1).V3
											__local_var_6_25 := (v1_1).V3
											__local_var_7_26 := v3_3
											__local_var_8_27 := ((v1_1).V1).V2
											__local_var_9_28 := (v1_1).V2
											__local_var_10_29 := v2_2
											__t126 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_23, __local_var_8_27, __local_var_5_24}), __local_var_9_28, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_25, __local_var_10_29, __local_var_7_26})})
											goto end_branch_126
										}
									}
									{
										var __t_tag_30 *Constructor_Main_Branch = (v1_1).V3
										_ = __t_tag_30
										if __t_tag_30 != nil {
											var __t84 *Constructor_Main_Branch
											{
												var __t_tag_35 uint32 = ((v1_1).V3).V0
												_ = __t_tag_35
												if uint32(__t_tag_35) == 2247809753 {
													__local_var_4_36 := (v1_1).V1
													__local_var_5_37 := ((v1_1).V3).V1
													__local_var_6_38 := ((v1_1).V3).V3
													__local_var_7_39 := v3_3
													__local_var_8_40 := (v1_1).V2
													__local_var_9_41 := ((v1_1).V3).V2
													__local_var_10_42 := v2_2
													__t84 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_36, __local_var_8_40, __local_var_5_37}), __local_var_9_41, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_38, __local_var_10_42, __local_var_7_39})})
													goto end_branch_84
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
													var __t83 *Constructor_Main_Branch
													{
														var __t_tag_49 *Constructor_Main_Branch = (v3_3).V1
														_ = __t_tag_49
														if __t_tag_49 != nil {
															var __t72 *Constructor_Main_Branch
															{
																var __t_tag_54 uint32 = ((v3_3).V1).V0
																_ = __t_tag_54
																if uint32(__t_tag_54) == 2247809753 {
																	__local_var_4_55 := v1_1
																	__local_var_5_56 := ((v3_3).V1).V1
																	__local_var_6_57 := ((v3_3).V1).V3
																	__local_var_7_58 := (v3_3).V3
																	__local_var_8_59 := v2_2
																	__local_var_9_60 := ((v3_3).V1).V2
																	__local_var_10_61 := (v3_3).V2
																	__t72 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_55, __local_var_8_59, __local_var_5_56}), __local_var_9_60, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_57, __local_var_10_61, __local_var_7_58})})
																	goto end_branch_72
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
																	__local_var_5_66 := (v3_3).V1
																	__local_var_6_67 := ((v3_3).V3).V1
																	__local_var_7_68 := ((v3_3).V3).V3
																	__local_var_8_69 := v2_2
																	__local_var_9_70 := (v3_3).V2
																	__local_var_10_71 := ((v3_3).V3).V2
																	__t72 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_65, __local_var_8_69, __local_var_5_66}), __local_var_9_70, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_67, __local_var_10_71, __local_var_7_68})})
																	goto end_branch_72
																}
															}
															{
																__local_var_4_50 := v1_1
																__local_var_5_51 := v3_3
																__local_var_6_52 := v_0
																__local_var_7_53 := v2_2
																__t72 = (&Constructor_Main_Branch{1, __local_var_6_52, __local_var_4_50, __local_var_7_53, __local_var_5_51})
															}
														end_branch_72:
															__t83 = __t72
															goto end_branch_83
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
															__local_var_5_77 := (v3_3).V1
															__local_var_6_78 := ((v3_3).V3).V1
															__local_var_7_79 := ((v3_3).V3).V3
															__local_var_8_80 := v2_2
															__local_var_9_81 := (v3_3).V2
															__local_var_10_82 := ((v3_3).V3).V2
															__t83 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_76, __local_var_8_80, __local_var_5_77}), __local_var_9_81, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_78, __local_var_10_82, __local_var_7_79})})
															goto end_branch_83
														}
													}
													{
														__local_var_4_45 := v1_1
														__local_var_5_46 := v3_3
														__local_var_6_47 := v_0
														__local_var_7_48 := v2_2
														__t83 = (&Constructor_Main_Branch{1, __local_var_6_47, __local_var_4_45, __local_var_7_48, __local_var_5_46})
													}
												end_branch_83:
													__t84 = __t83
													goto end_branch_84
												}
											}
											{
												__local_var_4_31 := v1_1
												__local_var_5_32 := v3_3
												__local_var_6_33 := v_0
												__local_var_7_34 := v2_2
												__t84 = (&Constructor_Main_Branch{1, __local_var_6_33, __local_var_4_31, __local_var_7_34, __local_var_5_32})
											}
										end_branch_84:
											__t126 = __t84
											goto end_branch_126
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
											var __t125 *Constructor_Main_Branch
											{
												var __t_tag_91 *Constructor_Main_Branch = (v3_3).V1
												_ = __t_tag_91
												if __t_tag_91 != nil {
													var __t114 *Constructor_Main_Branch
													{
														var __t_tag_96 uint32 = ((v3_3).V1).V0
														_ = __t_tag_96
														if uint32(__t_tag_96) == 2247809753 {
															__local_var_4_97 := v1_1
															__local_var_5_98 := ((v3_3).V1).V1
															__local_var_6_99 := ((v3_3).V1).V3
															__local_var_7_100 := (v3_3).V3
															__local_var_8_101 := v2_2
															__local_var_9_102 := ((v3_3).V1).V2
															__local_var_10_103 := (v3_3).V2
															__t114 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_97, __local_var_8_101, __local_var_5_98}), __local_var_9_102, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_99, __local_var_10_103, __local_var_7_100})})
															goto end_branch_114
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
															__local_var_5_108 := (v3_3).V1
															__local_var_6_109 := ((v3_3).V3).V1
															__local_var_7_110 := ((v3_3).V3).V3
															__local_var_8_111 := v2_2
															__local_var_9_112 := (v3_3).V2
															__local_var_10_113 := ((v3_3).V3).V2
															__t114 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_107, __local_var_8_111, __local_var_5_108}), __local_var_9_112, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_109, __local_var_10_113, __local_var_7_110})})
															goto end_branch_114
														}
													}
													{
														__local_var_4_92 := v1_1
														__local_var_5_93 := v3_3
														__local_var_6_94 := v_0
														__local_var_7_95 := v2_2
														__t114 = (&Constructor_Main_Branch{1, __local_var_6_94, __local_var_4_92, __local_var_7_95, __local_var_5_93})
													}
												end_branch_114:
													__t125 = __t114
													goto end_branch_125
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
													__local_var_5_119 := (v3_3).V1
													__local_var_6_120 := ((v3_3).V3).V1
													__local_var_7_121 := ((v3_3).V3).V3
													__local_var_8_122 := v2_2
													__local_var_9_123 := (v3_3).V2
													__local_var_10_124 := ((v3_3).V3).V2
													__t125 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_118, __local_var_8_122, __local_var_5_119}), __local_var_9_123, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_120, __local_var_10_124, __local_var_7_121})})
													goto end_branch_125
												}
											}
											{
												__local_var_4_87 := v1_1
												__local_var_5_88 := v3_3
												__local_var_6_89 := v_0
												__local_var_7_90 := v2_2
												__t125 = (&Constructor_Main_Branch{1, __local_var_6_89, __local_var_4_87, __local_var_7_90, __local_var_5_88})
											}
										end_branch_125:
											__t126 = __t125
											goto end_branch_126
										}
									}
									{
										__local_var_4_18 := v1_1
										__local_var_5_19 := v3_3
										__local_var_6_20 := v_0
										__local_var_7_21 := v2_2
										__t126 = (&Constructor_Main_Branch{1, __local_var_6_20, __local_var_4_18, __local_var_7_21, __local_var_5_19})
									}
								end_branch_126:
									__t223 = __t126
									goto end_branch_223
								}
							}
							{
								var __t_tag_127 *Constructor_Main_Branch = (v1_1).V3
								_ = __t_tag_127
								if __t_tag_127 != nil {
									var __t181 *Constructor_Main_Branch
									{
										var __t_tag_132 uint32 = ((v1_1).V3).V0
										_ = __t_tag_132
										if uint32(__t_tag_132) == 2247809753 {
											__local_var_4_133 := (v1_1).V1
											__local_var_5_134 := ((v1_1).V3).V1
											__local_var_6_135 := ((v1_1).V3).V3
											__local_var_7_136 := v3_3
											__local_var_8_137 := (v1_1).V2
											__local_var_9_138 := ((v1_1).V3).V2
											__local_var_10_139 := v2_2
											__t181 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_133, __local_var_8_137, __local_var_5_134}), __local_var_9_138, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_135, __local_var_10_139, __local_var_7_136})})
											goto end_branch_181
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
											var __t180 *Constructor_Main_Branch
											{
												var __t_tag_146 *Constructor_Main_Branch = (v3_3).V1
												_ = __t_tag_146
												if __t_tag_146 != nil {
													var __t169 *Constructor_Main_Branch
													{
														var __t_tag_151 uint32 = ((v3_3).V1).V0
														_ = __t_tag_151
														if uint32(__t_tag_151) == 2247809753 {
															__local_var_4_152 := v1_1
															__local_var_5_153 := ((v3_3).V1).V1
															__local_var_6_154 := ((v3_3).V1).V3
															__local_var_7_155 := (v3_3).V3
															__local_var_8_156 := v2_2
															__local_var_9_157 := ((v3_3).V1).V2
															__local_var_10_158 := (v3_3).V2
															__t169 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_152, __local_var_8_156, __local_var_5_153}), __local_var_9_157, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_154, __local_var_10_158, __local_var_7_155})})
															goto end_branch_169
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
															__local_var_5_163 := (v3_3).V1
															__local_var_6_164 := ((v3_3).V3).V1
															__local_var_7_165 := ((v3_3).V3).V3
															__local_var_8_166 := v2_2
															__local_var_9_167 := (v3_3).V2
															__local_var_10_168 := ((v3_3).V3).V2
															__t169 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_162, __local_var_8_166, __local_var_5_163}), __local_var_9_167, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_164, __local_var_10_168, __local_var_7_165})})
															goto end_branch_169
														}
													}
													{
														__local_var_4_147 := v1_1
														__local_var_5_148 := v3_3
														__local_var_6_149 := v_0
														__local_var_7_150 := v2_2
														__t169 = (&Constructor_Main_Branch{1, __local_var_6_149, __local_var_4_147, __local_var_7_150, __local_var_5_148})
													}
												end_branch_169:
													__t180 = __t169
													goto end_branch_180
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
													__local_var_5_174 := (v3_3).V1
													__local_var_6_175 := ((v3_3).V3).V1
													__local_var_7_176 := ((v3_3).V3).V3
													__local_var_8_177 := v2_2
													__local_var_9_178 := (v3_3).V2
													__local_var_10_179 := ((v3_3).V3).V2
													__t180 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_173, __local_var_8_177, __local_var_5_174}), __local_var_9_178, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_175, __local_var_10_179, __local_var_7_176})})
													goto end_branch_180
												}
											}
											{
												__local_var_4_142 := v1_1
												__local_var_5_143 := v3_3
												__local_var_6_144 := v_0
												__local_var_7_145 := v2_2
												__t180 = (&Constructor_Main_Branch{1, __local_var_6_144, __local_var_4_142, __local_var_7_145, __local_var_5_143})
											}
										end_branch_180:
											__t181 = __t180
											goto end_branch_181
										}
									}
									{
										__local_var_4_128 := v1_1
										__local_var_5_129 := v3_3
										__local_var_6_130 := v_0
										__local_var_7_131 := v2_2
										__t181 = (&Constructor_Main_Branch{1, __local_var_6_130, __local_var_4_128, __local_var_7_131, __local_var_5_129})
									}
								end_branch_181:
									__t223 = __t181
									goto end_branch_223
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
									var __t222 *Constructor_Main_Branch
									{
										var __t_tag_188 *Constructor_Main_Branch = (v3_3).V1
										_ = __t_tag_188
										if __t_tag_188 != nil {
											var __t211 *Constructor_Main_Branch
											{
												var __t_tag_193 uint32 = ((v3_3).V1).V0
												_ = __t_tag_193
												if uint32(__t_tag_193) == 2247809753 {
													__local_var_4_194 := v1_1
													__local_var_5_195 := ((v3_3).V1).V1
													__local_var_6_196 := ((v3_3).V1).V3
													__local_var_7_197 := (v3_3).V3
													__local_var_8_198 := v2_2
													__local_var_9_199 := ((v3_3).V1).V2
													__local_var_10_200 := (v3_3).V2
													__t211 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_194, __local_var_8_198, __local_var_5_195}), __local_var_9_199, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_196, __local_var_10_200, __local_var_7_197})})
													goto end_branch_211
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
													__local_var_5_205 := (v3_3).V1
													__local_var_6_206 := ((v3_3).V3).V1
													__local_var_7_207 := ((v3_3).V3).V3
													__local_var_8_208 := v2_2
													__local_var_9_209 := (v3_3).V2
													__local_var_10_210 := ((v3_3).V3).V2
													__t211 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_204, __local_var_8_208, __local_var_5_205}), __local_var_9_209, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_206, __local_var_10_210, __local_var_7_207})})
													goto end_branch_211
												}
											}
											{
												__local_var_4_189 := v1_1
												__local_var_5_190 := v3_3
												__local_var_6_191 := v_0
												__local_var_7_192 := v2_2
												__t211 = (&Constructor_Main_Branch{1, __local_var_6_191, __local_var_4_189, __local_var_7_192, __local_var_5_190})
											}
										end_branch_211:
											__t222 = __t211
											goto end_branch_222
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
											__local_var_5_216 := (v3_3).V1
											__local_var_6_217 := ((v3_3).V3).V1
											__local_var_7_218 := ((v3_3).V3).V3
											__local_var_8_219 := v2_2
											__local_var_9_220 := (v3_3).V2
											__local_var_10_221 := ((v3_3).V3).V2
											__t222 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_215, __local_var_8_219, __local_var_5_216}), __local_var_9_220, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_217, __local_var_10_221, __local_var_7_218})})
											goto end_branch_222
										}
									}
									{
										__local_var_4_184 := v1_1
										__local_var_5_185 := v3_3
										__local_var_6_186 := v_0
										__local_var_7_187 := v2_2
										__t222 = (&Constructor_Main_Branch{1, __local_var_6_186, __local_var_4_184, __local_var_7_187, __local_var_5_185})
									}
								end_branch_222:
									__t223 = __t222
									goto end_branch_223
								}
							}
							{
								__local_var_4_13 := v1_1
								__local_var_5_14 := v3_3
								__local_var_6_15 := v_0
								__local_var_7_16 := v2_2
								__t223 = (&Constructor_Main_Branch{1, __local_var_6_15, __local_var_4_13, __local_var_7_16, __local_var_5_14})
							}
						end_branch_223:
							__t265 = __t223
							goto end_branch_265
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
							var __t264 *Constructor_Main_Branch
							{
								var __t_tag_230 *Constructor_Main_Branch = (v3_3).V1
								_ = __t_tag_230
								if __t_tag_230 != nil {
									var __t253 *Constructor_Main_Branch
									{
										var __t_tag_235 uint32 = ((v3_3).V1).V0
										_ = __t_tag_235
										if uint32(__t_tag_235) == 2247809753 {
											__local_var_4_236 := v1_1
											__local_var_5_237 := ((v3_3).V1).V1
											__local_var_6_238 := ((v3_3).V1).V3
											__local_var_7_239 := (v3_3).V3
											__local_var_8_240 := v2_2
											__local_var_9_241 := ((v3_3).V1).V2
											__local_var_10_242 := (v3_3).V2
											__t253 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_236, __local_var_8_240, __local_var_5_237}), __local_var_9_241, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_238, __local_var_10_242, __local_var_7_239})})
											goto end_branch_253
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
											__local_var_5_247 := (v3_3).V1
											__local_var_6_248 := ((v3_3).V3).V1
											__local_var_7_249 := ((v3_3).V3).V3
											__local_var_8_250 := v2_2
											__local_var_9_251 := (v3_3).V2
											__local_var_10_252 := ((v3_3).V3).V2
											__t253 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_246, __local_var_8_250, __local_var_5_247}), __local_var_9_251, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_248, __local_var_10_252, __local_var_7_249})})
											goto end_branch_253
										}
									}
									{
										__local_var_4_231 := v1_1
										__local_var_5_232 := v3_3
										__local_var_6_233 := v_0
										__local_var_7_234 := v2_2
										__t253 = (&Constructor_Main_Branch{1, __local_var_6_233, __local_var_4_231, __local_var_7_234, __local_var_5_232})
									}
								end_branch_253:
									__t264 = __t253
									goto end_branch_264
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
									__local_var_5_258 := (v3_3).V1
									__local_var_6_259 := ((v3_3).V3).V1
									__local_var_7_260 := ((v3_3).V3).V3
									__local_var_8_261 := v2_2
									__local_var_9_262 := (v3_3).V2
									__local_var_10_263 := ((v3_3).V3).V2
									__t264 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_257, __local_var_8_261, __local_var_5_258}), __local_var_9_262, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_259, __local_var_10_263, __local_var_7_260})})
									goto end_branch_264
								}
							}
							{
								__local_var_4_226 := v1_1
								__local_var_5_227 := v3_3
								__local_var_6_228 := v_0
								__local_var_7_229 := v2_2
								__t264 = (&Constructor_Main_Branch{1, __local_var_6_228, __local_var_4_226, __local_var_7_229, __local_var_5_227})
							}
						end_branch_264:
							__t265 = __t264
							goto end_branch_265
						}
					}
					{
						__local_var_4_8 := v1_1
						__local_var_5_9 := v3_3
						__local_var_6_10 := v_0
						__local_var_7_11 := v2_2
						__t265 = (&Constructor_Main_Branch{1, __local_var_6_10, __local_var_4_8, __local_var_7_11, __local_var_5_9})
					}
				end_branch_265:
					__t307 = __t265
					goto end_branch_307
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
					var __t306 *Constructor_Main_Branch
					{
						var __t_tag_272 *Constructor_Main_Branch = (v3_3).V1
						_ = __t_tag_272
						if __t_tag_272 != nil {
							var __t295 *Constructor_Main_Branch
							{
								var __t_tag_277 uint32 = ((v3_3).V1).V0
								_ = __t_tag_277
								if uint32(__t_tag_277) == 2247809753 {
									__local_var_4_278 := v1_1
									__local_var_5_279 := ((v3_3).V1).V1
									__local_var_6_280 := ((v3_3).V1).V3
									__local_var_7_281 := (v3_3).V3
									__local_var_8_282 := v2_2
									__local_var_9_283 := ((v3_3).V1).V2
									__local_var_10_284 := (v3_3).V2
									__t295 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_278, __local_var_8_282, __local_var_5_279}), __local_var_9_283, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_280, __local_var_10_284, __local_var_7_281})})
									goto end_branch_295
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
									__local_var_5_289 := (v3_3).V1
									__local_var_6_290 := ((v3_3).V3).V1
									__local_var_7_291 := ((v3_3).V3).V3
									__local_var_8_292 := v2_2
									__local_var_9_293 := (v3_3).V2
									__local_var_10_294 := ((v3_3).V3).V2
									__t295 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_288, __local_var_8_292, __local_var_5_289}), __local_var_9_293, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_290, __local_var_10_294, __local_var_7_291})})
									goto end_branch_295
								}
							}
							{
								__local_var_4_273 := v1_1
								__local_var_5_274 := v3_3
								__local_var_6_275 := v_0
								__local_var_7_276 := v2_2
								__t295 = (&Constructor_Main_Branch{1, __local_var_6_275, __local_var_4_273, __local_var_7_276, __local_var_5_274})
							}
						end_branch_295:
							__t306 = __t295
							goto end_branch_306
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
							__local_var_5_300 := (v3_3).V1
							__local_var_6_301 := ((v3_3).V3).V1
							__local_var_7_302 := ((v3_3).V3).V3
							__local_var_8_303 := v2_2
							__local_var_9_304 := (v3_3).V2
							__local_var_10_305 := ((v3_3).V3).V2
							__t306 = (&Constructor_Main_Branch{1, uint32(2247809753), (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_4_299, __local_var_8_303, __local_var_5_300}), __local_var_9_304, (&Constructor_Main_Branch{1, uint32(1685833310), __local_var_6_301, __local_var_10_305, __local_var_7_302})})
							goto end_branch_306
						}
					}
					{
						__local_var_4_268 := v1_1
						__local_var_5_269 := v3_3
						__local_var_6_270 := v_0
						__local_var_7_271 := v2_2
						__t306 = (&Constructor_Main_Branch{1, __local_var_6_270, __local_var_4_268, __local_var_7_271, __local_var_5_269})
					}
				end_branch_306:
					__t307 = __t306
					goto end_branch_307
				}
			}
			{
				__local_var_4_4 := v1_1
				__local_var_5_5 := v3_3
				__local_var_6_6 := v_0
				__local_var_7_7 := v2_2
				__t307 = (&Constructor_Main_Branch{1, __local_var_6_6, __local_var_4_4, __local_var_7_7, __local_var_5_5})
			}
		end_branch_307:
			__t308 = __t307
			goto end_branch_308
		}
	}
	{
		__local_var_4_0 := v1_1
		__local_var_5_1 := v3_3
		__local_var_6_2 := v_0
		__local_var_7_3 := v2_2
		__t308 = (&Constructor_Main_Branch{1, __local_var_6_2, __local_var_4_0, __local_var_7_3, __local_var_5_1})
	}
end_branch_308:
	return __t308
}

func Call_Main_leftChild(v_0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	var __t0 *Constructor_Main_Branch
	{
		if v_0 == nil {
			__t0 = (*Constructor_Main_Branch)(nil)
			goto end_branch_0
		}
	}
	{
		if v_0 != nil {
			__t0 = (v_0).V1
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[*Constructor_Main_Branch]("Failed pattern match")
	}
end_branch_0:
	return __t0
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

func Call_Main_descend(v_0 int64, v1_1 *Constructor_Main_Branch) *Constructor_Main_Branch {
	var __t1 *Constructor_Main_Branch
	{
		if v1_1 == nil {
			__t1 = (&Constructor_Main_Branch{1, uint32(2247809753), (*Constructor_Main_Branch)(nil), v_0, (*Constructor_Main_Branch)(nil)})
			goto end_branch_1
		}
	}
	{
		if v1_1 != nil {
			var __t0 *Constructor_Main_Branch
			{
				if (v_0) < ((v1_1).V2) {
					__t0 = Call_Main_rebalance((v1_1).V0, Call_Main_descend(v_0, (v1_1).V1), (v1_1).V2, (v1_1).V3)
					goto end_branch_0
				}
			}
			{
				if (v_0) > ((v1_1).V2) {
					__t0 = Call_Main_rebalance((v1_1).V0, (v1_1).V1, (v1_1).V2, Call_Main_descend(v_0, (v1_1).V3))
					goto end_branch_0
				}
			}
			{
				__t0 = (&Constructor_Main_Branch{1, (v1_1).V0, (v1_1).V1, (v1_1).V2, (v1_1).V3})
			}
		end_branch_0:
			__t1 = __t0
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[*Constructor_Main_Branch]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Call_Main_blacken(v_0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	var __t1 *Constructor_Main_Branch
	{
		if v_0 == nil {
			__t1 = (*Constructor_Main_Branch)(nil)
			goto end_branch_1
		}
	}
	{
		if v_0 != nil {
			var __reuse_0 *Constructor_Main_Branch
			if ((v_0) != (nil)) && (((v_0).V0) == (uint32(1685833310))) {
				__reuse_0 = v_0
			} else {
				__reuse_0 = (&Constructor_Main_Branch{1, uint32(1685833310), (v_0).V1, (v_0).V2, (v_0).V3})
			}
			__t1 = __reuse_0
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[*Constructor_Main_Branch]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Call_Main_put(value_0 int64, tree_1 *Constructor_Main_Branch) *Constructor_Main_Branch {
	return Call_Main_blacken(Call_Main_descend(value_0, tree_1))
}

func Call_Main_build(v_0_loop int64, v1_1_loop int64, v2_2_loop *Constructor_Main_Branch) *Constructor_Main_Branch {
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
		var __t0 *Constructor_Main_Branch
		{
			if (v_0) == (int64(0)) {
				__t0 = v2_2
				goto end_branch_0
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = v1_1
			v2_2_loop = Call_Main_put(gopurs_runtime.IntMul(v_0, v1_1), v2_2)
			continue build
			__t0 = func() *Constructor_Main_Branch { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
	}
}

func Call_Main_graftAndPut(child_0 *Constructor_Main_Branch) *Constructor_Main_Branch {
	return Call_Main_put(int64(5), (&Constructor_Main_Branch{1, uint32(1685833310), child_0, int64(50), (&Constructor_Main_Branch{1, uint32(1685833310), (*Constructor_Main_Branch)(nil), int64(90), (*Constructor_Main_Branch)(nil)})}))
}

func Call_Main_mixed(v_0_loop int64, v1_1_loop *Constructor_Main_Branch) *Constructor_Main_Branch {
mixed:
	for {
		if false {
			continue mixed
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 *Constructor_Main_Branch = v1_1_loop
		_ = v1_1
		var __t0 *Constructor_Main_Branch
		{
			if (v_0) == (int64(0)) {
				__t0 = v1_1
				goto end_branch_0
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = Call_Main_put(gopurs_runtime.IntModPos64(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (47)))) <= ((uint64(2)) << (47)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(v_0, int64(37)), int64(127)), v1_1)
			continue mixed
			__t0 = func() *Constructor_Main_Branch { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
	}
}

func Call_Main_audit(v_0 int64, v1_1 int64, v2_2 *Constructor_Main_Branch) GRec_Main_3152293495 {
	var __t20 struct {
		P_blackHeight int64
		P_size        int64
		P_valid       bool
	}
	{
		if v2_2 == nil {
			__t20 = GRec_Main_3152293495{int64(1), int64(0), true}
			goto end_branch_20
		}
	}
	{
		if v2_2 != nil {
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
			__t20 = GRec_Main_3152293495{__t4, gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(l_4_1.P_size, r_3_0.P_size), int64(1)), __t_and_19}
			goto end_branch_20
		}
	}
	{
		__t20 = gopurs_runtime.Fail[struct {
			P_blackHeight int64
			P_size        int64
			P_valid       bool
		}]("Failed pattern match")
	}
end_branch_20:
	return __t20
}

func Call_Main_check(expectedSize_0 int64, tree_1 *Constructor_Main_Branch) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		result_2_0 := Call_Main_audit(int64(-1000000), int64(1000000), tree_1)
		__local_var_3_1 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{result_2_0.P_valid, true}), gopurs_runtime.Value{})
		_ = __local_var_3_1
		var __t_and_4 bool = false
		if tree_1 != nil {
			var __t_tag_3 uint32 = (tree_1).V0
			_ = __t_tag_3
			__t_and_4 = (uint32(__t_tag_3) == 2247809753)
		}
		__local_var_4_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{__t_and_4, false}), gopurs_runtime.Value{})
		_ = __local_var_4_2
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", struct {
			P_actual   int64
			P_expected int64
		}{result_2_0.P_size, expectedSize_0}), gopurs_runtime.Value{})
	})
}

func Call_Main_snapshots(v_0 int64, v1_1 *Constructor_Main_Branch) gopurs_runtime.Value {
	var __t12 gopurs_runtime.Value
	{
		if (v_0) == (int64(0)) {
			__t12 = Call_Main_check(int64(32), v1_1)
			goto end_branch_12
		}
	}
	{
		__t12 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_2_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(v1_1)})
			__local_var_3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
			refRd_st_3 := gopurs_runtime.AsEffectRef(__local_var_3_1)
			refRd_st_3.Mu.Lock()
			refRd_val_3 := refRd_st_3.Val
			refRd_st_3.Mu.Unlock()
			__local_var_4_2 := refRd_val_3
			__local_var_5_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_4_2))))
			refRd_st_6 := gopurs_runtime.AsEffectRef(__local_var_5_4)
			refRd_st_6.Mu.Lock()
			refRd_val_6 := refRd_st_6.Val
			refRd_st_6.Mu.Unlock()
			__local_var_6_5 := refRd_val_6
			__local_var_7_7 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(v_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_4_2)))})
			refRd_st_9 := gopurs_runtime.AsEffectRef(__local_var_7_7)
			refRd_st_9.Mu.Lock()
			refRd_val_9 := refRd_st_9.Val
			refRd_st_9.Mu.Unlock()
			__local_var_8_8 := refRd_val_9
			__local_var_9_10 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.IntSub(int64(33), v_0), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_8_8)), gopurs_runtime.Value{})
			_ = __local_var_9_10
			__local_var_10_11 := gopurs_runtime.Apply(Call_Main_snapshots(gopurs_runtime.IntSub(v_0, int64(1)), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_8_8)), gopurs_runtime.Value{})
			_ = __local_var_10_11
			return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_4_2)), __local_var_6_5.StrVal()}), gopurs_runtime.Value{})
		})
	}
end_branch_12:
	return __t12
}

//go:noinline
func Call_Main_three(a_0 int64, b_1 int64, c_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__callback_fn_1 := Get_Effect_Ref__new()
		__callback_arg_2 := GRec_Main_1914836579{a_0, b_1, c_2}
		__local_var_3_0 := func(__native_callback func(GRec_Main_1914836579) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_2)
			}
			return gopurs_runtime.Apply(__callback_fn_1, BoxRec_Main_1914836579(__callback_arg_2))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1914836579) gopurs_runtime.Value](__callback_fn_1))
		__local_var_4_3 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		refRd_st_5 := gopurs_runtime.AsEffectRef(__local_var_4_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		__local_var_5_4 := refRd_val_5
		__local_var_6_6 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2447690122, UnsafePtr: unsafe.Pointer(Call_Main_put(gopurs_runtime.RecordGet(__local_var_5_4, "c").IntVal, Call_Main_put(gopurs_runtime.RecordGet(__local_var_5_4, "b").IntVal, Call_Main___gopurs_owned_put_0(gopurs_runtime.RecordGet(__local_var_5_4, "a").IntVal, (*Constructor_Main_Branch)(nil)))))})
		refRd_st_8 := gopurs_runtime.AsEffectRef(__local_var_6_6)
		refRd_st_8.Mu.Lock()
		refRd_val_8 := refRd_st_8.Val
		refRd_st_8.Mu.Unlock()
		__local_var_7_7 := refRd_val_8
		__local_var_8_9 := gopurs_runtime.Apply(Call_Main_check(int64(3), gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_7_7)), gopurs_runtime.Value{})
		_ = __local_var_8_9
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Branch](__local_var_7_7)), "B2(B1(E)(E))(B3(E)(E))"}), gopurs_runtime.Value{})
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
