package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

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

func Get_Main_keepItems() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Main_keepItems(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_0_3_box)))}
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
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_keepIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))}))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Apply2(Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol()), gopurs_runtime.Apply(Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_2_1.IntVal, int64(2)))), gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(42)))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		makerRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(offset_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool((offset_4.IntVal) >= (int64(0))), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_2_1.IntVal, offset_4.IntVal)))
		}))
		refRd_st_6 := gopurs_runtime.AsEffectRef(makerRef_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		maker_5_5 := refRd_val_6
		_dollar___unused_6_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_keepIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))}))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Apply2(Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol()), gopurs_runtime.Apply(Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(maker_5_5, gopurs_runtime.Int(int64(5))), gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(45)))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_7_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_keepIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))}))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Apply2(Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol()), gopurs_runtime.Apply(Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(maker_5_5, gopurs_runtime.Int(int64(-1))), gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(39)))), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		partialRef_8_9 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(second_8 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_9_10 := gopurs_runtime.IntAdd(int64(2), second_8.IntVal)
			return gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool((__local_var_9_10) >= (int64(0))), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_2_1.IntVal, __local_var_9_10)))
		}))
		refRd_st_12 := gopurs_runtime.AsEffectRef(partialRef_8_9)
		refRd_st_12.Mu.Lock()
		refRd_val_12 := refRd_st_12.Val
		refRd_st_12.Mu.Unlock()
		partial_9_11 := refRd_val_12
		_dollar___unused_10_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_keepIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))}))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Apply2(Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol()), gopurs_runtime.Apply(Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_9_11, gopurs_runtime.Int(int64(3))), gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(45)))), gopurs_runtime.Value{})
		_ = _dollar___unused_10_13
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("local record returns", 20), gopurs_runtime.Value{})
	})
}

func Get_Main_checkItems() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, original_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkItems(label_0_box.StrVal(), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](expected_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](original_2_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_checkItems("guarded list preserves order", (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(7))), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(3))), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})}), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0))), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(7))), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(2))), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(3))), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})})}))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Main_checkItems("empty list", (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Main_checkItems("all rejected", (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(4))), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(8))), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Get_Main_checkRecordReturns(), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_keepItems(__eta_0_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	{
		var acc_1_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
		_ = acc_1_loop
		var v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = __eta_0_3
		_ = v_2_loop
		var __slab_0 []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var __slab_idx_0 int
		__slab_cap_0 := 1
	go__go_0_0_0:
		for {
			if false {
				continue go__go_0_0_0
			}
			var acc_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = acc_1_loop
			_ = acc_1
			var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
			_ = v_2
			if v_2 != nil {
				{
					if (gopurs_runtime.RecordGet((v_2).V0, "keep").IntVal) != (0) {
						var __slab_ptr_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
						if (__slab_idx_0) < (len(__slab_0)) {
							__slab_ptr_0 = &__slab_0[__slab_idx_0]
							__slab_idx_0++
						} else {
							if (__slab_cap_0) == (1) {
								__slab_ptr_0 = new(Constructor_Data_List_Types_Cons[gopurs_runtime.Value])
								__slab_cap_0 = 4
							} else {
								__slab_0 = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], __slab_cap_0)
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
			} else {
				return Call_Data_List_reverse(acc_1)
			}
		}
	}
}

func Call_Main_checkItems(label_0 string, expected_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], original_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		inputRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_2)})
		refRd_st_2 := gopurs_runtime.AsEffectRef(inputRef_4_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		input_5_1 := refRd_val_2
		_dollar___unused_6_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_List_Types_eqList(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_keepIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))})))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_List_Types_showList(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Apply2(Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol()), gopurs_runtime.Apply(Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))))), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Main_keepItems(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](input_5_1)))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(expected_1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_3
		refRd_st_5 := gopurs_runtime.AsEffectRef(inputRef_4_0)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		preserved_7_4 := refRd_val_5
		_dollar___unused_8_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_List_Types_eqList(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_keepIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))})))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_List_Types_showList(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Apply2(Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol()), gopurs_runtime.Apply(Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))))), gopurs_runtime.RecordDict2("actual", "expected", preserved_7_4, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_2)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(label_0), gopurs_runtime.Value{})
	})
}
