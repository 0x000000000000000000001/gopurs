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

//go:noinline
func Get_Main_NumberCell() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer((&Constructor_Main_NumberCell{1, value0.FloatVal(), value1.IntVal}))}
		})
	})
}

func Get_Main_setBlack() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](_dollar_clause0_0_box)))}
	})
}

func Get_Main_setSeven() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](_dollar_clause0_0_box)))}
	})
}

func Get_Main_setTrue() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](_dollar_clause0_0_box)))}
	})
}

func Get_Main_swapChildren() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_swapChildren(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](_dollar_clause0_0_box)))}
	})
}

func Get_Main_mixSources() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_mixSources(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](_dollar_clause0_0_box), gopurs_runtime.CoerceToStruct[Constructor_Main_Node](_dollar_clause1_1_box)))}
	})
}

func Get_Main_setBlackTrue() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setBlackTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](_dollar_clause0_0_box)))}
	})
}

func Get_Main_toSecond() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_toSecond)
}

func Get_Main_positiveZero() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_arg0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer(Call_Main_positiveZero(gopurs_runtime.CoerceToStruct[Constructor_Main_NumberCell](_arg0_0_box)))}
	})
}

func Get_Main_isNegativeZero() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_arg0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_isNegativeZero(gopurs_runtime.CoerceToStruct[Constructor_Main_NumberCell](_arg0_0_box)))
	})
}

func Get_Main_numberMarker() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_arg0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_numberMarker(gopurs_runtime.CoerceToStruct[Constructor_Main_NumberCell](_arg0_0_box)))
	})
}

func Get_Main_colorName() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_colorName(uint32(_dollar_clause0_0_box.IntVal)))
	})
}

func Get_Main_nodeText() gopurs_runtime.Value {
	return gopurs_runtime.Func5(func(color_0_box gopurs_runtime.Value, key_1_box gopurs_runtime.Value, active_2_box gopurs_runtime.Value, left_3_box gopurs_runtime.Value, right_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_nodeText(color_0_box.StrVal(), key_1_box.IntVal, (active_2_box.IntVal) != (0), left_3_box.StrVal(), right_4_box.StrVal()))
	})
}

func Get_Main_render() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](_dollar_clause0_0_box)))
	})
}

func Get_Main_renderTagged() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_renderTagged(_dollar_clause0_0_box))
	})
}

func Get_Main_expectTree() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(expected_0_box gopurs_runtime.Value, actual_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_expectTree(expected_0_box.StrVal(), gopurs_runtime.CoerceToStruct[Constructor_Main_Node](actual_1_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		redText_0_0 := Call_Main_nodeText("R", int64(17), false, "B:-3:true[E][E]", "R:9:false[E][E]")
		blackText_1_1 := Call_Main_nodeText("B", int64(17), false, "B:-3:true[E][E]", "R:9:false[E][E]")
		sevenText_2_2 := Call_Main_nodeText("R", int64(7), false, "B:-3:true[E][E]", "R:9:false[E][E]")
		trueText_3_3 := Call_Main_nodeText("R", int64(17), true, "B:-3:true[E][E]", "R:9:false[E][E]")
		inputsRef_5_4 := gopurs_runtime.NewEffectRef(BoxRec_Main_1841791130(GRec_Main_1841791130{(&Constructor_Main_Node{1, uint32(939353081), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}), (*Constructor_Main_Node)(nil), (&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), true, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(91), true, (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(42), true, (*Constructor_Main_Node)(nil)})}), (&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}), (&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(7), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})})}))
		refRd_st_6 := gopurs_runtime.AsEffectRef(inputsRef_5_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		inputs_6_5 := refRd_val_6
		_unused22_7_7 := gopurs_runtime.Apply(Call_Main_expectTree(blackText_1_1, Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "red")))), gopurs_runtime.Value{})
		_ = _unused22_7_7
		_unused28_8_8 := gopurs_runtime.Apply(Call_Main_expectTree(blackText_1_1, Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black")))), gopurs_runtime.Value{})
		_ = _unused28_8_8
		_unused34_9_9 := gopurs_runtime.Apply(Call_Main_expectTree("E", Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "empty")))), gopurs_runtime.Value{})
		_ = _unused34_9_9
		_unused40_10_10 := gopurs_runtime.Apply(Call_Main_expectTree(sevenText_2_2, Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "red")))), gopurs_runtime.Value{})
		_ = _unused40_10_10
		_unused46_11_11 := gopurs_runtime.Apply(Call_Main_expectTree(sevenText_2_2, Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "seven")))), gopurs_runtime.Value{})
		_ = _unused46_11_11
		_unused52_12_12 := gopurs_runtime.Apply(Call_Main_expectTree(trueText_3_3, Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "red")))), gopurs_runtime.Value{})
		_ = _unused52_12_12
		_unused58_13_13 := gopurs_runtime.Apply(Call_Main_expectTree(trueText_3_3, Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "flagged")))), gopurs_runtime.Value{})
		_ = _unused58_13_13
		_unused64_14_14 := gopurs_runtime.Apply(Call_Main_expectTree(redText_0_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "red"))), gopurs_runtime.Value{})
		_ = _unused64_14_14
		_unused70_15_15 := gopurs_runtime.Apply(Call_Main_expectTree(blackText_1_1, gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black"))), gopurs_runtime.Value{})
		_ = _unused70_15_15
		_unused76_16_16 := gopurs_runtime.Apply(Call_Main_expectTree("E", Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "empty")))), gopurs_runtime.Value{})
		_ = _unused76_16_16
		_unused82_17_17 := gopurs_runtime.Apply(Call_Main_expectTree("E", Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "empty")))), gopurs_runtime.Value{})
		_ = _unused82_17_17
		oldVersionRef_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "red"))))})
		refRd_st_20 := gopurs_runtime.AsEffectRef(oldVersionRef_18_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		oldVersion_19_19 := refRd_val_20
		newVersionRef_20_21 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](oldVersion_19_19)))})
		refRd_st_23 := gopurs_runtime.AsEffectRef(newVersionRef_20_21)
		refRd_st_23.Mu.Lock()
		refRd_val_23 := refRd_st_23.Val
		refRd_st_23.Mu.Unlock()
		newVersion_21_22 := refRd_val_23
		_unused104_22_24 := gopurs_runtime.Apply(Call_Main_expectTree(Call_Main_nodeText("B", int64(7), false, "B:-3:true[E][E]", "R:9:false[E][E]"), gopurs_runtime.CoerceToStruct[Constructor_Main_Node](newVersion_21_22)), gopurs_runtime.Value{})
		_ = _unused104_22_24
		_unused108_23_25 := gopurs_runtime.Apply(Call_Main_expectTree(blackText_1_1, gopurs_runtime.CoerceToStruct[Constructor_Main_Node](oldVersion_19_19)), gopurs_runtime.Value{})
		_ = _unused108_23_25
		_unused114_24_26 := gopurs_runtime.Apply(Call_Main_expectTree(redText_0_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "red"))), gopurs_runtime.Value{})
		_ = _unused114_24_26
		_unused120_25_27 := gopurs_runtime.Apply(Call_Main_expectTree(Call_Main_nodeText("B", int64(17), false, "R:9:false[E][E]", "B:-3:true[E][E]"), Call_Main_swapChildren(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black")))), gopurs_runtime.Value{})
		_ = _unused120_25_27
		_unused128_26_28 := gopurs_runtime.Apply(Call_Main_expectTree(Call_Main_nodeText("B", int64(17), false, "B:-3:true[E][E]", "B:42:true[E][E]"), Call_Main_mixSources(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black")), gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "other")))), gopurs_runtime.Value{})
		_ = _unused128_26_28
		_unused134_27_29 := gopurs_runtime.Apply(Call_Main_expectTree(blackText_1_1, gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black"))), gopurs_runtime.Value{})
		_ = _unused134_27_29
		_unused140_28_30 := gopurs_runtime.Apply(Call_Main_expectTree(Call_Main_nodeText("B", int64(17), true, "B:-3:true[E][E]", "R:9:false[E][E]"), Call_Main_setBlackTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black")))), gopurs_runtime.Value{})
		_ = _unused140_28_30
		_unused146_29_31 := gopurs_runtime.Apply(Call_Main_expectTree(blackText_1_1, gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black"))), gopurs_runtime.Value{})
		_ = _unused146_29_31
		taggedRef_30_32 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2444816644, UnsafePtr: unsafe.Pointer((&Constructor_Main_First{1, uint32(939353081), int64(41)}))})
		refRd_st_34 := gopurs_runtime.AsEffectRef(taggedRef_30_32)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		tagged_31_33 := refRd_val_34
		__local_var_32_35 := Call_Main_renderTagged(Call_Main_toSecond(tagged_31_33))
		message_33_36 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("second:B:41"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_32_35))
		result_34_37 := (__local_var_32_35) == ("second:B:41")
		_ = result_34_37
		__local_var_35_38 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_36))
		_ = __local_var_35_38
		var __t41 gopurs_runtime.Value
		if (result_34_37) != (true) {
			__t41 = gopurs_runtime.Apply(__local_var_35_38, gopurs_runtime.Value{})
		} else {
			__t41 = Get_Data_Unit_unit()
		}
		_unused21_36_40 := __t41
		_ = _unused21_36_40
		__ffi_effect_arg_43 := message_33_36
		__ffi_effect_arg_44 := result_34_37
		_unused159_36_39 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_43, __ffi_effect_arg_44)
		_ = _unused159_36_39
		__local_var_37_45 := Call_Main_renderTagged(tagged_31_33)
		message_38_46 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("first:B:41"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_37_45))
		result_39_47 := (__local_var_37_45) == ("first:B:41")
		_ = result_39_47
		__local_var_40_48 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_46))
		_ = __local_var_40_48
		var __t51 gopurs_runtime.Value
		if (result_39_47) != (true) {
			__t51 = gopurs_runtime.Apply(__local_var_40_48, gopurs_runtime.Value{})
		} else {
			__t51 = Get_Data_Unit_unit()
		}
		_unused21_41_50 := __t51
		_ = _unused21_41_50
		__ffi_effect_arg_53 := message_38_46
		__ffi_effect_arg_54 := result_39_47
		_unused164_41_49 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_53, __ffi_effect_arg_54)
		_ = _unused164_41_49
		zeroRef_42_55 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(0.0))
		refRd_st_57 := gopurs_runtime.AsEffectRef(zeroRef_42_55)
		refRd_st_57.Mu.Lock()
		refRd_val_57 := refRd_st_57.Val
		refRd_st_57.Mu.Unlock()
		zero_43_56 := refRd_val_57
		numberRef_44_58 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer((&Constructor_Main_NumberCell{1, -(zero_43_56.FloatVal()), int64(5)}))})
		refRd_st_60 := gopurs_runtime.AsEffectRef(numberRef_44_58)
		refRd_st_60.Mu.Lock()
		refRd_val_60 := refRd_st_60.Val
		refRd_st_60.Mu.Unlock()
		number_45_59 := refRd_val_60
		__local_var_46_61 := ((1.0) / ((*Constructor_Main_NumberCell)(number_45_59.UnsafePtr).V0)) < (0.0)
		_ = __local_var_46_61
		var __t63 string
		{
			if __local_var_46_61 {
				__t63 = "Expected: true\x0aActual:   true"
				goto end_branch_63
			}
		}
		{
			__t63 = "Expected: true\x0aActual:   false"
		}
	end_branch_63:
		message_47_62 := __t63
		__local_var_48_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_62))
		_ = __local_var_48_64
		var __t67 gopurs_runtime.Value
		if (__local_var_46_61) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_48_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_unused21_49_66 := __t67
		_ = _unused21_49_66
		__ffi_effect_arg_69 := message_47_62
		__ffi_effect_arg_70 := __local_var_46_61
		_unused186_49_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _unused186_49_65
		changedRef_50_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer(Call_Main_positiveZero(gopurs_runtime.CoerceToStruct[Constructor_Main_NumberCell](number_45_59)))})
		refRd_st_73 := gopurs_runtime.AsEffectRef(changedRef_50_71)
		refRd_st_73.Mu.Lock()
		refRd_val_73 := refRd_st_73.Val
		refRd_st_73.Mu.Unlock()
		changed_51_72 := refRd_val_73
		__local_var_52_74 := ((1.0) / ((*Constructor_Main_NumberCell)(changed_51_72.UnsafePtr).V0)) < (0.0)
		_ = __local_var_52_74
		var __t76 string
		{
			if __local_var_52_74 {
				__t76 = "Expected: false\x0aActual:   true"
				goto end_branch_76
			}
		}
		{
			__t76 = "Expected: false\x0aActual:   false"
		}
	end_branch_76:
		message_53_75 := __t76
		result_54_77 := (__local_var_52_74) != (true)
		_ = result_54_77
		__local_var_55_78 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_75))
		_ = __local_var_55_78
		var __t81 gopurs_runtime.Value
		if (result_54_77) != (true) {
			__t81 = gopurs_runtime.Apply(__local_var_55_78, gopurs_runtime.Value{})
		} else {
			__t81 = Get_Data_Unit_unit()
		}
		_unused21_56_80 := __t81
		_ = _unused21_56_80
		__ffi_effect_arg_83 := message_53_75
		__ffi_effect_arg_84 := result_54_77
		_unused199_56_79 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_83, __ffi_effect_arg_84)
		_ = _unused199_56_79
		__local_var_57_85 := ((1.0) / ((*Constructor_Main_NumberCell)(number_45_59.UnsafePtr).V0)) < (0.0)
		_ = __local_var_57_85
		var __t87 string
		{
			if __local_var_57_85 {
				__t87 = "Expected: true\x0aActual:   true"
				goto end_branch_87
			}
		}
		{
			__t87 = "Expected: true\x0aActual:   false"
		}
	end_branch_87:
		message_58_86 := __t87
		__local_var_59_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_86))
		_ = __local_var_59_88
		var __t91 gopurs_runtime.Value
		if (__local_var_57_85) != (true) {
			__t91 = gopurs_runtime.Apply(__local_var_59_88, gopurs_runtime.Value{})
		} else {
			__t91 = Get_Data_Unit_unit()
		}
		_unused21_60_90 := __t91
		_ = _unused21_60_90
		__ffi_effect_arg_93 := message_58_86
		__ffi_effect_arg_94 := __local_var_57_85
		_unused204_60_89 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_93, __ffi_effect_arg_94)
		_ = _unused204_60_89
		message_61_95 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(5)), "\x0aActual:   ", Data_Show_ShowIntImpl((*Constructor_Main_NumberCell)(changed_51_72.UnsafePtr).V1))
		result_62_96 := ((*Constructor_Main_NumberCell)(changed_51_72.UnsafePtr).V1) == (int64(5))
		_ = result_62_96
		__local_var_63_97 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_95))
		_ = __local_var_63_97
		var __t100 gopurs_runtime.Value
		if (result_62_96) != (true) {
			__t100 = gopurs_runtime.Apply(__local_var_63_97, gopurs_runtime.Value{})
		} else {
			__t100 = Get_Data_Unit_unit()
		}
		_unused21_64_99 := __t100
		_ = _unused21_64_99
		__ffi_effect_arg_102 := message_61_95
		__ffi_effect_arg_103 := result_62_96
		_unused209_64_98 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_102, __ffi_effect_arg_103)
		_ = _unused209_64_98
		__ffi_effect_arg_105 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_105)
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

type Constructor_Main_Red struct {
	Rc uint32
}

type Constructor_Main_Black struct {
	Rc uint32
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

type Constructor_Main_NumberCell struct {
	Rc uint32
	V0 float64
	V1 int64
}

func Call_Main_setBlack(_dollar_clause0_0 *Constructor_Main_Node) *Constructor_Main_Node {
	if _dollar_clause0_0 != nil {
		var __reuse_0 *Constructor_Main_Node
		if ((_dollar_clause0_0) != (nil)) && (((_dollar_clause0_0).V0) == (uint32(939353081))) {
			__reuse_0 = _dollar_clause0_0
		} else {
			__reuse_0 = (&Constructor_Main_Node{1, uint32(939353081), (_dollar_clause0_0).V1, (_dollar_clause0_0).V2, (_dollar_clause0_0).V3, (_dollar_clause0_0).V4})
		}
		return __reuse_0
	} else {
		return (*Constructor_Main_Node)(nil)
	}
}

func Call_Main_setSeven(_dollar_clause0_0 *Constructor_Main_Node) *Constructor_Main_Node {
	if _dollar_clause0_0 != nil {
		var __reuse_0 *Constructor_Main_Node
		if ((_dollar_clause0_0) != (nil)) && (((_dollar_clause0_0).V2) == (int64(7))) {
			__reuse_0 = _dollar_clause0_0
		} else {
			__reuse_0 = (&Constructor_Main_Node{1, (_dollar_clause0_0).V0, (_dollar_clause0_0).V1, int64(7), (_dollar_clause0_0).V3, (_dollar_clause0_0).V4})
		}
		return __reuse_0
	} else {
		return (*Constructor_Main_Node)(nil)
	}
}

func Call_Main_setTrue(_dollar_clause0_0 *Constructor_Main_Node) *Constructor_Main_Node {
	if _dollar_clause0_0 != nil {
		var __reuse_0 *Constructor_Main_Node
		if ((_dollar_clause0_0) != (nil)) && (((_dollar_clause0_0).V3) == (true)) {
			__reuse_0 = _dollar_clause0_0
		} else {
			__reuse_0 = (&Constructor_Main_Node{1, (_dollar_clause0_0).V0, (_dollar_clause0_0).V1, (_dollar_clause0_0).V2, true, (_dollar_clause0_0).V4})
		}
		return __reuse_0
	} else {
		return (*Constructor_Main_Node)(nil)
	}
}

func Call_Main_swapChildren(_dollar_clause0_0 *Constructor_Main_Node) *Constructor_Main_Node {
	if _dollar_clause0_0 != nil {
		return (&Constructor_Main_Node{1, uint32(939353081), (_dollar_clause0_0).V4, (_dollar_clause0_0).V2, (_dollar_clause0_0).V3, (_dollar_clause0_0).V1})
	} else {
		return (*Constructor_Main_Node)(nil)
	}
}

func Call_Main_mixSources(_dollar_clause0_0 *Constructor_Main_Node, _dollar_clause1_1 *Constructor_Main_Node) *Constructor_Main_Node {
	{
		if (_dollar_clause0_0 != nil) && (_dollar_clause1_1 != nil) {
			return (&Constructor_Main_Node{1, uint32(939353081), (_dollar_clause0_0).V1, (_dollar_clause0_0).V2, (_dollar_clause0_0).V3, (_dollar_clause1_1).V4})
		}
	}
	{
		return _dollar_clause0_0
	}
}

func Call_Main_setBlackTrue(_dollar_clause0_0 *Constructor_Main_Node) *Constructor_Main_Node {
	if _dollar_clause0_0 != nil {
		return (&Constructor_Main_Node{1, uint32(939353081), (_dollar_clause0_0).V1, (_dollar_clause0_0).V2, true, (_dollar_clause0_0).V4})
	} else {
		return (*Constructor_Main_Node)(nil)
	}
}

func Call_Main_toSecond(_dollar_clause0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 2444816644 {
			return gopurs_runtime.Value{Type: 9, IntVal: 1617734670, UnsafePtr: unsafe.Pointer((&Constructor_Main_Second{1, uint32(939353081), (*Constructor_Main_First)(_dollar_clause0_0.UnsafePtr).V1}))}
		}
	}
	{
		if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 1617734670 {
			return gopurs_runtime.Value{Type: 9, IntVal: 1617734670, UnsafePtr: unsafe.Pointer((&Constructor_Main_Second{1, uint32(939353081), (*Constructor_Main_Second)(_dollar_clause0_0.UnsafePtr).V1}))}
		}
	}
	{
		return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_positiveZero(_arg0_0 *Constructor_Main_NumberCell) *Constructor_Main_NumberCell {
	return (&Constructor_Main_NumberCell{1, 0.0, (_arg0_0).V1})
}

func Call_Main_isNegativeZero(_arg0_0 *Constructor_Main_NumberCell) bool {
	return ((1.0) / ((_arg0_0).V0)) < (0.0)
}

func Call_Main_numberMarker(_arg0_0 *Constructor_Main_NumberCell) int64 {
	return (_arg0_0).V1
}

func Call_Main_colorName(_dollar_clause0_0 uint32) string {
	{
		if _dollar_clause0_0 == 1227005933 {
			return "R"
		}
	}
	{
		if _dollar_clause0_0 == 939353081 {
			return "B"
		}
	}
	{
		return gopurs_runtime.Fail[string]("Failed pattern match")
	}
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

func Write_Main_render(__wsb *gopurs_runtime.StringBuilder, _dollar_clause0_0 *Constructor_Main_Node) {
	if _dollar_clause0_0 == nil {
		__wsb.WriteByte(byte(69))
		return
	} else {
		var __t2 string
		{
			var __t_tag_0 uint32 = (_dollar_clause0_0).V0
			_ = __t_tag_0
			if uint32(__t_tag_0) == 1227005933 {
				__t2 = "R"
				goto end_branch_2
			}
		}
		{
			var __t_tag_1 uint32 = (_dollar_clause0_0).V0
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
		Write_Main_nodeText(__wsb, __t2, (_dollar_clause0_0).V2, (_dollar_clause0_0).V3, Call_Main_render((_dollar_clause0_0).V1), Call_Main_render((_dollar_clause0_0).V4))
		return
	}
}

func Call_Main_render(_dollar_clause0_0 *Constructor_Main_Node) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_render(&__wsb, _dollar_clause0_0)
	return __wsb.Finish()
}

func Write_Main_renderTagged(__wsb *gopurs_runtime.StringBuilder, _dollar_clause0_0 gopurs_runtime.Value) {
	{
		if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 2444816644 {
			var __t2 string
			{
				var __t_tag_0 uint32 = (*Constructor_Main_First)(_dollar_clause0_0.UnsafePtr).V0
				_ = __t_tag_0
				if uint32(__t_tag_0) == 1227005933 {
					__t2 = "first:R:"
					goto end_branch_2
				}
			}
			{
				var __t_tag_1 uint32 = (*Constructor_Main_First)(_dollar_clause0_0.UnsafePtr).V0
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
			__wsb.WriteInt((*Constructor_Main_First)(_dollar_clause0_0.UnsafePtr).V1)
			return
		}
	}
	{
		if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 1617734670 {
			var __t5 string
			{
				var __t_tag_3 uint32 = (*Constructor_Main_Second)(_dollar_clause0_0.UnsafePtr).V0
				_ = __t_tag_3
				if uint32(__t_tag_3) == 1227005933 {
					__t5 = "second:R:"
					goto end_branch_5
				}
			}
			{
				var __t_tag_4 uint32 = (*Constructor_Main_Second)(_dollar_clause0_0.UnsafePtr).V0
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
			__wsb.WriteInt((*Constructor_Main_Second)(_dollar_clause0_0.UnsafePtr).V1)
			return
		}
	}
	{
		_ = gopurs_runtime.Fail[string]("Failed pattern match")
		return
	}
}

func Call_Main_renderTagged(_dollar_clause0_0 gopurs_runtime.Value) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_renderTagged(&__wsb, _dollar_clause0_0)
	return __wsb.Finish()
}

func Call_Main_expectTree(expected_0 string, actual_1 *Constructor_Main_Node) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := Call_Main_render(actual_1)
		message_3_1 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_0), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_0))
		result_4_2 := (__local_var_2_0) == (expected_0)
		_ = result_4_2
		__local_var_5_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_1))
		_ = __local_var_5_3
		var __t5 gopurs_runtime.Value
		if (result_4_2) != (true) {
			__t5 = gopurs_runtime.Apply(__local_var_5_3, gopurs_runtime.Value{})
		} else {
			__t5 = Get_Data_Unit_unit()
		}
		_unused21_7_4 := __t5
		_ = _unused21_7_4
		__ffi_effect_arg_7 := message_3_1
		__ffi_effect_arg_8 := result_4_2
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_7, __ffi_effect_arg_8)
	})
}

func BoxRec_Main_1841791130(orig GRec_Main_1841791130) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_black)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_empty)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_flagged)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_other)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_red)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_seven)}})
}

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("black", "empty", "flagged", "other", "red", "seven")
