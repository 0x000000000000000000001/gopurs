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

var cache_Main_eqEither gopurs_runtime.Value
var once_Main_eqEither sync.Once

func Get_Main_eqEither() gopurs_runtime.Value {
	once_Main_eqEither.Do(func() {
		cache_Main_eqEither = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if x_0.Type == 9 && x_0.IntVal == 3711209382 {
					__t0 = gopurs_runtime.Bool((y_1.Type == 9 && y_1.IntVal == 3711209382) && (((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.StrVal()) == ((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.StrVal())))
					goto end_branch_0
				}
			}
			__t0 = Call_Main___gopurs_cold_branch_0(x_0, y_1)
		end_branch_0:
			return __t0
		})}))}
	})
	return cache_Main_eqEither
}

var cache_Main_showEither gopurs_runtime.Value
var once_Main_showEither sync.Once

func Get_Main_showEither() gopurs_runtime.Value {
	once_Main_showEither.Do(func() {
		cache_Main_showEither = func() gopurs_runtime.Value {
			__local_var_0_0 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V1.IntVal)), ")"))
			})))))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 3711209382 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0.StrVal()), ")"))
						goto end_branch_1
					}
				}
				{
					if v_1.Type == 9 && v_1.IntVal == 2465973597 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right (fromFoldable ", gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Apply(Get_Foreign_Object_toArray(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0)).StrVal(), "))"))
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})}))}
		}()
	})
	return cache_Main_showEither
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main_eqArray
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}
	})
	return cache_Main_showArray
}

var cache_Main_eqMaybe gopurs_runtime.Value
var once_Main_eqMaybe sync.Once

func Get_Main_eqMaybe() gopurs_runtime.Value {
	once_Main_eqMaybe.Do(func() {
		cache_Main_eqMaybe = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3960201844_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.Bool((y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr == nil))
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Bool((x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr != nil) && ((y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(x_0.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(y_1.UnsafePtr).V0.IntVal))))
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main_eqMaybe
}

var cache_Main_showMaybe gopurs_runtime.Value
var once_Main_showMaybe sync.Once

func Get_Main_showMaybe() gopurs_runtime.Value {
	once_Main_showMaybe.Do(func() {
		cache_Main_showMaybe = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_0.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main_showMaybe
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
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.StringArray([]string{}))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		input_2_2 := func() gopurs_runtime.Value {
			objFromArr_src_3 := []*Constructor_Data_Tuple_Tuple[string, int64]{(&Constructor_Data_Tuple_Tuple[string, int64]{1, "a", int64(3)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "b", int64(7)})}
			objFromArr_dst_3 := gopurs_runtime.NewObjectTable(len(objFromArr_src_3), true)
			for _, objFromArr_item_3 := range objFromArr_src_3 {
				objFromArr_dst_3.SetInt(objFromArr_item_3.V0, objFromArr_item_3.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_3)
		}()
		__local_var_3_4 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4253721958("", GRec_Main_29701614{gopurs_runtime.Apply(Call_Main_run(__local_var_1_1), input_2_2), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
			objFromArr_src_5 := []*Constructor_Data_Tuple_Tuple[string, int64]{(&Constructor_Data_Tuple_Tuple[string, int64]{1, "a", int64(6)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "b", int64(14)})}
			objFromArr_dst_5 := gopurs_runtime.NewObjectTable(len(objFromArr_src_5), true)
			for _, objFromArr_item_5 := range objFromArr_src_5 {
				objFromArr_dst_5.SetInt(objFromArr_item_5.V0, objFromArr_item_5.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_5)
		}()})}}), gopurs_runtime.Value{})
		_ = __local_var_3_4
		refRd_st_8 := gopurs_runtime.AsEffectRef(__local_var_1_1)
		refRd_st_8.Mu.Lock()
		refRd_val_8 := refRd_st_8.Val
		refRd_st_8.Mu.Unlock()
		__local_var_4_7 := refRd_val_8
		__local_var_4_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4294120134("", GRec_Main_1325180814{gopurs_runtime.BorrowStringArray(__local_var_4_7), []string{"a", "b"}}), gopurs_runtime.Value{})
		_ = __local_var_4_6
		refWr_st_10 := gopurs_runtime.AsEffectRef(__local_var_1_1)
		refWr_st_10.Mu.Lock()
		refWr_st_10.Val = gopurs_runtime.StringArray([]string{})
		refWr_st_10.Mu.Unlock()
		__local_var_6_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4253721958("", GRec_Main_29701614{gopurs_runtime.Apply(Call_Main_run(__local_var_1_1), func() gopurs_runtime.Value {
			objFromArr_src_12 := []*Constructor_Data_Tuple_Tuple[string, int64]{(&Constructor_Data_Tuple_Tuple[string, int64]{1, "a", int64(-1)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "b", int64(8)}), (&Constructor_Data_Tuple_Tuple[string, int64]{1, "c", int64(-2)})}
			objFromArr_dst_12 := gopurs_runtime.NewObjectTable(len(objFromArr_src_12), true)
			for _, objFromArr_item_12 := range objFromArr_src_12 {
				objFromArr_dst_12.SetInt(objFromArr_item_12.V0, objFromArr_item_12.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_12)
		}()), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.StrWithCodeUnits("a", 1)})}}), gopurs_runtime.Value{})
		_ = __local_var_6_11
		refRd_st_15 := gopurs_runtime.AsEffectRef(__local_var_1_1)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		__local_var_7_14 := refRd_val_15
		__local_var_7_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4294120134("", GRec_Main_1325180814{gopurs_runtime.BorrowStringArray(__local_var_7_14), []string{"a", "b", "c"}}), gopurs_runtime.Value{})
		_ = __local_var_7_13
		refWr_st_17 := gopurs_runtime.AsEffectRef(__local_var_1_1)
		refWr_st_17.Mu.Lock()
		refWr_st_17.Val = gopurs_runtime.StringArray([]string{})
		refWr_st_17.Mu.Unlock()
		__local_var_9_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4253721958("", GRec_Main_29701614{gopurs_runtime.Apply(Call_Main_run(__local_var_1_1), Get_Foreign_Object_empty()), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: Get_Foreign_Object_empty()})}}), gopurs_runtime.Value{})
		_ = __local_var_9_18
		refRd_st_21 := gopurs_runtime.AsEffectRef(__local_var_1_1)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		__local_var_10_20 := refRd_val_21
		__local_var_10_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4294120134("", GRec_Main_1325180814{gopurs_runtime.BorrowStringArray(__local_var_10_20), []string{}}), gopurs_runtime.Value{})
		_ = __local_var_10_19
		__local_var_11_22 := gopurs_runtime.NewEffectRef(Call_Main_partial(__local_var_1_1, int64(10)))
		refRd_st_25 := gopurs_runtime.AsEffectRef(__local_var_1_1)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		__local_var_12_24 := refRd_val_25
		__local_var_12_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4294120134("", GRec_Main_1325180814{gopurs_runtime.BorrowStringArray(__local_var_12_24), []string{"capture"}}), gopurs_runtime.Value{})
		_ = __local_var_12_23
		refRd_st_27 := gopurs_runtime.AsEffectRef(__local_var_11_22)
		refRd_st_27.Mu.Lock()
		refRd_val_27 := refRd_st_27.Val
		refRd_st_27.Mu.Unlock()
		__local_var_13_26 := refRd_val_27
		__local_var_14_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4253721958("", GRec_Main_29701614{gopurs_runtime.Apply(__local_var_13_26, Call_Foreign_Object_singleton__2569136781("a", int64(3))), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: Call_Foreign_Object_singleton__2569136781("a", int64(13))})}}), gopurs_runtime.Value{})
		_ = __local_var_14_28
		__local_var_15_29 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4253721958("", GRec_Main_29701614{gopurs_runtime.Apply(__local_var_13_26, Call_Foreign_Object_singleton__2569136781("a", int64(7))), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: Call_Foreign_Object_singleton__2569136781("a", int64(17))})}}), gopurs_runtime.Value{})
		_ = __local_var_15_29
		refRd_st_32 := gopurs_runtime.AsEffectRef(__local_var_1_1)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		__local_var_16_31 := refRd_val_32
		__local_var_16_30 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4294120134("", GRec_Main_1325180814{gopurs_runtime.BorrowStringArray(__local_var_16_31), []string{"capture"}}), gopurs_runtime.Value{})
		_ = __local_var_16_30
		__local_var_17_33 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1573067846("", struct {
			P_actual   *Constructor_Data_Maybe_Just[int64]
			P_expected *Constructor_Data_Maybe_Just[int64]
		}{func() *Constructor_Data_Maybe_Just[int64] {
			_v := func(_m gopurs_runtime.Value, _k string) struct {
				V0 gopurs_runtime.Value
				V1 bool
			} { _v, _ok := gopurs_runtime.ObjectLookup(_m, _k); return struct {
				V0 gopurs_runtime.Value
				V1 bool
			}{_v, _ok} }(input_2_2, "a")
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[int64]{Rc: 1, V0: _v.V0.IntVal}
			}
			return nil
		}(), (&Constructor_Data_Maybe_Just[int64]{1, int64(3)})}), gopurs_runtime.Value{})
		_ = __local_var_17_33
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Bool((cold_arg_0.Type == 9 && cold_arg_0.IntVal == 2465973597) && ((cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((Call_Foreign_Object_isSubmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0)) && (Call_Foreign_Object_isSubmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0)))))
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
		var __t3 gopurs_runtime.Value
		{
			if (observed_3_2) < (int64(0)) {
				__t3 = gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: key_1})}
				goto end_branch_3
			}
		}
		{
			__t3 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(observed_3_2, int64(2)))})}
		}
	end_branch_3:
		return __t3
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
		_ = traverseObjectEither_output_5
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
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Any(traverseObjectEither_output_5)})}
	})
}

func Call_Main_partial(calls_0 gopurs_runtime.Value, offset_1 int64) gopurs_runtime.Value {
	captured_2_0 := Call_Main_track(calls_0, "capture", offset_1)
	_ = captured_2_0
	traverseObjectEither_arg_1 := gopurs_runtime.Value{Type: 9, IntVal: 2078610234, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Foreign_Object_traversableWithIndexObject()))}
	_ = traverseObjectEither_arg_1
	traverseObjectEither_arg_2 := Get_Data_Either_applicativeEither()
	_ = traverseObjectEither_arg_2
	traverseObjectEither_arg_3 := func(v_3 gopurs_runtime.Value, value_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(gopurs_runtime.IntAdd(value_4.IntVal, captured_2_0))})}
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
		_ = traverseObjectEither_output_4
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
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Any(traverseObjectEither_output_4)})}
	})
}

func Rebox_Main_1812164904_3467869399(in *Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_TraversableWithIndex_TraversableWithIndex[string, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_TraversableWithIndex_TraversableWithIndex[string, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1953100407_1386611502(in *Constructor_Data_Show_Show[[]string]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2818770644_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func Rebox_Main_3960201844_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[int64]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("show")
