package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1841791130 = struct {
	P_black   *Constructor_Main_Node
	P_empty   *Constructor_Main_Node
	P_flagged *Constructor_Main_Node
	P_other   *Constructor_Main_Node
	P_red     *Constructor_Main_Node
	P_seven   *Constructor_Main_Node
}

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
		inputsRef_4_4 := gopurs_runtime.NewEffectRef(BoxRec_Main_1841791130(GRec_Main_1841791130{(&Constructor_Main_Node{1, uint32(939353081), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}), (*Constructor_Main_Node)(nil), (&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), true, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(91), true, (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(42), true, (*Constructor_Main_Node)(nil)})}), (&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}), (&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(7), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})})}))
		refRd_st_6 := gopurs_runtime.AsEffectRef(inputsRef_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		inputs_5_5 := refRd_val_6
		_dollar___unused_6_7 := gopurs_runtime.Apply(Call_Main_expectTree(blackText_3_3, Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "red")))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_7_8 := gopurs_runtime.Apply(Call_Main_expectTree(blackText_3_3, Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "black")))), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		_dollar___unused_8_9 := gopurs_runtime.Apply(Call_Main_expectTree("E", Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "empty")))), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		_dollar___unused_9_10 := gopurs_runtime.Apply(Call_Main_expectTree(sevenText_1_1, Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "red")))), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		_dollar___unused_10_11 := gopurs_runtime.Apply(Call_Main_expectTree(sevenText_1_1, Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "seven")))), gopurs_runtime.Value{})
		_ = _dollar___unused_10_11
		_dollar___unused_11_12 := gopurs_runtime.Apply(Call_Main_expectTree(trueText_2_2, Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "red")))), gopurs_runtime.Value{})
		_ = _dollar___unused_11_12
		_dollar___unused_12_13 := gopurs_runtime.Apply(Call_Main_expectTree(trueText_2_2, Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "flagged")))), gopurs_runtime.Value{})
		_ = _dollar___unused_12_13
		_dollar___unused_13_14 := gopurs_runtime.Apply(Call_Main_expectTree(redText_0_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "red"))), gopurs_runtime.Value{})
		_ = _dollar___unused_13_14
		_dollar___unused_14_15 := gopurs_runtime.Apply(Call_Main_expectTree(blackText_3_3, gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "black"))), gopurs_runtime.Value{})
		_ = _dollar___unused_14_15
		_dollar___unused_15_16 := gopurs_runtime.Apply(Call_Main_expectTree("E", Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "empty")))), gopurs_runtime.Value{})
		_ = _dollar___unused_15_16
		_dollar___unused_16_17 := gopurs_runtime.Apply(Call_Main_expectTree("E", Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "empty")))), gopurs_runtime.Value{})
		_ = _dollar___unused_16_17
		oldVersionRef_17_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "red"))))})
		refRd_st_20 := gopurs_runtime.AsEffectRef(oldVersionRef_17_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		oldVersion_18_19 := refRd_val_20
		newVersionRef_19_21 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](oldVersion_18_19)))})
		refRd_st_23 := gopurs_runtime.AsEffectRef(newVersionRef_19_21)
		refRd_st_23.Mu.Lock()
		refRd_val_23 := refRd_st_23.Val
		refRd_st_23.Mu.Unlock()
		newVersion_20_22 := refRd_val_23
		_dollar___unused_21_24 := gopurs_runtime.Apply(Call_Main_expectTree(Call_Main_nodeText("B", int64(7), false, "B:-3:true[E][E]", "R:9:false[E][E]"), gopurs_runtime.CoerceToStruct[Constructor_Main_Node](newVersion_20_22)), gopurs_runtime.Value{})
		_ = _dollar___unused_21_24
		_dollar___unused_22_25 := gopurs_runtime.Apply(Call_Main_expectTree(blackText_3_3, gopurs_runtime.CoerceToStruct[Constructor_Main_Node](oldVersion_18_19)), gopurs_runtime.Value{})
		_ = _dollar___unused_22_25
		_dollar___unused_23_26 := gopurs_runtime.Apply(Call_Main_expectTree(redText_0_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "red"))), gopurs_runtime.Value{})
		_ = _dollar___unused_23_26
		_dollar___unused_24_27 := gopurs_runtime.Apply(Call_Main_expectTree(Call_Main_nodeText("B", int64(17), false, "R:9:false[E][E]", "B:-3:true[E][E]"), Call_Main_swapChildren(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "black")))), gopurs_runtime.Value{})
		_ = _dollar___unused_24_27
		_dollar___unused_25_28 := gopurs_runtime.Apply(Call_Main_expectTree(Call_Main_nodeText("B", int64(17), false, "B:-3:true[E][E]", "B:42:true[E][E]"), Call_Main_mixSources(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "black")), gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "other")))), gopurs_runtime.Value{})
		_ = _dollar___unused_25_28
		_dollar___unused_26_29 := gopurs_runtime.Apply(Call_Main_expectTree(blackText_3_3, gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "black"))), gopurs_runtime.Value{})
		_ = _dollar___unused_26_29
		_dollar___unused_27_30 := gopurs_runtime.Apply(Call_Main_expectTree(Call_Main_nodeText("B", int64(17), true, "B:-3:true[E][E]", "R:9:false[E][E]"), Call_Main_setBlackTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "black")))), gopurs_runtime.Value{})
		_ = _dollar___unused_27_30
		_dollar___unused_28_31 := gopurs_runtime.Apply(Call_Main_expectTree(blackText_3_3, gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_5_5, "black"))), gopurs_runtime.Value{})
		_ = _dollar___unused_28_31
		taggedRef_29_32 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2444816644, UnsafePtr: unsafe.Pointer((&Constructor_Main_First{1, uint32(939353081), int64(41)}))})
		refRd_st_34 := gopurs_runtime.AsEffectRef(taggedRef_29_32)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		tagged_30_33 := refRd_val_34
		__local_var_31_35 := Call_Main_renderTagged(Call_Main_toSecond(tagged_30_33))
		result_32_36 := (__local_var_31_35) == ("second:B:41")
		_ = result_32_36
		message_33_37 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("second:B:41"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_31_35))
		__local_var_34_38 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_37))
		_ = __local_var_34_38
		var __t41 gopurs_runtime.Value
		if (result_32_36) != (true) {
			__t41 = gopurs_runtime.Apply(__local_var_34_38, gopurs_runtime.Value{})
		} else {
			__t41 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_40 := __t41
		_ = _dollar___unused_35_40
		_dollar___unused_35_39 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_33_37), gopurs_runtime.Bool(result_32_36), gopurs_runtime.Value{})
		_ = _dollar___unused_35_39
		__local_var_36_42 := Call_Main_renderTagged(tagged_30_33)
		result_37_43 := (__local_var_36_42) == ("first:B:41")
		_ = result_37_43
		message_38_44 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("first:B:41"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_36_42))
		__local_var_39_45 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_44))
		_ = __local_var_39_45
		var __t48 gopurs_runtime.Value
		if (result_37_43) != (true) {
			__t48 = gopurs_runtime.Apply(__local_var_39_45, gopurs_runtime.Value{})
		} else {
			__t48 = Get_Data_Unit_unit()
		}
		_dollar___unused_40_47 := __t48
		_ = _dollar___unused_40_47
		_dollar___unused_40_46 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_38_44), gopurs_runtime.Bool(result_37_43), gopurs_runtime.Value{})
		_ = _dollar___unused_40_46
		zeroRef_41_49 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(0.0))
		refRd_st_51 := gopurs_runtime.AsEffectRef(zeroRef_41_49)
		refRd_st_51.Mu.Lock()
		refRd_val_51 := refRd_st_51.Val
		refRd_st_51.Mu.Unlock()
		zero_42_50 := refRd_val_51
		numberRef_43_52 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer((&Constructor_Main_NumberCell{1, -(zero_42_50.FloatVal()), int64(5)}))})
		refRd_st_54 := gopurs_runtime.AsEffectRef(numberRef_43_52)
		refRd_st_54.Mu.Lock()
		refRd_val_54 := refRd_st_54.Val
		refRd_st_54.Mu.Unlock()
		number_44_53 := refRd_val_54
		__local_var_45_55 := ((1.0) / ((*Constructor_Main_NumberCell)(number_44_53.UnsafePtr).V0)) < (0.0)
		_ = __local_var_45_55
		var __t57 string
		{
			if __local_var_45_55 {
				__t57 = "Expected: true\x0aActual:   true"
				goto end_branch_57
			}
		}
		{
			__t57 = "Expected: true\x0aActual:   false"
		}
	end_branch_57:
		message_46_56 := __t57
		__local_var_47_58 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_46_56))
		_ = __local_var_47_58
		var __t61 gopurs_runtime.Value
		if (__local_var_45_55) != (true) {
			__t61 = gopurs_runtime.Apply(__local_var_47_58, gopurs_runtime.Value{})
		} else {
			__t61 = Get_Data_Unit_unit()
		}
		_dollar___unused_48_60 := __t61
		_ = _dollar___unused_48_60
		_dollar___unused_48_59 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_46_56), gopurs_runtime.Bool(__local_var_45_55), gopurs_runtime.Value{})
		_ = _dollar___unused_48_59
		changedRef_49_62 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer(Call_Main_positiveZero(gopurs_runtime.CoerceToStruct[Constructor_Main_NumberCell](number_44_53)))})
		refRd_st_64 := gopurs_runtime.AsEffectRef(changedRef_49_62)
		refRd_st_64.Mu.Lock()
		refRd_val_64 := refRd_st_64.Val
		refRd_st_64.Mu.Unlock()
		changed_50_63 := refRd_val_64
		__local_var_51_65 := ((1.0) / ((*Constructor_Main_NumberCell)(changed_50_63.UnsafePtr).V0)) < (0.0)
		result_52_66 := (__local_var_51_65) != (true)
		_ = result_52_66
		var __t68 string
		{
			if __local_var_51_65 {
				__t68 = "Expected: false\x0aActual:   true"
				goto end_branch_68
			}
		}
		{
			__t68 = "Expected: false\x0aActual:   false"
		}
	end_branch_68:
		message_53_67 := __t68
		__local_var_54_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_67))
		_ = __local_var_54_69
		var __t72 gopurs_runtime.Value
		if (result_52_66) != (true) {
			__t72 = gopurs_runtime.Apply(__local_var_54_69, gopurs_runtime.Value{})
		} else {
			__t72 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_71 := __t72
		_ = _dollar___unused_55_71
		_dollar___unused_55_70 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_53_67), gopurs_runtime.Bool(result_52_66), gopurs_runtime.Value{})
		_ = _dollar___unused_55_70
		__local_var_56_73 := ((1.0) / ((*Constructor_Main_NumberCell)(number_44_53.UnsafePtr).V0)) < (0.0)
		_ = __local_var_56_73
		var __t75 string
		{
			if __local_var_56_73 {
				__t75 = "Expected: true\x0aActual:   true"
				goto end_branch_75
			}
		}
		{
			__t75 = "Expected: true\x0aActual:   false"
		}
	end_branch_75:
		message_57_74 := __t75
		__local_var_58_76 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_57_74))
		_ = __local_var_58_76
		var __t79 gopurs_runtime.Value
		if (__local_var_56_73) != (true) {
			__t79 = gopurs_runtime.Apply(__local_var_58_76, gopurs_runtime.Value{})
		} else {
			__t79 = Get_Data_Unit_unit()
		}
		_dollar___unused_59_78 := __t79
		_ = _dollar___unused_59_78
		_dollar___unused_59_77 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_57_74), gopurs_runtime.Bool(__local_var_56_73), gopurs_runtime.Value{})
		_ = _dollar___unused_59_77
		result_60_80 := ((*Constructor_Main_NumberCell)(changed_50_63.UnsafePtr).V1) == (int64(5))
		_ = result_60_80
		message_61_81 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(5)), "\x0aActual:   ", Data_Show_ShowIntImpl((*Constructor_Main_NumberCell)(changed_50_63.UnsafePtr).V1))
		__local_var_62_82 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_81))
		_ = __local_var_62_82
		var __t85 gopurs_runtime.Value
		if (result_60_80) != (true) {
			__t85 = gopurs_runtime.Apply(__local_var_62_82, gopurs_runtime.Value{})
		} else {
			__t85 = Get_Data_Unit_unit()
		}
		_dollar___unused_63_84 := __t85
		_ = _dollar___unused_63_84
		_dollar___unused_63_83 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_61_81), gopurs_runtime.Bool(result_60_80), gopurs_runtime.Value{})
		_ = _dollar___unused_63_83
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main___gopurs_owned_mixSources_0_consume(__arg0 *Constructor_Main_Node, __arg1 *Constructor_Main_Node, __donor *Constructor_Main_Node) *Constructor_Main_Node {
	if ((__arg0) != (nil)) && ((__arg1) != (nil)) {
		__scalar_3 := uint32(939353081)
		__read_7 := __arg1.V4
		__dead_8 := __arg0
		__dead_8.V0 = __scalar_3
		__dead_8.V4 = __read_7
		return __dead_8
	} else {
		__read_0 := __arg0
		return __read_0
	}
}

func Call_Main___gopurs_owned_mixSources_0(__arg0 *Constructor_Main_Node, __arg1 *Constructor_Main_Node) *Constructor_Main_Node {
	return Call_Main___gopurs_owned_mixSources_0_consume(__arg0, __arg1, nil)
}

func Call_Main___gopurs_owned_setBlack_0_consume(__arg0 *Constructor_Main_Node, __donor *Constructor_Main_Node) *Constructor_Main_Node {
	if (__arg0) != (nil) {
		__scalar_1 := uint32(939353081)
		__dead_6 := __arg0
		__dead_6.V0 = __scalar_1
		return __dead_6
	} else {
		return nil
	}
}

func Call_Main___gopurs_owned_setBlack_0(__arg0 *Constructor_Main_Node) *Constructor_Main_Node {
	return Call_Main___gopurs_owned_setBlack_0_consume(__arg0, nil)
}

func Call_Main___gopurs_owned_setBlackTrue_0_consume(__arg0 *Constructor_Main_Node, __donor *Constructor_Main_Node) *Constructor_Main_Node {
	if (__arg0) != (nil) {
		__scalar_1 := uint32(939353081)
		__scalar_4 := bool(true)
		__dead_6 := __arg0
		__dead_6.V0 = __scalar_1
		__dead_6.V3 = __scalar_4
		return __dead_6
	} else {
		return nil
	}
}

func Call_Main___gopurs_owned_setBlackTrue_0(__arg0 *Constructor_Main_Node) *Constructor_Main_Node {
	return Call_Main___gopurs_owned_setBlackTrue_0_consume(__arg0, nil)
}

func Call_Main___gopurs_owned_setSeven_0_consume(__arg0 *Constructor_Main_Node, __donor *Constructor_Main_Node) *Constructor_Main_Node {
	if (__arg0) != (nil) {
		__scalar_3 := int64(int64(7))
		__dead_6 := __arg0
		__dead_6.V2 = __scalar_3
		return __dead_6
	} else {
		return nil
	}
}

func Call_Main___gopurs_owned_setSeven_0(__arg0 *Constructor_Main_Node) *Constructor_Main_Node {
	return Call_Main___gopurs_owned_setSeven_0_consume(__arg0, nil)
}

func Call_Main___gopurs_owned_setTrue_0_consume(__arg0 *Constructor_Main_Node, __donor *Constructor_Main_Node) *Constructor_Main_Node {
	if (__arg0) != (nil) {
		__scalar_4 := bool(true)
		__dead_6 := __arg0
		__dead_6.V3 = __scalar_4
		return __dead_6
	} else {
		return nil
	}
}

func Call_Main___gopurs_owned_setTrue_0(__arg0 *Constructor_Main_Node) *Constructor_Main_Node {
	return Call_Main___gopurs_owned_setTrue_0_consume(__arg0, nil)
}

func Call_Main___gopurs_owned_swapChildren_0_consume(__arg0 *Constructor_Main_Node, __donor *Constructor_Main_Node) *Constructor_Main_Node {
	if (__arg0) != (nil) {
		__scalar_1 := uint32(939353081)
		__read_2 := __arg0.V4
		__read_5 := __arg0.V1
		__dead_6 := __arg0
		__dead_6.V0 = __scalar_1
		__dead_6.V1 = __read_2
		__dead_6.V4 = __read_5
		return __dead_6
	} else {
		return nil
	}
}

func Call_Main___gopurs_owned_swapChildren_0(__arg0 *Constructor_Main_Node) *Constructor_Main_Node {
	return Call_Main___gopurs_owned_swapChildren_0_consume(__arg0, nil)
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
	{
		if v_0.Type == 9 && v_0.IntVal == 2444816644 {
			return gopurs_runtime.Value{Type: 9, IntVal: 1617734670, UnsafePtr: unsafe.Pointer((&Constructor_Main_Second{1, uint32(939353081), (*Constructor_Main_First)(v_0.UnsafePtr).V1}))}
		}
	}
	{
		if v_0.Type == 9 && v_0.IntVal == 1617734670 {
			return gopurs_runtime.Value{Type: 9, IntVal: 1617734670, UnsafePtr: unsafe.Pointer((&Constructor_Main_Second{1, uint32(939353081), (*Constructor_Main_Second)(v_0.UnsafePtr).V1}))}
		}
	}
	{
		return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_swapChildren(v_0 *Constructor_Main_Node) *Constructor_Main_Node {
	if v_0 != nil {
		return (&Constructor_Main_Node{1, uint32(939353081), (v_0).V4, (v_0).V2, (v_0).V3, (v_0).V1})
	} else {
		return (*Constructor_Main_Node)(nil)
	}
}

func Call_Main_setTrue(v_0 *Constructor_Main_Node) *Constructor_Main_Node {
	if v_0 != nil {
		var __reuse_0 *Constructor_Main_Node
		if ((v_0) != (nil)) && (((v_0).V3) == (true)) {
			__reuse_0 = v_0
		} else {
			__reuse_0 = (&Constructor_Main_Node{1, (v_0).V0, (v_0).V1, (v_0).V2, true, (v_0).V4})
		}
		return __reuse_0
	} else {
		return (*Constructor_Main_Node)(nil)
	}
}

func Call_Main_setSeven(v_0 *Constructor_Main_Node) *Constructor_Main_Node {
	if v_0 != nil {
		var __reuse_0 *Constructor_Main_Node
		if ((v_0) != (nil)) && (((v_0).V2) == (int64(7))) {
			__reuse_0 = v_0
		} else {
			__reuse_0 = (&Constructor_Main_Node{1, (v_0).V0, (v_0).V1, int64(7), (v_0).V3, (v_0).V4})
		}
		return __reuse_0
	} else {
		return (*Constructor_Main_Node)(nil)
	}
}

func Call_Main_setBlackTrue(v_0 *Constructor_Main_Node) *Constructor_Main_Node {
	if v_0 != nil {
		return (&Constructor_Main_Node{1, uint32(939353081), (v_0).V1, (v_0).V2, true, (v_0).V4})
	} else {
		return (*Constructor_Main_Node)(nil)
	}
}

func Call_Main_setBlack(v_0 *Constructor_Main_Node) *Constructor_Main_Node {
	if v_0 != nil {
		var __reuse_0 *Constructor_Main_Node
		if ((v_0) != (nil)) && (((v_0).V0) == (uint32(939353081))) {
			__reuse_0 = v_0
		} else {
			__reuse_0 = (&Constructor_Main_Node{1, uint32(939353081), (v_0).V1, (v_0).V2, (v_0).V3, (v_0).V4})
		}
		return __reuse_0
	} else {
		return (*Constructor_Main_Node)(nil)
	}
}

func Call_Main_positiveZero(v_0 *Constructor_Main_NumberCell) *Constructor_Main_NumberCell {
	return (&Constructor_Main_NumberCell{1, 0.0, (v_0).V1})
}

func Call_Main_numberMarker(v_0 *Constructor_Main_NumberCell) int64 {
	return (v_0).V1
}

func Write_Main_nodeText(__wsb *gopurs_runtime.StringBuilder, color_0 string, key_1 int64, active_2 bool, left_3 string, right_4 string) {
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
	__wsb.WriteString(color_0)
	__wsb.WriteByte(byte(58))
	__wsb.WriteInt(key_1)
	__wsb.WriteByte(byte(58))
	__wsb.WriteString(__t0)
	__wsb.WriteByte(byte(91))
	__wsb.WriteString(left_3)
	__wsb.WriteString("][")
	__wsb.WriteString(right_4)
	__wsb.WriteByte(byte(93))
	return
}

func Call_Main_nodeText(color_0 string, key_1 int64, active_2 bool, left_3 string, right_4 string) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_nodeText(&__wsb, color_0, key_1, active_2, left_3, right_4)
	return __wsb.Finish()
}

func Call_Main_mixSources(v_0 *Constructor_Main_Node, v1_1 *Constructor_Main_Node) *Constructor_Main_Node {
	{
		if (v_0 != nil) && (v1_1 != nil) {
			return (&Constructor_Main_Node{1, uint32(939353081), (v_0).V1, (v_0).V2, (v_0).V3, (v1_1).V4})
		}
	}
	{
		return v_0
	}
}

func Call_Main_isNegativeZero(v_0 *Constructor_Main_NumberCell) bool {
	return ((1.0) / ((v_0).V0)) < (0.0)
}

func Call_Main_colorName(v_0 uint32) string {
	{
		if v_0 == 1227005933 {
			return "R"
		}
	}
	{
		if v_0 == 939353081 {
			return "B"
		}
	}
	{
		return gopurs_runtime.Fail[string]("Failed pattern match")
	}
}

func Write_Main_render(__wsb *gopurs_runtime.StringBuilder, v_0 *Constructor_Main_Node) {
	if v_0 == nil {
		__wsb.WriteByte(byte(69))
		return
	} else {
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
		Write_Main_nodeText(__wsb, __t2, (v_0).V2, (v_0).V3, Call_Main_render((v_0).V1), Call_Main_render((v_0).V4))
		return
	}
}

func Call_Main_render(v_0 *Constructor_Main_Node) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_render(&__wsb, v_0)
	return __wsb.Finish()
}

func Call_Main_expectTree(expected_0 string, actual_1 *Constructor_Main_Node) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := Call_Main_render(actual_1)
		result_3_1 := (__local_var_2_0) == (expected_0)
		_ = result_3_1
		message_4_2 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_0), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_0))
		__local_var_5_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_2))
		_ = __local_var_5_3
		var __t5 gopurs_runtime.Value
		if (result_3_1) != (true) {
			__t5 = gopurs_runtime.Apply(__local_var_5_3, gopurs_runtime.Value{})
		} else {
			__t5 = Get_Data_Unit_unit()
		}
		_dollar___unused_7_4 := __t5
		_ = _dollar___unused_7_4
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_4_2), gopurs_runtime.Bool(result_3_1), gopurs_runtime.Value{})
	})
}

func Write_Main_renderTagged(__wsb *gopurs_runtime.StringBuilder, v_0 gopurs_runtime.Value) {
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
			__wsb.WriteString(__t2)
			__wsb.WriteInt((*Constructor_Main_First)(v_0.UnsafePtr).V1)
			return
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
			__wsb.WriteString(__t5)
			__wsb.WriteInt((*Constructor_Main_Second)(v_0.UnsafePtr).V1)
			return
		}
	}
	{
		_ = gopurs_runtime.Fail[string]("Failed pattern match")
		return
	}
}

func Call_Main_renderTagged(v_0 gopurs_runtime.Value) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_renderTagged(&__wsb, v_0)
	return __wsb.Finish()
}

func BoxRec_Main_1841791130(orig GRec_Main_1841791130) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_black)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_empty)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_flagged)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_other)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_red)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_seven)}})
}

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("black", "empty", "flagged", "other", "red", "seven")
