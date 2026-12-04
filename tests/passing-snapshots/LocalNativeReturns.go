package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2044994929 = struct {
	P_keep  bool
	P_value int64
}

type GRec_Main_3260557358 = struct {
	P_actual   *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]
	P_expected *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]
}

type GRec_Main_3315166702 = struct {
	P_actual   GRec_Main_2044994929
	P_expected GRec_Main_2044994929
}

var cache_Main_eqRec gopurs_runtime.Value
var once_Main_eqRec sync.Once

func Get_Main_eqRec() gopurs_runtime.Value {
	once_Main_eqRec.Do(func() {
		cache_Main_eqRec = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main_eqRec
}

var cache_Main_valueIsSymbol gopurs_runtime.Value
var once_Main_valueIsSymbol sync.Once

func Get_Main_valueIsSymbol() gopurs_runtime.Value {
	once_Main_valueIsSymbol.Do(func() {
		cache_Main_valueIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("value", 5)
		}))
	})
	return cache_Main_valueIsSymbol
}

var cache_Main_keepIsSymbol gopurs_runtime.Value
var once_Main_keepIsSymbol sync.Once

func Get_Main_keepIsSymbol() gopurs_runtime.Value {
	once_Main_keepIsSymbol.Do(func() {
		cache_Main_keepIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("keep", 4)
		}))
	})
	return cache_Main_keepIsSymbol
}

var cache_Main_eqRowCons gopurs_runtime.Value
var once_Main_eqRowCons sync.Once

func Get_Main_eqRowCons() gopurs_runtime.Value {
	once_Main_eqRowCons.Do(func() {
		cache_Main_eqRowCons = func() gopurs_runtime.Value {
			orig := struct {
				P_eqRecord gopurs_runtime.Value
			}{gopurs_runtime.Func3(func(v_0 gopurs_runtime.Value, ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_1, "keep").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "keep").IntVal) != (0))) && ((gopurs_runtime.RecordGet(ra_1, "value").IntVal) == (gopurs_runtime.RecordGet(rb_2, "value").IntVal)))
			})}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_eqRecord)
		}()
	})
	return cache_Main_eqRowCons
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2988572624_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_2044994929]{1, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_0, "keep").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_1, "keep").IntVal) != (0))) && ((gopurs_runtime.RecordGet(ra_0, "value").IntVal) == (gopurs_runtime.RecordGet(rb_1, "value").IntVal)))
		})})))}
	})
	return cache_Main_eqRec1
}

var cache_Main_showRecord gopurs_runtime.Value
var once_Main_showRecord sync.Once

func Get_Main_showRecord() gopurs_runtime.Value {
	once_Main_showRecord.Do(func() {
		cache_Main_showRecord = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main_showRecord
}

var cache_Main_showRecordFieldsCons gopurs_runtime.Value
var once_Main_showRecordFieldsCons sync.Once

func Get_Main_showRecordFieldsCons() gopurs_runtime.Value {
	once_Main_showRecordFieldsCons.Do(func() {
		cache_Main_showRecordFieldsCons = Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})
	})
	return cache_Main_showRecordFieldsCons
}

var cache_Main_showRecord1 gopurs_runtime.Value
var once_Main_showRecord1 sync.Once

func Get_Main_showRecord1() gopurs_runtime.Value {
	once_Main_showRecord1.Do(func() {
		cache_Main_showRecord1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main_showRecord1
}

var cache_Main_eqList gopurs_runtime.Value
var once_Main_eqList sync.Once

func Get_Main_eqList() gopurs_runtime.Value {
	once_Main_eqList.Do(func() {
		cache_Main_eqList = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2079484380_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_List_Types_Cons[GRec_Main_2044994929]]{1, gopurs_runtime.Func2(func(xs_0 gopurs_runtime.Value, ys_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main___gopurs_localrec_1(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_0), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_1), true))
		})})))}
	})
	return cache_Main_eqList
}

var cache_Main_showList gopurs_runtime.Value
var once_Main_showList sync.Once

func Get_Main_showList() gopurs_runtime.Value {
	once_Main_showList.Do(func() {
		cache_Main_showList = func() gopurs_runtime.Value {
			show_0_0 := Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))))
			_ = show_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_4223843644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[GRec_Main_2044994929]]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t3 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 1358893437 && v_1.UnsafePtr == nil {
						__t3 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
						goto end_branch_3
					}
				}
				__t3 = Call_Main___gopurs_cold_branch_2(show_0_0, v_1)
			end_branch_3:
				return __t3
			})})))}
		}()
	})
	return cache_Main_showList
}

var cache_Main_keepItems gopurs_runtime.Value
var once_Main_keepItems sync.Once

func Get_Main_keepItems() gopurs_runtime.Value {
	once_Main_keepItems.Do(func() {
		cache_Main_keepItems = func() gopurs_runtime.Value {
			var Call_local_Main_go__770030980_0_0_3 func(*Constructor_Data_List_Types_Cons[struct {
				P_keep  bool
				P_value int64
			}], *Constructor_Data_List_Types_Cons[struct {
				P_keep  bool
				P_value int64
			}]) *Constructor_Data_List_Types_Cons[struct {
				P_keep  bool
				P_value int64
			}] = func(acc_1_loop *Constructor_Data_List_Types_Cons[GRec_Main_2044994929], v_2_loop *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) *Constructor_Data_List_Types_Cons[GRec_Main_2044994929] {
				var __slab_0 []Constructor_Data_List_Types_Cons[struct {
					P_keep  bool
					P_value int64
				}]
				var __slab_idx_0 int
				__slab_cap_0 := 1
			go__770030980_0_0_3:
				for {
					if false {
						continue go__770030980_0_0_3
					}
					var acc_1 *Constructor_Data_List_Types_Cons[struct {
						P_keep  bool
						P_value int64
					}] = acc_1_loop
					_ = acc_1
					var v_2 *Constructor_Data_List_Types_Cons[struct {
						P_keep  bool
						P_value int64
					}] = v_2_loop
					_ = v_2
					var __t4 *Constructor_Data_List_Types_Cons[struct {
						P_keep  bool
						P_value int64
					}]
					{
						if v_2 != nil {
							var __t2 *Constructor_Data_List_Types_Cons[struct {
								P_keep  bool
								P_value int64
							}]
							{
								if (v_2).V0.P_keep {
									var __slab_ptr_0 *Constructor_Data_List_Types_Cons[struct {
										P_keep  bool
										P_value int64
									}]
									if (__slab_idx_0) < (len(__slab_0)) {
										__slab_ptr_0 = &__slab_0[__slab_idx_0]
										__slab_idx_0++
									} else {
										if (__slab_cap_0) == (1) {
											__slab_ptr_0 = new(Constructor_Data_List_Types_Cons[struct {
												P_keep  bool
												P_value int64
											}])
											__slab_cap_0 = 4
										} else {
											__slab_0 = make([]Constructor_Data_List_Types_Cons[struct {
												P_keep  bool
												P_value int64
											}], __slab_cap_0)
											__slab_ptr_0 = &__slab_0[0]
											__slab_idx_0 = 1
											if __slab_cap_0 < 4096 {
												__slab_cap_0 <<= 1
											}
										}
									}
									__slab_ptr_0.Rc = 1
									__slab_ptr_0.V0 = (v_2).V0
									__slab_ptr_0.V1 = acc_1
									acc_1_loop = __slab_ptr_0
									v_2_loop = (v_2).V1
									continue go__770030980_0_0_3
									__t2 = func() *Constructor_Data_List_Types_Cons[struct {
										P_keep  bool
										P_value int64
									}] {
										panic("unreachable")
									}()
									goto end_branch_2
								}
							}
							{
								acc_1_loop = acc_1
								v_2_loop = (v_2).V1
								continue go__770030980_0_0_3
								__t2 = func() *Constructor_Data_List_Types_Cons[struct {
									P_keep  bool
									P_value int64
								}] {
									panic("unreachable")
								}()
							}
						end_branch_2:
							__t4 = __t2
							goto end_branch_4
						}
					}
					{
						if v_2 == nil {
							__t4 = func() *Constructor_Data_List_Types_Cons[GRec_Main_2044994929] {
								listRev_3_cur := acc_1
								if ((listRev_3_cur) == (nil)) || ((listRev_3_cur.V1) == (nil)) {
									return listRev_3_cur
								}
								var listRev_3_acc *Constructor_Data_List_Types_Cons[struct {
									P_keep  bool
									P_value int64
								}]
								var listRev_3_slab []Constructor_Data_List_Types_Cons[struct {
									P_keep  bool
									P_value int64
								}]
								var listRev_3_sidx int
								listRev_3_scap := 8
								for ; listRev_3_cur != nil; listRev_3_cur = listRev_3_cur.V1 {
									var listRev_3_node *Constructor_Data_List_Types_Cons[struct {
										P_keep  bool
										P_value int64
									}]
									if (listRev_3_sidx) < (len(listRev_3_slab)) {
										listRev_3_node = &listRev_3_slab[listRev_3_sidx]
										listRev_3_sidx++
									} else {
										listRev_3_slab = make([]Constructor_Data_List_Types_Cons[struct {
											P_keep  bool
											P_value int64
										}], listRev_3_scap)
										listRev_3_node = &listRev_3_slab[0]
										listRev_3_sidx = 1
										if listRev_3_scap < 4096 {
											listRev_3_scap <<= 1
										}
									}
									listRev_3_node.Rc = 1
									listRev_3_node.V0 = listRev_3_cur.V0
									listRev_3_node.V1 = listRev_3_acc
									listRev_3_acc = listRev_3_node
								}
								return listRev_3_acc
							}()
							goto end_branch_4
						}
					}
					{
						__t4 = gopurs_runtime.Fail[*Constructor_Data_List_Types_Cons[struct {
							P_keep  bool
							P_value int64
						}]]("Failed pattern match")
					}
				end_branch_4:
					return __t4
				}
			}
			_ = Call_local_Main_go__770030980_0_0_3
			var go__770030980_0_0_3 gopurs_runtime.Value
			_ = go__770030980_0_0_3
			go__770030980_0_0_3 = gopurs_runtime.Func2(func(acc_1_loop_val gopurs_runtime.Value, v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_1278836311_849153993(Call_local_Main_go__770030980_0_0_3(Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](acc_1_loop_val)), Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_2_loop_val)))))}
			})
			return gopurs_runtime.Apply(go__770030980_0_0_3, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
		}()
	})
	return cache_Main_keepItems
}

//go:noinline
func Get_Main_checkRecordReturns() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Int(int64(40)))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(__local_var_1_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		__local_var_2_2 := refRd_val_3
		__local_var_3_4 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___113132351("", GRec_Main_3315166702{GRec_Main_2044994929{true, gopurs_runtime.IntAdd(__local_var_2_2.IntVal, int64(2))}, GRec_Main_2044994929{true, int64(42)}}), gopurs_runtime.Value{})
		_ = __local_var_3_4
		__local_var_4_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(offset_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool((offset_4.IntVal) >= (int64(0))), gopurs_runtime.Int(gopurs_runtime.IntAdd(__local_var_2_2.IntVal, offset_4.IntVal)))
		}))
		refRd_st_7 := gopurs_runtime.AsEffectRef(__local_var_4_5)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		__local_var_5_6 := refRd_val_7
		__local_var_6_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___113132351("", GRec_Main_3315166702{UnboxRec_Main_2044994929(gopurs_runtime.Apply(__local_var_5_6, gopurs_runtime.Int(int64(5)))), GRec_Main_2044994929{true, int64(45)}}), gopurs_runtime.Value{})
		_ = __local_var_6_8
		__local_var_7_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___113132351("", GRec_Main_3315166702{UnboxRec_Main_2044994929(gopurs_runtime.Apply(__local_var_5_6, gopurs_runtime.Int(int64(-1)))), GRec_Main_2044994929{false, int64(39)}}), gopurs_runtime.Value{})
		_ = __local_var_7_9
		__local_var_8_10 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(second_8 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_9_11 := gopurs_runtime.IntAdd(int64(2), second_8.IntVal)
			return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool((__local_var_9_11) >= (int64(0))), gopurs_runtime.Int(gopurs_runtime.IntAdd(__local_var_2_2.IntVal, __local_var_9_11)))
		}))
		refRd_st_13 := gopurs_runtime.AsEffectRef(__local_var_8_10)
		refRd_st_13.Mu.Lock()
		refRd_val_13 := refRd_st_13.Val
		refRd_st_13.Mu.Unlock()
		__local_var_9_12 := refRd_val_13
		__local_var_10_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___113132351("", GRec_Main_3315166702{UnboxRec_Main_2044994929(gopurs_runtime.Apply(__local_var_9_12, gopurs_runtime.Int(int64(3)))), GRec_Main_2044994929{true, int64(45)}}), gopurs_runtime.Value{})
		_ = __local_var_10_14
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("local record returns", 20), gopurs_runtime.Value{})
	})
}

func Get_Main_checkItems() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, original_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkItems(label_0_box.StrVal(), Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](expected_1_box)), Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](original_2_box)))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_checkItems("guarded list preserves order", (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{true, int64(7)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{true, int64(3)}, (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)})}), (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(0)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{true, int64(7)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(2)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{true, int64(3)}, (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)})})})}))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply(Call_Main_checkItems("empty list", (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil), (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)), gopurs_runtime.Value{})
		_ = __local_var_2_2
		__local_var_3_3 := gopurs_runtime.Apply(Call_Main_checkItems("all rejected", (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil), (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(4)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(8)}, (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)})})), gopurs_runtime.Value{})
		_ = __local_var_3_3
		__local_var_4_4 := gopurs_runtime.Apply(Get_Main_checkRecordReturns(), gopurs_runtime.Value{})
		_ = __local_var_4_4
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main___gopurs_localrec_1(v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_5 bool) bool {
	var __t1 bool
	{
		if (v2_5) != (true) {
			__t1 = false
			goto end_branch_1
		}
	}
	{
		if v_3 == nil {
			__t1 = (v1_4 == nil) && (v2_5)
			goto end_branch_1
		}
	}
	{
		__t1 = (v_3 != nil) && ((v1_4 != nil) && (Call_Main___gopurs_localrec_1((v_3).V1, (v1_4).V1, (v2_5) && ((((gopurs_runtime.RecordGet((v1_4).V0, "keep").IntVal) != (0)) == ((gopurs_runtime.RecordGet((v_3).V0, "keep").IntVal) != (0))) && ((gopurs_runtime.RecordGet((v1_4).V0, "value").IntVal) == (gopurs_runtime.RecordGet((v_3).V0, "value").IntVal))))))
	}
end_branch_1:
	return __t1
}

//go:noinline
func Call_Main___gopurs_cold_branch_2(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) gopurs_runtime.Value {
	listMap_0_fn := cold_arg_0
	_ = listMap_0_fn
	return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", Rebox_Main_849153993_128126966(func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](cold_arg_1)
		_ = listMap_0_cur
		var listMap_0_head *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_slab []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_sidx int
		listMap_0_scap := 64
		for ; listMap_0_cur != nil; listMap_0_cur = listMap_0_cur.V1 {
			var listMap_0_node *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
			if (listMap_0_sidx) < (len(listMap_0_slab)) {
				listMap_0_node = &listMap_0_slab[listMap_0_sidx]
				listMap_0_sidx++
			} else {
				listMap_0_slab = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], listMap_0_scap)
				listMap_0_node = &listMap_0_slab[0]
				listMap_0_sidx = 1
				if listMap_0_scap < 4096 {
					listMap_0_scap <<= 1
				}
			}
			listMap_0_node.Rc = 1
			listMap_0_node.V0 = gopurs_runtime.Apply(listMap_0_fn, listMap_0_cur.V0)
			if listMap_0_tail == nil {
				listMap_0_head = listMap_0_node
				listMap_0_tail = listMap_0_node
			} else {
				listMap_0_tail.V1 = listMap_0_node
				listMap_0_tail = listMap_0_node
			}
		}
		return listMap_0_head
	}())), " : Nil)"))
}

func Call_Main_checkItems(label_0 string, expected_1 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929], original_2 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_1278836311_849153993(original_2))})
		__local_var_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(__local_var_4_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		__local_var_5_2 := refRd_val_3
		__local_var_6_4 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4237152774("", GRec_Main_3260557358{Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply(Get_Main_keepItems(), __local_var_5_2))), expected_1}), gopurs_runtime.Value{})
		_ = __local_var_6_4
		refRd_st_6 := gopurs_runtime.AsEffectRef(__local_var_4_1)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		__local_var_7_5 := refRd_val_6
		__local_var_8_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4237152774("", GRec_Main_3260557358{Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_7_5)), original_2}), gopurs_runtime.Value{})
		_ = __local_var_8_7
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(label_0), gopurs_runtime.Value{})
	})
}

func Rebox_Main_1278836311_849153993(in *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
	out.V0 = BoxRec_Main_2044994929(in.V0)
	out.V1 = Rebox_Main_1278836311_849153993(in.V1)
	return out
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

func Rebox_Main_2079484380_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_List_Types_Cons[GRec_Main_2044994929]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2988572624_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_2044994929]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_4223843644_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[GRec_Main_2044994929]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_849153993_1278836311(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[GRec_Main_2044994929] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[struct {
		P_keep  bool
		P_value int64
	}]{}
	out.V0 = UnboxRec_Main_2044994929(in.V0)
	out.V1 = Rebox_Main_849153993_1278836311(in.V1)
	return out
}

func Rebox_Main_849153993_128126966(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[string]{}
	out.V0 = in.V0.StrVal()
	out.V1 = Rebox_Main_849153993_128126966(in.V1)
	return out
}

func UnboxRec_Main_2044994929(orig gopurs_runtime.Value) GRec_Main_2044994929 {
	_ = orig
	clone := struct {
		P_keep  bool
		P_value int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "keep" && recordProjection_keys.K1 == "value" {
			clone.P_keep = (recordProjection_value0.IntVal) != (0)
			clone.P_value = recordProjection_value1.IntVal
			return clone
		}
	}
	clone.P_keep = (gopurs_runtime.RecordGet(orig, "keep").IntVal) != (0)
	clone.P_value = gopurs_runtime.RecordGet(orig, "value").IntVal
	return clone
}

func BoxRec_Main_2044994929(orig GRec_Main_2044994929) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(orig.P_keep), gopurs_runtime.Int(orig.P_value))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("eqRecord")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("keep", "value")
