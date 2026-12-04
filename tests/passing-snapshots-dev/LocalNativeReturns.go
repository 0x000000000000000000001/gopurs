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

var cache_Main_valueIsSymbol gopurs_runtime.Value
var once_Main_valueIsSymbol sync.Once

func Get_Main_valueIsSymbol() gopurs_runtime.Value {
	once_Main_valueIsSymbol.Do(func() {
		cache_Main_valueIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("value", 5)
		}))
	})
	return cache_Main_valueIsSymbol
}

var cache_Main_keepIsSymbol gopurs_runtime.Value
var once_Main_keepIsSymbol sync.Once

func Get_Main_keepIsSymbol() gopurs_runtime.Value {
	once_Main_keepIsSymbol.Do(func() {
		cache_Main_keepIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("keep", 4)
		}))
	})
	return cache_Main_keepIsSymbol
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_keepIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))}))
	})
	return cache_Main_eqRec1
}

var cache_Main_eqList gopurs_runtime.Value
var once_Main_eqList sync.Once

func Get_Main_eqList() gopurs_runtime.Value {
	once_Main_eqList.Do(func() {
		cache_Main_eqList = Call_Data_List_Types_eqList(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_keepIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))})))
	})
	return cache_Main_eqList
}

var cache_Main_showList gopurs_runtime.Value
var once_Main_showList sync.Once

func Get_Main_showList() gopurs_runtime.Value {
	once_Main_showList.Do(func() {
		cache_Main_showList = Call_Data_List_Types_showList(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))
	})
	return cache_Main_showList
}

var cache_Main_keepItems gopurs_runtime.Value
var once_Main_keepItems sync.Once

func Get_Main_keepItems() gopurs_runtime.Value {
	once_Main_keepItems.Do(func() {
		cache_Main_keepItems = func() gopurs_runtime.Value {
			var Call_local_Main_go__go_0_0_0 func(*Constructor_Data_List_Types_Cons[struct {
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
			go__go_0_0_0:
				for {
					if false {
						continue go__go_0_0_0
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
					var __t3 *Constructor_Data_List_Types_Cons[struct {
						P_keep  bool
						P_value int64
					}]
					{
						if v_2 != nil {
							var __t1 *Constructor_Data_List_Types_Cons[struct {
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
									continue go__go_0_0_0
									__t1 = func() *Constructor_Data_List_Types_Cons[struct {
										P_keep  bool
										P_value int64
									}] {
										panic("unreachable")
									}()
									goto end_branch_1
								}
							}
							{
								acc_1_loop = acc_1
								v_2_loop = (v_2).V1
								continue go__go_0_0_0
								__t1 = func() *Constructor_Data_List_Types_Cons[struct {
									P_keep  bool
									P_value int64
								}] {
									panic("unreachable")
								}()
							}
						end_branch_1:
							__t3 = __t1
							goto end_branch_3
						}
					}
					{
						if v_2 == nil {
							__t3 = func() *Constructor_Data_List_Types_Cons[GRec_Main_2044994929] {
								listRev_2_cur := acc_1
								if ((listRev_2_cur) == (nil)) || ((listRev_2_cur.V1) == (nil)) {
									return listRev_2_cur
								}
								var listRev_2_acc *Constructor_Data_List_Types_Cons[struct {
									P_keep  bool
									P_value int64
								}]
								var listRev_2_slab []Constructor_Data_List_Types_Cons[struct {
									P_keep  bool
									P_value int64
								}]
								var listRev_2_sidx int
								listRev_2_scap := 8
								for ; listRev_2_cur != nil; listRev_2_cur = listRev_2_cur.V1 {
									var listRev_2_node *Constructor_Data_List_Types_Cons[struct {
										P_keep  bool
										P_value int64
									}]
									if (listRev_2_sidx) < (len(listRev_2_slab)) {
										listRev_2_node = &listRev_2_slab[listRev_2_sidx]
										listRev_2_sidx++
									} else {
										listRev_2_slab = make([]Constructor_Data_List_Types_Cons[struct {
											P_keep  bool
											P_value int64
										}], listRev_2_scap)
										listRev_2_node = &listRev_2_slab[0]
										listRev_2_sidx = 1
										if listRev_2_scap < 4096 {
											listRev_2_scap <<= 1
										}
									}
									listRev_2_node.Rc = 1
									listRev_2_node.V0 = listRev_2_cur.V0
									listRev_2_node.V1 = listRev_2_acc
									listRev_2_acc = listRev_2_node
								}
								return listRev_2_acc
							}()
							goto end_branch_3
						}
					}
					{
						__t3 = gopurs_runtime.Fail[*Constructor_Data_List_Types_Cons[struct {
							P_keep  bool
							P_value int64
						}]]("Failed pattern match")
					}
				end_branch_3:
					return __t3
				}
			}
			_ = Call_local_Main_go__go_0_0_0
			var go__go_0_0_0 gopurs_runtime.Value
			_ = go__go_0_0_0
			go__go_0_0_0 = gopurs_runtime.Func2(func(acc_1_loop_val gopurs_runtime.Value, v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_1278836311_849153993(Call_local_Main_go__go_0_0_0(Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](acc_1_loop_val)), Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_2_loop_val)))))}
			})
			return gopurs_runtime.Apply(go__go_0_0_0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
		}()
	})
	return cache_Main_keepItems
}

//go:noinline
func Get_Main_checkRecordReturns() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(40)))
		seedRef_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(seedRef_1_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		seed_2_2 := refRd_val_3
		_dollar___unused_3_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), BoxRec_Main_3315166702(GRec_Main_3315166702{GRec_Main_2044994929{true, gopurs_runtime.IntAdd(seed_2_2.IntVal, int64(2))}, GRec_Main_2044994929{true, int64(42)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_4
		makerRef_4_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(offset_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool((offset_4.IntVal) >= (int64(0))), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_2_2.IntVal, offset_4.IntVal)))
		}))
		refRd_st_7 := gopurs_runtime.AsEffectRef(makerRef_4_5)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		maker_5_6 := refRd_val_7
		_dollar___unused_6_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), BoxRec_Main_3315166702(GRec_Main_3315166702{UnboxRec_Main_2044994929(gopurs_runtime.Apply(maker_5_6, gopurs_runtime.Int(int64(5)))), GRec_Main_2044994929{true, int64(45)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_8
		_dollar___unused_7_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), BoxRec_Main_3315166702(GRec_Main_3315166702{UnboxRec_Main_2044994929(gopurs_runtime.Apply(maker_5_6, gopurs_runtime.Int(int64(-1)))), GRec_Main_2044994929{false, int64(39)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_9
		partialRef_8_10 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(second_8 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_9_11 := gopurs_runtime.IntAdd(int64(2), second_8.IntVal)
			return gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool((__local_var_9_11) >= (int64(0))), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_2_2.IntVal, __local_var_9_11)))
		}))
		refRd_st_13 := gopurs_runtime.AsEffectRef(partialRef_8_10)
		refRd_st_13.Mu.Lock()
		refRd_val_13 := refRd_st_13.Val
		refRd_st_13.Mu.Unlock()
		partial_9_12 := refRd_val_13
		_dollar___unused_10_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), BoxRec_Main_3315166702(GRec_Main_3315166702{UnboxRec_Main_2044994929(gopurs_runtime.Apply(partial_9_12, gopurs_runtime.Int(int64(3)))), GRec_Main_2044994929{true, int64(45)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_14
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
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Main_checkItems("empty list", (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil), (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Main_checkItems("all rejected", (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil), (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(4)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(8)}, (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)})})), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Get_Main_checkRecordReturns(), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_checkItems(label_0 string, expected_1 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929], original_2 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_1278836311_849153993(original_2))})
		inputRef_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(inputRef_4_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		input_5_2 := refRd_val_3
		_dollar___unused_6_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqList()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showList())), BoxRec_Main_3260557358(GRec_Main_3260557358{Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply(Get_Main_keepItems(), input_5_2))), expected_1}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_4
		refRd_st_6 := gopurs_runtime.AsEffectRef(inputRef_4_1)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		preserved_7_5 := refRd_val_6
		_dollar___unused_8_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqList()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showList())), BoxRec_Main_3260557358(GRec_Main_3260557358{Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_7_5)), original_2}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_7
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

func Rebox_Main_1386611502_4223843644(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[GRec_Main_2044994929]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[struct {
		P_keep  bool
		P_value int64
	}]])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2079484380(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[*Constructor_Data_List_Types_Cons[GRec_Main_2044994929]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[*Constructor_Data_List_Types_Cons[struct {
		P_keep  bool
		P_value int64
	}]])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2737952170(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[bool])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2988572624(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[GRec_Main_2044994929] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[struct {
		P_keep  bool
		P_value int64
	}])(unsafe.Pointer(in))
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
	return gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(orig.P_keep), gopurs_runtime.Int(orig.P_value))
}

func BoxRec_Main_3260557358(orig GRec_Main_3260557358) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_1278836311_849153993(orig.P_actual))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_1278836311_849153993(orig.P_expected))})
}

func BoxRec_Main_3315166702(orig GRec_Main_3315166702) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", BoxRec_Main_2044994929(orig.P_actual), BoxRec_Main_2044994929(orig.P_expected))
}
