package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

//go:noinline
func Get_Main_NumberCell() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer((&Constructor_Main_NumberCell{1, value0.FloatVal(), value1.IntVal}))}
		})
	})
}

var cache_Main_Red gopurs_runtime.Value
var once_Main_Red sync.Once

func Get_Main_Red() gopurs_runtime.Value {
	once_Main_Red.Do(func() {
		cache_Main_Red = gopurs_runtime.Value{Type: 9, IntVal: int64(1227005933), UnsafePtr: nil}
	})
	return cache_Main_Red
}

var cache_Main_Black gopurs_runtime.Value
var once_Main_Black sync.Once

func Get_Main_Black() gopurs_runtime.Value {
	once_Main_Black.Do(func() {
		cache_Main_Black = gopurs_runtime.Value{Type: 9, IntVal: int64(939353081), UnsafePtr: nil}
	})
	return cache_Main_Black
}

//go:noinline
func Get_Main_First() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2444816644, UnsafePtr: unsafe.Pointer((&Constructor_Main_First{1, uint32(value0.IntVal), value1.IntVal}))}
		})
	})
}

//go:noinline
func Get_Main_Second() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1617734670, UnsafePtr: unsafe.Pointer((&Constructor_Main_Second{1, uint32(value0.IntVal), value1.IntVal}))}
		})
	})
}

var cache_Main_Empty gopurs_runtime.Value
var once_Main_Empty sync.Once

func Get_Main_Empty() gopurs_runtime.Value {
	once_Main_Empty.Do(func() {
		cache_Main_Empty = gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer((*Constructor_Main_Node)(nil))}
	})
	return cache_Main_Empty
}

//go:noinline
func Get_Main_Node() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(value3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Func(func(value4 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Node{1, uint32(value0.IntVal), gopurs_runtime.CoerceToStruct[Constructor_Main_Node](value1), value2.IntVal, (value3.IntVal) != (0), gopurs_runtime.CoerceToStruct[Constructor_Main_Node](value4)}))}
					})
				})
			})
		})
	})
}

func Get_Main_toSecond() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_toSecond)
}

func Get_Main_swapChildren() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_swapChildren(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](v_0_box)))}
	})
}

func Get_Main_setTrue() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](v_0_box)))}
	})
}

func Get_Main_setSeven() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](v_0_box)))}
	})
}

func Get_Main_setBlackTrue() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setBlackTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](v_0_box)))}
	})
}

func Get_Main_setBlack() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](v_0_box)))}
	})
}

func Get_Main_positiveZero() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer(Call_Main_positiveZero(gopurs_runtime.CoerceToStruct[Constructor_Main_NumberCell](v_0_box)))}
	})
}

func Get_Main_numberMarker() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_numberMarker(gopurs_runtime.CoerceToStruct[Constructor_Main_NumberCell](v_0_box)))
	})
}

func Get_Main_nodeText() gopurs_runtime.Value {
	return gopurs_runtime.Func5(func(color_0_box gopurs_runtime.Value, key_1_box gopurs_runtime.Value, active_2_box gopurs_runtime.Value, left_3_box gopurs_runtime.Value, right_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_nodeText(color_0_box.StrVal(), key_1_box.IntVal, (active_2_box.IntVal) != (0), left_3_box.StrVal(), right_4_box.StrVal()))
	})
}

func Get_Main_mixSources() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_mixSources(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](v_0_box), gopurs_runtime.CoerceToStruct[Constructor_Main_Node](v1_1_box)))}
	})
}

func Get_Main_isNegativeZero() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_isNegativeZero(gopurs_runtime.CoerceToStruct[Constructor_Main_NumberCell](v_0_box)))
	})
}

func Get_Main_colorName() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_colorName(uint32(v_0_box.IntVal)))
	})
}

func Get_Main_render() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](v_0_box)))
	})
}

func Get_Main_expectTree() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(expected_0_box gopurs_runtime.Value, actual_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_expectTree(expected_0_box.StrVal(), gopurs_runtime.CoerceToStruct[Constructor_Main_Node](actual_1_box))
	})
}

func Get_Main_renderTagged() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_renderTagged(v_0_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		redText_0_0 := Call_Main_nodeText("R", int64(17), false, "B:-3:true[E][E]", "R:9:false[E][E]")
		sevenText_1_1 := Call_Main_nodeText("R", int64(7), false, "B:-3:true[E][E]", "R:9:false[E][E]")
		trueText_2_2 := Call_Main_nodeText("R", int64(17), true, "B:-3:true[E][E]", "R:9:false[E][E]")
		blackText_3_3 := Call_Main_nodeText("B", int64(17), false, "B:-3:true[E][E]", "R:9:false[E][E]")
		__local_var_4_4 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.RecordDictInterned([]string{"black", "empty", "flagged", "other", "red", "seven"}, []gopurs_runtime.Value{gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Node{1, uint32(939353081), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}))}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer((*Constructor_Main_Node)(nil))}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), true, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}))}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(91), true, (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(42), true, (*Constructor_Main_Node)(nil)})}))}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}))}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(7), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}))}}))
		inputsRef_5_5 := gopurs_runtime.Apply(__local_var_4_4, gopurs_runtime.Value{})
		refRd_st_7 := gopurs_runtime.AsEffectRef(inputsRef_5_5)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		inputs_6_6 := refRd_val_7
		_dollar___unused_7_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "red"))))), gopurs_runtime.Str(blackText_3_3)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		_dollar___unused_8_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "black"))))), gopurs_runtime.Str(blackText_3_3)), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		_dollar___unused_9_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "empty"))))), gopurs_runtime.StrWithCodeUnits("E", 1)), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		_dollar___unused_10_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "red"))))), gopurs_runtime.Str(sevenText_1_1)), gopurs_runtime.Value{})
		_ = _dollar___unused_10_11
		_dollar___unused_11_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "seven"))))), gopurs_runtime.Str(sevenText_1_1)), gopurs_runtime.Value{})
		_ = _dollar___unused_11_12
		_dollar___unused_12_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "red"))))), gopurs_runtime.Str(trueText_2_2)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_13
		_dollar___unused_13_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "flagged"))))), gopurs_runtime.Str(trueText_2_2)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_14
		_dollar___unused_14_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "red")))), gopurs_runtime.Str(redText_0_0)), gopurs_runtime.Value{})
		_ = _dollar___unused_14_15
		_dollar___unused_15_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "black")))), gopurs_runtime.Str(blackText_3_3)), gopurs_runtime.Value{})
		_ = _dollar___unused_15_16
		_dollar___unused_16_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "empty"))))), gopurs_runtime.StrWithCodeUnits("E", 1)), gopurs_runtime.Value{})
		_ = _dollar___unused_16_17
		_dollar___unused_17_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "empty"))))), gopurs_runtime.StrWithCodeUnits("E", 1)), gopurs_runtime.Value{})
		_ = _dollar___unused_17_18
		oldVersionRef_18_19 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "red"))))})
		refRd_st_21 := gopurs_runtime.AsEffectRef(oldVersionRef_18_19)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		oldVersion_19_20 := refRd_val_21
		newVersionRef_20_22 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](oldVersion_19_20)))})
		refRd_st_24 := gopurs_runtime.AsEffectRef(newVersionRef_20_22)
		refRd_st_24.Mu.Lock()
		refRd_val_24 := refRd_st_24.Val
		refRd_st_24.Mu.Unlock()
		newVersion_21_23 := refRd_val_24
		_dollar___unused_22_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](newVersion_21_23))), gopurs_runtime.Str(Call_Main_nodeText("B", int64(7), false, "B:-3:true[E][E]", "R:9:false[E][E]"))), gopurs_runtime.Value{})
		_ = _dollar___unused_22_25
		_dollar___unused_23_26 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](oldVersion_19_20))), gopurs_runtime.Str(blackText_3_3)), gopurs_runtime.Value{})
		_ = _dollar___unused_23_26
		_dollar___unused_24_27 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "red")))), gopurs_runtime.Str(redText_0_0)), gopurs_runtime.Value{})
		_ = _dollar___unused_24_27
		_dollar___unused_25_28 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(Call_Main_swapChildren(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "black"))))), gopurs_runtime.Str(Call_Main_nodeText("B", int64(17), false, "R:9:false[E][E]", "B:-3:true[E][E]"))), gopurs_runtime.Value{})
		_ = _dollar___unused_25_28
		_dollar___unused_26_29 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(Call_Main_mixSources(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "black")), gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "other"))))), gopurs_runtime.Str(Call_Main_nodeText("B", int64(17), false, "B:-3:true[E][E]", "B:42:true[E][E]"))), gopurs_runtime.Value{})
		_ = _dollar___unused_26_29
		_dollar___unused_27_30 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "black")))), gopurs_runtime.Str(blackText_3_3)), gopurs_runtime.Value{})
		_ = _dollar___unused_27_30
		_dollar___unused_28_31 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(Call_Main_setBlackTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "black"))))), gopurs_runtime.Str(Call_Main_nodeText("B", int64(17), true, "B:-3:true[E][E]", "R:9:false[E][E]"))), gopurs_runtime.Value{})
		_ = _dollar___unused_28_31
		_dollar___unused_29_32 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_6, "black")))), gopurs_runtime.Str(blackText_3_3)), gopurs_runtime.Value{})
		_ = _dollar___unused_29_32
		taggedRef_30_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2444816644, UnsafePtr: unsafe.Pointer((&Constructor_Main_First{1, uint32(939353081), int64(41)}))})
		refRd_st_35 := gopurs_runtime.AsEffectRef(taggedRef_30_33)
		refRd_st_35.Mu.Lock()
		refRd_val_35 := refRd_st_35.Val
		refRd_st_35.Mu.Unlock()
		tagged_31_34 := refRd_val_35
		_dollar___unused_32_36 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_renderTagged(Call_Main_toSecond(tagged_31_34))), gopurs_runtime.StrWithCodeUnits("second:B:41", 11)), gopurs_runtime.Value{})
		_ = _dollar___unused_32_36
		_dollar___unused_33_37 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_renderTagged(tagged_31_34)), gopurs_runtime.StrWithCodeUnits("first:B:41", 10)), gopurs_runtime.Value{})
		_ = _dollar___unused_33_37
		zeroRef_34_38 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(0.0))
		refRd_st_40 := gopurs_runtime.AsEffectRef(zeroRef_34_38)
		refRd_st_40.Mu.Lock()
		refRd_val_40 := refRd_st_40.Val
		refRd_st_40.Mu.Unlock()
		zero_35_39 := refRd_val_40
		numberRef_36_41 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer((&Constructor_Main_NumberCell{1, -(zero_35_39.FloatVal()), int64(5)}))})
		refRd_st_43 := gopurs_runtime.AsEffectRef(numberRef_36_41)
		refRd_st_43.Mu.Lock()
		refRd_val_43 := refRd_st_43.Val
		refRd_st_43.Mu.Unlock()
		number_37_42 := refRd_val_43
		_ = number_37_42
		var __t_tag_46 uint32 = func(ordCmp_x_45 float64, ordCmp_y_45 float64) uint32 {
			if (ordCmp_x_45) < (ordCmp_y_45) {
				return uint32(1527465420)
			}
			if (ordCmp_x_45) == (ordCmp_y_45) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}((1.0)/((*Constructor_Main_NumberCell)(number_37_42.UnsafePtr).V0), 0.0)
		_ = __t_tag_46
		_dollar___unused_38_44 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_46) == 1527465420)), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _dollar___unused_38_44
		changedRef_39_47 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer(Call_Main_positiveZero(gopurs_runtime.CoerceToStruct[Constructor_Main_NumberCell](number_37_42)))})
		refRd_st_49 := gopurs_runtime.AsEffectRef(changedRef_39_47)
		refRd_st_49.Mu.Lock()
		refRd_val_49 := refRd_st_49.Val
		refRd_st_49.Mu.Unlock()
		changed_40_48 := refRd_val_49
		_ = changed_40_48
		var __t_tag_52 uint32 = func(ordCmp_x_51 float64, ordCmp_y_51 float64) uint32 {
			if (ordCmp_x_51) < (ordCmp_y_51) {
				return uint32(1527465420)
			}
			if (ordCmp_x_51) == (ordCmp_y_51) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}((1.0)/((*Constructor_Main_NumberCell)(changed_40_48.UnsafePtr).V0), 0.0)
		_ = __t_tag_52
		_dollar___unused_41_50 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_52) == 1527465420)), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _dollar___unused_41_50
		var __t_tag_55 uint32 = func(ordCmp_x_54 float64, ordCmp_y_54 float64) uint32 {
			if (ordCmp_x_54) < (ordCmp_y_54) {
				return uint32(1527465420)
			}
			if (ordCmp_x_54) == (ordCmp_y_54) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}((1.0)/((*Constructor_Main_NumberCell)(number_37_42.UnsafePtr).V0), 0.0)
		_ = __t_tag_55
		_dollar___unused_42_53 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_55) == 1527465420)), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _dollar___unused_42_53
		_dollar___unused_43_56 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int((*Constructor_Main_NumberCell)(changed_40_48.UnsafePtr).V1), gopurs_runtime.Int(int64(5))), gopurs_runtime.Value{})
		_ = _dollar___unused_43_56
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_NumberCell struct {
	Rc uint32
	V0 float64
	V1 int64
}

type Constructor_Main_Red struct {
	Rc uint32
}

type Constructor_Main_Black struct {
	Rc uint32
}

type Constructor_Main_First struct {
	Rc uint32
	V0 uint32
	V1 int64
}

type Constructor_Main_Second struct {
	Rc uint32
	V0 uint32
	V1 int64
}

type Constructor_Main_Empty struct {
	Rc uint32
}

type Constructor_Main_Node struct {
	Rc uint32
	V0 uint32
	V1 *Constructor_Main_Node
	V2 int64
	V3 bool
	V4 *Constructor_Main_Node
}

func Call_Main_toSecond(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var __t0 gopurs_runtime.Value
	{
		if v_0.Type == 9 && v_0.IntVal == 2444816644 {
			__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1617734670, UnsafePtr: unsafe.Pointer((&Constructor_Main_Second{1, uint32(939353081), (*Constructor_Main_First)(v_0.UnsafePtr).V1}))}
			goto end_branch_0
		}
	}
	{
		if v_0.Type == 9 && v_0.IntVal == 1617734670 {
			__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1617734670, UnsafePtr: unsafe.Pointer((&Constructor_Main_Second{1, uint32(939353081), (*Constructor_Main_Second)(v_0.UnsafePtr).V1}))}
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Main_swapChildren(v_0 *Constructor_Main_Node) *Constructor_Main_Node {
	var __t0 *Constructor_Main_Node
	{
		if v_0 != nil {
			__t0 = (&Constructor_Main_Node{1, uint32(939353081), (v_0).V4, (v_0).V2, (v_0).V3, (v_0).V1})
			goto end_branch_0
		}
	}
	{
		if v_0 == nil {
			__t0 = (*Constructor_Main_Node)(nil)
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[*Constructor_Main_Node]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Main_setTrue(v_0 *Constructor_Main_Node) *Constructor_Main_Node {
	var __t1 *Constructor_Main_Node
	{
		if v_0 != nil {
			var __reuse_0 *Constructor_Main_Node
			if ((v_0) != (nil)) && (((v_0).V3) == (true)) {
				__reuse_0 = v_0
			} else {
				__reuse_0 = (&Constructor_Main_Node{1, (v_0).V0, (v_0).V1, (v_0).V2, true, (v_0).V4})
			}
			__t1 = __reuse_0
			goto end_branch_1
		}
	}
	{
		if v_0 == nil {
			__t1 = (*Constructor_Main_Node)(nil)
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[*Constructor_Main_Node]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Call_Main_setSeven(v_0 *Constructor_Main_Node) *Constructor_Main_Node {
	var __t1 *Constructor_Main_Node
	{
		if v_0 != nil {
			var __reuse_0 *Constructor_Main_Node
			if ((v_0) != (nil)) && (((v_0).V2) == (int64(7))) {
				__reuse_0 = v_0
			} else {
				__reuse_0 = (&Constructor_Main_Node{1, (v_0).V0, (v_0).V1, int64(7), (v_0).V3, (v_0).V4})
			}
			__t1 = __reuse_0
			goto end_branch_1
		}
	}
	{
		if v_0 == nil {
			__t1 = (*Constructor_Main_Node)(nil)
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[*Constructor_Main_Node]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Call_Main_setBlackTrue(v_0 *Constructor_Main_Node) *Constructor_Main_Node {
	var __t0 *Constructor_Main_Node
	{
		if v_0 != nil {
			__t0 = (&Constructor_Main_Node{1, uint32(939353081), (v_0).V1, (v_0).V2, true, (v_0).V4})
			goto end_branch_0
		}
	}
	{
		if v_0 == nil {
			__t0 = (*Constructor_Main_Node)(nil)
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[*Constructor_Main_Node]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Main_setBlack(v_0 *Constructor_Main_Node) *Constructor_Main_Node {
	var __t1 *Constructor_Main_Node
	{
		if v_0 != nil {
			var __reuse_0 *Constructor_Main_Node
			if ((v_0) != (nil)) && (((v_0).V0) == (uint32(939353081))) {
				__reuse_0 = v_0
			} else {
				__reuse_0 = (&Constructor_Main_Node{1, uint32(939353081), (v_0).V1, (v_0).V2, (v_0).V3, (v_0).V4})
			}
			__t1 = __reuse_0
			goto end_branch_1
		}
	}
	{
		if v_0 == nil {
			__t1 = (*Constructor_Main_Node)(nil)
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[*Constructor_Main_Node]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Call_Main_positiveZero(v_0 *Constructor_Main_NumberCell) *Constructor_Main_NumberCell {
	return (&Constructor_Main_NumberCell{1, 0.0, (v_0).V1})
}

func Call_Main_numberMarker(v_0 *Constructor_Main_NumberCell) int64 {
	return (v_0).V1
}

func Call_Main_nodeText(color_0 string, key_1 int64, active_2 bool, left_3 string, right_4 string) string {
	var __t0 string
	{
		if active_2 {
			__t0 = "true"
			goto end_branch_0
		}
	}
	{
		__t0 = "false"
	}
end_branch_0:
	return gopurs_runtime.ConcatString4(gopurs_runtime.ConcatString4(gopurs_runtime.ConcatString4(color_0, ":", Data_Show_ShowIntImpl(key_1), ":"), __t0, "[", left_3), "][", right_4, "]")
}

func Call_Main_mixSources(v_0 *Constructor_Main_Node, v1_1 *Constructor_Main_Node) *Constructor_Main_Node {
	var __t0 *Constructor_Main_Node
	{
		if (v_0 != nil) && (v1_1 != nil) {
			__t0 = (&Constructor_Main_Node{1, uint32(939353081), (v_0).V1, (v_0).V2, (v_0).V3, (v1_1).V4})
			goto end_branch_0
		}
	}
	{
		__t0 = v_0
	}
end_branch_0:
	return __t0
}

func Call_Main_isNegativeZero(v_0 *Constructor_Main_NumberCell) bool {
	var __t_tag_1 uint32 = func(ordCmp_x_0 float64, ordCmp_y_0 float64) uint32 {
		if (ordCmp_x_0) < (ordCmp_y_0) {
			return uint32(1527465420)
		}
		if (ordCmp_x_0) == (ordCmp_y_0) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}((1.0)/((v_0).V0), 0.0)
	_ = __t_tag_1
	return (uint32(__t_tag_1) == 1527465420)
}

func Call_Main_colorName(v_0 uint32) string {
	var __t0 string
	{
		if v_0 == 1227005933 {
			__t0 = "R"
			goto end_branch_0
		}
	}
	{
		if v_0 == 939353081 {
			__t0 = "B"
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Main_render(v_0 *Constructor_Main_Node) string {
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
				if uint32(__t_tag_0) == 1227005933 {
					__t2 = "R"
					goto end_branch_2
				}
			}
			{
				var __t_tag_1 uint32 = (v_0).V0
				_ = __t_tag_1
				if uint32(__t_tag_1) == 939353081 {
					__t2 = "B"
					goto end_branch_2
				}
			}
			{
				__t2 = gopurs_runtime.Fail[string]("Failed pattern match")
			}
		end_branch_2:
			__t3 = Call_Main_nodeText(__t2, (v_0).V2, (v_0).V3, Call_Main_render((v_0).V1), Call_Main_render((v_0).V4))
			goto end_branch_3
		}
	}
	{
		__t3 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_3:
	return __t3
}

func Call_Main_expectTree(expected_0 string, actual_1 *Constructor_Main_Node) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_render(actual_1)), gopurs_runtime.Str(expected_0)))
}

func Call_Main_renderTagged(v_0 gopurs_runtime.Value) string {
	var __t6 string
	{
		if v_0.Type == 9 && v_0.IntVal == 2444816644 {
			var __t2 string
			{
				var __t_tag_0 uint32 = (*Constructor_Main_First)(v_0.UnsafePtr).V0
				_ = __t_tag_0
				if uint32(__t_tag_0) == 1227005933 {
					__t2 = "first:R:"
					goto end_branch_2
				}
			}
			{
				var __t_tag_1 uint32 = (*Constructor_Main_First)(v_0.UnsafePtr).V0
				_ = __t_tag_1
				if uint32(__t_tag_1) == 939353081 {
					__t2 = "first:B:"
					goto end_branch_2
				}
			}
			{
				__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").StrVal()
			}
		end_branch_2:
			__t6 = gopurs_runtime.ConcatString(__t2, Data_Show_ShowIntImpl((*Constructor_Main_First)(v_0.UnsafePtr).V1))
			goto end_branch_6
		}
	}
	{
		if v_0.Type == 9 && v_0.IntVal == 1617734670 {
			var __t5 string
			{
				var __t_tag_3 uint32 = (*Constructor_Main_Second)(v_0.UnsafePtr).V0
				_ = __t_tag_3
				if uint32(__t_tag_3) == 1227005933 {
					__t5 = "second:R:"
					goto end_branch_5
				}
			}
			{
				var __t_tag_4 uint32 = (*Constructor_Main_Second)(v_0.UnsafePtr).V0
				_ = __t_tag_4
				if uint32(__t_tag_4) == 939353081 {
					__t5 = "second:B:"
					goto end_branch_5
				}
			}
			{
				__t5 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").StrVal()
			}
		end_branch_5:
			__t6 = gopurs_runtime.ConcatString(__t5, Data_Show_ShowIntImpl((*Constructor_Main_Second)(v_0.UnsafePtr).V1))
			goto end_branch_6
		}
	}
	{
		__t6 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_6:
	return __t6
}
