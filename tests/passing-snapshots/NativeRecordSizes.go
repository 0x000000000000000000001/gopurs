package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_1045884608 = struct {
	P_count int64
}

type GRec_Main_1092951475 = struct {
	P_child  GRec_Main_3554445535
	P_count  int64
	P_flag   bool
	P_label  string
	P_number float64
	P_values []int64
}

type GRec_Main_3309132805 = struct {
	P_child   GRec_Main_3554445535
	P_count   int64
	P_flag    bool
	P_label   string
	P_payload gopurs_runtime.Value
}

type GRec_Main_3409544659 = struct {
	P_count  int64
	P_flag   bool
	P_number float64
}

type GRec_Main_3554445535 = struct {
	P_count int64
	P_label string
}

type GRec_Main_742945504 = struct {
	P_child  GRec_Main_3554445535
	P_count  int64
	P_label  string
	P_values []int64
}

func Get_Main_shapeZero() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeZero(func() struct {
		} {
			orig := row_0_box
			_ = orig
			clone := struct {
			}{}

			return clone
		}()))
	})
}

func Get_Main_shapeOne() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeOne(func() struct {
			P_count int64
		} {
			orig := row_0_box
			_ = orig
			clone := struct {
				P_count int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "count" {
					clone.P_count = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
			return clone
		}()))
	})
}

func Get_Main_shapeTwo() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeTwo(UnboxRec_Main_3554445535(row_0_box)))
	})
}

func Get_Main_shapeThree() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeThree(UnboxRec_Main_3409544659(row_0_box)))
	})
}

func Get_Main_shapeFour() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeFour(UnboxRec_Main_742945504(row_0_box)))
	})
}

func Get_Main_shapeFive() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeFive(UnboxRec_Main_3309132805(row_0_box)))
	})
}

func Get_Main_shapeSix() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeSix(UnboxRec_Main_1092951475(row_0_box)))
	})
}

func Get_Main_makeFour() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_742945504(Call_Main_makeFour(count_0_box.IntVal))
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, actual_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(label_0_box.StrVal(), expected_1_box.StrVal(), actual_2_box.StrVal())
	})
}

func Get_Main_produceFour() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(trace_0_box gopurs_runtime.Value, count_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_produceFour(trace_0_box, count_1_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(5)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		payload_3_3 := gopurs_runtime.Apply(Get_Main_opaqueValue(), gopurs_runtime.Value{})
		oneRef_4_4 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			orig := struct {
				P_count int64
			}{seed_2_1.IntVal}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_count))
		}())
		twoRef_5_5 := gopurs_runtime.NewEffectRef(BoxRec_Main_3554445535(GRec_Main_3554445535{seed_2_1.IntVal, "alpha"}))
		threeRef_6_6 := gopurs_runtime.NewEffectRef(BoxRec_Main_3409544659(GRec_Main_3409544659{seed_2_1.IntVal, true, -1.25}))
		fourRef_7_7 := gopurs_runtime.NewEffectRef(BoxRec_Main_742945504(Call_Main_makeFour(seed_2_1.IntVal)))
		fiveRef_8_8 := gopurs_runtime.NewEffectRef(BoxRec_Main_3309132805(GRec_Main_3309132805{GRec_Main_3554445535{int64(2), "nested"}, seed_2_1.IntVal, true, "five", payload_3_3}))
		sixRef_9_9 := gopurs_runtime.NewEffectRef(BoxRec_Main_1092951475(GRec_Main_1092951475{GRec_Main_3554445535{int64(2), "nested"}, seed_2_1.IntVal, true, "six", -1.25, []int64{int64(-3), int64(0), int64(7)}}))
		refRd_st_11 := gopurs_runtime.AsEffectRef(oneRef_4_4)
		refRd_st_11.Mu.Lock()
		refRd_val_11 := refRd_st_11.Val
		refRd_st_11.Mu.Unlock()
		one_10_10 := refRd_val_11
		_ = one_10_10
		refRd_st_13 := gopurs_runtime.AsEffectRef(twoRef_5_5)
		refRd_st_13.Mu.Lock()
		refRd_val_13 := refRd_st_13.Val
		refRd_st_13.Mu.Unlock()
		two_11_12 := refRd_val_13
		_ = two_11_12
		refRd_st_15 := gopurs_runtime.AsEffectRef(threeRef_6_6)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		three_12_14 := refRd_val_15
		_ = three_12_14
		refRd_st_17 := gopurs_runtime.AsEffectRef(fourRef_7_7)
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		four_13_16 := refRd_val_17
		_ = four_13_16
		refRd_st_19 := gopurs_runtime.AsEffectRef(fiveRef_8_8)
		refRd_st_19.Mu.Lock()
		refRd_val_19 := refRd_st_19.Val
		refRd_st_19.Mu.Unlock()
		five_14_18 := refRd_val_19
		_ = five_14_18
		refRd_st_21 := gopurs_runtime.AsEffectRef(sixRef_9_9)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		six_15_20 := refRd_val_21
		_ = six_15_20
		__inlEff_label_0_23 := "shape 0"
		_ = __inlEff_label_0_23
		__inlEff_expected_1_24 := "compact0:"
		__inlEff_actual_2_25 := Call_Main_shapeZero(struct{}{})
		message_3_26 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_24), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_25))
		result_4_27 := (__inlEff_actual_2_25) == (__inlEff_expected_1_24)
		_ = result_4_27
		__local_var_5_28 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_26))
		_ = __local_var_5_28
		var __t30 gopurs_runtime.Value
		if (result_4_27) != (true) {
			__t30 = __local_var_5_28
		} else {
			__t30 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_29 := __t30
		_unused21_7_32 := gopurs_runtime.Apply(__local_var_6_29, gopurs_runtime.Value{})
		_ = _unused21_7_32
		__ffi_effect_arg_34 := message_3_26
		__ffi_effect_arg_35 := result_4_27
		_unused4_7_31 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_34, __ffi_effect_arg_35)
		_ = _unused4_7_31
		__ffi_effect_arg_37 := gopurs_runtime.ConcatString3(__inlEff_label_0_23, ": ", __inlEff_actual_2_25)
		_unused63_16_22 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_37)
		_ = _unused63_16_22
		__inlEff_label_0_39 := "shape 1"
		_ = __inlEff_label_0_39
		__inlEff_expected_1_40 := "compact1:count"
		__inlEff_actual_2_41 := Call_Main_shapeOne(func() struct {
			P_count int64
		} {
			orig := one_10_10
			_ = orig
			clone := struct {
				P_count int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "count" {
					clone.P_count = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
			return clone
		}())
		message_3_42 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_40), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_41))
		result_4_43 := (__inlEff_actual_2_41) == (__inlEff_expected_1_40)
		_ = result_4_43
		__local_var_5_44 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_42))
		_ = __local_var_5_44
		var __t46 gopurs_runtime.Value
		if (result_4_43) != (true) {
			__t46 = __local_var_5_44
		} else {
			__t46 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_45 := __t46
		_unused21_7_48 := gopurs_runtime.Apply(__local_var_6_45, gopurs_runtime.Value{})
		_ = _unused21_7_48
		__ffi_effect_arg_50 := message_3_42
		__ffi_effect_arg_51 := result_4_43
		_unused4_7_47 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_50, __ffi_effect_arg_51)
		_ = _unused4_7_47
		__ffi_effect_arg_53 := gopurs_runtime.ConcatString3(__inlEff_label_0_39, ": ", __inlEff_actual_2_41)
		_unused67_17_38 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_53)
		_ = _unused67_17_38
		__inlEff_label_0_55 := "shape 2"
		_ = __inlEff_label_0_55
		__inlEff_expected_1_56 := "compact2:count|label"
		__inlEff_actual_2_57 := Call_Main_shapeTwo(UnboxRec_Main_3554445535(two_11_12))
		message_3_58 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_56), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_57))
		result_4_59 := (__inlEff_actual_2_57) == (__inlEff_expected_1_56)
		_ = result_4_59
		__local_var_5_60 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_58))
		_ = __local_var_5_60
		var __t62 gopurs_runtime.Value
		if (result_4_59) != (true) {
			__t62 = __local_var_5_60
		} else {
			__t62 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_61 := __t62
		_unused21_7_64 := gopurs_runtime.Apply(__local_var_6_61, gopurs_runtime.Value{})
		_ = _unused21_7_64
		__ffi_effect_arg_66 := message_3_58
		__ffi_effect_arg_67 := result_4_59
		_unused4_7_63 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_66, __ffi_effect_arg_67)
		_ = _unused4_7_63
		__ffi_effect_arg_69 := gopurs_runtime.ConcatString3(__inlEff_label_0_55, ": ", __inlEff_actual_2_57)
		_unused71_18_54 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_69)
		_ = _unused71_18_54
		__inlEff_label_0_71 := "shape 3"
		_ = __inlEff_label_0_71
		__inlEff_expected_1_72 := "compact3:count|flag|number"
		__inlEff_actual_2_73 := Call_Main_shapeThree(UnboxRec_Main_3409544659(three_12_14))
		message_3_74 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_72), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_73))
		result_4_75 := (__inlEff_actual_2_73) == (__inlEff_expected_1_72)
		_ = result_4_75
		__local_var_5_76 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_74))
		_ = __local_var_5_76
		var __t78 gopurs_runtime.Value
		if (result_4_75) != (true) {
			__t78 = __local_var_5_76
		} else {
			__t78 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_77 := __t78
		_unused21_7_80 := gopurs_runtime.Apply(__local_var_6_77, gopurs_runtime.Value{})
		_ = _unused21_7_80
		__ffi_effect_arg_82 := message_3_74
		__ffi_effect_arg_83 := result_4_75
		_unused4_7_79 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_82, __ffi_effect_arg_83)
		_ = _unused4_7_79
		__ffi_effect_arg_85 := gopurs_runtime.ConcatString3(__inlEff_label_0_71, ": ", __inlEff_actual_2_73)
		_unused75_19_70 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_85)
		_ = _unused75_19_70
		__inlEff_label_0_87 := "shape 4"
		_ = __inlEff_label_0_87
		__inlEff_expected_1_88 := "compact4:child|count|label|values"
		__inlEff_actual_2_89 := Call_Main_shapeFour(UnboxRec_Main_742945504(four_13_16))
		message_3_90 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_88), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_89))
		result_4_91 := (__inlEff_actual_2_89) == (__inlEff_expected_1_88)
		_ = result_4_91
		__local_var_5_92 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_90))
		_ = __local_var_5_92
		var __t94 gopurs_runtime.Value
		if (result_4_91) != (true) {
			__t94 = __local_var_5_92
		} else {
			__t94 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_93 := __t94
		_unused21_7_96 := gopurs_runtime.Apply(__local_var_6_93, gopurs_runtime.Value{})
		_ = _unused21_7_96
		__ffi_effect_arg_98 := message_3_90
		__ffi_effect_arg_99 := result_4_91
		_unused4_7_95 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_98, __ffi_effect_arg_99)
		_ = _unused4_7_95
		__ffi_effect_arg_101 := gopurs_runtime.ConcatString3(__inlEff_label_0_87, ": ", __inlEff_actual_2_89)
		_unused79_20_86 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_101)
		_ = _unused79_20_86
		__inlEff_label_0_103 := "shape 5"
		_ = __inlEff_label_0_103
		__inlEff_expected_1_104 := "compact5:child|count|flag|label|payload"
		__inlEff_actual_2_105 := Call_Main_shapeFive(UnboxRec_Main_3309132805(five_14_18))
		message_3_106 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_104), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_105))
		result_4_107 := (__inlEff_actual_2_105) == (__inlEff_expected_1_104)
		_ = result_4_107
		__local_var_5_108 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_106))
		_ = __local_var_5_108
		var __t110 gopurs_runtime.Value
		if (result_4_107) != (true) {
			__t110 = __local_var_5_108
		} else {
			__t110 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_109 := __t110
		_unused21_7_112 := gopurs_runtime.Apply(__local_var_6_109, gopurs_runtime.Value{})
		_ = _unused21_7_112
		__ffi_effect_arg_114 := message_3_106
		__ffi_effect_arg_115 := result_4_107
		_unused4_7_111 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
		_ = _unused4_7_111
		__ffi_effect_arg_117 := gopurs_runtime.ConcatString3(__inlEff_label_0_103, ": ", __inlEff_actual_2_105)
		_unused83_21_102 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_117)
		_ = _unused83_21_102
		__inlEff_label_0_119 := "shape 6"
		_ = __inlEff_label_0_119
		__inlEff_expected_1_120 := "generic6:child|count|flag|label|number|values"
		__inlEff_actual_2_121 := Call_Main_shapeSix(UnboxRec_Main_1092951475(six_15_20))
		message_3_122 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_120), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_121))
		result_4_123 := (__inlEff_actual_2_121) == (__inlEff_expected_1_120)
		_ = result_4_123
		__local_var_5_124 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_122))
		_ = __local_var_5_124
		var __t126 gopurs_runtime.Value
		if (result_4_123) != (true) {
			__t126 = __local_var_5_124
		} else {
			__t126 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_125 := __t126
		_unused21_7_128 := gopurs_runtime.Apply(__local_var_6_125, gopurs_runtime.Value{})
		_ = _unused21_7_128
		__ffi_effect_arg_130 := message_3_122
		__ffi_effect_arg_131 := result_4_123
		_unused4_7_127 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_130, __ffi_effect_arg_131)
		_ = _unused4_7_127
		__ffi_effect_arg_133 := gopurs_runtime.ConcatString3(__inlEff_label_0_119, ": ", __inlEff_actual_2_121)
		_unused87_22_118 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_133)
		_ = _unused87_22_118
		__inlEff_label_0_135 := "map 0"
		_ = __inlEff_label_0_135
		__inlEff_expected_1_136 := "{}"
		__inlEff_actual_2_137 := gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordDict0()).StrVal()
		message_3_138 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_136), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_137))
		result_4_139 := (__inlEff_actual_2_137) == (__inlEff_expected_1_136)
		_ = result_4_139
		__local_var_5_140 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_138))
		_ = __local_var_5_140
		var __t142 gopurs_runtime.Value
		if (result_4_139) != (true) {
			__t142 = __local_var_5_140
		} else {
			__t142 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_141 := __t142
		_unused21_7_144 := gopurs_runtime.Apply(__local_var_6_141, gopurs_runtime.Value{})
		_ = _unused21_7_144
		__ffi_effect_arg_146 := message_3_138
		__ffi_effect_arg_147 := result_4_139
		_unused4_7_143 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_146, __ffi_effect_arg_147)
		_ = _unused4_7_143
		__ffi_effect_arg_149 := gopurs_runtime.ConcatString3(__inlEff_label_0_135, ": ", __inlEff_actual_2_137)
		_unused92_23_134 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_149)
		_ = _unused92_23_134
		__callback_fn_151 := Get_Main_nativeMap()
		__callback_arg_152 := one_10_10
		__inlEff_label_0_153 := "map 1"
		_ = __inlEff_label_0_153
		__inlEff_expected_1_154 := "{count=i:5}"
		__inlEff_actual_2_155 := gopurs_runtime.Apply(__callback_fn_151, __callback_arg_152).StrVal()
		message_3_156 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_154), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_155))
		result_4_157 := (__inlEff_actual_2_155) == (__inlEff_expected_1_154)
		_ = result_4_157
		__local_var_5_158 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_156))
		_ = __local_var_5_158
		var __t160 gopurs_runtime.Value
		if (result_4_157) != (true) {
			__t160 = __local_var_5_158
		} else {
			__t160 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_159 := __t160
		_unused21_7_162 := gopurs_runtime.Apply(__local_var_6_159, gopurs_runtime.Value{})
		_ = _unused21_7_162
		__ffi_effect_arg_164 := message_3_156
		__ffi_effect_arg_165 := result_4_157
		_unused4_7_161 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_164, __ffi_effect_arg_165)
		_ = _unused4_7_161
		__ffi_effect_arg_167 := gopurs_runtime.ConcatString3(__inlEff_label_0_153, ": ", __inlEff_actual_2_155)
		_unused97_24_150 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_167)
		_ = _unused97_24_150
		__callback_fn_169 := Get_Main_nativeMap()
		__callback_arg_170 := two_11_12
		__inlEff_label_0_171 := "map 2"
		_ = __inlEff_label_0_171
		__inlEff_expected_1_172 := "{count=i:5,label=s:alpha}"
		__inlEff_actual_2_173 := gopurs_runtime.Apply(__callback_fn_169, __callback_arg_170).StrVal()
		message_3_174 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_172), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_173))
		result_4_175 := (__inlEff_actual_2_173) == (__inlEff_expected_1_172)
		_ = result_4_175
		__local_var_5_176 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_174))
		_ = __local_var_5_176
		var __t178 gopurs_runtime.Value
		if (result_4_175) != (true) {
			__t178 = __local_var_5_176
		} else {
			__t178 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_177 := __t178
		_unused21_7_180 := gopurs_runtime.Apply(__local_var_6_177, gopurs_runtime.Value{})
		_ = _unused21_7_180
		__ffi_effect_arg_182 := message_3_174
		__ffi_effect_arg_183 := result_4_175
		_unused4_7_179 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_182, __ffi_effect_arg_183)
		_ = _unused4_7_179
		__ffi_effect_arg_185 := gopurs_runtime.ConcatString3(__inlEff_label_0_171, ": ", __inlEff_actual_2_173)
		_unused102_25_168 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_185)
		_ = _unused102_25_168
		__callback_fn_187 := Get_Main_nativeMap()
		__callback_arg_188 := three_12_14
		__inlEff_label_0_189 := "map 3"
		_ = __inlEff_label_0_189
		__inlEff_expected_1_190 := "{count=i:5,flag=b:true,number=n:-1.25}"
		__inlEff_actual_2_191 := gopurs_runtime.Apply(__callback_fn_187, __callback_arg_188).StrVal()
		message_3_192 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_190), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_191))
		result_4_193 := (__inlEff_actual_2_191) == (__inlEff_expected_1_190)
		_ = result_4_193
		__local_var_5_194 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_192))
		_ = __local_var_5_194
		var __t196 gopurs_runtime.Value
		if (result_4_193) != (true) {
			__t196 = __local_var_5_194
		} else {
			__t196 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_195 := __t196
		_unused21_7_198 := gopurs_runtime.Apply(__local_var_6_195, gopurs_runtime.Value{})
		_ = _unused21_7_198
		__ffi_effect_arg_200 := message_3_192
		__ffi_effect_arg_201 := result_4_193
		_unused4_7_197 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_200, __ffi_effect_arg_201)
		_ = _unused4_7_197
		__ffi_effect_arg_203 := gopurs_runtime.ConcatString3(__inlEff_label_0_189, ": ", __inlEff_actual_2_191)
		_unused107_26_186 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_203)
		_ = _unused107_26_186
		__callback_fn_205 := Get_Main_nativeMap()
		__callback_arg_206 := four_13_16
		__inlEff_label_0_207 := "map 4"
		_ = __inlEff_label_0_207
		__inlEff_expected_1_208 := "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_209 := gopurs_runtime.Apply(__callback_fn_205, __callback_arg_206).StrVal()
		message_3_210 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_208), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_209))
		result_4_211 := (__inlEff_actual_2_209) == (__inlEff_expected_1_208)
		_ = result_4_211
		__local_var_5_212 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_210))
		_ = __local_var_5_212
		var __t214 gopurs_runtime.Value
		if (result_4_211) != (true) {
			__t214 = __local_var_5_212
		} else {
			__t214 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_213 := __t214
		_unused21_7_216 := gopurs_runtime.Apply(__local_var_6_213, gopurs_runtime.Value{})
		_ = _unused21_7_216
		__ffi_effect_arg_218 := message_3_210
		__ffi_effect_arg_219 := result_4_211
		_unused4_7_215 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_218, __ffi_effect_arg_219)
		_ = _unused4_7_215
		__ffi_effect_arg_221 := gopurs_runtime.ConcatString3(__inlEff_label_0_207, ": ", __inlEff_actual_2_209)
		_unused112_27_204 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_221)
		_ = _unused112_27_204
		__callback_fn_223 := Get_Main_nativeMap()
		__callback_arg_224 := five_14_18
		__inlEff_label_0_225 := "map 5"
		_ = __inlEff_label_0_225
		__inlEff_expected_1_226 := "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}"
		__inlEff_actual_2_227 := gopurs_runtime.Apply(__callback_fn_223, __callback_arg_224).StrVal()
		message_3_228 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_226), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_227))
		result_4_229 := (__inlEff_actual_2_227) == (__inlEff_expected_1_226)
		_ = result_4_229
		__local_var_5_230 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_228))
		_ = __local_var_5_230
		var __t232 gopurs_runtime.Value
		if (result_4_229) != (true) {
			__t232 = __local_var_5_230
		} else {
			__t232 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_231 := __t232
		_unused21_7_234 := gopurs_runtime.Apply(__local_var_6_231, gopurs_runtime.Value{})
		_ = _unused21_7_234
		__ffi_effect_arg_236 := message_3_228
		__ffi_effect_arg_237 := result_4_229
		_unused4_7_233 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_236, __ffi_effect_arg_237)
		_ = _unused4_7_233
		__ffi_effect_arg_239 := gopurs_runtime.ConcatString3(__inlEff_label_0_225, ": ", __inlEff_actual_2_227)
		_unused117_28_222 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_239)
		_ = _unused117_28_222
		__callback_fn_241 := Get_Main_nativeMap()
		__callback_arg_242 := six_15_20
		__inlEff_label_0_243 := "map 6"
		_ = __inlEff_label_0_243
		__inlEff_expected_1_244 := "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_245 := gopurs_runtime.Apply(__callback_fn_241, __callback_arg_242).StrVal()
		message_3_246 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_244), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_245))
		result_4_247 := (__inlEff_actual_2_245) == (__inlEff_expected_1_244)
		_ = result_4_247
		__local_var_5_248 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_246))
		_ = __local_var_5_248
		var __t250 gopurs_runtime.Value
		if (result_4_247) != (true) {
			__t250 = __local_var_5_248
		} else {
			__t250 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_249 := __t250
		_unused21_7_252 := gopurs_runtime.Apply(__local_var_6_249, gopurs_runtime.Value{})
		_ = _unused21_7_252
		__ffi_effect_arg_254 := message_3_246
		__ffi_effect_arg_255 := result_4_247
		_unused4_7_251 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_254, __ffi_effect_arg_255)
		_ = _unused4_7_251
		__ffi_effect_arg_257 := gopurs_runtime.ConcatString3(__inlEff_label_0_243, ": ", __inlEff_actual_2_245)
		_unused122_29_240 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_257)
		_ = _unused122_29_240
		__callback_fn_259 := Get_Main_nativeMap()
		__callback_arg_260 := gopurs_runtime.RecordUpdate1(one_10_10, "count", gopurs_runtime.Int(int64(-7)))
		__inlEff_label_0_261 := "update 1"
		_ = __inlEff_label_0_261
		__inlEff_expected_1_262 := "{count=i:-7}"
		__inlEff_actual_2_263 := gopurs_runtime.Apply(__callback_fn_259, __callback_arg_260).StrVal()
		message_3_264 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_262), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_263))
		result_4_265 := (__inlEff_actual_2_263) == (__inlEff_expected_1_262)
		_ = result_4_265
		__local_var_5_266 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_264))
		_ = __local_var_5_266
		var __t268 gopurs_runtime.Value
		if (result_4_265) != (true) {
			__t268 = __local_var_5_266
		} else {
			__t268 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_267 := __t268
		_unused21_7_270 := gopurs_runtime.Apply(__local_var_6_267, gopurs_runtime.Value{})
		_ = _unused21_7_270
		__ffi_effect_arg_272 := message_3_264
		__ffi_effect_arg_273 := result_4_265
		_unused4_7_269 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_272, __ffi_effect_arg_273)
		_ = _unused4_7_269
		__ffi_effect_arg_275 := gopurs_runtime.ConcatString3(__inlEff_label_0_261, ": ", __inlEff_actual_2_263)
		_unused129_30_258 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_275)
		_ = _unused129_30_258
		__callback_fn_277 := Get_Main_nativeMap()
		__callback_arg_278 := gopurs_runtime.RecordUpdate1(two_11_12, "label", gopurs_runtime.StrWithCodeUnits("", 0))
		__inlEff_label_0_279 := "update 2"
		_ = __inlEff_label_0_279
		__inlEff_expected_1_280 := "{count=i:5,label=s:}"
		__inlEff_actual_2_281 := gopurs_runtime.Apply(__callback_fn_277, __callback_arg_278).StrVal()
		message_3_282 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_280), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_281))
		result_4_283 := (__inlEff_actual_2_281) == (__inlEff_expected_1_280)
		_ = result_4_283
		__local_var_5_284 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_282))
		_ = __local_var_5_284
		var __t286 gopurs_runtime.Value
		if (result_4_283) != (true) {
			__t286 = __local_var_5_284
		} else {
			__t286 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_285 := __t286
		_unused21_7_288 := gopurs_runtime.Apply(__local_var_6_285, gopurs_runtime.Value{})
		_ = _unused21_7_288
		__ffi_effect_arg_290 := message_3_282
		__ffi_effect_arg_291 := result_4_283
		_unused4_7_287 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_290, __ffi_effect_arg_291)
		_ = _unused4_7_287
		__ffi_effect_arg_293 := gopurs_runtime.ConcatString3(__inlEff_label_0_279, ": ", __inlEff_actual_2_281)
		_unused136_31_276 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_293)
		_ = _unused136_31_276
		__callback_fn_295 := Get_Main_nativeMap()
		__callback_arg_296 := gopurs_runtime.RecordUpdate2(three_12_14, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))
		__inlEff_label_0_297 := "update 3"
		_ = __inlEff_label_0_297
		__inlEff_expected_1_298 := "{count=i:5,flag=b:false,number=n:2.5}"
		__inlEff_actual_2_299 := gopurs_runtime.Apply(__callback_fn_295, __callback_arg_296).StrVal()
		message_3_300 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_298), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_299))
		result_4_301 := (__inlEff_actual_2_299) == (__inlEff_expected_1_298)
		_ = result_4_301
		__local_var_5_302 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_300))
		_ = __local_var_5_302
		var __t304 gopurs_runtime.Value
		if (result_4_301) != (true) {
			__t304 = __local_var_5_302
		} else {
			__t304 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_303 := __t304
		_unused21_7_306 := gopurs_runtime.Apply(__local_var_6_303, gopurs_runtime.Value{})
		_ = _unused21_7_306
		__ffi_effect_arg_308 := message_3_300
		__ffi_effect_arg_309 := result_4_301
		_unused4_7_305 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_308, __ffi_effect_arg_309)
		_ = _unused4_7_305
		__ffi_effect_arg_311 := gopurs_runtime.ConcatString3(__inlEff_label_0_297, ": ", __inlEff_actual_2_299)
		_unused144_32_294 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_311)
		_ = _unused144_32_294
		__callback_fn_313 := Get_Main_nativeMap()
		__callback_arg_314 := gopurs_runtime.RecordUpdate1(four_13_16, "values", gopurs_runtime.Array(nil))
		__inlEff_label_0_315 := "update 4"
		_ = __inlEff_label_0_315
		__inlEff_expected_1_316 := "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[]}"
		__inlEff_actual_2_317 := gopurs_runtime.Apply(__callback_fn_313, __callback_arg_314).StrVal()
		message_3_318 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_316), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_317))
		result_4_319 := (__inlEff_actual_2_317) == (__inlEff_expected_1_316)
		_ = result_4_319
		__local_var_5_320 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_318))
		_ = __local_var_5_320
		var __t322 gopurs_runtime.Value
		if (result_4_319) != (true) {
			__t322 = __local_var_5_320
		} else {
			__t322 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_321 := __t322
		_unused21_7_324 := gopurs_runtime.Apply(__local_var_6_321, gopurs_runtime.Value{})
		_ = _unused21_7_324
		__ffi_effect_arg_326 := message_3_318
		__ffi_effect_arg_327 := result_4_319
		_unused4_7_323 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_326, __ffi_effect_arg_327)
		_ = _unused4_7_323
		__ffi_effect_arg_329 := gopurs_runtime.ConcatString3(__inlEff_label_0_315, ": ", __inlEff_actual_2_317)
		_unused152_33_312 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_329)
		_ = _unused152_33_312
		__callback_fn_331 := Get_Main_nativeMap()
		__callback_arg_332 := gopurs_runtime.RecordUpdate1(five_14_18, "flag", gopurs_runtime.Bool(false))
		__inlEff_label_0_333 := "update 5"
		_ = __inlEff_label_0_333
		__inlEff_expected_1_334 := "{child={count=i:2,label=s:nested},count=i:5,flag=b:false,label=s:five,payload=s:opaque}"
		__inlEff_actual_2_335 := gopurs_runtime.Apply(__callback_fn_331, __callback_arg_332).StrVal()
		message_3_336 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_334), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_335))
		result_4_337 := (__inlEff_actual_2_335) == (__inlEff_expected_1_334)
		_ = result_4_337
		__local_var_5_338 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_336))
		_ = __local_var_5_338
		var __t340 gopurs_runtime.Value
		if (result_4_337) != (true) {
			__t340 = __local_var_5_338
		} else {
			__t340 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_339 := __t340
		_unused21_7_342 := gopurs_runtime.Apply(__local_var_6_339, gopurs_runtime.Value{})
		_ = _unused21_7_342
		__ffi_effect_arg_344 := message_3_336
		__ffi_effect_arg_345 := result_4_337
		_unused4_7_341 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_344, __ffi_effect_arg_345)
		_ = _unused4_7_341
		__ffi_effect_arg_347 := gopurs_runtime.ConcatString3(__inlEff_label_0_333, ": ", __inlEff_actual_2_335)
		_unused159_34_330 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_347)
		_ = _unused159_34_330
		__callback_fn_349 := Get_Main_nativeMap()
		__callback_arg_350 := gopurs_runtime.RecordUpdate2(six_15_20, "label", gopurs_runtime.StrWithCodeUnits("", 0), "number", gopurs_runtime.Float(2.5))
		__inlEff_label_0_351 := "update 6"
		_ = __inlEff_label_0_351
		__inlEff_expected_1_352 := "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:,number=n:2.5,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_353 := gopurs_runtime.Apply(__callback_fn_349, __callback_arg_350).StrVal()
		message_3_354 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_352), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_353))
		result_4_355 := (__inlEff_actual_2_353) == (__inlEff_expected_1_352)
		_ = result_4_355
		__local_var_5_356 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_354))
		_ = __local_var_5_356
		var __t358 gopurs_runtime.Value
		if (result_4_355) != (true) {
			__t358 = __local_var_5_356
		} else {
			__t358 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_357 := __t358
		_unused21_7_360 := gopurs_runtime.Apply(__local_var_6_357, gopurs_runtime.Value{})
		_ = _unused21_7_360
		__ffi_effect_arg_362 := message_3_354
		__ffi_effect_arg_363 := result_4_355
		_unused4_7_359 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_362, __ffi_effect_arg_363)
		_ = _unused4_7_359
		__ffi_effect_arg_365 := gopurs_runtime.ConcatString3(__inlEff_label_0_351, ": ", __inlEff_actual_2_353)
		_unused167_35_348 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_365)
		_ = _unused167_35_348
		refRd_st_367 := gopurs_runtime.AsEffectRef(oneRef_4_4)
		refRd_st_367.Mu.Lock()
		refRd_val_367 := refRd_st_367.Val
		refRd_st_367.Mu.Unlock()
		savedOne_36_366 := refRd_val_367
		refRd_st_369 := gopurs_runtime.AsEffectRef(twoRef_5_5)
		refRd_st_369.Mu.Lock()
		refRd_val_369 := refRd_st_369.Val
		refRd_st_369.Mu.Unlock()
		savedTwo_37_368 := refRd_val_369
		_ = savedTwo_37_368
		refRd_st_371 := gopurs_runtime.AsEffectRef(threeRef_6_6)
		refRd_st_371.Mu.Lock()
		refRd_val_371 := refRd_st_371.Val
		refRd_st_371.Mu.Unlock()
		savedThree_38_370 := refRd_val_371
		_ = savedThree_38_370
		refRd_st_373 := gopurs_runtime.AsEffectRef(fourRef_7_7)
		refRd_st_373.Mu.Lock()
		refRd_val_373 := refRd_st_373.Val
		refRd_st_373.Mu.Unlock()
		savedFour_39_372 := refRd_val_373
		_ = savedFour_39_372
		refRd_st_375 := gopurs_runtime.AsEffectRef(fiveRef_8_8)
		refRd_st_375.Mu.Lock()
		refRd_val_375 := refRd_st_375.Val
		refRd_st_375.Mu.Unlock()
		savedFive_40_374 := refRd_val_375
		_ = savedFive_40_374
		refRd_st_377 := gopurs_runtime.AsEffectRef(sixRef_9_9)
		refRd_st_377.Mu.Lock()
		refRd_val_377 := refRd_st_377.Val
		refRd_st_377.Mu.Unlock()
		savedSix_41_376 := refRd_val_377
		_ = savedSix_41_376
		__callback_fn_379 := Get_Main_nativeMap()
		__callback_arg_380 := savedOne_36_366
		__inlEff_label_0_381 := "retained 1"
		_ = __inlEff_label_0_381
		__inlEff_expected_1_382 := "{count=i:5}"
		__inlEff_actual_2_383 := gopurs_runtime.Apply(__callback_fn_379, __callback_arg_380).StrVal()
		message_3_384 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_382), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_383))
		result_4_385 := (__inlEff_actual_2_383) == (__inlEff_expected_1_382)
		_ = result_4_385
		__local_var_5_386 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_384))
		_ = __local_var_5_386
		var __t388 gopurs_runtime.Value
		if (result_4_385) != (true) {
			__t388 = __local_var_5_386
		} else {
			__t388 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_387 := __t388
		_unused21_7_390 := gopurs_runtime.Apply(__local_var_6_387, gopurs_runtime.Value{})
		_ = _unused21_7_390
		__ffi_effect_arg_392 := message_3_384
		__ffi_effect_arg_393 := result_4_385
		_unused4_7_389 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_392, __ffi_effect_arg_393)
		_ = _unused4_7_389
		__ffi_effect_arg_395 := gopurs_runtime.ConcatString3(__inlEff_label_0_381, ": ", __inlEff_actual_2_383)
		_unused196_42_378 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_395)
		_ = _unused196_42_378
		__callback_fn_397 := Get_Main_nativeMap()
		__callback_arg_398 := savedTwo_37_368
		__inlEff_label_0_399 := "retained 2"
		_ = __inlEff_label_0_399
		__inlEff_expected_1_400 := "{count=i:5,label=s:alpha}"
		__inlEff_actual_2_401 := gopurs_runtime.Apply(__callback_fn_397, __callback_arg_398).StrVal()
		message_3_402 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_400), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_401))
		result_4_403 := (__inlEff_actual_2_401) == (__inlEff_expected_1_400)
		_ = result_4_403
		__local_var_5_404 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_402))
		_ = __local_var_5_404
		var __t406 gopurs_runtime.Value
		if (result_4_403) != (true) {
			__t406 = __local_var_5_404
		} else {
			__t406 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_405 := __t406
		_unused21_7_408 := gopurs_runtime.Apply(__local_var_6_405, gopurs_runtime.Value{})
		_ = _unused21_7_408
		__ffi_effect_arg_410 := message_3_402
		__ffi_effect_arg_411 := result_4_403
		_unused4_7_407 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_410, __ffi_effect_arg_411)
		_ = _unused4_7_407
		__ffi_effect_arg_413 := gopurs_runtime.ConcatString3(__inlEff_label_0_399, ": ", __inlEff_actual_2_401)
		_unused201_43_396 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_413)
		_ = _unused201_43_396
		__callback_fn_415 := Get_Main_nativeMap()
		__callback_arg_416 := savedThree_38_370
		__inlEff_label_0_417 := "retained 3"
		_ = __inlEff_label_0_417
		__inlEff_expected_1_418 := "{count=i:5,flag=b:true,number=n:-1.25}"
		__inlEff_actual_2_419 := gopurs_runtime.Apply(__callback_fn_415, __callback_arg_416).StrVal()
		message_3_420 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_418), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_419))
		result_4_421 := (__inlEff_actual_2_419) == (__inlEff_expected_1_418)
		_ = result_4_421
		__local_var_5_422 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_420))
		_ = __local_var_5_422
		var __t424 gopurs_runtime.Value
		if (result_4_421) != (true) {
			__t424 = __local_var_5_422
		} else {
			__t424 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_423 := __t424
		_unused21_7_426 := gopurs_runtime.Apply(__local_var_6_423, gopurs_runtime.Value{})
		_ = _unused21_7_426
		__ffi_effect_arg_428 := message_3_420
		__ffi_effect_arg_429 := result_4_421
		_unused4_7_425 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_428, __ffi_effect_arg_429)
		_ = _unused4_7_425
		__ffi_effect_arg_431 := gopurs_runtime.ConcatString3(__inlEff_label_0_417, ": ", __inlEff_actual_2_419)
		_unused206_44_414 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_431)
		_ = _unused206_44_414
		__callback_fn_433 := Get_Main_nativeMap()
		__callback_arg_434 := savedFour_39_372
		__inlEff_label_0_435 := "retained 4"
		_ = __inlEff_label_0_435
		__inlEff_expected_1_436 := "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_437 := gopurs_runtime.Apply(__callback_fn_433, __callback_arg_434).StrVal()
		message_3_438 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_436), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_437))
		result_4_439 := (__inlEff_actual_2_437) == (__inlEff_expected_1_436)
		_ = result_4_439
		__local_var_5_440 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_438))
		_ = __local_var_5_440
		var __t442 gopurs_runtime.Value
		if (result_4_439) != (true) {
			__t442 = __local_var_5_440
		} else {
			__t442 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_441 := __t442
		_unused21_7_444 := gopurs_runtime.Apply(__local_var_6_441, gopurs_runtime.Value{})
		_ = _unused21_7_444
		__ffi_effect_arg_446 := message_3_438
		__ffi_effect_arg_447 := result_4_439
		_unused4_7_443 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_446, __ffi_effect_arg_447)
		_ = _unused4_7_443
		__ffi_effect_arg_449 := gopurs_runtime.ConcatString3(__inlEff_label_0_435, ": ", __inlEff_actual_2_437)
		_unused211_45_432 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_449)
		_ = _unused211_45_432
		__callback_fn_451 := Get_Main_nativeMap()
		__callback_arg_452 := savedFive_40_374
		__inlEff_label_0_453 := "retained 5"
		_ = __inlEff_label_0_453
		__inlEff_expected_1_454 := "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}"
		__inlEff_actual_2_455 := gopurs_runtime.Apply(__callback_fn_451, __callback_arg_452).StrVal()
		message_3_456 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_454), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_455))
		result_4_457 := (__inlEff_actual_2_455) == (__inlEff_expected_1_454)
		_ = result_4_457
		__local_var_5_458 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_456))
		_ = __local_var_5_458
		var __t460 gopurs_runtime.Value
		if (result_4_457) != (true) {
			__t460 = __local_var_5_458
		} else {
			__t460 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_459 := __t460
		_unused21_7_462 := gopurs_runtime.Apply(__local_var_6_459, gopurs_runtime.Value{})
		_ = _unused21_7_462
		__ffi_effect_arg_464 := message_3_456
		__ffi_effect_arg_465 := result_4_457
		_unused4_7_461 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_464, __ffi_effect_arg_465)
		_ = _unused4_7_461
		__ffi_effect_arg_467 := gopurs_runtime.ConcatString3(__inlEff_label_0_453, ": ", __inlEff_actual_2_455)
		_unused216_46_450 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_467)
		_ = _unused216_46_450
		__callback_fn_469 := Get_Main_nativeMap()
		__callback_arg_470 := savedSix_41_376
		__inlEff_label_0_471 := "retained 6"
		_ = __inlEff_label_0_471
		__inlEff_expected_1_472 := "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_473 := gopurs_runtime.Apply(__callback_fn_469, __callback_arg_470).StrVal()
		message_3_474 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_472), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_473))
		result_4_475 := (__inlEff_actual_2_473) == (__inlEff_expected_1_472)
		_ = result_4_475
		__local_var_5_476 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_474))
		_ = __local_var_5_476
		var __t478 gopurs_runtime.Value
		if (result_4_475) != (true) {
			__t478 = __local_var_5_476
		} else {
			__t478 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_477 := __t478
		_unused21_7_480 := gopurs_runtime.Apply(__local_var_6_477, gopurs_runtime.Value{})
		_ = _unused21_7_480
		__ffi_effect_arg_482 := message_3_474
		__ffi_effect_arg_483 := result_4_475
		_unused4_7_479 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_482, __ffi_effect_arg_483)
		_ = _unused4_7_479
		__ffi_effect_arg_485 := gopurs_runtime.ConcatString3(__inlEff_label_0_471, ": ", __inlEff_actual_2_473)
		_unused221_47_468 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_485)
		_ = _unused221_47_468
		var __t487 string
		{
			if (gopurs_runtime.RecordGet(three_12_14, "flag").IntVal) != (0) {
				__t487 = "true"
				goto end_branch_487
			}
		}
		{
			__t487 = "false"
		}
	end_branch_487:
		__inlEff_label_0_488 := "native field access"
		_ = __inlEff_label_0_488
		__inlEff_expected_1_489 := "5:true:-1.25:nested:[-3,0,7]"
		__inlEff_actual_2_490 := gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4(gopurs_runtime.ConcatString4(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(three_12_14, "count").IntVal), ":", __t487, ":"), Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(three_12_14, "number").FloatVal()), ":", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(four_13_16, "child"), "label").StrVal()), ":", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.RecordGet(four_13_16, "values")).StrVal())
		message_3_491 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_489), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_490))
		result_4_492 := (__inlEff_actual_2_490) == (__inlEff_expected_1_489)
		_ = result_4_492
		__local_var_5_493 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_491))
		_ = __local_var_5_493
		var __t495 gopurs_runtime.Value
		if (result_4_492) != (true) {
			__t495 = __local_var_5_493
		} else {
			__t495 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_494 := __t495
		_unused21_7_497 := gopurs_runtime.Apply(__local_var_6_494, gopurs_runtime.Value{})
		_ = _unused21_7_497
		__ffi_effect_arg_499 := message_3_491
		__ffi_effect_arg_500 := result_4_492
		_unused4_7_496 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_499, __ffi_effect_arg_500)
		_ = _unused4_7_496
		__ffi_effect_arg_502 := gopurs_runtime.ConcatString3(__inlEff_label_0_488, ": ", __inlEff_actual_2_490)
		_unused249_48_486 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_502)
		_ = _unused249_48_486
		__callback_fn_504 := Get_Main_nativeMap()
		__callback_arg_505 := gopurs_runtime.RecordUpdate1(four_13_16, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(four_13_16, "child"), "label", gopurs_runtime.StrWithCodeUnits("changed", 7)))
		__inlEff_label_0_506 := "nested update"
		_ = __inlEff_label_0_506
		__inlEff_expected_1_507 := "{child={count=i:2,label=s:changed},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_508 := gopurs_runtime.Apply(__callback_fn_504, __callback_arg_505).StrVal()
		message_3_509 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_507), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_508))
		result_4_510 := (__inlEff_actual_2_508) == (__inlEff_expected_1_507)
		_ = result_4_510
		__local_var_5_511 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_509))
		_ = __local_var_5_511
		var __t513 gopurs_runtime.Value
		if (result_4_510) != (true) {
			__t513 = __local_var_5_511
		} else {
			__t513 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_512 := __t513
		_unused21_7_515 := gopurs_runtime.Apply(__local_var_6_512, gopurs_runtime.Value{})
		_ = _unused21_7_515
		__ffi_effect_arg_517 := message_3_509
		__ffi_effect_arg_518 := result_4_510
		_unused4_7_514 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_517, __ffi_effect_arg_518)
		_ = _unused4_7_514
		__ffi_effect_arg_520 := gopurs_runtime.ConcatString3(__inlEff_label_0_506, ": ", __inlEff_actual_2_508)
		_unused260_49_503 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_520)
		_ = _unused260_49_503
		__callback_fn_522 := Get_Main_nativeMap()
		__callback_arg_523 := four_13_16
		__inlEff_label_0_524 := "nested original"
		_ = __inlEff_label_0_524
		__inlEff_expected_1_525 := "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_526 := gopurs_runtime.Apply(__callback_fn_522, __callback_arg_523).StrVal()
		message_3_527 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_525), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_526))
		result_4_528 := (__inlEff_actual_2_526) == (__inlEff_expected_1_525)
		_ = result_4_528
		__local_var_5_529 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_527))
		_ = __local_var_5_529
		var __t531 gopurs_runtime.Value
		if (result_4_528) != (true) {
			__t531 = __local_var_5_529
		} else {
			__t531 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_530 := __t531
		_unused21_7_533 := gopurs_runtime.Apply(__local_var_6_530, gopurs_runtime.Value{})
		_ = _unused21_7_533
		__ffi_effect_arg_535 := message_3_527
		__ffi_effect_arg_536 := result_4_528
		_unused4_7_532 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_535, __ffi_effect_arg_536)
		_ = _unused4_7_532
		__ffi_effect_arg_538 := gopurs_runtime.ConcatString3(__inlEff_label_0_524, ": ", __inlEff_actual_2_526)
		_unused265_50_521 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_538)
		_ = _unused265_50_521
		trace_51_539 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		refMod_ref_541 := trace_51_539
		refMod_st_541 := gopurs_runtime.AsEffectRef(refMod_ref_541)
		refMod_st_541.Mu.Lock()
		refMod_cur_541 := refMod_st_541.Val
		concatArr_arg_542 := refMod_cur_541
		concatArr_arg_543 := []string{"before"}
		refMod_st_541.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_544 := gopurs_runtime.BorrowStringArray(concatArr_arg_542)
			concatNat_r_544 := concatArr_arg_543
			if len(concatNat_l_544) == 0 {
				return concatNat_r_544
			}
			if len(concatNat_r_544) == 0 {
				return concatNat_l_544
			}
			concatNat_out_544 := make([]string, len(concatNat_l_544)+len(concatNat_r_544))
			copy(concatNat_out_544, concatNat_l_544)
			copy(concatNat_out_544[len(concatNat_l_544):], concatNat_r_544)
			return concatNat_out_544
		}())
		refMod_val_541 := gopurs_runtime.Value{}
		_ = refMod_val_541
		refMod_st_541.Mu.Unlock()
		produced_53_545 := Exec_Main_produceFour(trace_51_539, seed_2_1.IntVal)
		_ = produced_53_545
		refMod_ref_547 := trace_51_539
		refMod_st_547 := gopurs_runtime.AsEffectRef(refMod_ref_547)
		refMod_st_547.Mu.Lock()
		refMod_cur_547 := refMod_st_547.Val
		concatArr_arg_548 := refMod_cur_547
		concatArr_arg_549 := []string{gopurs_runtime.ConcatString("consume:", Call_Main_shapeFour(produced_53_545))}
		refMod_st_547.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_550 := gopurs_runtime.BorrowStringArray(concatArr_arg_548)
			concatNat_r_550 := concatArr_arg_549
			if len(concatNat_l_550) == 0 {
				return concatNat_r_550
			}
			if len(concatNat_r_550) == 0 {
				return concatNat_l_550
			}
			concatNat_out_550 := make([]string, len(concatNat_l_550)+len(concatNat_r_550))
			copy(concatNat_out_550, concatNat_l_550)
			copy(concatNat_out_550[len(concatNat_l_550):], concatNat_r_550)
			return concatNat_out_550
		}())
		refMod_val_547 := gopurs_runtime.Value{}
		_ = refMod_val_547
		refMod_st_547.Mu.Unlock()
		refMod_ref_552 := trace_51_539
		refMod_st_552 := gopurs_runtime.AsEffectRef(refMod_ref_552)
		refMod_st_552.Mu.Lock()
		refMod_cur_552 := refMod_st_552.Val
		concatArr_arg_553 := refMod_cur_552
		concatArr_arg_554 := []string{"after"}
		refMod_st_552.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_555 := gopurs_runtime.BorrowStringArray(concatArr_arg_553)
			concatNat_r_555 := concatArr_arg_554
			if len(concatNat_l_555) == 0 {
				return concatNat_r_555
			}
			if len(concatNat_r_555) == 0 {
				return concatNat_l_555
			}
			concatNat_out_555 := make([]string, len(concatNat_l_555)+len(concatNat_r_555))
			copy(concatNat_out_555, concatNat_l_555)
			copy(concatNat_out_555[len(concatNat_l_555):], concatNat_r_555)
			return concatNat_out_555
		}())
		refMod_val_552 := gopurs_runtime.Value{}
		_ = refMod_val_552
		refMod_st_552.Mu.Unlock()
		refRd_st_557 := gopurs_runtime.AsEffectRef(trace_51_539)
		refRd_st_557.Mu.Lock()
		refRd_val_557 := refRd_st_557.Val
		refRd_st_557.Mu.Unlock()
		actualTrace_56_556 := refRd_val_557
		message_57_558 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{"before", "produce", "consume:compact4:child|count|label|values", "after"})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actualTrace_56_556).StrVal())
		arrayEq_arg_560 := actualTrace_56_556
		_ = arrayEq_arg_560
		arrayEq_arg_561 := []string{"before", "produce", "consume:compact4:child|count|label|values", "after"}
		_ = arrayEq_arg_561
		result_58_559 := func() bool {
			arrayEq_leftValue := arrayEq_arg_560
			arrayEq_rightValue := arrayEq_arg_561
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_58_559
		__local_var_59_562 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_57_558))
		_ = __local_var_59_562
		var __t565 gopurs_runtime.Value
		if (result_58_559) != (true) {
			__t565 = gopurs_runtime.Apply(__local_var_59_562, gopurs_runtime.Value{})
		} else {
			__t565 = Get_Data_Unit_unit()
		}
		_unused21_60_564 := __t565
		_ = _unused21_60_564
		__ffi_effect_arg_567 := message_57_558
		__ffi_effect_arg_568 := result_58_559
		_unused305_60_563 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_567, __ffi_effect_arg_568)
		_ = _unused305_60_563
		__ffi_effect_arg_570 := gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actualTrace_56_556).StrVal())
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_570)
		__ffi_effect_arg_572 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_572)
	})
}

func Call_Main_shapeZero(row_0 struct{}) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), func() gopurs_runtime.Value {
		orig := row_0
		_ = orig
		return gopurs_runtime.RecordDict0()
	}()).StrVal()
}

func Call_Main_shapeOne(row_0 GRec_Main_1045884608) string {
	__callback_fn_0 := Get_Main_nativeShape()
	__callback_arg_1 := row_0
	return func(__native_callback func(GRec_Main_1045884608) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
			orig := __callback_arg_1
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_count))
		}())
	}(gopurs_runtime.FunctionData[func(GRec_Main_1045884608) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_shapeTwo(row_0 GRec_Main_3554445535) string {
	__callback_fn_0 := Get_Main_nativeShape()
	__callback_arg_1 := row_0
	return func(__native_callback func(GRec_Main_3554445535) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_3554445535(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(GRec_Main_3554445535) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_shapeThree(row_0 GRec_Main_3409544659) string {
	__callback_fn_0 := Get_Main_nativeShape()
	__callback_arg_1 := row_0
	return func(__native_callback func(GRec_Main_3409544659) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_3409544659(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(GRec_Main_3409544659) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_shapeFour(row_0 GRec_Main_742945504) string {
	__callback_fn_0 := Get_Main_nativeShape()
	__callback_arg_1 := row_0
	return func(__native_callback func(GRec_Main_742945504) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_742945504(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(GRec_Main_742945504) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_shapeFive(row_0 GRec_Main_3309132805) string {
	__callback_fn_0 := Get_Main_nativeShape()
	__callback_arg_1 := row_0
	return func(__native_callback func(GRec_Main_3309132805) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_3309132805(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(GRec_Main_3309132805) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_shapeSix(row_0 GRec_Main_1092951475) string {
	__callback_fn_0 := Get_Main_nativeShape()
	__callback_arg_1 := row_0
	return func(__native_callback func(GRec_Main_1092951475) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_1092951475(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(GRec_Main_1092951475) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_makeFour(count_0 int64) GRec_Main_742945504 {
	return GRec_Main_742945504{GRec_Main_3554445535{int64(2), "nested"}, count_0, "four", []int64{int64(-3), int64(0), int64(7)}}
}

func Exec_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	message_3_0 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_1), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_2))
	result_4_1 := (actual_2) == (expected_1)
	_ = result_4_1
	__local_var_5_2 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_0))
	_ = __local_var_5_2
	var __t4 gopurs_runtime.Value
	if (result_4_1) != (true) {
		__t4 = __local_var_5_2
	} else {
		__t4 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_3 := __t4
	_unused21_7_6 := gopurs_runtime.Apply(__local_var_6_3, gopurs_runtime.Value{})
	_ = _unused21_7_6
	__ffi_effect_arg_8 := message_3_0
	__ffi_effect_arg_9 := result_4_1
	_unused4_7_5 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_8, __ffi_effect_arg_9)
	_ = _unused4_7_5
	__ffi_effect_arg_11 := gopurs_runtime.ConcatString3(label_0, ": ", actual_2)
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_11)
}

func Call_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_check(label_0, expected_1, actual_2)
	})
}

func Exec_Main_produceFour(trace_0 gopurs_runtime.Value, count_1 int64) GRec_Main_742945504 {
	refMod_ref_1 := trace_0
	refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
	refMod_st_1.Mu.Lock()
	refMod_cur_1 := refMod_st_1.Val
	concatArr_arg_2 := refMod_cur_1
	concatArr_arg_3 := []string{"produce"}
	refMod_st_1.Val = gopurs_runtime.StringArray(func() []string {
		concatNat_l_4 := gopurs_runtime.BorrowStringArray(concatArr_arg_2)
		concatNat_r_4 := concatArr_arg_3
		if len(concatNat_l_4) == 0 {
			return concatNat_r_4
		}
		if len(concatNat_r_4) == 0 {
			return concatNat_l_4
		}
		concatNat_out_4 := make([]string, len(concatNat_l_4)+len(concatNat_r_4))
		copy(concatNat_out_4, concatNat_l_4)
		copy(concatNat_out_4[len(concatNat_l_4):], concatNat_r_4)
		return concatNat_out_4
	}())
	refMod_val_1 := gopurs_runtime.Value{}
	_ = refMod_val_1
	refMod_st_1.Mu.Unlock()
	return Call_Main_makeFour(count_1)
}

func Call_Main_produceFour(trace_0 gopurs_runtime.Value, count_1 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_742945504(Exec_Main_produceFour(trace_0, count_1))
	})
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys5 = gopurs_runtime.InternRecordKeys5("child", "count", "flag", "label", "payload")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys5 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("count", "flag", "number")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_1
}

var cache___gopurs_record_keys_Main_2 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("count", "label")

func Get___gopurs_record_keys_Main_2() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_2
}

var cache___gopurs_record_keys_Main_3 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("child", "count", "label", "values")

func Get___gopurs_record_keys_Main_3() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_3
}

func UnboxRec_Main_1092951475(orig gopurs_runtime.Value) GRec_Main_1092951475 {
	_ = orig
	clone := struct {
		P_child struct {
			P_count int64
			P_label string
		}
		P_count  int64
		P_flag   bool
		P_label  string
		P_number float64
		P_values []int64
	}{}
	clone.P_child = UnboxRec_Main_3554445535(gopurs_runtime.RecordGet(orig, "child"))
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_flag = (gopurs_runtime.RecordGet(orig, "flag").IntVal) != (0)
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	clone.P_number = gopurs_runtime.RecordGet(orig, "number").FloatVal()
	clone.P_values = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "values"))
	return clone
}

func UnboxRec_Main_3309132805(orig gopurs_runtime.Value) GRec_Main_3309132805 {
	_ = orig
	clone := struct {
		P_child struct {
			P_count int64
			P_label string
		}
		P_count   int64
		P_flag    bool
		P_label   string
		P_payload gopurs_runtime.Value
	}{}
	clone.P_child = UnboxRec_Main_3554445535(gopurs_runtime.RecordGet(orig, "child"))
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_flag = (gopurs_runtime.RecordGet(orig, "flag").IntVal) != (0)
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	clone.P_payload = gopurs_runtime.RecordGet(orig, "payload")
	return clone
}

func UnboxRec_Main_3409544659(orig gopurs_runtime.Value) GRec_Main_3409544659 {
	_ = orig
	clone := struct {
		P_count  int64
		P_flag   bool
		P_number float64
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 == Get___gopurs_record_keys_Main_1() || (recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "count" && recordProjection_data.RecordKeys3.K1 == "flag" && recordProjection_data.RecordKeys3.K2 == "number") {
			clone.P_count = recordProjection_data.V0.IntVal
			clone.P_flag = (recordProjection_data.V1.IntVal) != (0)
			clone.P_number = recordProjection_data.V2.FloatVal()
			return clone
		}
	}
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_flag = (gopurs_runtime.RecordGet(orig, "flag").IntVal) != (0)
	clone.P_number = gopurs_runtime.RecordGet(orig, "number").FloatVal()
	return clone
}

func UnboxRec_Main_3554445535(orig gopurs_runtime.Value) GRec_Main_3554445535 {
	_ = orig
	clone := struct {
		P_count int64
		P_label string
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_2() || (recordProjection_keys != nil && recordProjection_keys.K0 == "count" && recordProjection_keys.K1 == "label") {
			clone.P_count = recordProjection_value0.IntVal
			clone.P_label = recordProjection_value1.StrVal()
			return clone
		}
	}
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	return clone
}

func UnboxRec_Main_742945504(orig gopurs_runtime.Value) GRec_Main_742945504 {
	_ = orig
	clone := struct {
		P_child struct {
			P_count int64
			P_label string
		}
		P_count  int64
		P_label  string
		P_values []int64
	}{}
	clone.P_child = UnboxRec_Main_3554445535(gopurs_runtime.RecordGet(orig, "child"))
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	clone.P_values = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "values"))
	return clone
}

func BoxRec_Main_1092951475(orig GRec_Main_1092951475) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{BoxRec_Main_3554445535(orig.P_child), gopurs_runtime.Int(orig.P_count), gopurs_runtime.Bool(orig.P_flag), gopurs_runtime.Str(orig.P_label), gopurs_runtime.Float(orig.P_number), gopurs_runtime.IntArray(orig.P_values)})
}

func BoxRec_Main_3309132805(orig GRec_Main_3309132805) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape5(GopursRecordKeys_4d61696e_1, BoxRec_Main_3554445535(orig.P_child), gopurs_runtime.Int(orig.P_count), gopurs_runtime.Bool(orig.P_flag), gopurs_runtime.Str(orig.P_label), orig.P_payload)
}

func BoxRec_Main_3409544659(orig GRec_Main_3409544659) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_count), gopurs_runtime.Bool(orig.P_flag), gopurs_runtime.Float(orig.P_number))
}

func BoxRec_Main_3554445535(orig GRec_Main_3554445535) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_count), gopurs_runtime.Str(orig.P_label))
}

func BoxRec_Main_742945504(orig GRec_Main_742945504) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_4, BoxRec_Main_3554445535(orig.P_child), gopurs_runtime.Int(orig.P_count), gopurs_runtime.Str(orig.P_label), gopurs_runtime.IntArray(orig.P_values))
}

func Get_Main_nativeMap() gopurs_runtime.Value {
	return _Gopurs_Main_NativeMap
}

func Get_Main_nativeShape() gopurs_runtime.Value {
	return _Gopurs_Main_NativeShape
}

func Get_Main_opaqueValue() gopurs_runtime.Value {
	return _Gopurs_Main_OpaqueValue
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("count")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("child", "count", "flag", "label", "number", "values")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys5("child", "count", "flag", "label", "payload")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys3("count", "flag", "number")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys2("count", "label")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys4("child", "count", "label", "values")
