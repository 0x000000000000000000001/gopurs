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
		_ = changed_7_8
		__local_var_8_9 := Call_Worker_score(original_3_3)
		result_9_10 := (__local_var_8_9) == (int64(35))
		_ = result_9_10
		message_10_11 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(35)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_8_9))
		__local_var_11_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_11))
		_ = __local_var_11_12
		var __t15 gopurs_runtime.Value
		if (result_9_10) != (true) {
			__t15 = gopurs_runtime.Apply(__local_var_11_12, gopurs_runtime.Value{})
		} else {
			__t15 = Get_Data_Unit_unit()
		}
		_dollar___unused_12_14 := __t15
		_ = _dollar___unused_12_14
		__ffi_effect_arg_17 := message_10_11
		__ffi_effect_arg_18 := result_9_10
		_dollar___unused_12_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
		_ = _dollar___unused_12_13
		__local_var_13_19 := Call_Worker_score(Call_Worker_makePacket(int64(0)))
		result_14_20 := (__local_var_13_19) == (int64(15))
		_ = result_14_20
		message_15_21 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_13_19))
		__local_var_16_22 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_21))
		_ = __local_var_16_22
		var __t25 gopurs_runtime.Value
		if (result_14_20) != (true) {
			__t25 = gopurs_runtime.Apply(__local_var_16_22, gopurs_runtime.Value{})
		} else {
			__t25 = Get_Data_Unit_unit()
		}
		_dollar___unused_17_24 := __t25
		_ = _dollar___unused_17_24
		__ffi_effect_arg_27 := message_15_21
		__ffi_effect_arg_28 := result_14_20
		_dollar___unused_17_23 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_27, __ffi_effect_arg_28)
		_ = _dollar___unused_17_23
		__local_var_18_29 := Call_Worker_score(changed_7_8)
		result_19_30 := (__local_var_18_29) == (int64(49))
		_ = result_19_30
		message_20_31 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(49)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_18_29))
		__local_var_21_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_31))
		_ = __local_var_21_32
		var __t35 gopurs_runtime.Value
		if (result_19_30) != (true) {
			__t35 = gopurs_runtime.Apply(__local_var_21_32, gopurs_runtime.Value{})
		} else {
			__t35 = Get_Data_Unit_unit()
		}
		_dollar___unused_22_34 := __t35
		_ = _dollar___unused_22_34
		__ffi_effect_arg_37 := message_20_31
		__ffi_effect_arg_38 := result_19_30
		_dollar___unused_22_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
		_ = _dollar___unused_22_33
		result_23_39 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(original_3_3), "column").IntVal) == (int64(5))
		_ = result_23_39
		message_24_40 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(5)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(original_3_3), "column").IntVal))
		__local_var_25_41 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_40))
		_ = __local_var_25_41
		var __t44 gopurs_runtime.Value
		if (result_23_39) != (true) {
			__t44 = gopurs_runtime.Apply(__local_var_25_41, gopurs_runtime.Value{})
		} else {
			__t44 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_43 := __t44
		_ = _dollar___unused_26_43
		__ffi_effect_arg_46 := message_24_40
		__ffi_effect_arg_47 := result_23_39
		_dollar___unused_26_42 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_46, __ffi_effect_arg_47)
		_ = _dollar___unused_26_42
		result_27_48 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(original_3_3), "score").IntVal) == (int64(12))
		_ = result_27_48
		message_28_49 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(12)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(original_3_3), "score").IntVal))
		__local_var_29_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_49))
		_ = __local_var_29_50
		var __t53 gopurs_runtime.Value
		if (result_27_48) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_29_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_52 := __t53
		_ = _dollar___unused_30_52
		__ffi_effect_arg_55 := message_28_49
		__ffi_effect_arg_56 := result_27_48
		_dollar___unused_30_51 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		_ = _dollar___unused_30_51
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
		_dollar___unused_33_61 := __t62
		_ = _dollar___unused_33_61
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
		_dollar___unused_33_60 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_64, __ffi_effect_arg_65)
		_ = _dollar___unused_33_60
		result_34_66 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(changed_7_8), "column").IntVal) == (int64(8))
		_ = result_34_66
		message_35_67 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(8)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(changed_7_8), "column").IntVal))
		__local_var_36_68 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_67))
		_ = __local_var_36_68
		var __t71 gopurs_runtime.Value
		if (result_34_66) != (true) {
			__t71 = gopurs_runtime.Apply(__local_var_36_68, gopurs_runtime.Value{})
		} else {
			__t71 = Get_Data_Unit_unit()
		}
		_dollar___unused_37_70 := __t71
		_ = _dollar___unused_37_70
		__ffi_effect_arg_73 := message_35_67
		__ffi_effect_arg_74 := result_34_66
		_dollar___unused_37_69 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_73, __ffi_effect_arg_74)
		_ = _dollar___unused_37_69
		result_38_75 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "score").IntVal) == (int64(24))
		_ = result_38_75
		message_39_76 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(24)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "score").IntVal))
		__local_var_40_77 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_39_76))
		_ = __local_var_40_77
		var __t80 gopurs_runtime.Value
		if (result_38_75) != (true) {
			__t80 = gopurs_runtime.Apply(__local_var_40_77, gopurs_runtime.Value{})
		} else {
			__t80 = Get_Data_Unit_unit()
		}
		_dollar___unused_41_79 := __t80
		_ = _dollar___unused_41_79
		__ffi_effect_arg_82 := message_39_76
		__ffi_effect_arg_83 := result_38_75
		_dollar___unused_41_78 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_82, __ffi_effect_arg_83)
		_ = _dollar___unused_41_78
		result_42_84 := ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "enabled")
		}(changed_7_8).IntVal) != (0)) != (true)
		_ = result_42_84
		var __t86 string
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
				__t86 = "Expected: false\x0aActual:   true"
				goto end_branch_86
			}
		}
		{
			__t86 = "Expected: false\x0aActual:   false"
		}
	end_branch_86:
		message_43_85 := __t86
		__local_var_44_87 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_85))
		_ = __local_var_44_87
		var __t90 gopurs_runtime.Value
		if (result_42_84) != (true) {
			__t90 = gopurs_runtime.Apply(__local_var_44_87, gopurs_runtime.Value{})
		} else {
			__t90 = Get_Data_Unit_unit()
		}
		_dollar___unused_45_89 := __t90
		_ = _dollar___unused_45_89
		__ffi_effect_arg_92 := message_43_85
		__ffi_effect_arg_93 := result_42_84
		_dollar___unused_45_88 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_92, __ffi_effect_arg_93)
		_ = _dollar___unused_45_88
		result_46_94 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "label").StrVal()) == ("keep")
		_ = result_46_94
		message_47_95 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("keep"), "\x0aActual:   ", Data_Show_ShowStringImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "label").StrVal()))
		__local_var_48_96 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_95))
		_ = __local_var_48_96
		var __t99 gopurs_runtime.Value
		if (result_46_94) != (true) {
			__t99 = gopurs_runtime.Apply(__local_var_48_96, gopurs_runtime.Value{})
		} else {
			__t99 = Get_Data_Unit_unit()
		}
		_dollar___unused_49_98 := __t99
		_ = _dollar___unused_49_98
		__ffi_effect_arg_101 := message_47_95
		__ffi_effect_arg_102 := result_46_94
		_dollar___unused_49_97 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_101, __ffi_effect_arg_102)
		_ = _dollar___unused_49_97
		savedRef_50_103 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_keep__3447480899(), changed_7_8))
		refRd_st_105 := gopurs_runtime.AsEffectRef(savedRef_50_103)
		refRd_st_105.Mu.Lock()
		refRd_val_105 := refRd_st_105.Val
		refRd_st_105.Mu.Unlock()
		saved_51_104 := refRd_val_105
		echoed_52_106 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Apply(saved_51_104, Get_Data_Unit_unit()))
		__local_var_53_107 := Call_Worker_score(echoed_52_106)
		result_54_108 := (__local_var_53_107) == (int64(49))
		_ = result_54_108
		message_55_109 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(49)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_53_107))
		__local_var_56_110 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_55_109))
		_ = __local_var_56_110
		var __t113 gopurs_runtime.Value
		if (result_54_108) != (true) {
			__t113 = gopurs_runtime.Apply(__local_var_56_110, gopurs_runtime.Value{})
		} else {
			__t113 = Get_Data_Unit_unit()
		}
		_dollar___unused_57_112 := __t113
		_ = _dollar___unused_57_112
		__ffi_effect_arg_115 := message_55_109
		__ffi_effect_arg_116 := result_54_108
		_dollar___unused_57_111 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_115, __ffi_effect_arg_116)
		_ = _dollar___unused_57_111
		__local_var_58_117 := Call_Worker_readColumn__939769914(echoed_52_106)
		result_59_118 := (__local_var_58_117) == (int64(8))
		_ = result_59_118
		message_60_119 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(8)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_58_117))
		__local_var_61_120 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_119))
		_ = __local_var_61_120
		var __t123 gopurs_runtime.Value
		if (result_59_118) != (true) {
			__t123 = gopurs_runtime.Apply(__local_var_61_120, gopurs_runtime.Value{})
		} else {
			__t123 = Get_Data_Unit_unit()
		}
		_dollar___unused_62_122 := __t123
		_ = _dollar___unused_62_122
		__ffi_effect_arg_125 := message_60_119
		__ffi_effect_arg_126 := result_59_118
		_dollar___unused_62_121 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_125, __ffi_effect_arg_126)
		_ = _dollar___unused_62_121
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
		_dollar___unused_65_131 := __t132
		_ = _dollar___unused_65_131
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
		_dollar___unused_65_130 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_134, __ffi_effect_arg_135)
		_ = _dollar___unused_65_130
		result_66_136 := ((gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(echoed_52_106), "active").IntVal) != (0)) != (true)
		_ = result_66_136
		var __t138 string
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
				__t138 = "Expected: false\x0aActual:   true"
				goto end_branch_138
			}
		}
		{
			__t138 = "Expected: false\x0aActual:   false"
		}
	end_branch_138:
		message_67_137 := __t138
		__local_var_68_139 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_67_137))
		_ = __local_var_68_139
		var __t142 gopurs_runtime.Value
		if (result_66_136) != (true) {
			__t142 = gopurs_runtime.Apply(__local_var_68_139, gopurs_runtime.Value{})
		} else {
			__t142 = Get_Data_Unit_unit()
		}
		_dollar___unused_69_141 := __t142
		_ = _dollar___unused_69_141
		__ffi_effect_arg_144 := message_67_137
		__ffi_effect_arg_145 := result_66_136
		_dollar___unused_69_140 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_144, __ffi_effect_arg_145)
		_ = _dollar___unused_69_140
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
				result_70_148 := ((*Constructor_Worker_Payload[gopurs_runtime.Value])(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "left")
				}(echoed_52_106), "note").UnsafePtr).V0.IntVal) == (int64(6))
				_ = result_70_148
				message_71_149 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(6)), "\x0aActual:   ", Data_Show_ShowIntImpl((*Constructor_Worker_Payload[gopurs_runtime.Value])(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "left")
				}(echoed_52_106), "note").UnsafePtr).V0.IntVal))
				__local_var_72_150 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_71_149))
				_ = __local_var_72_150
				var __t152 gopurs_runtime.Value
				if (result_70_148) != (true) {
					__t152 = gopurs_runtime.Apply(__local_var_72_150, gopurs_runtime.Value{})
				} else {
					__t152 = Get_Data_Unit_unit()
				}
				_dollar___unused_73_151 := __t152
				_ = _dollar___unused_73_151
				__ffi_effect_arg_154 := message_71_149
				__ffi_effect_arg_155 := result_70_148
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
		_dollar___unused_70_146 := __t161
		_ = _dollar___unused_70_146
		other_71_162 := Call_Worker_invoke(gopurs_runtime.Apply(Get_Worker_advance(), gopurs_runtime.Int(int64(-2))), original_3_3)
		__local_var_72_163 := Call_Worker_score(other_71_162)
		result_73_164 := (__local_var_72_163) == (int64(39))
		_ = result_73_164
		message_74_165 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(39)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_72_163))
		__local_var_75_166 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_74_165))
		_ = __local_var_75_166
		var __t169 gopurs_runtime.Value
		if (result_73_164) != (true) {
			__t169 = gopurs_runtime.Apply(__local_var_75_166, gopurs_runtime.Value{})
		} else {
			__t169 = Get_Data_Unit_unit()
		}
		_dollar___unused_76_168 := __t169
		_ = _dollar___unused_76_168
		__ffi_effect_arg_171 := message_74_165
		__ffi_effect_arg_172 := result_73_164
		_dollar___unused_76_167 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_171, __ffi_effect_arg_172)
		_ = _dollar___unused_76_167
		__local_var_77_173 := Call_Worker_score(changed_7_8)
		result_78_174 := (__local_var_77_173) == (int64(49))
		_ = result_78_174
		message_79_175 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(49)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_77_173))
		__local_var_80_176 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_79_175))
		_ = __local_var_80_176
		var __t179 gopurs_runtime.Value
		if (result_78_174) != (true) {
			__t179 = gopurs_runtime.Apply(__local_var_80_176, gopurs_runtime.Value{})
		} else {
			__t179 = Get_Data_Unit_unit()
		}
		_dollar___unused_81_178 := __t179
		_ = _dollar___unused_81_178
		__ffi_effect_arg_181 := message_79_175
		__ffi_effect_arg_182 := result_78_174
		_dollar___unused_81_177 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_181, __ffi_effect_arg_182)
		_ = _dollar___unused_81_177
		refRd_st_184 := gopurs_runtime.AsEffectRef(originalRef_4_4)
		refRd_st_184.Mu.Lock()
		refRd_val_184 := refRd_st_184.Val
		refRd_st_184.Mu.Unlock()
		preserved_82_183 := refRd_val_184
		__local_var_83_185 := Call_Worker_score(preserved_82_183)
		result_84_186 := (__local_var_83_185) == (int64(35))
		_ = result_84_186
		message_85_187 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(35)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_83_185))
		__local_var_86_188 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_85_187))
		_ = __local_var_86_188
		var __t191 gopurs_runtime.Value
		if (result_84_186) != (true) {
			__t191 = gopurs_runtime.Apply(__local_var_86_188, gopurs_runtime.Value{})
		} else {
			__t191 = Get_Data_Unit_unit()
		}
		_dollar___unused_87_190 := __t191
		_ = _dollar___unused_87_190
		__ffi_effect_arg_193 := message_85_187
		__ffi_effect_arg_194 := result_84_186
		_dollar___unused_87_189 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_193, __ffi_effect_arg_194)
		_ = _dollar___unused_87_189
		result_88_195 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(other_71_162), "column").IntVal) == (int64(3))
		_ = result_88_195
		message_89_196 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(3)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(other_71_162), "column").IntVal))
		__local_var_90_197 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_89_196))
		_ = __local_var_90_197
		var __t200 gopurs_runtime.Value
		if (result_88_195) != (true) {
			__t200 = gopurs_runtime.Apply(__local_var_90_197, gopurs_runtime.Value{})
		} else {
			__t200 = Get_Data_Unit_unit()
		}
		_dollar___unused_91_199 := __t200
		_ = _dollar___unused_91_199
		__ffi_effect_arg_202 := message_89_196
		__ffi_effect_arg_203 := result_88_195
		_dollar___unused_91_198 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_202, __ffi_effect_arg_203)
		_ = _dollar___unused_91_198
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
		_dollar___unused_96_209 := __t216
		_ = _dollar___unused_96_209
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
				result_98_221 := (sharedValue_97_219.IntVal) == (int64(23))
				_ = result_98_221
				message_99_222 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(23)), "\x0aActual:   ", Data_Show_ShowIntImpl(sharedValue_97_219.IntVal))
				__local_var_100_223 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_99_222))
				_ = __local_var_100_223
				var __t225 gopurs_runtime.Value
				if (result_98_221) != (true) {
					__t225 = gopurs_runtime.Apply(__local_var_100_223, gopurs_runtime.Value{})
				} else {
					__t225 = Get_Data_Unit_unit()
				}
				_dollar___unused_101_224 := __t225
				_ = _dollar___unused_101_224
				__ffi_effect_arg_227 := message_99_222
				__ffi_effect_arg_228 := result_98_221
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
		_dollar___unused_97_217 := __t234
		_ = _dollar___unused_97_217
		refRd_st_236 := gopurs_runtime.AsEffectRef(cell_92_204)
		refRd_st_236.Mu.Lock()
		refRd_val_236 := refRd_st_236.Val
		refRd_st_236.Mu.Unlock()
		observed_98_235 := refRd_val_236
		result_99_237 := (observed_98_235.IntVal) == (int64(23))
		_ = result_99_237
		message_100_238 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(23)), "\x0aActual:   ", Data_Show_ShowIntImpl(observed_98_235.IntVal))
		__local_var_101_239 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_100_238))
		_ = __local_var_101_239
		var __t242 gopurs_runtime.Value
		if (result_99_237) != (true) {
			__t242 = gopurs_runtime.Apply(__local_var_101_239, gopurs_runtime.Value{})
		} else {
			__t242 = Get_Data_Unit_unit()
		}
		_dollar___unused_102_241 := __t242
		_ = _dollar___unused_102_241
		__ffi_effect_arg_244 := message_100_238
		__ffi_effect_arg_245 := result_99_237
		_dollar___unused_102_240 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_244, __ffi_effect_arg_245)
		_ = _dollar___unused_102_240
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
		__local_var_106_250 := Call_Worker_readColumn__3384532789(roundtrip_105_249)
		result_107_251 := (__local_var_106_250) == (int64(5))
		_ = result_107_251
		message_108_252 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(5)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_106_250))
		__local_var_109_253 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_108_252))
		_ = __local_var_109_253
		var __t256 gopurs_runtime.Value
		if (result_107_251) != (true) {
			__t256 = gopurs_runtime.Apply(__local_var_109_253, gopurs_runtime.Value{})
		} else {
			__t256 = Get_Data_Unit_unit()
		}
		_dollar___unused_110_255 := __t256
		_ = _dollar___unused_110_255
		__ffi_effect_arg_258 := message_108_252
		__ffi_effect_arg_259 := result_107_251
		_dollar___unused_110_254 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_258, __ffi_effect_arg_259)
		_ = _dollar___unused_110_254
		result_111_260 := (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord5 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData5)(_rec.UnsafePtr)
				if (_d.RecordKeys5) == (Get___gopurs_record_keys_Main_1()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "extra")
		}(roundtrip_105_249).StrVal()) == ("retained")
		_ = result_111_260
		message_112_261 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("retained"), "\x0aActual:   ", Data_Show_ShowStringImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord5 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData5)(_rec.UnsafePtr)
				if (_d.RecordKeys5) == (Get___gopurs_record_keys_Main_1()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "extra")
		}(roundtrip_105_249).StrVal()))
		__local_var_113_262 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_112_261))
		_ = __local_var_113_262
		var __t265 gopurs_runtime.Value
		if (result_111_260) != (true) {
			__t265 = gopurs_runtime.Apply(__local_var_113_262, gopurs_runtime.Value{})
		} else {
			__t265 = Get_Data_Unit_unit()
		}
		_dollar___unused_114_264 := __t265
		_ = _dollar___unused_114_264
		__ffi_effect_arg_267 := message_112_261
		__ffi_effect_arg_268 := result_111_260
		_dollar___unused_114_263 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_267, __ffi_effect_arg_268)
		_ = _dollar___unused_114_263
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
