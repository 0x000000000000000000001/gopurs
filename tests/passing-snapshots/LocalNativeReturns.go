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

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

func Get_Main_greaterThanOrEq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_greaterThanOrEq(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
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

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2313525018()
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

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate(a_0_box.IntVal))
	})
}

var cache_Main_bind3 gopurs_runtime.Value
var once_Main_bind3 sync.Once

func Get_Main_bind3() gopurs_runtime.Value {
	once_Main_bind3.Do(func() {
		cache_Main_bind3 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind3
}

var cache_Main_bind4 gopurs_runtime.Value
var once_Main_bind4 sync.Once

func Get_Main_bind4() gopurs_runtime.Value {
	once_Main_bind4.Do(func() {
		cache_Main_bind4 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind4
}

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__693105197()
}

func Get_Main_keepItems() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_1278836311_849153993(Call_Main_keepItems(Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_0_3_box)))))}
	})
}

//go:noinline
func Get_Main_checkRecordReturns() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(40)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1921447463(Rebox_Main_1386611502_2003300912(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_0())), "", GRec_Main_3315166702{GRec_Main_2044994929{true, gopurs_runtime.IntAdd(seed_2_1.IntVal, int64(2))}, GRec_Main_2044994929{true, int64(42)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		makerRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(offset_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool((offset_4.IntVal) >= (int64(0))), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_2_1.IntVal, offset_4.IntVal)))
		}))
		refRd_st_6 := gopurs_runtime.AsEffectRef(makerRef_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		maker_5_5 := refRd_val_6
		_dollar___unused_6_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1921447463(Rebox_Main_1386611502_2003300912(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_1())), "", GRec_Main_3315166702{UnboxRec_Main_2044994929(gopurs_runtime.Apply(maker_5_5, gopurs_runtime.Int(int64(5)))), GRec_Main_2044994929{true, int64(45)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_7_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1921447463(Rebox_Main_1386611502_2003300912(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_2())), "", GRec_Main_3315166702{UnboxRec_Main_2044994929(gopurs_runtime.Apply(maker_5_5, gopurs_runtime.Int(int64(-1)))), GRec_Main_2044994929{false, int64(39)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		partialRef_8_9 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(second_8 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_9_10 := gopurs_runtime.IntAdd(int64(2), second_8.IntVal)
			return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool((__local_var_9_10) >= (int64(0))), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_2_1.IntVal, __local_var_9_10)))
		}))
		refRd_st_12 := gopurs_runtime.AsEffectRef(partialRef_8_9)
		refRd_st_12.Mu.Lock()
		refRd_val_12 := refRd_st_12.Val
		refRd_st_12.Mu.Unlock()
		partial_9_11 := refRd_val_12
		_dollar___unused_10_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1921447463(Rebox_Main_1386611502_2003300912(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_3())), "", GRec_Main_3315166702{UnboxRec_Main_2044994929(gopurs_runtime.Apply(partial_9_11, gopurs_runtime.Int(int64(3)))), GRec_Main_2044994929{true, int64(45)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_13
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

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main___cached_dict_3
}

func Call_Main_greaterThanOrEq(a1_0 int64, a2_1 int64) bool {
	return (a1_0) >= (a2_1)
}

func Call_Main_negate(a_0 int64) int64 {
	return gopurs_runtime.IntNegate(a_0)
}

func Call_Main___gopurs_list_reverse_1(cur *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) *Constructor_Data_List_Types_Cons[GRec_Main_2044994929] {
	if ((cur) == (nil)) || ((cur.V1) == (nil)) {
		return cur
	}
	n := 0
	for p := cur; p != nil; p = p.V1 {
		n++
	}
	slab := make([]Constructor_Data_List_Types_Cons[struct {
		P_keep  bool
		P_value int64
	}], n)
	var acc *Constructor_Data_List_Types_Cons[struct {
		P_keep  bool
		P_value int64
	}]
	for i := 0; cur != nil; i++ {
		node := &slab[i]
		node.Rc = 1
		node.V0 = cur.V0
		node.V1 = acc
		acc = node
		cur = cur.V1
	}
	return acc
}

func Call_Main_keepItems(__eta_0_3 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) *Constructor_Data_List_Types_Cons[GRec_Main_2044994929] {
	var __loop_res_3 *Constructor_Data_List_Types_Cons[struct {
		P_keep  bool
		P_value int64
	}]
	{
		var acc_1_loop *Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}] = (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)
		_ = acc_1_loop
		var v_2_loop *Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}] = __eta_0_3
		_ = v_2_loop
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
			var __t2 *Constructor_Data_List_Types_Cons[struct {
				P_keep  bool
				P_value int64
			}]
			if v_2 != nil {
				var __t1 *Constructor_Data_List_Types_Cons[struct {
					P_keep  bool
					P_value int64
				}]
				_ = __t1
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
					}
				}
				{
					acc_1_loop = acc_1
					v_2_loop = (v_2).V1
					continue go__go_0_0_0
				}
				__t2 = __t1
			} else {
				__t2 = func(_cur *Constructor_Data_List_Types_Cons[struct {
					P_keep  bool
					P_value int64
				}]) *Constructor_Data_List_Types_Cons[struct {
					P_keep  bool
					P_value int64
				}] {
					var _prev *Constructor_Data_List_Types_Cons[struct {
						P_keep  bool
						P_value int64
					}]
					for _cur != nil {
						_next := _cur.V1
						_cur.V1 = _prev
						_prev = _cur
						_cur = _next
					}
					return _prev
				}(acc_1)
			}
			__loop_res_3 = __t2
			goto __loop_done_3
		}
	}
__loop_done_3:
	;
	return __loop_res_3
}

func Call_Main_checkItems(label_0 string, expected_1 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929], original_2 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		inputRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_1278836311_849153993(original_2))})
		refRd_st_2 := gopurs_runtime.AsEffectRef(inputRef_4_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		input_5_1 := refRd_val_2
		_dollar___unused_6_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__693105197(GRec_Main_3260557358{Call_Main_keepItems(Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](input_5_1))), expected_1}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_3
		refRd_st_5 := gopurs_runtime.AsEffectRef(inputRef_4_0)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		preserved_7_4 := refRd_val_5
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__693105197(GRec_Main_3260557358{Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_7_4)), original_2}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(label_0), gopurs_runtime.Value{})
	})
}

var cache___gopurs_record_keys_Main_2 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("keep", "value")

func Get___gopurs_record_keys_Main_2() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_2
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

func Rebox_Main_1386611502_2003300912(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[GRec_Main_2044994929] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[struct {
		P_keep  bool
		P_value int64
	}])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_2() || (recordProjection_keys != nil && recordProjection_keys.K0 == "keep" && recordProjection_keys.K1 == "value") {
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
