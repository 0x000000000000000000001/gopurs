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
		changed_7_8 := Call_Worker_invoke__3087683017(callback_6_6, original_3_3)
		_ = changed_7_8
		__local_var_8_9 := Call_Worker_score(original_3_3)
		message_9_10 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(35)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_8_9))
		result_10_11 := (__local_var_8_9) == (int64(35))
		_ = result_10_11
		__local_var_11_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_10))
		_ = __local_var_11_12
		var __t15 gopurs_runtime.Value
		if (result_10_11) != (true) {
			__t15 = gopurs_runtime.Apply(__local_var_11_12, gopurs_runtime.Value{})
		} else {
			__t15 = Get_Data_Unit_unit()
		}
		_unused21_12_14 := __t15
		_ = _unused21_12_14
		__ffi_effect_arg_17 := message_9_10
		__ffi_effect_arg_18 := result_10_11
		_unused26_12_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
		_ = _unused26_12_13
		__local_var_13_19 := Call_Worker_score(Call_Worker_makePacket(int64(0)))
		message_14_20 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_13_19))
		result_15_21 := (__local_var_13_19) == (int64(15))
		_ = result_15_21
		__local_var_16_22 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_20))
		_ = __local_var_16_22
		var __t25 gopurs_runtime.Value
		if (result_15_21) != (true) {
			__t25 = gopurs_runtime.Apply(__local_var_16_22, gopurs_runtime.Value{})
		} else {
			__t25 = Get_Data_Unit_unit()
		}
		_unused21_17_24 := __t25
		_ = _unused21_17_24
		__ffi_effect_arg_27 := message_14_20
		__ffi_effect_arg_28 := result_15_21
		_unused31_17_23 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_27, __ffi_effect_arg_28)
		_ = _unused31_17_23
		__local_var_18_29 := Call_Worker_score(changed_7_8)
		message_19_30 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(49)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_18_29))
		result_20_31 := (__local_var_18_29) == (int64(49))
		_ = result_20_31
		__local_var_21_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_30))
		_ = __local_var_21_32
		var __t35 gopurs_runtime.Value
		if (result_20_31) != (true) {
			__t35 = gopurs_runtime.Apply(__local_var_21_32, gopurs_runtime.Value{})
		} else {
			__t35 = Get_Data_Unit_unit()
		}
		_unused21_22_34 := __t35
		_ = _unused21_22_34
		__ffi_effect_arg_37 := message_19_30
		__ffi_effect_arg_38 := result_20_31
		_unused36_22_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
		_ = _unused36_22_33
		message_23_39 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(5)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(original_3_3), "column").IntVal))
		result_24_40 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(original_3_3), "column").IntVal) == (int64(5))
		_ = result_24_40
		__local_var_25_41 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_39))
		_ = __local_var_25_41
		var __t44 gopurs_runtime.Value
		if (result_24_40) != (true) {
			__t44 = gopurs_runtime.Apply(__local_var_25_41, gopurs_runtime.Value{})
		} else {
			__t44 = Get_Data_Unit_unit()
		}
		_unused21_26_43 := __t44
		_ = _unused21_26_43
		__ffi_effect_arg_46 := message_23_39
		__ffi_effect_arg_47 := result_24_40
		_unused45_26_42 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_46, __ffi_effect_arg_47)
		_ = _unused45_26_42
		message_27_48 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(12)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(original_3_3), "score").IntVal))
		result_28_49 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(original_3_3), "score").IntVal) == (int64(12))
		_ = result_28_49
		__local_var_29_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_48))
		_ = __local_var_29_50
		var __t53 gopurs_runtime.Value
		if (result_28_49) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_29_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_unused21_30_52 := __t53
		_ = _unused21_30_52
		__ffi_effect_arg_55 := message_27_48
		__ffi_effect_arg_56 := result_28_49
		_unused54_30_51 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		_ = _unused54_30_51
		var __t58 string
		{
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V0
					}
				}
				return gopurs_runtime.RecordGet(_rec, "enabled")
			}(original_3_3).IntVal) != (0) {
				__t58 = "Expected: true\x0aActual:   true"
				goto end_branch_58
			}
		}
		{
			__t58 = "Expected: true\x0aActual:   false"
		}
	end_branch_58:
		message_31_57 := __t58
		__local_var_32_59 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_57))
		_ = __local_var_32_59
		var __t62 gopurs_runtime.Value
		{
			if ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V0
					}
				}
				return gopurs_runtime.RecordGet(_rec, "enabled")
			}(original_3_3).IntVal) != (0)) != (true) {
				__t62 = gopurs_runtime.Apply(__local_var_32_59, gopurs_runtime.Value{})
				goto end_branch_62
			}
		}
		{
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V0
					}
				}
				return gopurs_runtime.RecordGet(_rec, "enabled")
			}(original_3_3).IntVal) != (0) {
				__t62 = Get_Data_Unit_unit()
				goto end_branch_62
			}
		}
		{
			__t62 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_62:
		_unused21_33_61 := __t62
		_ = _unused21_33_61
		__ffi_effect_arg_64 := message_31_57
		__ffi_effect_arg_65 := (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "enabled")
		}(original_3_3).IntVal) != (0)
		_unused61_33_60 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_64, __ffi_effect_arg_65)
		_ = _unused61_33_60
		message_34_66 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(8)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(changed_7_8), "column").IntVal))
		result_35_67 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(changed_7_8), "column").IntVal) == (int64(8))
		_ = result_35_67
		__local_var_36_68 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_66))
		_ = __local_var_36_68
		var __t71 gopurs_runtime.Value
		if (result_35_67) != (true) {
			__t71 = gopurs_runtime.Apply(__local_var_36_68, gopurs_runtime.Value{})
		} else {
			__t71 = Get_Data_Unit_unit()
		}
		_unused21_37_70 := __t71
		_ = _unused21_37_70
		__ffi_effect_arg_73 := message_34_66
		__ffi_effect_arg_74 := result_35_67
		_unused70_37_69 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_73, __ffi_effect_arg_74)
		_ = _unused70_37_69
		message_38_75 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(24)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "score").IntVal))
		result_39_76 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "score").IntVal) == (int64(24))
		_ = result_39_76
		__local_var_40_77 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_75))
		_ = __local_var_40_77
		var __t80 gopurs_runtime.Value
		if (result_39_76) != (true) {
			__t80 = gopurs_runtime.Apply(__local_var_40_77, gopurs_runtime.Value{})
		} else {
			__t80 = Get_Data_Unit_unit()
		}
		_unused21_41_79 := __t80
		_ = _unused21_41_79
		__ffi_effect_arg_82 := message_38_75
		__ffi_effect_arg_83 := result_39_76
		_unused79_41_78 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_82, __ffi_effect_arg_83)
		_ = _unused79_41_78
		var __t85 string
		{
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V0
					}
				}
				return gopurs_runtime.RecordGet(_rec, "enabled")
			}(changed_7_8).IntVal) != (0) {
				__t85 = "Expected: false\x0aActual:   true"
				goto end_branch_85
			}
		}
		{
			__t85 = "Expected: false\x0aActual:   false"
		}
	end_branch_85:
		message_42_84 := __t85
		result_43_86 := ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "enabled")
		}(changed_7_8).IntVal) != (0)) != (true)
		_ = result_43_86
		__local_var_44_87 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_42_84))
		_ = __local_var_44_87
		var __t90 gopurs_runtime.Value
		if (result_43_86) != (true) {
			__t90 = gopurs_runtime.Apply(__local_var_44_87, gopurs_runtime.Value{})
		} else {
			__t90 = Get_Data_Unit_unit()
		}
		_unused21_45_89 := __t90
		_ = _unused21_45_89
		__ffi_effect_arg_92 := message_42_84
		__ffi_effect_arg_93 := result_43_86
		_unused86_45_88 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_92, __ffi_effect_arg_93)
		_ = _unused86_45_88
		message_46_94 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("keep"), "\x0aActual:   ", Data_Show_ShowStringImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "label").StrVal()))
		result_47_95 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "label").StrVal()) == ("keep")
		_ = result_47_95
		__local_var_48_96 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_46_94))
		_ = __local_var_48_96
		var __t99 gopurs_runtime.Value
		if (result_47_95) != (true) {
			__t99 = gopurs_runtime.Apply(__local_var_48_96, gopurs_runtime.Value{})
		} else {
			__t99 = Get_Data_Unit_unit()
		}
		_unused21_49_98 := __t99
		_ = _unused21_49_98
		__ffi_effect_arg_101 := message_46_94
		__ffi_effect_arg_102 := result_47_95
		_unused95_49_97 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_101, __ffi_effect_arg_102)
		_ = _unused95_49_97
		savedRef_50_103 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_keep__3447480899(), changed_7_8))
		refRd_st_105 := gopurs_runtime.AsEffectRef(savedRef_50_103)
		refRd_st_105.Mu.Lock()
		refRd_val_105 := refRd_st_105.Val
		refRd_st_105.Mu.Unlock()
		saved_51_104 := refRd_val_105
		echoed_52_106 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Apply(saved_51_104, Get_Data_Unit_unit()))
		__local_var_53_107 := Call_Worker_score(echoed_52_106)
		message_54_108 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(49)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_53_107))
		result_55_109 := (__local_var_53_107) == (int64(49))
		_ = result_55_109
		__local_var_56_110 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_108))
		_ = __local_var_56_110
		var __t113 gopurs_runtime.Value
		if (result_55_109) != (true) {
			__t113 = gopurs_runtime.Apply(__local_var_56_110, gopurs_runtime.Value{})
		} else {
			__t113 = Get_Data_Unit_unit()
		}
		_unused21_57_112 := __t113
		_ = _unused21_57_112
		__ffi_effect_arg_115 := message_54_108
		__ffi_effect_arg_116 := result_55_109
		_unused111_57_111 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_115, __ffi_effect_arg_116)
		_ = _unused111_57_111
		__local_var_58_117 := Call_Worker_readColumn__92762682(echoed_52_106)
		message_59_118 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(8)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_58_117))
		result_60_119 := (__local_var_58_117) == (int64(8))
		_ = result_60_119
		__local_var_61_120 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_59_118))
		_ = __local_var_61_120
		var __t123 gopurs_runtime.Value
		if (result_60_119) != (true) {
			__t123 = gopurs_runtime.Apply(__local_var_61_120, gopurs_runtime.Value{})
		} else {
			__t123 = Get_Data_Unit_unit()
		}
		_unused21_62_122 := __t123
		_ = _unused21_62_122
		__ffi_effect_arg_125 := message_59_118
		__ffi_effect_arg_126 := result_60_119
		_unused118_62_121 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_125, __ffi_effect_arg_126)
		_ = _unused118_62_121
		var __t128 string
		{
			if (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "left")
			}(echoed_52_106), "active").IntVal) != (0) {
				__t128 = "Expected: true\x0aActual:   true"
				goto end_branch_128
			}
		}
		{
			__t128 = "Expected: true\x0aActual:   false"
		}
	end_branch_128:
		message_63_127 := __t128
		__local_var_64_129 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_63_127))
		_ = __local_var_64_129
		var __t132 gopurs_runtime.Value
		{
			if ((gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "left")
			}(echoed_52_106), "active").IntVal) != (0)) != (true) {
				__t132 = gopurs_runtime.Apply(__local_var_64_129, gopurs_runtime.Value{})
				goto end_branch_132
			}
		}
		{
			if (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "left")
			}(echoed_52_106), "active").IntVal) != (0) {
				__t132 = Get_Data_Unit_unit()
				goto end_branch_132
			}
		}
		{
			__t132 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_132:
		_unused21_65_131 := __t132
		_ = _unused21_65_131
		__ffi_effect_arg_134 := message_63_127
		__ffi_effect_arg_135 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(echoed_52_106), "active").IntVal) != (0)
		_unused127_65_130 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_134, __ffi_effect_arg_135)
		_ = _unused127_65_130
		var __t137 string
		{
			if (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V3
					}
				}
				return gopurs_runtime.RecordGet(_rec, "right")
			}(echoed_52_106), "active").IntVal) != (0) {
				__t137 = "Expected: false\x0aActual:   true"
				goto end_branch_137
			}
		}
		{
			__t137 = "Expected: false\x0aActual:   false"
		}
	end_branch_137:
		message_66_136 := __t137
		result_67_138 := ((gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(echoed_52_106), "active").IntVal) != (0)) != (true)
		_ = result_67_138
		__local_var_68_139 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_136))
		_ = __local_var_68_139
		var __t142 gopurs_runtime.Value
		if (result_67_138) != (true) {
			__t142 = gopurs_runtime.Apply(__local_var_68_139, gopurs_runtime.Value{})
		} else {
			__t142 = Get_Data_Unit_unit()
		}
		_unused21_69_141 := __t142
		_ = _unused21_69_141
		__ffi_effect_arg_144 := message_66_136
		__ffi_effect_arg_145 := result_67_138
		_unused136_69_140 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_144, __ffi_effect_arg_145)
		_ = _unused136_69_140
		var __t161 gopurs_runtime.Value
		{
			var __t_tag_147 gopurs_runtime.Value = gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "left")
			}(echoed_52_106), "note")
			_ = __t_tag_147
			if __t_tag_147.Type == 9 && __t_tag_147.IntVal == 4153609677 {
				message_70_148 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(6)), "\x0aActual:   ", Data_Show_ShowIntImpl((*Constructor_Worker_Payload[gopurs_runtime.Value])(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "left")
				}(echoed_52_106), "note").UnsafePtr).V0.IntVal))
				result_71_149 := ((*Constructor_Worker_Payload[gopurs_runtime.Value])(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "left")
				}(echoed_52_106), "note").UnsafePtr).V0.IntVal) == (int64(6))
				_ = result_71_149
				__local_var_72_150 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_70_148))
				_ = __local_var_72_150
				var __t152 gopurs_runtime.Value
				if (result_71_149) != (true) {
					__t152 = gopurs_runtime.Apply(__local_var_72_150, gopurs_runtime.Value{})
				} else {
					__t152 = Get_Data_Unit_unit()
				}
				_unused21_73_151 := __t152
				_ = _unused21_73_151
				__ffi_effect_arg_154 := message_70_148
				__ffi_effect_arg_155 := result_71_149
				__t161 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_154, __ffi_effect_arg_155)
				goto end_branch_161
			}
		}
		{
			__ffi_effect_arg_157 := "Expected: true\x0aActual:   false"
			_ = Effect_Console_Error_runEffectWorker(__ffi_effect_arg_157)
			__ffi_effect_arg_159 := "Expected: true\x0aActual:   false"
			__ffi_effect_arg_160 := false
			__t161 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_159, __ffi_effect_arg_160)
		}
	end_branch_161:
		_unused148_70_146 := __t161
		_ = _unused148_70_146
		other_71_162 := Call_Worker_invoke__3087683017(gopurs_runtime.Apply(Get_Worker_advance(), gopurs_runtime.Int(int64(-2))), original_3_3)
		__local_var_72_163 := Call_Worker_score(other_71_162)
		message_73_164 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(39)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_72_163))
		result_74_165 := (__local_var_72_163) == (int64(39))
		_ = result_74_165
		__local_var_75_166 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_73_164))
		_ = __local_var_75_166
		var __t169 gopurs_runtime.Value
		if (result_74_165) != (true) {
			__t169 = gopurs_runtime.Apply(__local_var_75_166, gopurs_runtime.Value{})
		} else {
			__t169 = Get_Data_Unit_unit()
		}
		_unused21_76_168 := __t169
		_ = _unused21_76_168
		__ffi_effect_arg_171 := message_73_164
		__ffi_effect_arg_172 := result_74_165
		_unused154_76_167 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_171, __ffi_effect_arg_172)
		_ = _unused154_76_167
		__local_var_77_173 := Call_Worker_score(changed_7_8)
		message_78_174 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(49)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_77_173))
		result_79_175 := (__local_var_77_173) == (int64(49))
		_ = result_79_175
		__local_var_80_176 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_78_174))
		_ = __local_var_80_176
		var __t179 gopurs_runtime.Value
		if (result_79_175) != (true) {
			__t179 = gopurs_runtime.Apply(__local_var_80_176, gopurs_runtime.Value{})
		} else {
			__t179 = Get_Data_Unit_unit()
		}
		_unused21_81_178 := __t179
		_ = _unused21_81_178
		__ffi_effect_arg_181 := message_78_174
		__ffi_effect_arg_182 := result_79_175
		_unused159_81_177 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_181, __ffi_effect_arg_182)
		_ = _unused159_81_177
		refRd_st_184 := gopurs_runtime.AsEffectRef(originalRef_4_4)
		refRd_st_184.Mu.Lock()
		refRd_val_184 := refRd_st_184.Val
		refRd_st_184.Mu.Unlock()
		preserved_82_183 := refRd_val_184
		__local_var_83_185 := Call_Worker_score(preserved_82_183)
		message_84_186 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(35)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_83_185))
		result_85_187 := (__local_var_83_185) == (int64(35))
		_ = result_85_187
		__local_var_86_188 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_84_186))
		_ = __local_var_86_188
		var __t191 gopurs_runtime.Value
		if (result_85_187) != (true) {
			__t191 = gopurs_runtime.Apply(__local_var_86_188, gopurs_runtime.Value{})
		} else {
			__t191 = Get_Data_Unit_unit()
		}
		_unused21_87_190 := __t191
		_ = _unused21_87_190
		__ffi_effect_arg_193 := message_84_186
		__ffi_effect_arg_194 := result_85_187
		_unused168_87_189 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_193, __ffi_effect_arg_194)
		_ = _unused168_87_189
		message_88_195 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(3)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(other_71_162), "column").IntVal))
		result_89_196 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(other_71_162), "column").IntVal) == (int64(3))
		_ = result_89_196
		__local_var_90_197 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_88_195))
		_ = __local_var_90_197
		var __t200 gopurs_runtime.Value
		if (result_89_196) != (true) {
			__t200 = gopurs_runtime.Apply(__local_var_90_197, gopurs_runtime.Value{})
		} else {
			__t200 = Get_Data_Unit_unit()
		}
		_unused21_91_199 := __t200
		_ = _unused21_91_199
		__ffi_effect_arg_202 := message_88_195
		__ffi_effect_arg_203 := result_89_196
		_unused177_91_198 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_202, __ffi_effect_arg_203)
		_ = _unused177_91_198
		cell_92_204 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(7)))
		retainedRef_93_205 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_keep__2475384899(), gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_0, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "enabled")
		}(original_3_3), gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_1, gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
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
		}(original_3_3), "line"), gopurs_runtime.Value{Type: 9, IntVal: 4153609677, UnsafePtr: unsafe.Pointer((&Constructor_Worker_Payload[gopurs_runtime.Value]{1, cell_92_204}))}), gopurs_runtime.Value{Type: 9, IntVal: 4153609677, UnsafePtr: unsafe.Pointer((&Constructor_Worker_Payload[gopurs_runtime.Value]{1, cell_92_204}))}, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(original_3_3))))
		refRd_st_207 := gopurs_runtime.AsEffectRef(retainedRef_93_205)
		refRd_st_207.Mu.Lock()
		refRd_val_207 := refRd_st_207.Val
		refRd_st_207.Mu.Unlock()
		retained_94_206 := refRd_val_207
		returned_95_208 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Apply(retained_94_206, Get_Data_Unit_unit()))
		_ = returned_95_208
		var __t216 gopurs_runtime.Value
		{
			var __t_tag_210 gopurs_runtime.Value = func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V2
					}
				}
				return gopurs_runtime.RecordGet(_rec, "payload")
			}(returned_95_208)
			_ = __t_tag_210
			if __t_tag_210.Type == 9 && __t_tag_210.IntVal == 4153609677 {
				__t216 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.Int(int64(23)), (*Constructor_Worker_Payload[gopurs_runtime.Value])(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "payload")
				}(returned_95_208).UnsafePtr).V0), gopurs_runtime.Value{})
				goto end_branch_216
			}
		}
		{
			__ffi_effect_arg_212 := "Expected: true\x0aActual:   false"
			_ = Effect_Console_Error_runEffectWorker(__ffi_effect_arg_212)
			__ffi_effect_arg_214 := "Expected: true\x0aActual:   false"
			__ffi_effect_arg_215 := false
			__t216 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_214, __ffi_effect_arg_215)
		}
	end_branch_216:
		_unused221_96_209 := __t216
		_ = _unused221_96_209
		var __t234 gopurs_runtime.Value
		{
			var __t_tag_218 gopurs_runtime.Value = gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "left")
			}(returned_95_208), "note")
			_ = __t_tag_218
			if __t_tag_218.Type == 9 && __t_tag_218.IntVal == 4153609677 {
				refRd_st_220 := gopurs_runtime.AsEffectRef((*Constructor_Worker_Payload[gopurs_runtime.Value])(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "left")
				}(returned_95_208), "note").UnsafePtr).V0)
				refRd_st_220.Mu.Lock()
				refRd_val_220 := refRd_st_220.Val
				refRd_st_220.Mu.Unlock()
				sharedValue_97_219 := refRd_val_220
				message_98_221 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(23)), "\x0aActual:   ", Data_Show_ShowIntImpl(sharedValue_97_219.IntVal))
				result_99_222 := (sharedValue_97_219.IntVal) == (int64(23))
				_ = result_99_222
				__local_var_100_223 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_98_221))
				_ = __local_var_100_223
				var __t225 gopurs_runtime.Value
				if (result_99_222) != (true) {
					__t225 = gopurs_runtime.Apply(__local_var_100_223, gopurs_runtime.Value{})
				} else {
					__t225 = Get_Data_Unit_unit()
				}
				_unused21_101_224 := __t225
				_ = _unused21_101_224
				__ffi_effect_arg_227 := message_98_221
				__ffi_effect_arg_228 := result_99_222
				__t234 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_227, __ffi_effect_arg_228)
				goto end_branch_234
			}
		}
		{
			__ffi_effect_arg_230 := "Expected: true\x0aActual:   false"
			_ = Effect_Console_Error_runEffectWorker(__ffi_effect_arg_230)
			__ffi_effect_arg_232 := "Expected: true\x0aActual:   false"
			__ffi_effect_arg_233 := false
			__t234 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_232, __ffi_effect_arg_233)
		}
	end_branch_234:
		_unused237_97_217 := __t234
		_ = _unused237_97_217
		refRd_st_236 := gopurs_runtime.AsEffectRef(cell_92_204)
		refRd_st_236.Mu.Lock()
		refRd_val_236 := refRd_st_236.Val
		refRd_st_236.Mu.Unlock()
		observed_98_235 := refRd_val_236
		message_99_237 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(23)), "\x0aActual:   ", Data_Show_ShowIntImpl(observed_98_235.IntVal))
		result_100_238 := (observed_98_235.IntVal) == (int64(23))
		_ = result_100_238
		__local_var_101_239 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_99_237))
		_ = __local_var_101_239
		var __t242 gopurs_runtime.Value
		if (result_100_238) != (true) {
			__t242 = gopurs_runtime.Apply(__local_var_101_239, gopurs_runtime.Value{})
		} else {
			__t242 = Get_Data_Unit_unit()
		}
		_unused21_102_241 := __t242
		_ = _unused21_102_241
		__ffi_effect_arg_244 := message_99_237
		__ffi_effect_arg_245 := result_100_238
		_unused246_102_240 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_244, __ffi_effect_arg_245)
		_ = _unused246_102_240
		genericRef_103_246 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(x_103 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_103
		}))
		refRd_st_248 := gopurs_runtime.AsEffectRef(genericRef_103_246)
		refRd_st_248.Mu.Lock()
		refRd_val_248 := refRd_st_248.Val
		refRd_st_248.Mu.Unlock()
		generic_104_247 := refRd_val_248
		roundtrip_105_249 := gopurs_runtime.Apply(Get_Main_echoPayload(), Call_Worker_invoke__1334230857(generic_104_247, gopurs_runtime.RecordShape5(GopursRecordKeys_4d61696e_2, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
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
		__local_var_106_250 := Call_Worker_readColumn__3051834069(roundtrip_105_249)
		message_107_251 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(5)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_106_250))
		result_108_252 := (__local_var_106_250) == (int64(5))
		_ = result_108_252
		__local_var_109_253 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_107_251))
		_ = __local_var_109_253
		var __t256 gopurs_runtime.Value
		if (result_108_252) != (true) {
			__t256 = gopurs_runtime.Apply(__local_var_109_253, gopurs_runtime.Value{})
		} else {
			__t256 = Get_Data_Unit_unit()
		}
		_unused21_110_255 := __t256
		_ = _unused21_110_255
		__ffi_effect_arg_258 := message_107_251
		__ffi_effect_arg_259 := result_108_252
		_unused276_110_254 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_258, __ffi_effect_arg_259)
		_ = _unused276_110_254
		message_111_260 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("retained"), "\x0aActual:   ", Data_Show_ShowStringImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord5 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData5)(_rec.UnsafePtr)
				if (_d.RecordKeys5) == (Get___gopurs_record_keys_Main_1()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "extra")
		}(roundtrip_105_249).StrVal()))
		result_112_261 := (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord5 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData5)(_rec.UnsafePtr)
				if (_d.RecordKeys5) == (Get___gopurs_record_keys_Main_1()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "extra")
		}(roundtrip_105_249).StrVal()) == ("retained")
		_ = result_112_261
		__local_var_113_262 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_111_260))
		_ = __local_var_113_262
		var __t265 gopurs_runtime.Value
		if (result_112_261) != (true) {
			__t265 = gopurs_runtime.Apply(__local_var_113_262, gopurs_runtime.Value{})
		} else {
			__t265 = Get_Data_Unit_unit()
		}
		_unused21_114_264 := __t265
		_ = _unused21_114_264
		__ffi_effect_arg_267 := message_111_260
		__ffi_effect_arg_268 := result_112_261
		_unused283_114_263 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_267, __ffi_effect_arg_268)
		_ = _unused283_114_263
		__ffi_effect_arg_270 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_270)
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

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys4("enabled", "left", "payload", "right")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys4("active", "column", "line", "note")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys5("enabled", "extra", "left", "payload", "right")
