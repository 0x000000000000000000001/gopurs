package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_261802157 = struct {
	P_flag   bool
	P_number float64
}

type GRec_Main_3234768449 = struct {
	P_child  GRec_Main_3554445535
	P_values []int64
}

type GRec_Main_3554445535 = struct {
	P_count int64
	P_label string
}

//go:noinline
func Get_Main_inspectProduced__1003637247() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(inspect_unused_0_box gopurs_runtime.Value, produce_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_inspectProduced__1003637247(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3234768449) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_child struct {
					P_count int64
					P_label string
				}
				P_values []int64
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3234768449) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3234768449(fnArg0)).StrVal()
			}
		}(inspect_unused_0_box), produce_unused_1_box)
	})
}

//go:noinline
func Get_Main_inspectProduced__1784222911() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(inspect_unused_0_box gopurs_runtime.Value, produce_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_inspectProduced__1784222911(func(boxedFn gopurs_runtime.Value) func(GRec_Main_261802157) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_flag   bool
				P_number float64
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_261802157) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_261802157(fnArg0)).StrVal()
			}
		}(inspect_unused_0_box), produce_unused_1_box)
	})
}

//go:noinline
func Get_Main_inspectProduced__1824334758() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(inspect_unused_0_box gopurs_runtime.Value, produce_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_inspectProduced__1824334758(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(inspect_unused_0_box), produce_1_box)
	})
}

//go:noinline
func Get_Main_inspectProduced__2901793856() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(inspect_unused_0_box gopurs_runtime.Value, produce_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_inspectProduced__2901793856(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(inspect_unused_0_box), produce_1_box)
	})
}

//go:noinline
func Get_Main_inspectProduced__354691939() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(inspect_unused_0_box gopurs_runtime.Value, produce_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_inspectProduced__354691939(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3234768449) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_child struct {
					P_count int64
					P_label string
				}
				P_values []int64
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3234768449) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3234768449(fnArg0)).StrVal()
			}
		}(inspect_unused_0_box), produce_unused_1_box)
	})
}

//go:noinline
func Get_Main_inspectProduced__3949581232() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(inspect_unused_0_box gopurs_runtime.Value, produce_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_inspectProduced__3949581232(func(boxedFn gopurs_runtime.Value) func(GRec_Main_261802157) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_flag   bool
				P_number float64
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_261802157) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_261802157(fnArg0)).StrVal()
			}
		}(inspect_unused_0_box), produce_unused_1_box)
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, actual_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(label_0_box.StrVal(), expected_1_box.StrVal(), actual_2_box.StrVal())
	})
}

func Get_Main_checkEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(reverse_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkEntry((reverse_0_box.IntVal) != (0))
	})
}

//go:noinline
func Get_Main_checkPayload() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		payload_0_0 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
		retained_1_1 := gopurs_runtime.NewEffectRef(payload_0_0)
		_ = retained_1_1
		__inlEff_inspect_unused_0_3 := func(boxedFn gopurs_runtime.Value) func(GRec_Main_3234768449) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_child struct {
					P_count int64
					P_label string
				}
				P_values []int64
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3234768449) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3234768449(fnArg0)).StrVal()
			}
		}(Get_Main_compactKeys())
		_ = __inlEff_inspect_unused_0_3
		__inlEff_produce_unused_1_4 := Get_Main_compactPayload()
		_ = __inlEff_produce_unused_1_4
		value_2_5 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
		__callback_fn_6 := Get_Main_compactKeys()
		__callback_arg_7 := value_2_5
		actualKeys_2_2 := gopurs_runtime.Apply(__callback_fn_6, __callback_arg_7).StrVal()
		__inlEff_label_0_9 := "payload compact keys"
		_ = __inlEff_label_0_9
		__inlEff_expected_1_10 := "values|child"
		__inlEff_actual_2_11 := actualKeys_2_2
		message_3_12 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_10), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_11))
		result_4_13 := (__inlEff_actual_2_11) == (__inlEff_expected_1_10)
		_ = result_4_13
		__local_var_5_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_12))
		_ = __local_var_5_14
		var __t16 gopurs_runtime.Value
		if (result_4_13) != (true) {
			__t16 = __local_var_5_14
		} else {
			__t16 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_15 := __t16
		_unused21_7_18 := gopurs_runtime.Apply(__local_var_6_15, gopurs_runtime.Value{})
		_ = _unused21_7_18
		__ffi_effect_arg_20 := message_3_12
		__ffi_effect_arg_21 := result_4_13
		_unused4_7_17 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_20, __ffi_effect_arg_21)
		_ = _unused4_7_17
		__ffi_effect_arg_23 := gopurs_runtime.ConcatString3(__inlEff_label_0_9, ": ", __inlEff_actual_2_11)
		_unused15_3_8 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_23)
		_ = _unused15_3_8
		__inlEff_label_0_25 := "nested count access"
		_ = __inlEff_label_0_25
		__inlEff_expected_1_26 := "2"
		__inlEff_actual_2_27 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(payload_0_0, "child"), "count").IntVal)
		message_3_28 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_26), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_27))
		result_4_29 := (__inlEff_actual_2_27) == (__inlEff_expected_1_26)
		_ = result_4_29
		__local_var_5_30 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_28))
		_ = __local_var_5_30
		var __t32 gopurs_runtime.Value
		if (result_4_29) != (true) {
			__t32 = __local_var_5_30
		} else {
			__t32 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_31 := __t32
		_unused21_7_34 := gopurs_runtime.Apply(__local_var_6_31, gopurs_runtime.Value{})
		_ = _unused21_7_34
		__ffi_effect_arg_36 := message_3_28
		__ffi_effect_arg_37 := result_4_29
		_unused4_7_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_36, __ffi_effect_arg_37)
		_ = _unused4_7_33
		__ffi_effect_arg_39 := gopurs_runtime.ConcatString3(__inlEff_label_0_25, ": ", __inlEff_actual_2_27)
		_unused24_4_24 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_39)
		_ = _unused24_4_24
		__inlEff_label_0_41 := "nested label access"
		_ = __inlEff_label_0_41
		__inlEff_expected_1_42 := "nested"
		__inlEff_actual_2_43 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(payload_0_0, "child"), "label").StrVal()
		message_3_44 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_42), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_43))
		result_4_45 := (__inlEff_actual_2_43) == (__inlEff_expected_1_42)
		_ = result_4_45
		__local_var_5_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_44))
		_ = __local_var_5_46
		var __t48 gopurs_runtime.Value
		if (result_4_45) != (true) {
			__t48 = __local_var_5_46
		} else {
			__t48 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_47 := __t48
		_unused21_7_50 := gopurs_runtime.Apply(__local_var_6_47, gopurs_runtime.Value{})
		_ = _unused21_7_50
		__ffi_effect_arg_52 := message_3_44
		__ffi_effect_arg_53 := result_4_45
		_unused4_7_49 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_52, __ffi_effect_arg_53)
		_ = _unused4_7_49
		__ffi_effect_arg_55 := gopurs_runtime.ConcatString3(__inlEff_label_0_41, ": ", __inlEff_actual_2_43)
		_unused32_5_40 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_55)
		_ = _unused32_5_40
		__inlEff_label_0_57 := "array access"
		_ = __inlEff_label_0_57
		__inlEff_expected_1_58 := "[-3,0,7]"
		__inlEff_actual_2_59 := gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.RecordGet(payload_0_0, "values")).StrVal()
		message_3_60 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_58), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_59))
		result_4_61 := (__inlEff_actual_2_59) == (__inlEff_expected_1_58)
		_ = result_4_61
		__local_var_5_62 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_60))
		_ = __local_var_5_62
		var __t64 gopurs_runtime.Value
		if (result_4_61) != (true) {
			__t64 = __local_var_5_62
		} else {
			__t64 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_63 := __t64
		_unused21_7_66 := gopurs_runtime.Apply(__local_var_6_63, gopurs_runtime.Value{})
		_ = _unused21_7_66
		__ffi_effect_arg_68 := message_3_60
		__ffi_effect_arg_69 := result_4_61
		_unused4_7_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_68, __ffi_effect_arg_69)
		_ = _unused4_7_65
		__ffi_effect_arg_71 := gopurs_runtime.ConcatString3(__inlEff_label_0_57, ": ", __inlEff_actual_2_59)
		_unused39_6_56 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_71)
		_ = _unused39_6_56
		__callback_fn_73 := Get_Main_describePayloadMap()
		__callback_arg_74 := payload_0_0
		__inlEff_label_0_75 := "payload FFI map"
		_ = __inlEff_label_0_75
		__inlEff_expected_1_76 := "2:nested:[-3 0 7]"
		__inlEff_actual_2_77 := gopurs_runtime.Apply(__callback_fn_73, __callback_arg_74).StrVal()
		message_3_78 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_76), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_77))
		result_4_79 := (__inlEff_actual_2_77) == (__inlEff_expected_1_76)
		_ = result_4_79
		__local_var_5_80 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_78))
		_ = __local_var_5_80
		var __t82 gopurs_runtime.Value
		if (result_4_79) != (true) {
			__t82 = __local_var_5_80
		} else {
			__t82 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_81 := __t82
		_unused21_7_84 := gopurs_runtime.Apply(__local_var_6_81, gopurs_runtime.Value{})
		_ = _unused21_7_84
		__ffi_effect_arg_86 := message_3_78
		__ffi_effect_arg_87 := result_4_79
		_unused4_7_83 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_86, __ffi_effect_arg_87)
		_ = _unused4_7_83
		__ffi_effect_arg_89 := gopurs_runtime.ConcatString3(__inlEff_label_0_75, ": ", __inlEff_actual_2_77)
		_unused43_7_72 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_89)
		_ = _unused43_7_72
		__inlEff_inspect_unused_0_91 := func(boxedFn gopurs_runtime.Value) func(GRec_Main_3234768449) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_child struct {
					P_count int64
					P_label string
				}
				P_values []int64
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3234768449) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3234768449(fnArg0)).StrVal()
			}
		}(Get_Main_describePayloadMap())
		_ = __inlEff_inspect_unused_0_91
		__inlEff_produce_unused_1_92 := Get_Main_compactPayload()
		_ = __inlEff_produce_unused_1_92
		value_2_93 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
		__callback_fn_94 := Get_Main_describePayloadMap()
		__callback_arg_95 := value_2_93
		directMap_8_90 := gopurs_runtime.Apply(__callback_fn_94, __callback_arg_95).StrVal()
		__inlEff_label_0_97 := "compact payload FFI map"
		_ = __inlEff_label_0_97
		__inlEff_expected_1_98 := "2:nested:[-3 0 7]"
		__inlEff_actual_2_99 := directMap_8_90
		message_3_100 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_98), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_99))
		result_4_101 := (__inlEff_actual_2_99) == (__inlEff_expected_1_98)
		_ = result_4_101
		__local_var_5_102 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_100))
		_ = __local_var_5_102
		var __t104 gopurs_runtime.Value
		if (result_4_101) != (true) {
			__t104 = __local_var_5_102
		} else {
			__t104 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_103 := __t104
		_unused21_7_106 := gopurs_runtime.Apply(__local_var_6_103, gopurs_runtime.Value{})
		_ = _unused21_7_106
		__ffi_effect_arg_108 := message_3_100
		__ffi_effect_arg_109 := result_4_101
		_unused4_7_105 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_108, __ffi_effect_arg_109)
		_ = _unused4_7_105
		__ffi_effect_arg_111 := gopurs_runtime.ConcatString3(__inlEff_label_0_97, ": ", __inlEff_actual_2_99)
		_unused51_9_96 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_111)
		_ = _unused51_9_96
		__callback_fn_113 := Get_Main_describePayloadMap()
		__callback_arg_114 := gopurs_runtime.RecordUpdate1(payload_0_0, "values", gopurs_runtime.IntArray([]int64{}))
		__inlEff_label_0_115 := "empty array update"
		_ = __inlEff_label_0_115
		__inlEff_expected_1_116 := "2:nested:[]"
		__inlEff_actual_2_117 := gopurs_runtime.Apply(__callback_fn_113, __callback_arg_114).StrVal()
		message_3_118 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_116), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_117))
		result_4_119 := (__inlEff_actual_2_117) == (__inlEff_expected_1_116)
		_ = result_4_119
		__local_var_5_120 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_118))
		_ = __local_var_5_120
		var __t122 gopurs_runtime.Value
		if (result_4_119) != (true) {
			__t122 = __local_var_5_120
		} else {
			__t122 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_121 := __t122
		_unused21_7_124 := gopurs_runtime.Apply(__local_var_6_121, gopurs_runtime.Value{})
		_ = _unused21_7_124
		__ffi_effect_arg_126 := message_3_118
		__ffi_effect_arg_127 := result_4_119
		_unused4_7_123 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_126, __ffi_effect_arg_127)
		_ = _unused4_7_123
		__ffi_effect_arg_129 := gopurs_runtime.ConcatString3(__inlEff_label_0_115, ": ", __inlEff_actual_2_117)
		_unused69_10_112 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_129)
		_ = _unused69_10_112
		__callback_fn_131 := Get_Main_describePayloadMap()
		__callback_arg_132 := gopurs_runtime.RecordUpdate1(payload_0_0, "child", BoxRec_Main_3554445535(GRec_Main_3554445535{int64(9), "replacement"}))
		__inlEff_label_0_133 := "child update"
		_ = __inlEff_label_0_133
		__inlEff_expected_1_134 := "9:replacement:[-3 0 7]"
		__inlEff_actual_2_135 := gopurs_runtime.Apply(__callback_fn_131, __callback_arg_132).StrVal()
		message_3_136 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_134), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_135))
		result_4_137 := (__inlEff_actual_2_135) == (__inlEff_expected_1_134)
		_ = result_4_137
		__local_var_5_138 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_136))
		_ = __local_var_5_138
		var __t140 gopurs_runtime.Value
		if (result_4_137) != (true) {
			__t140 = __local_var_5_138
		} else {
			__t140 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_139 := __t140
		_unused21_7_142 := gopurs_runtime.Apply(__local_var_6_139, gopurs_runtime.Value{})
		_ = _unused21_7_142
		__ffi_effect_arg_144 := message_3_136
		__ffi_effect_arg_145 := result_4_137
		_unused4_7_141 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_144, __ffi_effect_arg_145)
		_ = _unused4_7_141
		__ffi_effect_arg_147 := gopurs_runtime.ConcatString3(__inlEff_label_0_133, ": ", __inlEff_actual_2_135)
		_unused73_11_130 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_147)
		_ = _unused73_11_130
		__callback_fn_149 := Get_Main_describePayloadMap()
		__callback_arg_150 := gopurs_runtime.RecordUpdate1(payload_0_0, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(payload_0_0, "child"), "label", gopurs_runtime.StrWithCodeUnits("updated", 7)))
		__inlEff_label_0_151 := "nested field update"
		_ = __inlEff_label_0_151
		__inlEff_expected_1_152 := "2:updated:[-3 0 7]"
		__inlEff_actual_2_153 := gopurs_runtime.Apply(__callback_fn_149, __callback_arg_150).StrVal()
		message_3_154 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_152), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_153))
		result_4_155 := (__inlEff_actual_2_153) == (__inlEff_expected_1_152)
		_ = result_4_155
		__local_var_5_156 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_154))
		_ = __local_var_5_156
		var __t158 gopurs_runtime.Value
		if (result_4_155) != (true) {
			__t158 = __local_var_5_156
		} else {
			__t158 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_157 := __t158
		_unused21_7_160 := gopurs_runtime.Apply(__local_var_6_157, gopurs_runtime.Value{})
		_ = _unused21_7_160
		__ffi_effect_arg_162 := message_3_154
		__ffi_effect_arg_163 := result_4_155
		_unused4_7_159 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_162, __ffi_effect_arg_163)
		_ = _unused4_7_159
		__ffi_effect_arg_165 := gopurs_runtime.ConcatString3(__inlEff_label_0_151, ": ", __inlEff_actual_2_153)
		_unused77_12_148 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_165)
		_ = _unused77_12_148
		__callback_fn_167 := Get_Main_describePayloadMap()
		__callback_arg_168 := payload_0_0
		__inlEff_label_0_169 := "payload after updates"
		_ = __inlEff_label_0_169
		__inlEff_expected_1_170 := "2:nested:[-3 0 7]"
		__inlEff_actual_2_171 := gopurs_runtime.Apply(__callback_fn_167, __callback_arg_168).StrVal()
		message_3_172 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_170), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_171))
		result_4_173 := (__inlEff_actual_2_171) == (__inlEff_expected_1_170)
		_ = result_4_173
		__local_var_5_174 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_172))
		_ = __local_var_5_174
		var __t176 gopurs_runtime.Value
		if (result_4_173) != (true) {
			__t176 = __local_var_5_174
		} else {
			__t176 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_175 := __t176
		_unused21_7_178 := gopurs_runtime.Apply(__local_var_6_175, gopurs_runtime.Value{})
		_ = _unused21_7_178
		__ffi_effect_arg_180 := message_3_172
		__ffi_effect_arg_181 := result_4_173
		_unused4_7_177 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_180, __ffi_effect_arg_181)
		_ = _unused4_7_177
		__ffi_effect_arg_183 := gopurs_runtime.ConcatString3(__inlEff_label_0_169, ": ", __inlEff_actual_2_171)
		_unused81_13_166 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_183)
		_ = _unused81_13_166
		refRd_st_185 := gopurs_runtime.AsEffectRef(retained_1_1)
		refRd_st_185.Mu.Lock()
		refRd_val_185 := refRd_st_185.Val
		refRd_st_185.Mu.Unlock()
		originalAgain_14_184 := refRd_val_185
		__callback_fn_186 := Get_Main_describePayloadMap()
		__callback_arg_187 := originalAgain_14_184
		__inlEff_label_0_188 := "retained payload"
		_ = __inlEff_label_0_188
		__inlEff_expected_1_189 := "2:nested:[-3 0 7]"
		__inlEff_actual_2_190 := gopurs_runtime.Apply(__callback_fn_186, __callback_arg_187).StrVal()
		message_3_191 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_189), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_190))
		result_4_192 := (__inlEff_actual_2_190) == (__inlEff_expected_1_189)
		_ = result_4_192
		__local_var_5_193 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_191))
		_ = __local_var_5_193
		var __t195 gopurs_runtime.Value
		if (result_4_192) != (true) {
			__t195 = __local_var_5_193
		} else {
			__t195 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_194 := __t195
		_unused21_7_197 := gopurs_runtime.Apply(__local_var_6_194, gopurs_runtime.Value{})
		_ = _unused21_7_197
		__ffi_effect_arg_199 := message_3_191
		__ffi_effect_arg_200 := result_4_192
		_unused4_7_196 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_199, __ffi_effect_arg_200)
		_ = _unused4_7_196
		__ffi_effect_arg_202 := gopurs_runtime.ConcatString3(__inlEff_label_0_188, ": ", __inlEff_actual_2_190)
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_202)
	})
}

//go:noinline
func Get_Main_checkScalars() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		scalars_0_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		_ = scalars_0_0
		__inlEff_inspect_unused_0_2 := func(boxedFn gopurs_runtime.Value) func(GRec_Main_261802157) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_flag   bool
				P_number float64
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_261802157) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_261802157(fnArg0)).StrVal()
			}
		}(Get_Main_compactKeys())
		_ = __inlEff_inspect_unused_0_2
		__inlEff_produce_unused_1_3 := Get_Main_compactScalars()
		_ = __inlEff_produce_unused_1_3
		value_2_4 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		__callback_fn_5 := Get_Main_compactKeys()
		__callback_arg_6 := value_2_4
		actualKeys_1_1 := gopurs_runtime.Apply(__callback_fn_5, __callback_arg_6).StrVal()
		__inlEff_label_0_8 := "scalar compact keys"
		_ = __inlEff_label_0_8
		__inlEff_expected_1_9 := "number|flag"
		__inlEff_actual_2_10 := actualKeys_1_1
		message_3_11 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_9), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_10))
		result_4_12 := (__inlEff_actual_2_10) == (__inlEff_expected_1_9)
		_ = result_4_12
		__local_var_5_13 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_11))
		_ = __local_var_5_13
		var __t15 gopurs_runtime.Value
		if (result_4_12) != (true) {
			__t15 = __local_var_5_13
		} else {
			__t15 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_14 := __t15
		_unused21_7_17 := gopurs_runtime.Apply(__local_var_6_14, gopurs_runtime.Value{})
		_ = _unused21_7_17
		__ffi_effect_arg_19 := message_3_11
		__ffi_effect_arg_20 := result_4_12
		_unused4_7_16 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		_ = _unused4_7_16
		__ffi_effect_arg_22 := gopurs_runtime.ConcatString3(__inlEff_label_0_8, ": ", __inlEff_actual_2_10)
		_unused11_2_7 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_22)
		_ = _unused11_2_7
		var __t24 string
		{
			if (gopurs_runtime.RecordGet(scalars_0_0, "flag").IntVal) != (0) {
				__t24 = "true"
				goto end_branch_24
			}
		}
		{
			__t24 = "false"
		}
	end_branch_24:
		__inlEff_label_0_25 := "boolean access"
		_ = __inlEff_label_0_25
		__inlEff_expected_1_26 := "true"
		__inlEff_actual_2_27 := __t24
		message_3_28 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_26), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_27))
		result_4_29 := (__inlEff_actual_2_27) == (__inlEff_expected_1_26)
		_ = result_4_29
		__local_var_5_30 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_28))
		_ = __local_var_5_30
		var __t32 gopurs_runtime.Value
		if (result_4_29) != (true) {
			__t32 = __local_var_5_30
		} else {
			__t32 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_31 := __t32
		_unused21_7_34 := gopurs_runtime.Apply(__local_var_6_31, gopurs_runtime.Value{})
		_ = _unused21_7_34
		__ffi_effect_arg_36 := message_3_28
		__ffi_effect_arg_37 := result_4_29
		_unused4_7_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_36, __ffi_effect_arg_37)
		_ = _unused4_7_33
		__ffi_effect_arg_39 := gopurs_runtime.ConcatString3(__inlEff_label_0_25, ": ", __inlEff_actual_2_27)
		_unused18_3_23 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_39)
		_ = _unused18_3_23
		__inlEff_label_0_41 := "number access"
		_ = __inlEff_label_0_41
		__inlEff_expected_1_42 := "-1.25"
		__inlEff_actual_2_43 := Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(scalars_0_0, "number").FloatVal())
		message_3_44 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_42), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_43))
		result_4_45 := (__inlEff_actual_2_43) == (__inlEff_expected_1_42)
		_ = result_4_45
		__local_var_5_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_44))
		_ = __local_var_5_46
		var __t48 gopurs_runtime.Value
		if (result_4_45) != (true) {
			__t48 = __local_var_5_46
		} else {
			__t48 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_47 := __t48
		_unused21_7_50 := gopurs_runtime.Apply(__local_var_6_47, gopurs_runtime.Value{})
		_ = _unused21_7_50
		__ffi_effect_arg_52 := message_3_44
		__ffi_effect_arg_53 := result_4_45
		_unused4_7_49 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_52, __ffi_effect_arg_53)
		_ = _unused4_7_49
		__ffi_effect_arg_55 := gopurs_runtime.ConcatString3(__inlEff_label_0_41, ": ", __inlEff_actual_2_43)
		_unused25_4_40 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_55)
		_ = _unused25_4_40
		__callback_fn_57 := Get_Main_describeScalarsMap()
		__callback_arg_58 := scalars_0_0
		__inlEff_label_0_59 := "scalar FFI map"
		_ = __inlEff_label_0_59
		__inlEff_expected_1_60 := "true:-1.25"
		__inlEff_actual_2_61 := gopurs_runtime.Apply(__callback_fn_57, __callback_arg_58).StrVal()
		message_3_62 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_60), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_61))
		result_4_63 := (__inlEff_actual_2_61) == (__inlEff_expected_1_60)
		_ = result_4_63
		__local_var_5_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_62))
		_ = __local_var_5_64
		var __t66 gopurs_runtime.Value
		if (result_4_63) != (true) {
			__t66 = __local_var_5_64
		} else {
			__t66 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_65 := __t66
		_unused21_7_68 := gopurs_runtime.Apply(__local_var_6_65, gopurs_runtime.Value{})
		_ = _unused21_7_68
		__ffi_effect_arg_70 := message_3_62
		__ffi_effect_arg_71 := result_4_63
		_unused4_7_67 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_70, __ffi_effect_arg_71)
		_ = _unused4_7_67
		__ffi_effect_arg_73 := gopurs_runtime.ConcatString3(__inlEff_label_0_59, ": ", __inlEff_actual_2_61)
		_unused29_5_56 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_73)
		_ = _unused29_5_56
		__inlEff_inspect_unused_0_75 := func(boxedFn gopurs_runtime.Value) func(GRec_Main_261802157) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_flag   bool
				P_number float64
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_261802157) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_261802157(fnArg0)).StrVal()
			}
		}(Get_Main_describeScalarsMap())
		_ = __inlEff_inspect_unused_0_75
		__inlEff_produce_unused_1_76 := Get_Main_compactScalars()
		_ = __inlEff_produce_unused_1_76
		value_2_77 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		__callback_fn_78 := Get_Main_describeScalarsMap()
		__callback_arg_79 := value_2_77
		directMap_6_74 := gopurs_runtime.Apply(__callback_fn_78, __callback_arg_79).StrVal()
		__inlEff_label_0_81 := "compact scalar FFI map"
		_ = __inlEff_label_0_81
		__inlEff_expected_1_82 := "true:-1.25"
		__inlEff_actual_2_83 := directMap_6_74
		message_3_84 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_82), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_83))
		result_4_85 := (__inlEff_actual_2_83) == (__inlEff_expected_1_82)
		_ = result_4_85
		__local_var_5_86 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_84))
		_ = __local_var_5_86
		var __t88 gopurs_runtime.Value
		if (result_4_85) != (true) {
			__t88 = __local_var_5_86
		} else {
			__t88 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_87 := __t88
		_unused21_7_90 := gopurs_runtime.Apply(__local_var_6_87, gopurs_runtime.Value{})
		_ = _unused21_7_90
		__ffi_effect_arg_92 := message_3_84
		__ffi_effect_arg_93 := result_4_85
		_unused4_7_89 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_92, __ffi_effect_arg_93)
		_ = _unused4_7_89
		__ffi_effect_arg_95 := gopurs_runtime.ConcatString3(__inlEff_label_0_81, ": ", __inlEff_actual_2_83)
		_unused37_7_80 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_95)
		_ = _unused37_7_80
		__callback_fn_97 := Get_Main_describeScalarsMap()
		__callback_arg_98 := gopurs_runtime.RecordUpdate2(scalars_0_0, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))
		__inlEff_label_0_99 := "scalar updates"
		_ = __inlEff_label_0_99
		__inlEff_expected_1_100 := "false:2.5"
		__inlEff_actual_2_101 := gopurs_runtime.Apply(__callback_fn_97, __callback_arg_98).StrVal()
		message_3_102 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_100), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_101))
		result_4_103 := (__inlEff_actual_2_101) == (__inlEff_expected_1_100)
		_ = result_4_103
		__local_var_5_104 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_102))
		_ = __local_var_5_104
		var __t106 gopurs_runtime.Value
		if (result_4_103) != (true) {
			__t106 = __local_var_5_104
		} else {
			__t106 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_105 := __t106
		_unused21_7_108 := gopurs_runtime.Apply(__local_var_6_105, gopurs_runtime.Value{})
		_ = _unused21_7_108
		__ffi_effect_arg_110 := message_3_102
		__ffi_effect_arg_111 := result_4_103
		_unused4_7_107 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_110, __ffi_effect_arg_111)
		_ = _unused4_7_107
		__ffi_effect_arg_113 := gopurs_runtime.ConcatString3(__inlEff_label_0_99, ": ", __inlEff_actual_2_101)
		_unused45_8_96 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_113)
		_ = _unused45_8_96
		__callback_fn_114 := Get_Main_describeScalarsMap()
		__callback_arg_115 := scalars_0_0
		__inlEff_label_0_116 := "retained scalars"
		_ = __inlEff_label_0_116
		__inlEff_expected_1_117 := "true:-1.25"
		__inlEff_actual_2_118 := gopurs_runtime.Apply(__callback_fn_114, __callback_arg_115).StrVal()
		message_3_119 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_117), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_118))
		result_4_120 := (__inlEff_actual_2_118) == (__inlEff_expected_1_117)
		_ = result_4_120
		__local_var_5_121 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_119))
		_ = __local_var_5_121
		var __t123 gopurs_runtime.Value
		if (result_4_120) != (true) {
			__t123 = __local_var_5_121
		} else {
			__t123 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_122 := __t123
		_unused21_7_125 := gopurs_runtime.Apply(__local_var_6_122, gopurs_runtime.Value{})
		_ = _unused21_7_125
		__ffi_effect_arg_127 := message_3_119
		__ffi_effect_arg_128 := result_4_120
		_unused4_7_124 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_127, __ffi_effect_arg_128)
		_ = _unused4_7_124
		__ffi_effect_arg_130 := gopurs_runtime.ConcatString3(__inlEff_label_0_116, ": ", __inlEff_actual_2_118)
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_130)
	})
}

func Get_Main_makeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, label_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_3554445535(Call_Main_makeEntry(count_0_box.IntVal, label_1_box.StrVal()))
	})
}

func Get_Main_produceEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_produceEntry)
}

//go:noinline
func Get_Main_checkEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		trace_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		__native_fn_8 := func(entry_2 GRec_Main_3554445535) gopurs_runtime.Value {
			refMod_ref_2 := trace_1_0
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_st_2 := gopurs_runtime.AsEffectRef(refMod_ref_2)
				refMod_st_2.Mu.Lock()
				refMod_cur_2 := refMod_st_2.Val
				concatArr_arg_3 := refMod_cur_2
				__callback_fn_4 := Get_Main_describeEntryMap()
				_ = __callback_fn_4
				__callback_arg_5 := entry_2
				_ = __callback_arg_5
				concatArr_arg_6 := []string{gopurs_runtime.ConcatString("consume:", func(__native_callback func(struct {
					P_count int64
					P_label string
				}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_5)
					}
					return gopurs_runtime.Apply(__callback_fn_4, BoxRec_Main_3554445535(__callback_arg_5))
				}(gopurs_runtime.FunctionData[func(struct {
					P_count int64
					P_label string
				}) gopurs_runtime.Value](__callback_fn_4)).StrVal())}
				refMod_st_2.Val = gopurs_runtime.StringArray(func() []string {
					concatNat_l_7 := gopurs_runtime.BorrowStringArray(concatArr_arg_3)
					concatNat_r_7 := concatArr_arg_6
					if len(concatNat_l_7) == 0 {
						return concatNat_r_7
					}
					if len(concatNat_r_7) == 0 {
						return concatNat_l_7
					}
					concatNat_out_7 := make([]string, len(concatNat_l_7)+len(concatNat_r_7))
					copy(concatNat_out_7, concatNat_l_7)
					copy(concatNat_out_7[len(concatNat_l_7):], concatNat_r_7)
					return concatNat_out_7
				}())
				refMod_val_2 := gopurs_runtime.Value{}
				refMod_st_2.Mu.Unlock()
				return refMod_val_2
			})
		}
		consumerRef_2_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(entry_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return __native_fn_8(UnboxRec_Main_3554445535(entry_2))
		}), __native_fn_8))
		refRd_st_10 := gopurs_runtime.AsEffectRef(consumerRef_2_1)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		consume_3_9 := refRd_val_10
		refMod_ref_12 := trace_1_0
		refMod_st_12 := gopurs_runtime.AsEffectRef(refMod_ref_12)
		refMod_st_12.Mu.Lock()
		refMod_cur_12 := refMod_st_12.Val
		concatArr_arg_13 := refMod_cur_12
		concatArr_arg_14 := []string{"before"}
		refMod_st_12.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_15 := gopurs_runtime.BorrowStringArray(concatArr_arg_13)
			concatNat_r_15 := concatArr_arg_14
			if len(concatNat_l_15) == 0 {
				return concatNat_r_15
			}
			if len(concatNat_r_15) == 0 {
				return concatNat_l_15
			}
			concatNat_out_15 := make([]string, len(concatNat_l_15)+len(concatNat_r_15))
			copy(concatNat_out_15, concatNat_l_15)
			copy(concatNat_out_15[len(concatNat_l_15):], concatNat_r_15)
			return concatNat_out_15
		}())
		refMod_val_12 := gopurs_runtime.Value{}
		_ = refMod_val_12
		refMod_st_12.Mu.Unlock()
		entry_5_16 := Exec_Main_produceEntry(trace_1_0)
		__callback_fn_18 := consume_3_9
		__callback_arg_19 := entry_5_16
		_unused31_6_17 := gopurs_runtime.Apply(func(__native_callback func(GRec_Main_3554445535) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_19)
			}
			return gopurs_runtime.Apply(__callback_fn_18, BoxRec_Main_3554445535(__callback_arg_19))
		}(gopurs_runtime.FunctionData[func(GRec_Main_3554445535) gopurs_runtime.Value](__callback_fn_18)), gopurs_runtime.Value{})
		_ = _unused31_6_17
		refMod_ref_21 := trace_1_0
		refMod_st_21 := gopurs_runtime.AsEffectRef(refMod_ref_21)
		refMod_st_21.Mu.Lock()
		refMod_cur_21 := refMod_st_21.Val
		concatArr_arg_22 := refMod_cur_21
		concatArr_arg_23 := []string{"after"}
		refMod_st_21.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_24 := gopurs_runtime.BorrowStringArray(concatArr_arg_22)
			concatNat_r_24 := concatArr_arg_23
			if len(concatNat_l_24) == 0 {
				return concatNat_r_24
			}
			if len(concatNat_r_24) == 0 {
				return concatNat_l_24
			}
			concatNat_out_24 := make([]string, len(concatNat_l_24)+len(concatNat_r_24))
			copy(concatNat_out_24, concatNat_l_24)
			copy(concatNat_out_24[len(concatNat_l_24):], concatNat_r_24)
			return concatNat_out_24
		}())
		refMod_val_21 := gopurs_runtime.Value{}
		_ = refMod_val_21
		refMod_st_21.Mu.Unlock()
		refRd_st_26 := gopurs_runtime.AsEffectRef(trace_1_0)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		actual_8_25 := refRd_val_26
		message_9_27 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{"before", "produce", "consume:9:created", "after"})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_8_25).StrVal())
		arrayEq_arg_29 := actual_8_25
		_ = arrayEq_arg_29
		arrayEq_arg_30 := []string{"before", "produce", "consume:9:created", "after"}
		_ = arrayEq_arg_30
		result_10_28 := func() bool {
			arrayEq_leftValue := arrayEq_arg_29
			arrayEq_rightValue := arrayEq_arg_30
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_10_28
		__local_var_11_31 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_27))
		_ = __local_var_11_31
		var __t34 gopurs_runtime.Value
		if (result_10_28) != (true) {
			__t34 = gopurs_runtime.Apply(__local_var_11_31, gopurs_runtime.Value{})
		} else {
			__t34 = Get_Data_Unit_unit()
		}
		_unused21_12_33 := __t34
		_ = _unused21_12_33
		__ffi_effect_arg_36 := message_9_27
		__ffi_effect_arg_37 := result_10_28
		_unused48_12_32 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_36, __ffi_effect_arg_37)
		_ = _unused48_12_32
		__ffi_effect_arg_39 := gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_8_25).StrVal())
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_39)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused3_1_0 := Exec_Main_checkEntry(false)
		_ = _unused3_1_0
		_unused7_2_1 := Exec_Main_checkEntry(true)
		_ = _unused7_2_1
		_unused11_3_2 := gopurs_runtime.Apply(Get_Main_checkPayload(), gopurs_runtime.Value{})
		_ = _unused11_3_2
		_unused15_4_3 := gopurs_runtime.Apply(Get_Main_checkScalars(), gopurs_runtime.Value{})
		_ = _unused15_4_3
		_unused19_5_4 := gopurs_runtime.Apply(Get_Main_checkEffects(), gopurs_runtime.Value{})
		_ = _unused19_5_4
		__ffi_effect_arg_6 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_6)
	})
}

func Exec_Main_inspectProduced__1003637247(inspect_unused_0 func(GRec_Main_3234768449) string, produce_unused_1 gopurs_runtime.Value) string {
	value_2_0 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
	__callback_fn_1 := Get_Main_describePayloadMap()
	__callback_arg_2 := value_2_0
	return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2).StrVal()
}

func Call_Main_inspectProduced__1003637247(inspect_unused_0 func(GRec_Main_3234768449) string, produce_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Exec_Main_inspectProduced__1003637247(inspect_unused_0, produce_unused_1))
	})
}

func Exec_Main_inspectProduced__1784222911(inspect_unused_0 func(GRec_Main_261802157) string, produce_unused_1 gopurs_runtime.Value) string {
	value_2_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
	__callback_fn_1 := Get_Main_describeScalarsMap()
	__callback_arg_2 := value_2_0
	return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2).StrVal()
}

func Call_Main_inspectProduced__1784222911(inspect_unused_0 func(GRec_Main_261802157) string, produce_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Exec_Main_inspectProduced__1784222911(inspect_unused_0, produce_unused_1))
	})
}

func Exec_Main_inspectProduced__1824334758(inspect_unused_0 func(GRec_Main_3554445535) string, produce_1 gopurs_runtime.Value) string {
	value_2_0 := gopurs_runtime.Apply(produce_1, gopurs_runtime.Value{})
	__callback_fn_1 := Get_Main_describeEntryMap()
	__callback_arg_2 := value_2_0
	return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2).StrVal()
}

func Call_Main_inspectProduced__1824334758(inspect_unused_0 func(GRec_Main_3554445535) string, produce_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Exec_Main_inspectProduced__1824334758(inspect_unused_0, produce_1))
	})
}

func Exec_Main_inspectProduced__2901793856(inspect_unused_0 func(GRec_Main_3554445535) string, produce_1 gopurs_runtime.Value) string {
	value_2_0 := gopurs_runtime.Apply(produce_1, gopurs_runtime.Value{})
	__callback_fn_1 := Get_Main_compactKeys()
	__callback_arg_2 := value_2_0
	return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2).StrVal()
}

func Call_Main_inspectProduced__2901793856(inspect_unused_0 func(GRec_Main_3554445535) string, produce_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Exec_Main_inspectProduced__2901793856(inspect_unused_0, produce_1))
	})
}

func Exec_Main_inspectProduced__354691939(inspect_unused_0 func(GRec_Main_3234768449) string, produce_unused_1 gopurs_runtime.Value) string {
	value_2_0 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
	__callback_fn_1 := Get_Main_compactKeys()
	__callback_arg_2 := value_2_0
	return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2).StrVal()
}

func Call_Main_inspectProduced__354691939(inspect_unused_0 func(GRec_Main_3234768449) string, produce_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Exec_Main_inspectProduced__354691939(inspect_unused_0, produce_unused_1))
	})
}

func Exec_Main_inspectProduced__3949581232(inspect_unused_0 func(GRec_Main_261802157) string, produce_unused_1 gopurs_runtime.Value) string {
	value_2_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
	__callback_fn_1 := Get_Main_compactKeys()
	__callback_arg_2 := value_2_0
	return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2).StrVal()
}

func Call_Main_inspectProduced__3949581232(inspect_unused_0 func(GRec_Main_261802157) string, produce_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Exec_Main_inspectProduced__3949581232(inspect_unused_0, produce_unused_1))
	})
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

func Exec_Main_checkEntry(reverse_0 bool) gopurs_runtime.Value {
	entry_2_1 := gopurs_runtime.Apply2(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0), gopurs_runtime.Value{})
	retained_3_2 := gopurs_runtime.NewEffectRef(entry_2_1)
	_ = retained_3_2
	var __t4 string
	{
		if reverse_0 {
			__t4 = "reversed "
			goto end_branch_4
		}
	}
	{
		__t4 = "ordered "
	}
end_branch_4:
	prefix_4_3 := __t4
	_ = prefix_4_3
	__inlEff_inspect_unused_0_6 := func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
		if _native, _ok := gopurs_runtime.FunctionData[func(struct {
			P_count int64
			P_label string
		}) string](boxedFn); _ok {
			return _native
		}
		return func(fnArg0 GRec_Main_3554445535) string {
			return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
		}
	}(Get_Main_compactKeys())
	_ = __inlEff_inspect_unused_0_6
	value_2_8 := gopurs_runtime.Apply2(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0), gopurs_runtime.Value{})
	__callback_fn_9 := Get_Main_compactKeys()
	__callback_arg_10 := value_2_8
	actualKeys_5_5 := gopurs_runtime.Apply(__callback_fn_9, __callback_arg_10).StrVal()
	_ = actualKeys_5_5
	var __t12 string
	{
		if reverse_0 {
			__t12 = "label|count"
			goto end_branch_12
		}
	}
	{
		__t12 = "count|label"
	}
end_branch_12:
	__inlEff_label_0_13 := gopurs_runtime.ConcatString(prefix_4_3, "compact keys")
	_ = __inlEff_label_0_13
	__inlEff_expected_1_14 := __t12
	__inlEff_actual_2_15 := actualKeys_5_5
	message_3_16 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_14), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_15))
	result_4_17 := (__inlEff_actual_2_15) == (__inlEff_expected_1_14)
	_ = result_4_17
	__local_var_5_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_16))
	_ = __local_var_5_18
	var __t20 gopurs_runtime.Value
	if (result_4_17) != (true) {
		__t20 = __local_var_5_18
	} else {
		__t20 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_19 := __t20
	_unused21_7_22 := gopurs_runtime.Apply(__local_var_6_19, gopurs_runtime.Value{})
	_ = _unused21_7_22
	__ffi_effect_arg_24 := message_3_16
	__ffi_effect_arg_25 := result_4_17
	_unused4_7_21 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_24, __ffi_effect_arg_25)
	_ = _unused4_7_21
	__ffi_effect_arg_27 := gopurs_runtime.ConcatString3(__inlEff_label_0_13, ": ", __inlEff_actual_2_15)
	_unused18_6_11 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_27)
	_ = _unused18_6_11
	__inlEff_label_0_29 := gopurs_runtime.ConcatString(prefix_4_3, "count access")
	_ = __inlEff_label_0_29
	__inlEff_expected_1_30 := "5"
	__inlEff_actual_2_31 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(entry_2_1, "count").IntVal)
	message_3_32 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_30), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_31))
	result_4_33 := (__inlEff_actual_2_31) == (__inlEff_expected_1_30)
	_ = result_4_33
	__local_var_5_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_32))
	_ = __local_var_5_34
	var __t36 gopurs_runtime.Value
	if (result_4_33) != (true) {
		__t36 = __local_var_5_34
	} else {
		__t36 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_35 := __t36
	_unused21_7_38 := gopurs_runtime.Apply(__local_var_6_35, gopurs_runtime.Value{})
	_ = _unused21_7_38
	__ffi_effect_arg_40 := message_3_32
	__ffi_effect_arg_41 := result_4_33
	_unused4_7_37 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_40, __ffi_effect_arg_41)
	_ = _unused4_7_37
	__ffi_effect_arg_43 := gopurs_runtime.ConcatString3(__inlEff_label_0_29, ": ", __inlEff_actual_2_31)
	_unused26_7_28 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_43)
	_ = _unused26_7_28
	__inlEff_label_0_45 := gopurs_runtime.ConcatString(prefix_4_3, "label access")
	_ = __inlEff_label_0_45
	__inlEff_expected_1_46 := "alpha"
	__inlEff_actual_2_47 := gopurs_runtime.RecordGet(entry_2_1, "label").StrVal()
	message_3_48 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_46), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_47))
	result_4_49 := (__inlEff_actual_2_47) == (__inlEff_expected_1_46)
	_ = result_4_49
	__local_var_5_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_48))
	_ = __local_var_5_50
	var __t52 gopurs_runtime.Value
	if (result_4_49) != (true) {
		__t52 = __local_var_5_50
	} else {
		__t52 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_51 := __t52
	_unused21_7_54 := gopurs_runtime.Apply(__local_var_6_51, gopurs_runtime.Value{})
	_ = _unused21_7_54
	__ffi_effect_arg_56 := message_3_48
	__ffi_effect_arg_57 := result_4_49
	_unused4_7_53 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_56, __ffi_effect_arg_57)
	_ = _unused4_7_53
	__ffi_effect_arg_59 := gopurs_runtime.ConcatString3(__inlEff_label_0_45, ": ", __inlEff_actual_2_47)
	_unused33_8_44 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_59)
	_ = _unused33_8_44
	__callback_fn_61 := Get_Main_describeEntryMap()
	__callback_arg_62 := entry_2_1
	__inlEff_label_0_63 := gopurs_runtime.ConcatString(prefix_4_3, "FFI map")
	_ = __inlEff_label_0_63
	__inlEff_expected_1_64 := "5:alpha"
	__inlEff_actual_2_65 := gopurs_runtime.Apply(__callback_fn_61, __callback_arg_62).StrVal()
	message_3_66 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_64), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_65))
	result_4_67 := (__inlEff_actual_2_65) == (__inlEff_expected_1_64)
	_ = result_4_67
	__local_var_5_68 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_66))
	_ = __local_var_5_68
	var __t70 gopurs_runtime.Value
	if (result_4_67) != (true) {
		__t70 = __local_var_5_68
	} else {
		__t70 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_69 := __t70
	_unused21_7_72 := gopurs_runtime.Apply(__local_var_6_69, gopurs_runtime.Value{})
	_ = _unused21_7_72
	__ffi_effect_arg_74 := message_3_66
	__ffi_effect_arg_75 := result_4_67
	_unused4_7_71 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_74, __ffi_effect_arg_75)
	_ = _unused4_7_71
	__ffi_effect_arg_77 := gopurs_runtime.ConcatString3(__inlEff_label_0_63, ": ", __inlEff_actual_2_65)
	_unused38_9_60 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_77)
	_ = _unused38_9_60
	__inlEff_inspect_unused_0_79 := func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
		if _native, _ok := gopurs_runtime.FunctionData[func(struct {
			P_count int64
			P_label string
		}) string](boxedFn); _ok {
			return _native
		}
		return func(fnArg0 GRec_Main_3554445535) string {
			return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
		}
	}(Get_Main_describeEntryMap())
	_ = __inlEff_inspect_unused_0_79
	value_2_81 := gopurs_runtime.Apply2(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0), gopurs_runtime.Value{})
	__callback_fn_82 := Get_Main_describeEntryMap()
	__callback_arg_83 := value_2_81
	directMap_10_78 := gopurs_runtime.Apply(__callback_fn_82, __callback_arg_83).StrVal()
	__inlEff_label_0_85 := gopurs_runtime.ConcatString(prefix_4_3, "compact FFI map")
	_ = __inlEff_label_0_85
	__inlEff_expected_1_86 := "5:alpha"
	__inlEff_actual_2_87 := directMap_10_78
	message_3_88 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_86), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_87))
	result_4_89 := (__inlEff_actual_2_87) == (__inlEff_expected_1_86)
	_ = result_4_89
	__local_var_5_90 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_88))
	_ = __local_var_5_90
	var __t92 gopurs_runtime.Value
	if (result_4_89) != (true) {
		__t92 = __local_var_5_90
	} else {
		__t92 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_91 := __t92
	_unused21_7_94 := gopurs_runtime.Apply(__local_var_6_91, gopurs_runtime.Value{})
	_ = _unused21_7_94
	__ffi_effect_arg_96 := message_3_88
	__ffi_effect_arg_97 := result_4_89
	_unused4_7_93 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_96, __ffi_effect_arg_97)
	_ = _unused4_7_93
	__ffi_effect_arg_99 := gopurs_runtime.ConcatString3(__inlEff_label_0_85, ": ", __inlEff_actual_2_87)
	_unused47_11_84 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_99)
	_ = _unused47_11_84
	changedCount_12_100 := gopurs_runtime.RecordUpdate1(entry_2_1, "count", gopurs_runtime.Int(int64(-7)))
	savedCount_13_101 := gopurs_runtime.NewEffectRef(changedCount_12_100)
	_ = savedCount_13_101
	__callback_fn_103 := Get_Main_describeEntryMap()
	__callback_arg_104 := changedCount_12_100
	__inlEff_label_0_105 := gopurs_runtime.ConcatString(prefix_4_3, "count update")
	_ = __inlEff_label_0_105
	__inlEff_expected_1_106 := "-7:alpha"
	__inlEff_actual_2_107 := gopurs_runtime.Apply(__callback_fn_103, __callback_arg_104).StrVal()
	message_3_108 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_106), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_107))
	result_4_109 := (__inlEff_actual_2_107) == (__inlEff_expected_1_106)
	_ = result_4_109
	__local_var_5_110 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_108))
	_ = __local_var_5_110
	var __t112 gopurs_runtime.Value
	if (result_4_109) != (true) {
		__t112 = __local_var_5_110
	} else {
		__t112 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_111 := __t112
	_unused21_7_114 := gopurs_runtime.Apply(__local_var_6_111, gopurs_runtime.Value{})
	_ = _unused21_7_114
	__ffi_effect_arg_116 := message_3_108
	__ffi_effect_arg_117 := result_4_109
	_unused4_7_113 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_116, __ffi_effect_arg_117)
	_ = _unused4_7_113
	__ffi_effect_arg_119 := gopurs_runtime.ConcatString3(__inlEff_label_0_105, ": ", __inlEff_actual_2_107)
	_unused66_14_102 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_119)
	_ = _unused66_14_102
	__callback_fn_121 := Get_Main_describeEntryMap()
	__callback_arg_122 := gopurs_runtime.RecordUpdate1(entry_2_1, "label", gopurs_runtime.StrWithCodeUnits("beta", 4))
	__inlEff_label_0_123 := gopurs_runtime.ConcatString(prefix_4_3, "label update")
	_ = __inlEff_label_0_123
	__inlEff_expected_1_124 := "5:beta"
	__inlEff_actual_2_125 := gopurs_runtime.Apply(__callback_fn_121, __callback_arg_122).StrVal()
	message_3_126 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_124), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_125))
	result_4_127 := (__inlEff_actual_2_125) == (__inlEff_expected_1_124)
	_ = result_4_127
	__local_var_5_128 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_126))
	_ = __local_var_5_128
	var __t130 gopurs_runtime.Value
	if (result_4_127) != (true) {
		__t130 = __local_var_5_128
	} else {
		__t130 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_129 := __t130
	_unused21_7_132 := gopurs_runtime.Apply(__local_var_6_129, gopurs_runtime.Value{})
	_ = _unused21_7_132
	__ffi_effect_arg_134 := message_3_126
	__ffi_effect_arg_135 := result_4_127
	_unused4_7_131 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_134, __ffi_effect_arg_135)
	_ = _unused4_7_131
	__ffi_effect_arg_137 := gopurs_runtime.ConcatString3(__inlEff_label_0_123, ": ", __inlEff_actual_2_125)
	_unused71_15_120 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_137)
	_ = _unused71_15_120
	__callback_fn_139 := Get_Main_describeEntryMap()
	__callback_arg_140 := gopurs_runtime.RecordUpdate2(entry_2_1, "label", gopurs_runtime.StrWithCodeUnits("", 0), "count", gopurs_runtime.Int(int64(0)))
	__inlEff_label_0_141 := gopurs_runtime.ConcatString(prefix_4_3, "both updates")
	_ = __inlEff_label_0_141
	__inlEff_expected_1_142 := "0:"
	__inlEff_actual_2_143 := gopurs_runtime.Apply(__callback_fn_139, __callback_arg_140).StrVal()
	message_3_144 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_142), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_143))
	result_4_145 := (__inlEff_actual_2_143) == (__inlEff_expected_1_142)
	_ = result_4_145
	__local_var_5_146 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_144))
	_ = __local_var_5_146
	var __t148 gopurs_runtime.Value
	if (result_4_145) != (true) {
		__t148 = __local_var_5_146
	} else {
		__t148 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_147 := __t148
	_unused21_7_150 := gopurs_runtime.Apply(__local_var_6_147, gopurs_runtime.Value{})
	_ = _unused21_7_150
	__ffi_effect_arg_152 := message_3_144
	__ffi_effect_arg_153 := result_4_145
	_unused4_7_149 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_152, __ffi_effect_arg_153)
	_ = _unused4_7_149
	__ffi_effect_arg_155 := gopurs_runtime.ConcatString3(__inlEff_label_0_141, ": ", __inlEff_actual_2_143)
	_unused76_16_138 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_155)
	_ = _unused76_16_138
	__callback_fn_157 := Get_Main_describeEntryMap()
	__callback_arg_158 := entry_2_1
	__inlEff_label_0_159 := gopurs_runtime.ConcatString(prefix_4_3, "original after updates")
	_ = __inlEff_label_0_159
	__inlEff_expected_1_160 := "5:alpha"
	__inlEff_actual_2_161 := gopurs_runtime.Apply(__callback_fn_157, __callback_arg_158).StrVal()
	message_3_162 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_160), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_161))
	result_4_163 := (__inlEff_actual_2_161) == (__inlEff_expected_1_160)
	_ = result_4_163
	__local_var_5_164 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_162))
	_ = __local_var_5_164
	var __t166 gopurs_runtime.Value
	if (result_4_163) != (true) {
		__t166 = __local_var_5_164
	} else {
		__t166 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_165 := __t166
	_unused21_7_168 := gopurs_runtime.Apply(__local_var_6_165, gopurs_runtime.Value{})
	_ = _unused21_7_168
	__ffi_effect_arg_170 := message_3_162
	__ffi_effect_arg_171 := result_4_163
	_unused4_7_167 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_170, __ffi_effect_arg_171)
	_ = _unused4_7_167
	__ffi_effect_arg_173 := gopurs_runtime.ConcatString3(__inlEff_label_0_159, ": ", __inlEff_actual_2_161)
	_unused81_17_156 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_173)
	_ = _unused81_17_156
	refRd_st_175 := gopurs_runtime.AsEffectRef(retained_3_2)
	refRd_st_175.Mu.Lock()
	refRd_val_175 := refRd_st_175.Val
	refRd_st_175.Mu.Unlock()
	originalAgain_18_174 := refRd_val_175
	refRd_st_177 := gopurs_runtime.AsEffectRef(savedCount_13_101)
	refRd_st_177.Mu.Lock()
	refRd_val_177 := refRd_st_177.Val
	refRd_st_177.Mu.Unlock()
	countAgain_19_176 := refRd_val_177
	_ = countAgain_19_176
	__callback_fn_179 := Get_Main_describeEntryMap()
	__callback_arg_180 := originalAgain_18_174
	__inlEff_label_0_181 := gopurs_runtime.ConcatString(prefix_4_3, "retained original")
	_ = __inlEff_label_0_181
	__inlEff_expected_1_182 := "5:alpha"
	__inlEff_actual_2_183 := gopurs_runtime.Apply(__callback_fn_179, __callback_arg_180).StrVal()
	message_3_184 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_182), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_183))
	result_4_185 := (__inlEff_actual_2_183) == (__inlEff_expected_1_182)
	_ = result_4_185
	__local_var_5_186 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_184))
	_ = __local_var_5_186
	var __t188 gopurs_runtime.Value
	if (result_4_185) != (true) {
		__t188 = __local_var_5_186
	} else {
		__t188 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_187 := __t188
	_unused21_7_190 := gopurs_runtime.Apply(__local_var_6_187, gopurs_runtime.Value{})
	_ = _unused21_7_190
	__ffi_effect_arg_192 := message_3_184
	__ffi_effect_arg_193 := result_4_185
	_unused4_7_189 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_192, __ffi_effect_arg_193)
	_ = _unused4_7_189
	__ffi_effect_arg_195 := gopurs_runtime.ConcatString3(__inlEff_label_0_181, ": ", __inlEff_actual_2_183)
	_unused94_20_178 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_195)
	_ = _unused94_20_178
	__callback_fn_196 := Get_Main_describeEntryMap()
	__callback_arg_197 := countAgain_19_176
	__inlEff_label_0_198 := gopurs_runtime.ConcatString(prefix_4_3, "retained count update")
	_ = __inlEff_label_0_198
	__inlEff_expected_1_199 := "-7:alpha"
	__inlEff_actual_2_200 := gopurs_runtime.Apply(__callback_fn_196, __callback_arg_197).StrVal()
	message_3_201 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_199), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_200))
	result_4_202 := (__inlEff_actual_2_200) == (__inlEff_expected_1_199)
	_ = result_4_202
	__local_var_5_203 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_201))
	_ = __local_var_5_203
	var __t205 gopurs_runtime.Value
	if (result_4_202) != (true) {
		__t205 = __local_var_5_203
	} else {
		__t205 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_204 := __t205
	_unused21_7_207 := gopurs_runtime.Apply(__local_var_6_204, gopurs_runtime.Value{})
	_ = _unused21_7_207
	__ffi_effect_arg_209 := message_3_201
	__ffi_effect_arg_210 := result_4_202
	_unused4_7_206 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_209, __ffi_effect_arg_210)
	_ = _unused4_7_206
	__ffi_effect_arg_212 := gopurs_runtime.ConcatString3(__inlEff_label_0_198, ": ", __inlEff_actual_2_200)
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_212)
}

func Call_Main_checkEntry(reverse_0 bool) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkEntry(reverse_0)
	})
}

func Call_Main_makeEntry(count_0 int64, label_1 string) GRec_Main_3554445535 {
	return GRec_Main_3554445535{count_0, label_1}
}

func Exec_Main_produceEntry(trace_0 gopurs_runtime.Value) GRec_Main_3554445535 {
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
	return Call_Main_makeEntry(int64(9), "created")
}

func Call_Main_produceEntry(trace_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_3554445535(Exec_Main_produceEntry(trace_0))
	})
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("count", "label")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func UnboxRec_Main_3554445535(orig gopurs_runtime.Value) GRec_Main_3554445535 {
	_ = orig
	clone := struct {
		P_count int64
		P_label string
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "count" && recordProjection_keys.K1 == "label") {
			clone.P_count = recordProjection_value0.IntVal
			clone.P_label = recordProjection_value1.StrVal()
			return clone
		}
	}
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	return clone
}

func BoxRec_Main_261802157(orig GRec_Main_261802157) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_flag), gopurs_runtime.Float(orig.P_number))
}

func BoxRec_Main_3234768449(orig GRec_Main_3234768449) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, BoxRec_Main_3554445535(orig.P_child), gopurs_runtime.IntArray(orig.P_values))
}

func BoxRec_Main_3554445535(orig GRec_Main_3554445535) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_count), gopurs_runtime.Str(orig.P_label))
}

func Get_Main_compactEntry() gopurs_runtime.Value {
	return _Gopurs_Main_CompactEntry
}

func Get_Main_compactKeys() gopurs_runtime.Value {
	return _Gopurs_Main_CompactKeys
}

func Get_Main_compactPayload() gopurs_runtime.Value {
	return _Gopurs_Main_CompactPayload
}

func Get_Main_compactScalars() gopurs_runtime.Value {
	return _Gopurs_Main_CompactScalars
}

func Get_Main_describeEntryMap() gopurs_runtime.Value {
	return _Gopurs_Main_DescribeEntryMap
}

func Get_Main_describePayloadMap() gopurs_runtime.Value {
	return _Gopurs_Main_DescribePayloadMap
}

func Get_Main_describeScalarsMap() gopurs_runtime.Value {
	return _Gopurs_Main_DescribeScalarsMap
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("flag", "number")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("child", "values")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("count", "label")
