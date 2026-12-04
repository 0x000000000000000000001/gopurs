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

type GRec_Main_220637390 = struct {
	P_actual   string
	P_expected string
}

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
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

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		redText_0_0 := Call_Main_nodeText("R", int64(17), false, "B:-3:true[E][E]", "R:9:false[E][E]")
		sevenText_1_1 := Call_Main_nodeText("R", int64(7), false, "B:-3:true[E][E]", "R:9:false[E][E]")
		trueText_2_2 := Call_Main_nodeText("R", int64(17), true, "B:-3:true[E][E]", "R:9:false[E][E]")
		blackText_3_3 := Call_Main_nodeText("B", int64(17), false, "B:-3:true[E][E]", "R:9:false[E][E]")
		__callback_fn_5 := Get_Effect_Ref__new()
		__callback_arg_6 := GRec_Main_1841791130{(&Constructor_Main_Node{1, uint32(939353081), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}), (*Constructor_Main_Node)(nil), (&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), true, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(91), true, (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(42), true, (*Constructor_Main_Node)(nil)})}), (&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(17), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})}), (&Constructor_Main_Node{1, uint32(1227005933), (&Constructor_Main_Node{1, uint32(939353081), (*Constructor_Main_Node)(nil), int64(-3), true, (*Constructor_Main_Node)(nil)}), int64(7), false, (&Constructor_Main_Node{1, uint32(1227005933), (*Constructor_Main_Node)(nil), int64(9), false, (*Constructor_Main_Node)(nil)})})}
		__local_var_4_4 := func(__native_callback func(GRec_Main_1841791130) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_6)
			}
			return gopurs_runtime.Apply(__callback_fn_5, BoxRec_Main_1841791130(__callback_arg_6))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1841791130) gopurs_runtime.Value](__callback_fn_5))
		__local_var_5_7 := gopurs_runtime.Apply(__local_var_4_4, gopurs_runtime.Value{})
		refRd_st_9 := gopurs_runtime.AsEffectRef(__local_var_5_7)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		__local_var_6_8 := refRd_val_9
		__local_var_7_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "red")))), blackText_3_3}), gopurs_runtime.Value{})
		_ = __local_var_7_10
		__local_var_8_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "black")))), blackText_3_3}), gopurs_runtime.Value{})
		_ = __local_var_8_11
		__local_var_9_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "empty")))), "E"}), gopurs_runtime.Value{})
		_ = __local_var_9_12
		__local_var_10_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "red")))), sevenText_1_1}), gopurs_runtime.Value{})
		_ = __local_var_10_13
		__local_var_11_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "seven")))), sevenText_1_1}), gopurs_runtime.Value{})
		_ = __local_var_11_14
		__local_var_12_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "red")))), trueText_2_2}), gopurs_runtime.Value{})
		_ = __local_var_12_15
		__local_var_13_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "flagged")))), trueText_2_2}), gopurs_runtime.Value{})
		_ = __local_var_13_16
		__local_var_14_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "red"))), redText_0_0}), gopurs_runtime.Value{})
		_ = __local_var_14_17
		__local_var_15_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "black"))), blackText_3_3}), gopurs_runtime.Value{})
		_ = __local_var_15_18
		__local_var_16_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "empty")))), "E"}), gopurs_runtime.Value{})
		_ = __local_var_16_19
		__local_var_17_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(Call_Main_setTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "empty")))), "E"}), gopurs_runtime.Value{})
		_ = __local_var_17_20
		__local_var_18_21 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setBlack(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "red"))))})
		refRd_st_23 := gopurs_runtime.AsEffectRef(__local_var_18_21)
		refRd_st_23.Mu.Lock()
		refRd_val_23 := refRd_st_23.Val
		refRd_st_23.Mu.Unlock()
		__local_var_19_22 := refRd_val_23
		__local_var_20_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(Call_Main_setSeven(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](__local_var_19_22)))})
		refRd_st_26 := gopurs_runtime.AsEffectRef(__local_var_20_24)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		__local_var_21_25 := refRd_val_26
		__local_var_22_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](__local_var_21_25)), Call_Main_nodeText("B", int64(7), false, "B:-3:true[E][E]", "R:9:false[E][E]")}), gopurs_runtime.Value{})
		_ = __local_var_22_27
		__local_var_23_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](__local_var_19_22)), blackText_3_3}), gopurs_runtime.Value{})
		_ = __local_var_23_28
		__local_var_24_29 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "red"))), redText_0_0}), gopurs_runtime.Value{})
		_ = __local_var_24_29
		__local_var_25_30 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(Call_Main_swapChildren(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "black")))), Call_Main_nodeText("B", int64(17), false, "R:9:false[E][E]", "B:-3:true[E][E]")}), gopurs_runtime.Value{})
		_ = __local_var_25_30
		__local_var_26_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(Call_Main_mixSources(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "black")), gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "other")))), Call_Main_nodeText("B", int64(17), false, "B:-3:true[E][E]", "B:42:true[E][E]")}), gopurs_runtime.Value{})
		_ = __local_var_26_31
		__local_var_27_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "black"))), blackText_3_3}), gopurs_runtime.Value{})
		_ = __local_var_27_32
		__local_var_28_33 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(Call_Main_setBlackTrue(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "black")))), Call_Main_nodeText("B", int64(17), true, "B:-3:true[E][E]", "R:9:false[E][E]")}), gopurs_runtime.Value{})
		_ = __local_var_28_33
		__local_var_29_34 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(gopurs_runtime.CoerceToStruct[Constructor_Main_Node](gopurs_runtime.RecordGet(__local_var_6_8, "black"))), blackText_3_3}), gopurs_runtime.Value{})
		_ = __local_var_29_34
		__local_var_30_35 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 2444816644, UnsafePtr: unsafe.Pointer((&Constructor_Main_First{1, uint32(939353081), int64(41)}))})
		refRd_st_37 := gopurs_runtime.AsEffectRef(__local_var_30_35)
		refRd_st_37.Mu.Lock()
		refRd_val_37 := refRd_st_37.Val
		refRd_st_37.Mu.Unlock()
		__local_var_31_36 := refRd_val_37
		__local_var_32_38 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_renderTagged(Call_Main_toSecond(__local_var_31_36)), "second:B:41"}), gopurs_runtime.Value{})
		_ = __local_var_32_38
		__local_var_33_39 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_renderTagged(__local_var_31_36), "first:B:41"}), gopurs_runtime.Value{})
		_ = __local_var_33_39
		__local_var_34_40 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(0.0))
		refRd_st_42 := gopurs_runtime.AsEffectRef(__local_var_34_40)
		refRd_st_42.Mu.Lock()
		refRd_val_42 := refRd_st_42.Val
		refRd_st_42.Mu.Unlock()
		__local_var_35_41 := refRd_val_42
		__local_var_36_43 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer((&Constructor_Main_NumberCell{1, -(__local_var_35_41.FloatVal()), int64(5)}))})
		refRd_st_45 := gopurs_runtime.AsEffectRef(__local_var_36_43)
		refRd_st_45.Mu.Lock()
		refRd_val_45 := refRd_st_45.Val
		refRd_st_45.Mu.Unlock()
		__local_var_37_44 := refRd_val_45
		_ = __local_var_37_44
		var __t_tag_48 uint32 = func(ordCmp_x_47 float64, ordCmp_y_47 float64) uint32 {
			if (ordCmp_x_47) < (ordCmp_y_47) {
				return uint32(1527465420)
			}
			if (ordCmp_x_47) == (ordCmp_y_47) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}((1.0)/((*Constructor_Main_NumberCell)(__local_var_37_44.UnsafePtr).V0), 0.0)
		_ = __t_tag_48
		__local_var_38_46 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_48) == 1527465420), true}), gopurs_runtime.Value{})
		_ = __local_var_38_46
		__local_var_39_49 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1758940859, UnsafePtr: unsafe.Pointer(Call_Main_positiveZero(gopurs_runtime.CoerceToStruct[Constructor_Main_NumberCell](__local_var_37_44)))})
		refRd_st_51 := gopurs_runtime.AsEffectRef(__local_var_39_49)
		refRd_st_51.Mu.Lock()
		refRd_val_51 := refRd_st_51.Val
		refRd_st_51.Mu.Unlock()
		__local_var_40_50 := refRd_val_51
		_ = __local_var_40_50
		var __t_tag_54 uint32 = func(ordCmp_x_53 float64, ordCmp_y_53 float64) uint32 {
			if (ordCmp_x_53) < (ordCmp_y_53) {
				return uint32(1527465420)
			}
			if (ordCmp_x_53) == (ordCmp_y_53) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}((1.0)/((*Constructor_Main_NumberCell)(__local_var_40_50.UnsafePtr).V0), 0.0)
		_ = __t_tag_54
		__local_var_41_52 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_54) == 1527465420), false}), gopurs_runtime.Value{})
		_ = __local_var_41_52
		var __t_tag_57 uint32 = func(ordCmp_x_56 float64, ordCmp_y_56 float64) uint32 {
			if (ordCmp_x_56) < (ordCmp_y_56) {
				return uint32(1527465420)
			}
			if (ordCmp_x_56) == (ordCmp_y_56) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}((1.0)/((*Constructor_Main_NumberCell)(__local_var_37_44.UnsafePtr).V0), 0.0)
		_ = __t_tag_57
		__local_var_42_55 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_57) == 1527465420), true}), gopurs_runtime.Value{})
		_ = __local_var_42_55
		__local_var_43_58 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", struct {
			P_actual   int64
			P_expected int64
		}{(*Constructor_Main_NumberCell)(__local_var_40_50.UnsafePtr).V1, int64(5)}), gopurs_runtime.Value{})
		_ = __local_var_43_58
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
	return Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_render(actual_1), expected_0})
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

func BoxRec_Main_1841791130(orig GRec_Main_1841791130) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_black)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_empty)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_flagged)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_other)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_red)}, gopurs_runtime.Value{Type: 9, IntVal: 4068147934, UnsafePtr: unsafe.Pointer(orig.P_seven)}})
}

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("black", "empty", "flagged", "other", "red", "seven")
