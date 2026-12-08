package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sort "sort"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1325180814 = struct {
	P_actual   []string
	P_expected []string
}

type GRec_Main_29701614 = struct {
	P_actual   gopurs_runtime.Value
	P_expected gopurs_runtime.Value
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatArray()
}

var cache_Main_pure gopurs_runtime.Value
var once_Main_pure sync.Once

func Get_Main_pure() gopurs_runtime.Value {
	once_Main_pure.Do(func() {
		cache_Main_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Main_pure
}

var cache_Main_traverseWithIndex gopurs_runtime.Value
var once_Main_traverseWithIndex sync.Once

func Get_Main_traverseWithIndex() gopurs_runtime.Value {
	once_Main_traverseWithIndex.Do(func() {
		cache_Main_traverseWithIndex = func() gopurs_runtime.Value {
			traverseObjectEither_arg_0 := gopurs_runtime.Value{Type: 9, IntVal: 2078610234, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Foreign_Object_traversableWithIndexObject()))}
			_ = traverseObjectEither_arg_0
			traverseObjectEither_arg_1 := Get_Data_Either_applicativeEither()
			_ = traverseObjectEither_arg_1
			return gopurs_runtime.Func2(func(traverseObjectEither_callback_2 gopurs_runtime.Value, traverseObjectEither_input_2 gopurs_runtime.Value) gopurs_runtime.Value {
				traverseObjectEither_values_2 := gopurs_runtime.UnboxObject(traverseObjectEither_input_2)
				traverseObjectEither_keys_2 := make([]string, 0, len(traverseObjectEither_values_2))
				for traverseObjectEither_key_2 := range traverseObjectEither_values_2 {
					traverseObjectEither_keys_2 = append(traverseObjectEither_keys_2, traverseObjectEither_key_2)
				}
				sort.Strings(traverseObjectEither_keys_2)
				traverseObjectEither_output_2 := make(map[string]any, len(traverseObjectEither_values_2))
				traverseObjectEither_firstError_2 := gopurs_runtime.Value{}
				traverseObjectEither_failed_2 := false
				for _, traverseObjectEither_key_2 := range traverseObjectEither_keys_2 {
					traverseObjectEither_result_2 := gopurs_runtime.Apply2(traverseObjectEither_callback_2, gopurs_runtime.Str(traverseObjectEither_key_2), gopurs_runtime.Box((traverseObjectEither_values_2)[traverseObjectEither_key_2]))
					if traverseObjectEither_result_2.Type == 9 && traverseObjectEither_result_2.IntVal == 2465973597 {
						traverseObjectEither_output_2[traverseObjectEither_key_2] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseObjectEither_result_2.UnsafePtr).V0
					} else {
						if traverseObjectEither_result_2.Type == 9 && traverseObjectEither_result_2.IntVal == 3711209382 {
							if !(traverseObjectEither_failed_2) {
								traverseObjectEither_firstError_2 = traverseObjectEither_result_2
								traverseObjectEither_failed_2 = true
							}
						} else {
							panic("Failed pattern match")
						}
					}
				}
				if traverseObjectEither_failed_2 {
					return traverseObjectEither_firstError_2
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Any(traverseObjectEither_output_2)}))}
			})
		}()
	})
	return cache_Main_traverseWithIndex
}

func Get_Main_lessThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThan(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

func Get_Main_mul() gopurs_runtime.Value {
	return Get_Data_Semiring_intMul()
}

var cache_Main_traverseWithIndex1 gopurs_runtime.Value
var once_Main_traverseWithIndex1 sync.Once

func Get_Main_traverseWithIndex1() gopurs_runtime.Value {
	once_Main_traverseWithIndex1.Do(func() {
		cache_Main_traverseWithIndex1 = func() gopurs_runtime.Value {
			traverseObjectEither_arg_0 := gopurs_runtime.Value{Type: 9, IntVal: 2078610234, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Foreign_Object_traversableWithIndexObject()))}
			_ = traverseObjectEither_arg_0
			traverseObjectEither_arg_1 := Get_Data_Either_applicativeEither()
			_ = traverseObjectEither_arg_1
			return gopurs_runtime.Func2(func(traverseObjectEither_callback_2 gopurs_runtime.Value, traverseObjectEither_input_2 gopurs_runtime.Value) gopurs_runtime.Value {
				traverseObjectEither_values_2 := gopurs_runtime.UnboxObject(traverseObjectEither_input_2)
				traverseObjectEither_keys_2 := make([]string, 0, len(traverseObjectEither_values_2))
				for traverseObjectEither_key_2 := range traverseObjectEither_values_2 {
					traverseObjectEither_keys_2 = append(traverseObjectEither_keys_2, traverseObjectEither_key_2)
				}
				sort.Strings(traverseObjectEither_keys_2)
				traverseObjectEither_output_2 := make(map[string]any, len(traverseObjectEither_values_2))
				traverseObjectEither_firstError_2 := gopurs_runtime.Value{}
				traverseObjectEither_failed_2 := false
				for _, traverseObjectEither_key_2 := range traverseObjectEither_keys_2 {
					traverseObjectEither_result_2 := gopurs_runtime.Apply2(traverseObjectEither_callback_2, gopurs_runtime.Str(traverseObjectEither_key_2), gopurs_runtime.Box((traverseObjectEither_values_2)[traverseObjectEither_key_2]))
					if traverseObjectEither_result_2.Type == 9 && traverseObjectEither_result_2.IntVal == 2465973597 {
						traverseObjectEither_output_2[traverseObjectEither_key_2] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseObjectEither_result_2.UnsafePtr).V0
					} else {
						if traverseObjectEither_result_2.Type == 9 && traverseObjectEither_result_2.IntVal == 3711209382 {
							if !(traverseObjectEither_failed_2) {
								traverseObjectEither_firstError_2 = traverseObjectEither_result_2
								traverseObjectEither_failed_2 = true
							}
						} else {
							panic("Failed pattern match")
						}
					}
				}
				if traverseObjectEither_failed_2 {
					return traverseObjectEither_firstError_2
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Any(traverseObjectEither_output_2)}))}
			})
		}()
	})
	return cache_Main_traverseWithIndex1
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_fromFoldable() gopurs_runtime.Value {
	return Get_Foreign_Object_fromFoldable__3869353495()
}

var cache_Main_discard1 gopurs_runtime.Value
var once_Main_discard1 sync.Once

func Get_Main_discard1() gopurs_runtime.Value {
	once_Main_discard1.Do(func() {
		cache_Main_discard1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard1
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__3596056405()
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2813600053()
}

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate(a_0_box.IntVal))
	})
}

var cache_Main_bind1 gopurs_runtime.Value
var once_Main_bind1 sync.Once

func Get_Main_bind1() gopurs_runtime.Value {
	once_Main_bind1.Do(func() {
		cache_Main_bind1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind1
}

var cache_Main_bind2 gopurs_runtime.Value
var once_Main_bind2 sync.Once

func Get_Main_bind2() gopurs_runtime.Value {
	once_Main_bind2.Do(func() {
		cache_Main_bind2 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind2
}

func Get_Main_assertEqual2() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__374790306()
}

func Get_Main_track() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(calls_0_box gopurs_runtime.Value, key_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_track(calls_0_box, key_1_box.StrVal(), value_2_box.IntVal))
	})
}

func Get_Main_run() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_run)
}

func Get_Main_partial() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(calls_0_box gopurs_runtime.Value, offset_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_partial(calls_0_box, offset_1_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		calls_0_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		input_1_1 := func() gopurs_runtime.Value {
			objFromArr_src_2 := []*Constructor_Data_Tuple_Tuple[string, int64]{(&Constructor_Data_Tuple_Tuple[string, int64]{1, "a", int64(3)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "b", int64(7)})}
			objFromArr_dst_2 := gopurs_runtime.NewObjectTable(len(objFromArr_src_2), true)
			for _, objFromArr_item_2 := range objFromArr_src_2 {
				objFromArr_dst_2.SetInt(objFromArr_item_2.V0, objFromArr_item_2.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_2)
		}()
		_dollar___unused_2_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__3596056405(GRec_Main_29701614{gopurs_runtime.Apply(Call_Main_run(calls_0_0), input_1_1), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
			objFromArr_src_4 := []*Constructor_Data_Tuple_Tuple[string, int64]{(&Constructor_Data_Tuple_Tuple[string, int64]{1, "a", int64(6)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "b", int64(14)})}
			objFromArr_dst_4 := gopurs_runtime.NewObjectTable(len(objFromArr_src_4), true)
			for _, objFromArr_item_4 := range objFromArr_src_4 {
				objFromArr_dst_4.SetInt(objFromArr_item_4.V0, objFromArr_item_4.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_4)
		}()}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		refRd_st_7 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		actual_3_6 := refRd_val_7
		_dollar___unused_3_5 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1268761764((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())}), "", GRec_Main_1325180814{gopurs_runtime.BorrowStringArray(actual_3_6), []string{"a", "b"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_5
		refWr_st_9 := gopurs_runtime.AsEffectRef(calls_0_0)
		refWr_st_9.Mu.Lock()
		refWr_st_9.Val = gopurs_runtime.StringArray([]string{})
		refWr_st_9.Mu.Unlock()
		_dollar___unused_5_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__3596056405(GRec_Main_29701614{gopurs_runtime.Apply(Call_Main_run(calls_0_0), func() gopurs_runtime.Value {
			objFromArr_src_11 := []*Constructor_Data_Tuple_Tuple[string, int64]{(&Constructor_Data_Tuple_Tuple[string, int64]{1, "a", int64(-1)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "b", int64(8)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "c", int64(-2)})}
			objFromArr_dst_11 := gopurs_runtime.NewObjectTable(len(objFromArr_src_11), true)
			for _, objFromArr_item_11 := range objFromArr_src_11 {
				objFromArr_dst_11.SetInt(objFromArr_item_11.V0, objFromArr_item_11.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_11)
		}()), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.StrWithCodeUnits("a", 1)}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_10
		refRd_st_14 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_14.Mu.Lock()
		refRd_val_14 := refRd_st_14.Val
		refRd_st_14.Mu.Unlock()
		actual_6_13 := refRd_val_14
		_dollar___unused_6_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1268761764((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())}), "", GRec_Main_1325180814{gopurs_runtime.BorrowStringArray(actual_6_13), []string{"a", "b", "c"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_12
		refWr_st_16 := gopurs_runtime.AsEffectRef(calls_0_0)
		refWr_st_16.Mu.Lock()
		refWr_st_16.Val = gopurs_runtime.StringArray([]string{})
		refWr_st_16.Mu.Unlock()
		_dollar___unused_8_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__3596056405(GRec_Main_29701614{gopurs_runtime.Apply(Call_Main_run(calls_0_0), Get_Foreign_Object_empty()), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: Get_Foreign_Object_empty()}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_17
		refRd_st_20 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		actual_9_19 := refRd_val_20
		_dollar___unused_9_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1268761764((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())}), "", GRec_Main_1325180814{gopurs_runtime.BorrowStringArray(actual_9_19), []string{}}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_18
		held_10_21 := gopurs_runtime.NewEffectRef(Call_Main_partial(calls_0_0, int64(10)))
		refRd_st_24 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_24.Mu.Lock()
		refRd_val_24 := refRd_st_24.Val
		refRd_st_24.Mu.Unlock()
		actual_11_23 := refRd_val_24
		_dollar___unused_11_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1268761764((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())}), "", GRec_Main_1325180814{gopurs_runtime.BorrowStringArray(actual_11_23), []string{"capture"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_22
		refRd_st_26 := gopurs_runtime.AsEffectRef(held_10_21)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		callback_12_25 := refRd_val_26
		_dollar___unused_13_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__3596056405(GRec_Main_29701614{gopurs_runtime.Apply(callback_12_25, Call_Foreign_Object_singleton__2569136781("a", int64(3))), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: Call_Foreign_Object_singleton__2569136781("a", int64(13))}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_27
		_dollar___unused_14_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__3596056405(GRec_Main_29701614{gopurs_runtime.Apply(callback_12_25, Call_Foreign_Object_singleton__2569136781("a", int64(7))), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: Call_Foreign_Object_singleton__2569136781("a", int64(17))}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_28
		refRd_st_31 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_31.Mu.Lock()
		refRd_val_31 := refRd_st_31.Val
		refRd_st_31.Mu.Unlock()
		actual_15_30 := refRd_val_31
		_dollar___unused_15_29 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1268761764((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())}), "", GRec_Main_1325180814{gopurs_runtime.BorrowStringArray(actual_15_30), []string{"capture"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_29
		_dollar___unused_16_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__374790306(struct {
			P_actual   *Constructor_Data_Maybe_Just[int64]
			P_expected *Constructor_Data_Maybe_Just[int64]
		}{func() *Constructor_Data_Maybe_Just[int64] {
			_v := func(_m gopurs_runtime.Value, _k string) struct {
				V0 gopurs_runtime.Value
				V1 bool
			} { _v, _ok := gopurs_runtime.ObjectLookup(_m, _k); return struct {
				V0 gopurs_runtime.Value
				V1 bool
			}{_v, _ok} }(input_1_1, "a")
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[int64]{Rc: 1, V0: _v.V0.IntVal}
			}
			return nil
		}(), (&Constructor_Data_Maybe_Just[int64]{1, int64(3)})}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_32
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_lessThan(a1_0 int64, a2_1 int64) bool {
	return (a1_0) < (a2_1)
}

func Call_Main_negate(a_0 int64) int64 {
	return gopurs_runtime.IntNegate(a_0)
}

func Call_Main_track(calls_0 gopurs_runtime.Value, key_1 string, value_2 int64) int64 {
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.StringArray([]string{key_1}))
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return gopurs_runtime.Int(value_2)
	})).IntVal
}

func Call_Main_run(calls_0 gopurs_runtime.Value) gopurs_runtime.Value {
	traverseObjectEither_arg_0 := gopurs_runtime.Value{Type: 9, IntVal: 2078610234, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Foreign_Object_traversableWithIndexObject()))}
	_ = traverseObjectEither_arg_0
	traverseObjectEither_arg_1 := Get_Data_Either_applicativeEither()
	_ = traverseObjectEither_arg_1
	traverseObjectEither_arg_4 := func(key_1 gopurs_runtime.Value, value_2 gopurs_runtime.Value) gopurs_runtime.Value {
		observed_3_2 := Call_Main_track(calls_0, key_1.StrVal(), value_2.IntVal)
		_ = observed_3_2
		{
			if (observed_3_2) < (int64(0)) {
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: key_1}))}
			}
		}
		{
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(observed_3_2, int64(2)))}))}
		}
	}
	_ = traverseObjectEither_arg_4
	return gopurs_runtime.Func(func(traverseObjectEither_input_5 gopurs_runtime.Value) gopurs_runtime.Value {
		traverseObjectEither_values_5 := gopurs_runtime.UnboxObject(traverseObjectEither_input_5)
		traverseObjectEither_keys_5 := make([]string, 0, len(traverseObjectEither_values_5))
		for traverseObjectEither_key_5 := range traverseObjectEither_values_5 {
			traverseObjectEither_keys_5 = append(traverseObjectEither_keys_5, traverseObjectEither_key_5)
		}
		sort.Strings(traverseObjectEither_keys_5)
		traverseObjectEither_output_5 := make(map[string]any, len(traverseObjectEither_values_5))
		traverseObjectEither_firstError_5 := gopurs_runtime.Value{}
		traverseObjectEither_failed_5 := false
		for _, traverseObjectEither_key_5 := range traverseObjectEither_keys_5 {
			traverseObjectEither_result_5 := traverseObjectEither_arg_4(gopurs_runtime.Str(traverseObjectEither_key_5), gopurs_runtime.Box((traverseObjectEither_values_5)[traverseObjectEither_key_5]))
			if traverseObjectEither_result_5.Type == 9 && traverseObjectEither_result_5.IntVal == 2465973597 {
				traverseObjectEither_output_5[traverseObjectEither_key_5] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseObjectEither_result_5.UnsafePtr).V0
			} else {
				if traverseObjectEither_result_5.Type == 9 && traverseObjectEither_result_5.IntVal == 3711209382 {
					if !(traverseObjectEither_failed_5) {
						traverseObjectEither_firstError_5 = traverseObjectEither_result_5
						traverseObjectEither_failed_5 = true
					}
				} else {
					panic("Failed pattern match")
				}
			}
		}
		if traverseObjectEither_failed_5 {
			return traverseObjectEither_firstError_5
		}
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Any(traverseObjectEither_output_5)}))}
	})
}

func Call_Main_partial(calls_0 gopurs_runtime.Value, offset_1 int64) gopurs_runtime.Value {
	captured_2_0 := Call_Main_track(calls_0, "capture", offset_1)
	traverseObjectEither_arg_1 := gopurs_runtime.Value{Type: 9, IntVal: 2078610234, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Foreign_Object_traversableWithIndexObject()))}
	_ = traverseObjectEither_arg_1
	traverseObjectEither_arg_2 := Get_Data_Either_applicativeEither()
	_ = traverseObjectEither_arg_2
	traverseObjectEither_arg_3 := func(v_3 gopurs_runtime.Value, value_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(gopurs_runtime.IntAdd(value_4.IntVal, captured_2_0))}))}
	}
	_ = traverseObjectEither_arg_3
	return gopurs_runtime.Func(func(traverseObjectEither_input_4 gopurs_runtime.Value) gopurs_runtime.Value {
		traverseObjectEither_values_4 := gopurs_runtime.UnboxObject(traverseObjectEither_input_4)
		traverseObjectEither_keys_4 := make([]string, 0, len(traverseObjectEither_values_4))
		for traverseObjectEither_key_4 := range traverseObjectEither_values_4 {
			traverseObjectEither_keys_4 = append(traverseObjectEither_keys_4, traverseObjectEither_key_4)
		}
		sort.Strings(traverseObjectEither_keys_4)
		traverseObjectEither_output_4 := make(map[string]any, len(traverseObjectEither_values_4))
		traverseObjectEither_firstError_4 := gopurs_runtime.Value{}
		traverseObjectEither_failed_4 := false
		for _, traverseObjectEither_key_4 := range traverseObjectEither_keys_4 {
			traverseObjectEither_result_4 := traverseObjectEither_arg_3(gopurs_runtime.Str(traverseObjectEither_key_4), gopurs_runtime.Box((traverseObjectEither_values_4)[traverseObjectEither_key_4]))
			if traverseObjectEither_result_4.Type == 9 && traverseObjectEither_result_4.IntVal == 2465973597 {
				traverseObjectEither_output_4[traverseObjectEither_key_4] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseObjectEither_result_4.UnsafePtr).V0
			} else {
				if traverseObjectEither_result_4.Type == 9 && traverseObjectEither_result_4.IntVal == 3711209382 {
					if !(traverseObjectEither_failed_4) {
						traverseObjectEither_firstError_4 = traverseObjectEither_result_4
						traverseObjectEither_failed_4 = true
					}
				} else {
					panic("Failed pattern match")
				}
			}
		}
		if traverseObjectEither_failed_4 {
			return traverseObjectEither_firstError_4
		}
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Any(traverseObjectEither_output_4)}))}
	})
}

func Rebox_Main_1812164904_3467869399(in *Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_TraversableWithIndex_TraversableWithIndex[string, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_TraversableWithIndex_TraversableWithIndex[string, gopurs_runtime.Value])(unsafe.Pointer(in))
}
