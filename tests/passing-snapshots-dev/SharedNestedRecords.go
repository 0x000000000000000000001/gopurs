package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(5)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		original_3_3 := Call_Worker_makePacket(seed_2_1.IntVal)
		originalRef_4_4 := gopurs_runtime.NewEffectRef(original_3_3)
		_ = originalRef_4_4
		callbackRef_5_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_advance(), gopurs_runtime.Int(int64(3))))
		refRd_st_7 := gopurs_runtime.AsEffectRef(callbackRef_5_5)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		callback_6_6 := refRd_val_7
		changed_7_8 := Call_Worker_invoke(callback_6_6, original_3_3)
		_dollar___unused_8_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Worker_score(original_3_3)), gopurs_runtime.Int(int64(35))), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		_dollar___unused_9_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Worker_score(Call_Worker_makePacket(int64(0)))), gopurs_runtime.Int(int64(15))), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		_dollar___unused_10_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Worker_score(changed_7_8)), gopurs_runtime.Int(int64(49))), gopurs_runtime.Value{})
		_ = _dollar___unused_10_11
		_dollar___unused_11_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(original_3_3), "column"), gopurs_runtime.Int(int64(5))), gopurs_runtime.Value{})
		_ = _dollar___unused_11_12
		_dollar___unused_12_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(original_3_3), "score"), gopurs_runtime.Int(int64(12))), gopurs_runtime.Value{})
		_ = _dollar___unused_12_13
		_dollar___unused_13_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "enabled")
		}(original_3_3), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_14
		_dollar___unused_14_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(changed_7_8), "column"), gopurs_runtime.Int(int64(8))), gopurs_runtime.Value{})
		_ = _dollar___unused_14_15
		_dollar___unused_15_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "score"), gopurs_runtime.Int(int64(24))), gopurs_runtime.Value{})
		_ = _dollar___unused_15_16
		_dollar___unused_16_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "enabled")
		}(changed_7_8), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _dollar___unused_16_17
		_dollar___unused_17_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "label"), gopurs_runtime.StrWithCodeUnits("keep", 4)), gopurs_runtime.Value{})
		_ = _dollar___unused_17_18
		savedRef_18_19 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_keep(), changed_7_8))
		refRd_st_21 := gopurs_runtime.AsEffectRef(savedRef_18_19)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		saved_19_20 := refRd_val_21
		echoed_20_22 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Apply(saved_19_20, Get_Data_Unit_unit()))
		_dollar___unused_21_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Worker_score(echoed_20_22)), gopurs_runtime.Int(int64(49))), gopurs_runtime.Value{})
		_ = _dollar___unused_21_23
		_dollar___unused_22_24 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Worker_readColumn(echoed_20_22)), gopurs_runtime.Int(int64(8))), gopurs_runtime.Value{})
		_ = _dollar___unused_22_24
		_dollar___unused_23_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(echoed_20_22), "active"), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _dollar___unused_23_25
		_dollar___unused_24_26 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(echoed_20_22), "active"), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _dollar___unused_24_26
		var __t29 gopurs_runtime.Value
		{
			var __t_tag_28 gopurs_runtime.Value = gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "left")
			}(echoed_20_22), "note")
			_ = __t_tag_28
			if __t_tag_28.Type == 9 && __t_tag_28.IntVal == 4153609677 {
				__t29 = gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", (*Constructor_Worker_Payload[gopurs_runtime.Value])(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "left")
				}(echoed_20_22), "note").UnsafePtr).V0, gopurs_runtime.Int(int64(6))))
				goto end_branch_29
			}
		}
		{
			__t29 = gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(false), gopurs_runtime.Bool(true)))
		}
	end_branch_29:
		_dollar___unused_25_27 := gopurs_runtime.Apply(__t29, gopurs_runtime.Value{})
		_ = _dollar___unused_25_27
		other_26_30 := Call_Worker_invoke(gopurs_runtime.Apply(Get_Worker_advance(), gopurs_runtime.Int(int64(-2))), original_3_3)
		_dollar___unused_27_31 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Worker_score(other_26_30)), gopurs_runtime.Int(int64(39))), gopurs_runtime.Value{})
		_ = _dollar___unused_27_31
		_dollar___unused_28_32 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Worker_score(changed_7_8)), gopurs_runtime.Int(int64(49))), gopurs_runtime.Value{})
		_ = _dollar___unused_28_32
		refRd_st_34 := gopurs_runtime.AsEffectRef(originalRef_4_4)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		preserved_29_33 := refRd_val_34
		_dollar___unused_30_35 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Worker_score(preserved_29_33)), gopurs_runtime.Int(int64(35))), gopurs_runtime.Value{})
		_ = _dollar___unused_30_35
		_dollar___unused_31_36 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(other_26_30), "column"), gopurs_runtime.Int(int64(3))), gopurs_runtime.Value{})
		_ = _dollar___unused_31_36
		cell_32_37 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(7)))
		retainedRef_33_38 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_keep(), gopurs_runtime.RecordDict4("enabled", "left", "payload", "right", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "enabled")
		}(original_3_3), gopurs_runtime.RecordDict4("active", "column", "line", "note", gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(original_3_3), "active"), gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(original_3_3), "column"), gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(original_3_3), "line"), gopurs_runtime.Value{Type: 9, IntVal: 4153609677, UnsafePtr: unsafe.Pointer((&Constructor_Worker_Payload[gopurs_runtime.Value]{1, cell_32_37}))}), gopurs_runtime.Value{Type: 9, IntVal: 4153609677, UnsafePtr: unsafe.Pointer((&Constructor_Worker_Payload[gopurs_runtime.Value]{1, cell_32_37}))}, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(original_3_3))))
		refRd_st_40 := gopurs_runtime.AsEffectRef(retainedRef_33_38)
		refRd_st_40.Mu.Lock()
		refRd_val_40 := refRd_st_40.Val
		refRd_st_40.Mu.Unlock()
		retained_34_39 := refRd_val_40
		returned_35_41 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Apply(retained_34_39, Get_Data_Unit_unit()))
		_ = returned_35_41
		var __t44 gopurs_runtime.Value
		{
			var __t_tag_43 gopurs_runtime.Value = func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V2
					}
				}
				return gopurs_runtime.RecordGet(_rec, "payload")
			}(returned_35_41)
			_ = __t_tag_43
			if __t_tag_43.Type == 9 && __t_tag_43.IntVal == 4153609677 {
				__t44 = gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.Int(int64(23)), (*Constructor_Worker_Payload[gopurs_runtime.Value])(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "payload")
				}(returned_35_41).UnsafePtr).V0)
				goto end_branch_44
			}
		}
		{
			__t44 = gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(false), gopurs_runtime.Bool(true)))
		}
	end_branch_44:
		_dollar___unused_36_42 := gopurs_runtime.Apply(__t44, gopurs_runtime.Value{})
		_ = _dollar___unused_36_42
		var __t49 gopurs_runtime.Value
		{
			var __t_tag_46 gopurs_runtime.Value = gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "left")
			}(returned_35_41), "note")
			_ = __t_tag_46
			if __t_tag_46.Type == 9 && __t_tag_46.IntVal == 4153609677 {
				refRd_st_48 := gopurs_runtime.AsEffectRef((*Constructor_Worker_Payload[gopurs_runtime.Value])(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "left")
				}(returned_35_41), "note").UnsafePtr).V0)
				refRd_st_48.Mu.Lock()
				refRd_val_48 := refRd_st_48.Val
				refRd_st_48.Mu.Unlock()
				sharedValue_37_47 := refRd_val_48
				__t49 = gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", sharedValue_37_47, gopurs_runtime.Int(int64(23))), gopurs_runtime.Value{})
				goto end_branch_49
			}
		}
		{
			__t49 = gopurs_runtime.Apply(gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(false), gopurs_runtime.Bool(true))), gopurs_runtime.Value{})
		}
	end_branch_49:
		_dollar___unused_37_45 := __t49
		_ = _dollar___unused_37_45
		refRd_st_51 := gopurs_runtime.AsEffectRef(cell_32_37)
		refRd_st_51.Mu.Lock()
		refRd_val_51 := refRd_st_51.Val
		refRd_st_51.Mu.Unlock()
		observed_38_50 := refRd_val_51
		_dollar___unused_39_52 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", observed_38_50, gopurs_runtime.Int(int64(23))), gopurs_runtime.Value{})
		_ = _dollar___unused_39_52
		genericRef_40_53 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(x_40 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_40
		}))
		refRd_st_55 := gopurs_runtime.AsEffectRef(genericRef_40_53)
		refRd_st_55.Mu.Lock()
		refRd_val_55 := refRd_st_55.Val
		refRd_st_55.Mu.Unlock()
		generic_41_54 := refRd_val_55
		roundtrip_42_56 := gopurs_runtime.Apply(Get_Main_echoPayload(), Call_Worker_invoke(generic_41_54, gopurs_runtime.RecordDict5("enabled", "extra", "left", "payload", "right", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "enabled")
		}(original_3_3), gopurs_runtime.StrWithCodeUnits("retained", 8), func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(original_3_3), func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "payload")
		}(original_3_3), func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(original_3_3))))
		_dollar___unused_43_57 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Worker_readColumn(roundtrip_42_56)), gopurs_runtime.Int(int64(5))), gopurs_runtime.Value{})
		_ = _dollar___unused_43_57
		_dollar___unused_44_58 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord5 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData5)(_rec.UnsafePtr)
				if (_d.RecordKeys5) == (Get___gopurs_record_keys_Main_1()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "extra")
		}(roundtrip_42_56), gopurs_runtime.StrWithCodeUnits("retained", 8)), gopurs_runtime.Value{})
		_ = _dollar___unused_44_58
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("enabled", "left", "payload", "right")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys5 = gopurs_runtime.InternRecordKeys5("enabled", "extra", "left", "payload", "right")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys5 {
	return cache___gopurs_record_keys_Main_1
}

func Get_Main_echoPayload() gopurs_runtime.Value {
	return _Gopurs_Main_EchoPayload
}
