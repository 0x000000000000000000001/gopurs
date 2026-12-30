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
		return func() gopurs_runtime.Value {
			_fv := Call_Main_positiveZero(func() struct {
				V0 int64
				V1 float64
				V2 uint32
			} { _fv := _arg0_0_box; switch _fv.IntVal {
			case 1758940859:
				if _fv.UnsafePtr != nil {
					_fc := (*Constructor_Main_NumberCell)(_fv.UnsafePtr)
					return struct {
						V0 int64
						V1 float64
						V2 uint32
					}{V1: _fc.V0, V0: _fc.V1, V2: uint32(1758940859)}
				}
			}; return struct {
				V0 int64
				V1 float64
				V2 uint32
			}{V2: uint32(_fv.IntVal)} }())
			switch _fv.V2 {
			case 1758940859:
				return gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer(&Constructor_Main_NumberCell{Rc: 1, V0: _fv.V1, V1: _fv.V0})}
			default:
				return gopurs_runtime.Value{Type: 9, IntVal: int64(_fv.V2)}
			}
		}()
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
		_ = redText_0_0
		blackText_1_1 := Call_Main_nodeText("B", int64(17), false, "B:-3:true[E][E]", "R:9:false[E][E]")
		sevenText_2_2 := Call_Main_nodeText("R", int64(7), false, "B:-3:true[E][E]", "R:9:false[E][E]")
		_ = sevenText_2_2
		trueText_3_3 := Call_Main_nodeText("R", int64(17), true, "B:-3:true[E][E]", "R:9:false[E][E]")
		_ = trueText_3_3
		inputsRef_5_4 := gopurs_runtime.NewEffectRef(BoxRec_Main_1841791130(GRec_Main_1841791130{(&Constructor_Main_Node{1, uint32(939353081), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}), (*Constructor_Main_Node)(nil), (&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), true, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(91), true, (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(42), true, (*Constructor_Main_Node)(nil)})}), (&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}), (&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(7), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})})}))
		refRd_st_6 := gopurs_runtime.AsEffectRef(inputsRef_5_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		inputs_6_5 := refRd_val_6
		__inlEff_expected_0_8 := blackText_1_1
		__inlEff_actual_1_9 := Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "red")))
		__local_var_2_10 := Call_Main_render(__inlEff_actual_1_9)
		message_3_11 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_8), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_10))
		result_4_12 := (__local_var_2_10) == (__inlEff_expected_0_8)
		_ = result_4_12
		__local_var_5_13 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_11))
		_ = __local_var_5_13
		var __t15 gopurs_runtime.Value
		if (result_4_12) != (true) {
			__t15 = gopurs_runtime.Apply(__local_var_5_13, gopurs_runtime.Value{})
		} else {
			__t15 = Get_Data_Unit_unit()
		}
		_unused21_7_14 := __t15
		_ = _unused21_7_14
		__ffi_effect_arg_17 := message_3_11
		__ffi_effect_arg_18 := result_4_12
		_unused22_7_7 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
		_ = _unused22_7_7
		__inlEff_expected_0_20 := blackText_1_1
		__inlEff_actual_1_21 := Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black")))
		__local_var_2_22 := Call_Main_render(__inlEff_actual_1_21)
		message_3_23 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_20), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_22))
		result_4_24 := (__local_var_2_22) == (__inlEff_expected_0_20)
		_ = result_4_24
		__local_var_5_25 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_23))
		_ = __local_var_5_25
		var __t27 gopurs_runtime.Value
		if (result_4_24) != (true) {
			__t27 = gopurs_runtime.Apply(__local_var_5_25, gopurs_runtime.Value{})
		} else {
			__t27 = Get_Data_Unit_unit()
		}
		_unused21_7_26 := __t27
		_ = _unused21_7_26
		__ffi_effect_arg_29 := message_3_23
		__ffi_effect_arg_30 := result_4_24
		_unused28_8_19 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_29, __ffi_effect_arg_30)
		_ = _unused28_8_19
		__inlEff_expected_0_32 := "E"
		__inlEff_actual_1_33 := Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "empty")))
		__local_var_2_34 := Call_Main_render(__inlEff_actual_1_33)
		message_3_35 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_32), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_34))
		result_4_36 := (__local_var_2_34) == (__inlEff_expected_0_32)
		_ = result_4_36
		__local_var_5_37 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_35))
		_ = __local_var_5_37
		var __t39 gopurs_runtime.Value
		if (result_4_36) != (true) {
			__t39 = gopurs_runtime.Apply(__local_var_5_37, gopurs_runtime.Value{})
		} else {
			__t39 = Get_Data_Unit_unit()
		}
		_unused21_7_38 := __t39
		_ = _unused21_7_38
		__ffi_effect_arg_41 := message_3_35
		__ffi_effect_arg_42 := result_4_36
		_unused34_9_31 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_41, __ffi_effect_arg_42)
		_ = _unused34_9_31
		__inlEff_expected_0_44 := sevenText_2_2
		__inlEff_actual_1_45 := Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "red")))
		__local_var_2_46 := Call_Main_render(__inlEff_actual_1_45)
		message_3_47 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_44), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_46))
		result_4_48 := (__local_var_2_46) == (__inlEff_expected_0_44)
		_ = result_4_48
		__local_var_5_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_47))
		_ = __local_var_5_49
		var __t51 gopurs_runtime.Value
		if (result_4_48) != (true) {
			__t51 = gopurs_runtime.Apply(__local_var_5_49, gopurs_runtime.Value{})
		} else {
			__t51 = Get_Data_Unit_unit()
		}
		_unused21_7_50 := __t51
		_ = _unused21_7_50
		__ffi_effect_arg_53 := message_3_47
		__ffi_effect_arg_54 := result_4_48
		_unused40_10_43 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_53, __ffi_effect_arg_54)
		_ = _unused40_10_43
		__inlEff_expected_0_56 := sevenText_2_2
		__inlEff_actual_1_57 := Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "seven")))
		__local_var_2_58 := Call_Main_render(__inlEff_actual_1_57)
		message_3_59 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_56), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_58))
		result_4_60 := (__local_var_2_58) == (__inlEff_expected_0_56)
		_ = result_4_60
		__local_var_5_61 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_59))
		_ = __local_var_5_61
		var __t63 gopurs_runtime.Value
		if (result_4_60) != (true) {
			__t63 = gopurs_runtime.Apply(__local_var_5_61, gopurs_runtime.Value{})
		} else {
			__t63 = Get_Data_Unit_unit()
		}
		_unused21_7_62 := __t63
		_ = _unused21_7_62
		__ffi_effect_arg_65 := message_3_59
		__ffi_effect_arg_66 := result_4_60
		_unused46_11_55 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_65, __ffi_effect_arg_66)
		_ = _unused46_11_55
		__inlEff_expected_0_68 := trueText_3_3
		__inlEff_actual_1_69 := Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "red")))
		__local_var_2_70 := Call_Main_render(__inlEff_actual_1_69)
		message_3_71 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_68), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_70))
		result_4_72 := (__local_var_2_70) == (__inlEff_expected_0_68)
		_ = result_4_72
		__local_var_5_73 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_71))
		_ = __local_var_5_73
		var __t75 gopurs_runtime.Value
		if (result_4_72) != (true) {
			__t75 = gopurs_runtime.Apply(__local_var_5_73, gopurs_runtime.Value{})
		} else {
			__t75 = Get_Data_Unit_unit()
		}
		_unused21_7_74 := __t75
		_ = _unused21_7_74
		__ffi_effect_arg_77 := message_3_71
		__ffi_effect_arg_78 := result_4_72
		_unused52_12_67 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_77, __ffi_effect_arg_78)
		_ = _unused52_12_67
		__inlEff_expected_0_80 := trueText_3_3
		__inlEff_actual_1_81 := Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "flagged")))
		__local_var_2_82 := Call_Main_render(__inlEff_actual_1_81)
		message_3_83 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_80), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_82))
		result_4_84 := (__local_var_2_82) == (__inlEff_expected_0_80)
		_ = result_4_84
		__local_var_5_85 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_83))
		_ = __local_var_5_85
		var __t87 gopurs_runtime.Value
		if (result_4_84) != (true) {
			__t87 = gopurs_runtime.Apply(__local_var_5_85, gopurs_runtime.Value{})
		} else {
			__t87 = Get_Data_Unit_unit()
		}
		_unused21_7_86 := __t87
		_ = _unused21_7_86
		__ffi_effect_arg_89 := message_3_83
		__ffi_effect_arg_90 := result_4_84
		_unused58_13_79 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_89, __ffi_effect_arg_90)
		_ = _unused58_13_79
		__inlEff_expected_0_92 := redText_0_0
		__inlEff_actual_1_93 := gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "red"))
		__local_var_2_94 := Call_Main_render(__inlEff_actual_1_93)
		message_3_95 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_92), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_94))
		result_4_96 := (__local_var_2_94) == (__inlEff_expected_0_92)
		_ = result_4_96
		__local_var_5_97 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_95))
		_ = __local_var_5_97
		var __t99 gopurs_runtime.Value
		if (result_4_96) != (true) {
			__t99 = gopurs_runtime.Apply(__local_var_5_97, gopurs_runtime.Value{})
		} else {
			__t99 = Get_Data_Unit_unit()
		}
		_unused21_7_98 := __t99
		_ = _unused21_7_98
		__ffi_effect_arg_101 := message_3_95
		__ffi_effect_arg_102 := result_4_96
		_unused64_14_91 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_101, __ffi_effect_arg_102)
		_ = _unused64_14_91
		__inlEff_expected_0_104 := blackText_1_1
		__inlEff_actual_1_105 := gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black"))
		__local_var_2_106 := Call_Main_render(__inlEff_actual_1_105)
		message_3_107 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_104), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_106))
		result_4_108 := (__local_var_2_106) == (__inlEff_expected_0_104)
		_ = result_4_108
		__local_var_5_109 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_107))
		_ = __local_var_5_109
		var __t111 gopurs_runtime.Value
		if (result_4_108) != (true) {
			__t111 = gopurs_runtime.Apply(__local_var_5_109, gopurs_runtime.Value{})
		} else {
			__t111 = Get_Data_Unit_unit()
		}
		_unused21_7_110 := __t111
		_ = _unused21_7_110
		__ffi_effect_arg_113 := message_3_107
		__ffi_effect_arg_114 := result_4_108
		_unused70_15_103 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_113, __ffi_effect_arg_114)
		_ = _unused70_15_103
		__inlEff_expected_0_116 := "E"
		__inlEff_actual_1_117 := Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "empty")))
		__local_var_2_118 := Call_Main_render(__inlEff_actual_1_117)
		message_3_119 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_116), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_118))
		result_4_120 := (__local_var_2_118) == (__inlEff_expected_0_116)
		_ = result_4_120
		__local_var_5_121 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_119))
		_ = __local_var_5_121
		var __t123 gopurs_runtime.Value
		if (result_4_120) != (true) {
			__t123 = gopurs_runtime.Apply(__local_var_5_121, gopurs_runtime.Value{})
		} else {
			__t123 = Get_Data_Unit_unit()
		}
		_unused21_7_122 := __t123
		_ = _unused21_7_122
		__ffi_effect_arg_125 := message_3_119
		__ffi_effect_arg_126 := result_4_120
		_unused76_16_115 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_125, __ffi_effect_arg_126)
		_ = _unused76_16_115
		__inlEff_expected_0_128 := "E"
		__inlEff_actual_1_129 := Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "empty")))
		__local_var_2_130 := Call_Main_render(__inlEff_actual_1_129)
		message_3_131 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_128), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_130))
		result_4_132 := (__local_var_2_130) == (__inlEff_expected_0_128)
		_ = result_4_132
		__local_var_5_133 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_131))
		_ = __local_var_5_133
		var __t135 gopurs_runtime.Value
		if (result_4_132) != (true) {
			__t135 = gopurs_runtime.Apply(__local_var_5_133, gopurs_runtime.Value{})
		} else {
			__t135 = Get_Data_Unit_unit()
		}
		_unused21_7_134 := __t135
		_ = _unused21_7_134
		__ffi_effect_arg_137 := message_3_131
		__ffi_effect_arg_138 := result_4_132
		_unused82_17_127 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_137, __ffi_effect_arg_138)
		_ = _unused82_17_127
		oldVersionRef_18_139 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "red"))))})
		refRd_st_141 := gopurs_runtime.AsEffectRef(oldVersionRef_18_139)
		refRd_st_141.Mu.Lock()
		refRd_val_141 := refRd_st_141.Val
		refRd_st_141.Mu.Unlock()
		oldVersion_19_140 := refRd_val_141
		newVersionRef_20_142 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](oldVersion_19_140)))})
		refRd_st_144 := gopurs_runtime.AsEffectRef(newVersionRef_20_142)
		refRd_st_144.Mu.Lock()
		refRd_val_144 := refRd_st_144.Val
		refRd_st_144.Mu.Unlock()
		newVersion_21_143 := refRd_val_144
		__inlEff_expected_0_146 := Call_Main_nodeText("B", int64(7), false, "B:-3:true[E][E]", "R:9:false[E][E]")
		__inlEff_actual_1_147 := gopurs_runtime.CoerceToStruct[Constructor_Main_Node](newVersion_21_143)
		__local_var_2_148 := Call_Main_render(__inlEff_actual_1_147)
		message_3_149 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_146), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_148))
		result_4_150 := (__local_var_2_148) == (__inlEff_expected_0_146)
		_ = result_4_150
		__local_var_5_151 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_149))
		_ = __local_var_5_151
		var __t153 gopurs_runtime.Value
		if (result_4_150) != (true) {
			__t153 = gopurs_runtime.Apply(__local_var_5_151, gopurs_runtime.Value{})
		} else {
			__t153 = Get_Data_Unit_unit()
		}
		_unused21_7_152 := __t153
		_ = _unused21_7_152
		__ffi_effect_arg_155 := message_3_149
		__ffi_effect_arg_156 := result_4_150
		_unused104_22_145 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_155, __ffi_effect_arg_156)
		_ = _unused104_22_145
		__inlEff_expected_0_158 := blackText_1_1
		__inlEff_actual_1_159 := gopurs_runtime.CoerceToStruct[Constructor_Main_Node](oldVersion_19_140)
		__local_var_2_160 := Call_Main_render(__inlEff_actual_1_159)
		message_3_161 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_158), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_160))
		result_4_162 := (__local_var_2_160) == (__inlEff_expected_0_158)
		_ = result_4_162
		__local_var_5_163 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_161))
		_ = __local_var_5_163
		var __t165 gopurs_runtime.Value
		if (result_4_162) != (true) {
			__t165 = gopurs_runtime.Apply(__local_var_5_163, gopurs_runtime.Value{})
		} else {
			__t165 = Get_Data_Unit_unit()
		}
		_unused21_7_164 := __t165
		_ = _unused21_7_164
		__ffi_effect_arg_167 := message_3_161
		__ffi_effect_arg_168 := result_4_162
		_unused108_23_157 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_167, __ffi_effect_arg_168)
		_ = _unused108_23_157
		__inlEff_expected_0_170 := redText_0_0
		__inlEff_actual_1_171 := gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "red"))
		__local_var_2_172 := Call_Main_render(__inlEff_actual_1_171)
		message_3_173 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_170), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_172))
		result_4_174 := (__local_var_2_172) == (__inlEff_expected_0_170)
		_ = result_4_174
		__local_var_5_175 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_173))
		_ = __local_var_5_175
		var __t177 gopurs_runtime.Value
		if (result_4_174) != (true) {
			__t177 = gopurs_runtime.Apply(__local_var_5_175, gopurs_runtime.Value{})
		} else {
			__t177 = Get_Data_Unit_unit()
		}
		_unused21_7_176 := __t177
		_ = _unused21_7_176
		__ffi_effect_arg_179 := message_3_173
		__ffi_effect_arg_180 := result_4_174
		_unused114_24_169 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_179, __ffi_effect_arg_180)
		_ = _unused114_24_169
		__inlEff_expected_0_182 := Call_Main_nodeText("B", int64(17), false, "R:9:false[E][E]", "B:-3:true[E][E]")
		__inlEff_actual_1_183 := Call_Main_swapChildren(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black")))
		__local_var_2_184 := Call_Main_render(__inlEff_actual_1_183)
		message_3_185 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_182), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_184))
		result_4_186 := (__local_var_2_184) == (__inlEff_expected_0_182)
		_ = result_4_186
		__local_var_5_187 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_185))
		_ = __local_var_5_187
		var __t189 gopurs_runtime.Value
		if (result_4_186) != (true) {
			__t189 = gopurs_runtime.Apply(__local_var_5_187, gopurs_runtime.Value{})
		} else {
			__t189 = Get_Data_Unit_unit()
		}
		_unused21_7_188 := __t189
		_ = _unused21_7_188
		__ffi_effect_arg_191 := message_3_185
		__ffi_effect_arg_192 := result_4_186
		_unused120_25_181 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_191, __ffi_effect_arg_192)
		_ = _unused120_25_181
		__inlEff_expected_0_194 := Call_Main_nodeText("B", int64(17), false, "B:-3:true[E][E]", "B:42:true[E][E]")
		__inlEff_actual_1_195 := Call_Main_mixSources(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black")), gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "other")))
		__local_var_2_196 := Call_Main_render(__inlEff_actual_1_195)
		message_3_197 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_194), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_196))
		result_4_198 := (__local_var_2_196) == (__inlEff_expected_0_194)
		_ = result_4_198
		__local_var_5_199 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_197))
		_ = __local_var_5_199
		var __t201 gopurs_runtime.Value
		if (result_4_198) != (true) {
			__t201 = gopurs_runtime.Apply(__local_var_5_199, gopurs_runtime.Value{})
		} else {
			__t201 = Get_Data_Unit_unit()
		}
		_unused21_7_200 := __t201
		_ = _unused21_7_200
		__ffi_effect_arg_203 := message_3_197
		__ffi_effect_arg_204 := result_4_198
		_unused128_26_193 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_203, __ffi_effect_arg_204)
		_ = _unused128_26_193
		__inlEff_expected_0_206 := blackText_1_1
		__inlEff_actual_1_207 := gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black"))
		__local_var_2_208 := Call_Main_render(__inlEff_actual_1_207)
		message_3_209 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_206), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_208))
		result_4_210 := (__local_var_2_208) == (__inlEff_expected_0_206)
		_ = result_4_210
		__local_var_5_211 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_209))
		_ = __local_var_5_211
		var __t213 gopurs_runtime.Value
		if (result_4_210) != (true) {
			__t213 = gopurs_runtime.Apply(__local_var_5_211, gopurs_runtime.Value{})
		} else {
			__t213 = Get_Data_Unit_unit()
		}
		_unused21_7_212 := __t213
		_ = _unused21_7_212
		__ffi_effect_arg_215 := message_3_209
		__ffi_effect_arg_216 := result_4_210
		_unused134_27_205 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_215, __ffi_effect_arg_216)
		_ = _unused134_27_205
		__inlEff_expected_0_218 := Call_Main_nodeText("B", int64(17), true, "B:-3:true[E][E]", "R:9:false[E][E]")
		__inlEff_actual_1_219 := Call_Main_setBlackTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black")))
		__local_var_2_220 := Call_Main_render(__inlEff_actual_1_219)
		message_3_221 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_218), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_220))
		result_4_222 := (__local_var_2_220) == (__inlEff_expected_0_218)
		_ = result_4_222
		__local_var_5_223 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_221))
		_ = __local_var_5_223
		var __t225 gopurs_runtime.Value
		if (result_4_222) != (true) {
			__t225 = gopurs_runtime.Apply(__local_var_5_223, gopurs_runtime.Value{})
		} else {
			__t225 = Get_Data_Unit_unit()
		}
		_unused21_7_224 := __t225
		_ = _unused21_7_224
		__ffi_effect_arg_227 := message_3_221
		__ffi_effect_arg_228 := result_4_222
		_unused140_28_217 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_227, __ffi_effect_arg_228)
		_ = _unused140_28_217
		__inlEff_expected_0_230 := blackText_1_1
		__inlEff_actual_1_231 := gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(inputs_6_5, "black"))
		__local_var_2_232 := Call_Main_render(__inlEff_actual_1_231)
		message_3_233 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_230), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_2_232))
		result_4_234 := (__local_var_2_232) == (__inlEff_expected_0_230)
		_ = result_4_234
		__local_var_5_235 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_233))
		_ = __local_var_5_235
		var __t237 gopurs_runtime.Value
		if (result_4_234) != (true) {
			__t237 = gopurs_runtime.Apply(__local_var_5_235, gopurs_runtime.Value{})
		} else {
			__t237 = Get_Data_Unit_unit()
		}
		_unused21_7_236 := __t237
		_ = _unused21_7_236
		__ffi_effect_arg_239 := message_3_233
		__ffi_effect_arg_240 := result_4_234
		_unused146_29_229 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_239, __ffi_effect_arg_240)
		_ = _unused146_29_229
		taggedRef_30_241 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2444816644, UnsafePtr: unsafe.Pointer((&Constructor_Main_First{1, uint32(939353081), int64(41)}))})
		refRd_st_243 := gopurs_runtime.AsEffectRef(taggedRef_30_241)
		refRd_st_243.Mu.Lock()
		refRd_val_243 := refRd_st_243.Val
		refRd_st_243.Mu.Unlock()
		tagged_31_242 := refRd_val_243
		__local_var_32_244 := Call_Main_renderTagged(Call_Main_toSecond(tagged_31_242))
		message_33_245 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("second:B:41"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_32_244))
		result_34_246 := (__local_var_32_244) == ("second:B:41")
		_ = result_34_246
		__local_var_35_247 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_245))
		_ = __local_var_35_247
		var __t250 gopurs_runtime.Value
		if (result_34_246) != (true) {
			__t250 = gopurs_runtime.Apply(__local_var_35_247, gopurs_runtime.Value{})
		} else {
			__t250 = Get_Data_Unit_unit()
		}
		_unused21_36_249 := __t250
		_ = _unused21_36_249
		__ffi_effect_arg_252 := message_33_245
		__ffi_effect_arg_253 := result_34_246
		_unused159_36_248 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_252, __ffi_effect_arg_253)
		_ = _unused159_36_248
		__local_var_37_254 := Call_Main_renderTagged(tagged_31_242)
		message_38_255 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("first:B:41"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_37_254))
		result_39_256 := (__local_var_37_254) == ("first:B:41")
		_ = result_39_256
		__local_var_40_257 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_255))
		_ = __local_var_40_257
		var __t260 gopurs_runtime.Value
		if (result_39_256) != (true) {
			__t260 = gopurs_runtime.Apply(__local_var_40_257, gopurs_runtime.Value{})
		} else {
			__t260 = Get_Data_Unit_unit()
		}
		_unused21_41_259 := __t260
		_ = _unused21_41_259
		__ffi_effect_arg_262 := message_38_255
		__ffi_effect_arg_263 := result_39_256
		_unused164_41_258 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_262, __ffi_effect_arg_263)
		_ = _unused164_41_258
		zeroRef_42_264 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(0.0))
		refRd_st_266 := gopurs_runtime.AsEffectRef(zeroRef_42_264)
		refRd_st_266.Mu.Lock()
		refRd_val_266 := refRd_st_266.Val
		refRd_st_266.Mu.Unlock()
		zero_43_265 := refRd_val_266
		numberRef_44_267 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer((&Constructor_Main_NumberCell{1, -(zero_43_265.FloatVal()), int64(5)}))})
		refRd_st_269 := gopurs_runtime.AsEffectRef(numberRef_44_267)
		refRd_st_269.Mu.Lock()
		refRd_val_269 := refRd_st_269.Val
		refRd_st_269.Mu.Unlock()
		number_45_268 := refRd_val_269
		__local_var_46_270 := ((1.0) / ((*Constructor_Main_NumberCell)(number_45_268.UnsafePtr).V0)) < (0.0)
		_ = __local_var_46_270
		var __t272 string
		{
			if __local_var_46_270 {
				__t272 = "Expected: true\x0aActual:   true"
				goto end_branch_272
			}
		}
		{
			__t272 = "Expected: true\x0aActual:   false"
		}
	end_branch_272:
		message_47_271 := __t272
		__local_var_48_273 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_271))
		_ = __local_var_48_273
		var __t276 gopurs_runtime.Value
		if (__local_var_46_270) != (true) {
			__t276 = gopurs_runtime.Apply(__local_var_48_273, gopurs_runtime.Value{})
		} else {
			__t276 = Get_Data_Unit_unit()
		}
		_unused21_49_275 := __t276
		_ = _unused21_49_275
		__ffi_effect_arg_278 := message_47_271
		__ffi_effect_arg_279 := __local_var_46_270
		_unused186_49_274 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_278, __ffi_effect_arg_279)
		_ = _unused186_49_274
		changedRef_50_280 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_fv := Call_Main_positiveZero(func() struct {
				V0 int64
				V1 float64
				V2 uint32
			} { _fv := number_45_268; switch _fv.IntVal {
			case 1758940859:
				if _fv.UnsafePtr != nil {
					_fc := (*Constructor_Main_NumberCell)(_fv.UnsafePtr)
					return struct {
						V0 int64
						V1 float64
						V2 uint32
					}{V1: _fc.V0, V0: _fc.V1, V2: uint32(1758940859)}
				}
			}; return struct {
				V0 int64
				V1 float64
				V2 uint32
			}{V2: uint32(_fv.IntVal)} }())
			switch _fv.V2 {
			case 1758940859:
				return gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer(&Constructor_Main_NumberCell{Rc: 1, V0: _fv.V1, V1: _fv.V0})}
			default:
				return gopurs_runtime.Value{Type: 9, IntVal: int64(_fv.V2)}
			}
		}())
		refRd_st_282 := gopurs_runtime.AsEffectRef(changedRef_50_280)
		refRd_st_282.Mu.Lock()
		refRd_val_282 := refRd_st_282.Val
		refRd_st_282.Mu.Unlock()
		changed_51_281 := refRd_val_282
		__local_var_52_283 := ((1.0) / ((*Constructor_Main_NumberCell)(changed_51_281.UnsafePtr).V0)) < (0.0)
		_ = __local_var_52_283
		var __t285 string
		{
			if __local_var_52_283 {
				__t285 = "Expected: false\x0aActual:   true"
				goto end_branch_285
			}
		}
		{
			__t285 = "Expected: false\x0aActual:   false"
		}
	end_branch_285:
		message_53_284 := __t285
		result_54_286 := (__local_var_52_283) != (true)
		_ = result_54_286
		__local_var_55_287 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_284))
		_ = __local_var_55_287
		var __t290 gopurs_runtime.Value
		if (result_54_286) != (true) {
			__t290 = gopurs_runtime.Apply(__local_var_55_287, gopurs_runtime.Value{})
		} else {
			__t290 = Get_Data_Unit_unit()
		}
		_unused21_56_289 := __t290
		_ = _unused21_56_289
		__ffi_effect_arg_292 := message_53_284
		__ffi_effect_arg_293 := result_54_286
		_unused199_56_288 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_292, __ffi_effect_arg_293)
		_ = _unused199_56_288
		__local_var_57_294 := ((1.0) / ((*Constructor_Main_NumberCell)(number_45_268.UnsafePtr).V0)) < (0.0)
		_ = __local_var_57_294
		var __t296 string
		{
			if __local_var_57_294 {
				__t296 = "Expected: true\x0aActual:   true"
				goto end_branch_296
			}
		}
		{
			__t296 = "Expected: true\x0aActual:   false"
		}
	end_branch_296:
		message_58_295 := __t296
		__local_var_59_297 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_295))
		_ = __local_var_59_297
		var __t300 gopurs_runtime.Value
		if (__local_var_57_294) != (true) {
			__t300 = gopurs_runtime.Apply(__local_var_59_297, gopurs_runtime.Value{})
		} else {
			__t300 = Get_Data_Unit_unit()
		}
		_unused21_60_299 := __t300
		_ = _unused21_60_299
		__ffi_effect_arg_302 := message_58_295
		__ffi_effect_arg_303 := __local_var_57_294
		_unused204_60_298 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_302, __ffi_effect_arg_303)
		_ = _unused204_60_298
		message_61_304 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(5)), "\x0aActual:   ", Data_Show_ShowIntImpl((*Constructor_Main_NumberCell)(changed_51_281.UnsafePtr).V1))
		result_62_305 := ((*Constructor_Main_NumberCell)(changed_51_281.UnsafePtr).V1) == (int64(5))
		_ = result_62_305
		__local_var_63_306 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_304))
		_ = __local_var_63_306
		var __t309 gopurs_runtime.Value
		if (result_62_305) != (true) {
			__t309 = gopurs_runtime.Apply(__local_var_63_306, gopurs_runtime.Value{})
		} else {
			__t309 = Get_Data_Unit_unit()
		}
		_unused21_64_308 := __t309
		_ = _unused21_64_308
		__ffi_effect_arg_311 := message_61_304
		__ffi_effect_arg_312 := result_62_305
		_unused209_64_307 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_311, __ffi_effect_arg_312)
		_ = _unused209_64_307
		__ffi_effect_arg_314 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_314)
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

func Call_Main_positiveZero(_arg0_0 struct {
	V0 int64
	V1 float64
	V2 uint32
}) struct {
	V0 int64
	V1 float64
	V2 uint32
} {
	return struct {
		V0 int64
		V1 float64
		V2 uint32
	}{_arg0_0.V0, 0.0, uint32(1758940859)}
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

func Exec_Main_expectTree(expected_0 string, actual_1 *Constructor_Main_Node) gopurs_runtime.Value {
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
}

func Call_Main_expectTree(expected_0 string, actual_1 *Constructor_Main_Node) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_expectTree(expected_0, actual_1)
	})
}

func BoxRec_Main_1841791130(orig GRec_Main_1841791130) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_black)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_empty)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_flagged)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_other)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_red)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_seven)}})
}

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("black", "empty", "flagged", "other", "red", "seven")
