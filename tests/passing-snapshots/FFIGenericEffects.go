package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Main_3799775403 = struct {
	P_count int64
	P_tag   string
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused3_0_0 := gopurs_runtime.Apply(Get_Main_resetTrace(), gopurs_runtime.Value{})
		_ = _unused3_0_0
		__ffi_effect_arg_2 := "Go"
		sMono_1_1 := Main_IdentityMono_runEffectWorker(__ffi_effect_arg_2)
		__ffi_effect_arg_4 := gopurs_runtime.StrWithCodeUnits("Go", 2)
		sGen_2_3 := Main_IdentityGeneric_runEffectWorker(__ffi_effect_arg_4)
		_ = sGen_2_3
		__ffi_effect_arg_6 := gopurs_runtime.StrWithCodeUnits("Conc", 4)
		sConc_3_5 := Main_IdentityGenericConcrete_runEffectWorker(__ffi_effect_arg_6)
		_ = sConc_3_5
		message_4_7 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("Go"), "\x0aActual:   ", Data_Show_ShowStringImpl(sMono_1_1))
		result_5_8 := (sMono_1_1) == ("Go")
		_ = result_5_8
		__local_var_6_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_7))
		_ = __local_var_6_9
		var __t12 gopurs_runtime.Value
		if (result_5_8) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_6_9, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_unused21_7_11 := __t12
		_ = _unused21_7_11
		__ffi_effect_arg_14 := message_4_7
		__ffi_effect_arg_15 := result_5_8
		_unused18_7_10 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
		_ = _unused18_7_10
		message_8_16 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("Go"), "\x0aActual:   ", Data_Show_ShowStringImpl(sGen_2_3.StrVal()))
		result_9_17 := (sGen_2_3.StrVal()) == ("Go")
		_ = result_9_17
		__local_var_10_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_16))
		_ = __local_var_10_18
		var __t21 gopurs_runtime.Value
		if (result_9_17) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_10_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_unused21_11_20 := __t21
		_ = _unused21_11_20
		__ffi_effect_arg_23 := message_8_16
		__ffi_effect_arg_24 := result_9_17
		_unused23_11_19 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_23, __ffi_effect_arg_24)
		_ = _unused23_11_19
		message_12_25 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("Conc"), "\x0aActual:   ", Data_Show_ShowStringImpl(sConc_3_5.StrVal()))
		result_13_26 := (sConc_3_5.StrVal()) == ("Conc")
		_ = result_13_26
		__local_var_14_27 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_25))
		_ = __local_var_14_27
		var __t30 gopurs_runtime.Value
		if (result_13_26) != (true) {
			__t30 = gopurs_runtime.Apply(__local_var_14_27, gopurs_runtime.Value{})
		} else {
			__t30 = Get_Data_Unit_unit()
		}
		_unused21_15_29 := __t30
		_ = _unused21_15_29
		__ffi_effect_arg_32 := message_12_25
		__ffi_effect_arg_33 := result_13_26
		_unused28_15_28 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_32, __ffi_effect_arg_33)
		_ = _unused28_15_28
		__ffi_effect_arg_35 := gopurs_runtime.Int(int64(42))
		n_16_34 := Main_IdentityGeneric_runEffectWorker(__ffi_effect_arg_35)
		__ffi_effect_arg_37 := BoxRec_Main_3799775403(GRec_Main_3799775403{int64(7), "ok"})
		r_17_36 := Main_IdentityGeneric_runEffectWorker(__ffi_effect_arg_37)
		_ = r_17_36
		__ffi_effect_arg_39 := gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)})
		arr_18_38 := Main_IdentityGeneric_runEffectWorker(__ffi_effect_arg_39)
		_ = arr_18_38
		__ffi_effect_arg_41 := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("present", 7)}))}
		mb_19_40 := Main_IdentityGeneric_runEffectWorker(__ffi_effect_arg_41)
		_ = mb_19_40
		__ffi_effect_arg_43 := gopurs_runtime.Int(int64(99))
		__ffi_effect_arg_44 := gopurs_runtime.Bool(true)
		picked_20_42 := Main_PickSecondGeneric_runEffectWorker(__ffi_effect_arg_43, __ffi_effect_arg_44)
		_ = picked_20_42
		message_21_45 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(n_16_34.IntVal))
		result_22_46 := (n_16_34.IntVal) == (int64(42))
		_ = result_22_46
		__local_var_23_47 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_45))
		_ = __local_var_23_47
		var __t50 gopurs_runtime.Value
		if (result_22_46) != (true) {
			__t50 = gopurs_runtime.Apply(__local_var_23_47, gopurs_runtime.Value{})
		} else {
			__t50 = Get_Data_Unit_unit()
		}
		_unused21_24_49 := __t50
		_ = _unused21_24_49
		__ffi_effect_arg_52 := message_21_45
		__ffi_effect_arg_53 := result_22_46
		_unused56_24_48 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_52, __ffi_effect_arg_53)
		_ = _unused56_24_48
		message_25_54 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("ok"), "\x0aActual:   ", Data_Show_ShowStringImpl(gopurs_runtime.RecordGet(r_17_36, "tag").StrVal()))
		result_26_55 := (gopurs_runtime.RecordGet(r_17_36, "tag").StrVal()) == ("ok")
		_ = result_26_55
		__local_var_27_56 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_54))
		_ = __local_var_27_56
		var __t59 gopurs_runtime.Value
		if (result_26_55) != (true) {
			__t59 = gopurs_runtime.Apply(__local_var_27_56, gopurs_runtime.Value{})
		} else {
			__t59 = Get_Data_Unit_unit()
		}
		_unused21_28_58 := __t59
		_ = _unused21_28_58
		__ffi_effect_arg_61 := message_25_54
		__ffi_effect_arg_62 := result_26_55
		_unused63_28_57 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_61, __ffi_effect_arg_62)
		_ = _unused63_28_57
		message_29_63 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(7)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(r_17_36, "count").IntVal))
		result_30_64 := (gopurs_runtime.RecordGet(r_17_36, "count").IntVal) == (int64(7))
		_ = result_30_64
		__local_var_31_65 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_63))
		_ = __local_var_31_65
		var __t68 gopurs_runtime.Value
		if (result_30_64) != (true) {
			__t68 = gopurs_runtime.Apply(__local_var_31_65, gopurs_runtime.Value{})
		} else {
			__t68 = Get_Data_Unit_unit()
		}
		_unused21_32_67 := __t68
		_ = _unused21_32_67
		__ffi_effect_arg_70 := message_29_63
		__ffi_effect_arg_71 := result_30_64
		_unused70_32_66 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_70, __ffi_effect_arg_71)
		_ = _unused70_32_66
		message_33_72 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), arr_18_38).StrVal())
		arrayEq_arg_74 := arr_18_38
		_ = arrayEq_arg_74
		arrayEq_arg_75 := []int64{int64(1), int64(2), int64(3)}
		_ = arrayEq_arg_75
		result_34_73 := func() bool {
			arrayEq_leftValue := arrayEq_arg_74
			arrayEq_rightValue := arrayEq_arg_75
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_34_73
		__local_var_35_76 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_72))
		_ = __local_var_35_76
		var __t79 gopurs_runtime.Value
		if (result_34_73) != (true) {
			__t79 = gopurs_runtime.Apply(__local_var_35_76, gopurs_runtime.Value{})
		} else {
			__t79 = Get_Data_Unit_unit()
		}
		_unused21_36_78 := __t79
		_ = _unused21_36_78
		__ffi_effect_arg_81 := message_33_72
		__ffi_effect_arg_82 := result_34_73
		_unused76_36_77 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_81, __ffi_effect_arg_82)
		_ = _unused76_36_77
		var __t84 string
		{
			if mb_19_40.Type == 9 && mb_19_40.IntVal == 930809136 && mb_19_40.UnsafePtr != nil {
				__t84 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowStringImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mb_19_40.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_84
			}
		}
		{
			if mb_19_40.Type == 9 && mb_19_40.IntVal == 930809136 && mb_19_40.UnsafePtr == nil {
				__t84 = "Nothing"
				goto end_branch_84
			}
		}
		{
			__t84 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_84:
		message_37_83 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowStringImpl("present"), ")\x0aActual:   ", __t84)
		_ = message_37_83
		var __t86 bool
		{
			if mb_19_40.Type == 9 && mb_19_40.IntVal == 930809136 && mb_19_40.UnsafePtr == nil {
				__t86 = false
				goto end_branch_86
			}
		}
		{
			__t86 = (mb_19_40.Type == 9 && mb_19_40.IntVal == 930809136 && mb_19_40.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mb_19_40.UnsafePtr).V0.StrVal()) == ("present"))
		}
	end_branch_86:
		result_38_85 := __t86
		_ = result_38_85
		__local_var_39_87 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_37_83))
		_ = __local_var_39_87
		var __t90 gopurs_runtime.Value
		if (result_38_85) != (true) {
			__t90 = gopurs_runtime.Apply(__local_var_39_87, gopurs_runtime.Value{})
		} else {
			__t90 = Get_Data_Unit_unit()
		}
		_unused21_40_89 := __t90
		_ = _unused21_40_89
		__ffi_effect_arg_92 := message_37_83
		__ffi_effect_arg_93 := result_38_85
		_unused82_40_88 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_92, __ffi_effect_arg_93)
		_ = _unused82_40_88
		var __t95 string
		{
			if (picked_20_42.IntVal) != (0) {
				__t95 = "Expected: true\x0aActual:   true"
				goto end_branch_95
			}
		}
		{
			__t95 = "Expected: true\x0aActual:   false"
		}
	end_branch_95:
		message_41_94 := __t95
		__local_var_42_96 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_94))
		_ = __local_var_42_96
		var __t99 gopurs_runtime.Value
		{
			if ((picked_20_42.IntVal) != (0)) != (true) {
				__t99 = gopurs_runtime.Apply(__local_var_42_96, gopurs_runtime.Value{})
				goto end_branch_99
			}
		}
		{
			if (picked_20_42.IntVal) != (0) {
				__t99 = Get_Data_Unit_unit()
				goto end_branch_99
			}
		}
		{
			__t99 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_99:
		_unused21_43_98 := __t99
		_ = _unused21_43_98
		__ffi_effect_arg_101 := message_41_94
		__ffi_effect_arg_102 := (picked_20_42.IntVal) != (0)
		_unused87_43_97 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_101, __ffi_effect_arg_102)
		_ = _unused87_43_97
		t1_44_103 := gopurs_runtime.Apply(Get_Main_readTrace(), gopurs_runtime.Value{})
		message_45_104 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("MGCGGGGP"), "\x0aActual:   ", Data_Show_ShowStringImpl(t1_44_103.StrVal()))
		result_46_105 := (t1_44_103.StrVal()) == ("MGCGGGGP")
		_ = result_46_105
		__local_var_47_106 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_104))
		_ = __local_var_47_106
		var __t109 gopurs_runtime.Value
		if (result_46_105) != (true) {
			__t109 = gopurs_runtime.Apply(__local_var_47_106, gopurs_runtime.Value{})
		} else {
			__t109 = Get_Data_Unit_unit()
		}
		_unused21_48_108 := __t109
		_ = _unused21_48_108
		__ffi_effect_arg_111 := message_45_104
		__ffi_effect_arg_112 := result_46_105
		_unused95_48_107 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_111, __ffi_effect_arg_112)
		_ = _unused95_48_107
		_unused99_49_113 := gopurs_runtime.Apply(Get_Main_resetTrace(), gopurs_runtime.Value{})
		_ = _unused99_49_113
		savedGen_50_114 := gopurs_runtime.Apply(Get_Main_identityGeneric(), gopurs_runtime.StrWithCodeUnits("lazy", 4))
		_ = savedGen_50_114
		savedFac_51_115 := gopurs_runtime.Apply(Get_Main_manualFactoryGeneric(), gopurs_runtime.Int(int64(77)))
		_ = savedFac_51_115
		tBefore_52_116 := gopurs_runtime.Apply(Get_Main_readTrace(), gopurs_runtime.Value{})
		message_53_117 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("F"), "\x0aActual:   ", Data_Show_ShowStringImpl(tBefore_52_116.StrVal()))
		result_54_118 := (tBefore_52_116.StrVal()) == ("F")
		_ = result_54_118
		__local_var_55_119 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_117))
		_ = __local_var_55_119
		var __t122 gopurs_runtime.Value
		if (result_54_118) != (true) {
			__t122 = gopurs_runtime.Apply(__local_var_55_119, gopurs_runtime.Value{})
		} else {
			__t122 = Get_Data_Unit_unit()
		}
		_unused21_56_121 := __t122
		_ = _unused21_56_121
		__ffi_effect_arg_124 := message_53_117
		__ffi_effect_arg_125 := result_54_118
		_unused111_56_120 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_124, __ffi_effect_arg_125)
		_ = _unused111_56_120
		_unused3_57_126 := gopurs_runtime.Apply(savedGen_50_114, gopurs_runtime.Value{})
		_ = _unused3_57_126
		vGen_58_127 := gopurs_runtime.Apply(savedGen_50_114, gopurs_runtime.Value{})
		_unused3_59_128 := gopurs_runtime.Apply(savedFac_51_115, gopurs_runtime.Value{})
		_ = _unused3_59_128
		vFac_60_129 := gopurs_runtime.Apply(savedFac_51_115, gopurs_runtime.Value{})
		_ = vFac_60_129
		message_61_130 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("lazy"), "\x0aActual:   ", Data_Show_ShowStringImpl(vGen_58_127.StrVal()))
		result_62_131 := (vGen_58_127.StrVal()) == ("lazy")
		_ = result_62_131
		__local_var_63_132 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_130))
		_ = __local_var_63_132
		var __t135 gopurs_runtime.Value
		if (result_62_131) != (true) {
			__t135 = gopurs_runtime.Apply(__local_var_63_132, gopurs_runtime.Value{})
		} else {
			__t135 = Get_Data_Unit_unit()
		}
		_unused21_64_134 := __t135
		_ = _unused21_64_134
		__ffi_effect_arg_137 := message_61_130
		__ffi_effect_arg_138 := result_62_131
		_unused124_64_133 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_137, __ffi_effect_arg_138)
		_ = _unused124_64_133
		message_65_139 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(77)), "\x0aActual:   ", Data_Show_ShowIntImpl(vFac_60_129.IntVal))
		result_66_140 := (vFac_60_129.IntVal) == (int64(77))
		_ = result_66_140
		__local_var_67_141 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_65_139))
		_ = __local_var_67_141
		var __t144 gopurs_runtime.Value
		if (result_66_140) != (true) {
			__t144 = gopurs_runtime.Apply(__local_var_67_141, gopurs_runtime.Value{})
		} else {
			__t144 = Get_Data_Unit_unit()
		}
		_unused21_68_143 := __t144
		_ = _unused21_68_143
		__ffi_effect_arg_146 := message_65_139
		__ffi_effect_arg_147 := result_66_140
		_unused129_68_142 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_146, __ffi_effect_arg_147)
		_ = _unused129_68_142
		tAfter_69_148 := gopurs_runtime.Apply(Get_Main_readTrace(), gopurs_runtime.Value{})
		message_70_149 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("FGGEE"), "\x0aActual:   ", Data_Show_ShowStringImpl(tAfter_69_148.StrVal()))
		result_71_150 := (tAfter_69_148.StrVal()) == ("FGGEE")
		_ = result_71_150
		__local_var_72_151 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_70_149))
		_ = __local_var_72_151
		var __t154 gopurs_runtime.Value
		if (result_71_150) != (true) {
			__t154 = gopurs_runtime.Apply(__local_var_72_151, gopurs_runtime.Value{})
		} else {
			__t154 = Get_Data_Unit_unit()
		}
		_unused21_73_153 := __t154
		_ = _unused21_73_153
		__ffi_effect_arg_156 := message_70_149
		__ffi_effect_arg_157 := result_71_150
		_unused137_73_152 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_156, __ffi_effect_arg_157)
		_ = _unused137_73_152
		__ffi_effect_arg_159 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_159)
	})
}

func BoxRec_Main_3799775403(orig GRec_Main_3799775403) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_count), gopurs_runtime.Str(orig.P_tag))
}

func Get_Main_identityGeneric() gopurs_runtime.Value {
	return _Gopurs_Main_IdentityGeneric
}

func Get_Main_identityGenericConcrete() gopurs_runtime.Value {
	return _Gopurs_Main_IdentityGenericConcrete
}

func Get_Main_identityMono() gopurs_runtime.Value {
	return _Gopurs_Main_IdentityMono
}

func Get_Main_manualFactoryGeneric() gopurs_runtime.Value {
	return _Gopurs_Main_ManualFactoryGeneric
}

func Get_Main_pickSecondGeneric() gopurs_runtime.Value {
	return _Gopurs_Main_PickSecondGeneric
}

func Get_Main_readTrace() gopurs_runtime.Value {
	return _Gopurs_Main_ReadTrace
}

func Get_Main_resetTrace() gopurs_runtime.Value {
	return _Gopurs_Main_ResetTrace
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("count", "tag")
