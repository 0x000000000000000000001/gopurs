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
		_dollar___unused_12_13 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_10_11), gopurs_runtime.Bool(result_9_10), gopurs_runtime.Value{})
		_ = _dollar___unused_12_13
		__local_var_13_16 := Call_Worker_score(Call_Worker_makePacket(int64(0)))
		result_14_17 := (__local_var_13_16) == (int64(15))
		_ = result_14_17
		message_15_18 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_13_16))
		__local_var_16_19 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_18))
		_ = __local_var_16_19
		var __t22 gopurs_runtime.Value
		if (result_14_17) != (true) {
			__t22 = gopurs_runtime.Apply(__local_var_16_19, gopurs_runtime.Value{})
		} else {
			__t22 = Get_Data_Unit_unit()
		}
		_dollar___unused_17_21 := __t22
		_ = _dollar___unused_17_21
		_dollar___unused_17_20 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_15_18), gopurs_runtime.Bool(result_14_17), gopurs_runtime.Value{})
		_ = _dollar___unused_17_20
		__local_var_18_23 := Call_Worker_score(changed_7_8)
		result_19_24 := (__local_var_18_23) == (int64(49))
		_ = result_19_24
		message_20_25 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(49)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_18_23))
		__local_var_21_26 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_25))
		_ = __local_var_21_26
		var __t29 gopurs_runtime.Value
		if (result_19_24) != (true) {
			__t29 = gopurs_runtime.Apply(__local_var_21_26, gopurs_runtime.Value{})
		} else {
			__t29 = Get_Data_Unit_unit()
		}
		_dollar___unused_22_28 := __t29
		_ = _dollar___unused_22_28
		_dollar___unused_22_27 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_20_25), gopurs_runtime.Bool(result_19_24), gopurs_runtime.Value{})
		_ = _dollar___unused_22_27
		result_23_30 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(original_3_3), "column").IntVal) == (int64(5))
		_ = result_23_30
		message_24_31 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(5)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(original_3_3), "column").IntVal))
		__local_var_25_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_31))
		_ = __local_var_25_32
		var __t35 gopurs_runtime.Value
		if (result_23_30) != (true) {
			__t35 = gopurs_runtime.Apply(__local_var_25_32, gopurs_runtime.Value{})
		} else {
			__t35 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_34 := __t35
		_ = _dollar___unused_26_34
		_dollar___unused_26_33 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_24_31), gopurs_runtime.Bool(result_23_30), gopurs_runtime.Value{})
		_ = _dollar___unused_26_33
		result_27_36 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(original_3_3), "score").IntVal) == (int64(12))
		_ = result_27_36
		message_28_37 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(12)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(original_3_3), "score").IntVal))
		__local_var_29_38 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_37))
		_ = __local_var_29_38
		var __t41 gopurs_runtime.Value
		if (result_27_36) != (true) {
			__t41 = gopurs_runtime.Apply(__local_var_29_38, gopurs_runtime.Value{})
		} else {
			__t41 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_40 := __t41
		_ = _dollar___unused_30_40
		_dollar___unused_30_39 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_37), gopurs_runtime.Bool(result_27_36), gopurs_runtime.Value{})
		_ = _dollar___unused_30_39
		var __t43 string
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
				__t43 = "Expected: true\x0aActual:   true"
				goto end_branch_43
			}
		}
		{
			__t43 = "Expected: true\x0aActual:   false"
		}
	end_branch_43:
		message_31_42 := __t43
		__local_var_32_44 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_42))
		_ = __local_var_32_44
		var __t47 gopurs_runtime.Value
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
				__t47 = gopurs_runtime.Apply(__local_var_32_44, gopurs_runtime.Value{})
				goto end_branch_47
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
				__t47 = Get_Data_Unit_unit()
				goto end_branch_47
			}
		}
		{
			__t47 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_47:
		_dollar___unused_33_46 := __t47
		_ = _dollar___unused_33_46
		_dollar___unused_33_45 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_31_42), gopurs_runtime.Bool((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "enabled")
		}(original_3_3).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_33_45
		result_34_48 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(changed_7_8), "column").IntVal) == (int64(8))
		_ = result_34_48
		message_35_49 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(8)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(changed_7_8), "column").IntVal))
		__local_var_36_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_49))
		_ = __local_var_36_50
		var __t53 gopurs_runtime.Value
		if (result_34_48) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_36_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_dollar___unused_37_52 := __t53
		_ = _dollar___unused_37_52
		_dollar___unused_37_51 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_35_49), gopurs_runtime.Bool(result_34_48), gopurs_runtime.Value{})
		_ = _dollar___unused_37_51
		result_38_54 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "score").IntVal) == (int64(24))
		_ = result_38_54
		message_39_55 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(24)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "score").IntVal))
		__local_var_40_56 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_39_55))
		_ = __local_var_40_56
		var __t59 gopurs_runtime.Value
		if (result_38_54) != (true) {
			__t59 = gopurs_runtime.Apply(__local_var_40_56, gopurs_runtime.Value{})
		} else {
			__t59 = Get_Data_Unit_unit()
		}
		_dollar___unused_41_58 := __t59
		_ = _dollar___unused_41_58
		_dollar___unused_41_57 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_39_55), gopurs_runtime.Bool(result_38_54), gopurs_runtime.Value{})
		_ = _dollar___unused_41_57
		result_42_60 := ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "enabled")
		}(changed_7_8).IntVal) != (0)) != (true)
		_ = result_42_60
		var __t62 string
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
				__t62 = "Expected: false\x0aActual:   true"
				goto end_branch_62
			}
		}
		{
			__t62 = "Expected: false\x0aActual:   false"
		}
	end_branch_62:
		message_43_61 := __t62
		__local_var_44_63 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_61))
		_ = __local_var_44_63
		var __t66 gopurs_runtime.Value
		if (result_42_60) != (true) {
			__t66 = gopurs_runtime.Apply(__local_var_44_63, gopurs_runtime.Value{})
		} else {
			__t66 = Get_Data_Unit_unit()
		}
		_dollar___unused_45_65 := __t66
		_ = _dollar___unused_45_65
		_dollar___unused_45_64 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_43_61), gopurs_runtime.Bool(result_42_60), gopurs_runtime.Value{})
		_ = _dollar___unused_45_64
		result_46_67 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "label").StrVal()) == ("keep")
		_ = result_46_67
		message_47_68 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("keep"), "\x0aActual:   ", Data_Show_ShowStringImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(changed_7_8), "label").StrVal()))
		__local_var_48_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_68))
		_ = __local_var_48_69
		var __t72 gopurs_runtime.Value
		if (result_46_67) != (true) {
			__t72 = gopurs_runtime.Apply(__local_var_48_69, gopurs_runtime.Value{})
		} else {
			__t72 = Get_Data_Unit_unit()
		}
		_dollar___unused_49_71 := __t72
		_ = _dollar___unused_49_71
		_dollar___unused_49_70 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_47_68), gopurs_runtime.Bool(result_46_67), gopurs_runtime.Value{})
		_ = _dollar___unused_49_70
		savedRef_50_73 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_keep__3447480899(), changed_7_8))
		refRd_st_75 := gopurs_runtime.AsEffectRef(savedRef_50_73)
		refRd_st_75.Mu.Lock()
		refRd_val_75 := refRd_st_75.Val
		refRd_st_75.Mu.Unlock()
		saved_51_74 := refRd_val_75
		echoed_52_76 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Apply(saved_51_74, Get_Data_Unit_unit()))
		__local_var_53_77 := Call_Worker_score(echoed_52_76)
		result_54_78 := (__local_var_53_77) == (int64(49))
		_ = result_54_78
		message_55_79 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(49)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_53_77))
		__local_var_56_80 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_55_79))
		_ = __local_var_56_80
		var __t83 gopurs_runtime.Value
		if (result_54_78) != (true) {
			__t83 = gopurs_runtime.Apply(__local_var_56_80, gopurs_runtime.Value{})
		} else {
			__t83 = Get_Data_Unit_unit()
		}
		_dollar___unused_57_82 := __t83
		_ = _dollar___unused_57_82
		_dollar___unused_57_81 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_55_79), gopurs_runtime.Bool(result_54_78), gopurs_runtime.Value{})
		_ = _dollar___unused_57_81
		__local_var_58_84 := Call_Worker_readColumn__939769914(echoed_52_76)
		result_59_85 := (__local_var_58_84) == (int64(8))
		_ = result_59_85
		message_60_86 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(8)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_58_84))
		__local_var_61_87 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_86))
		_ = __local_var_61_87
		var __t90 gopurs_runtime.Value
		if (result_59_85) != (true) {
			__t90 = gopurs_runtime.Apply(__local_var_61_87, gopurs_runtime.Value{})
		} else {
			__t90 = Get_Data_Unit_unit()
		}
		_dollar___unused_62_89 := __t90
		_ = _dollar___unused_62_89
		_dollar___unused_62_88 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_60_86), gopurs_runtime.Bool(result_59_85), gopurs_runtime.Value{})
		_ = _dollar___unused_62_88
		var __t92 string
		{
			if (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "left")
			}(echoed_52_76), "active").IntVal) != (0) {
				__t92 = "Expected: true\x0aActual:   true"
				goto end_branch_92
			}
		}
		{
			__t92 = "Expected: true\x0aActual:   false"
		}
	end_branch_92:
		message_63_91 := __t92
		__local_var_64_93 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_63_91))
		_ = __local_var_64_93
		var __t96 gopurs_runtime.Value
		{
			if ((gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "left")
			}(echoed_52_76), "active").IntVal) != (0)) != (true) {
				__t96 = gopurs_runtime.Apply(__local_var_64_93, gopurs_runtime.Value{})
				goto end_branch_96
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
			}(echoed_52_76), "active").IntVal) != (0) {
				__t96 = Get_Data_Unit_unit()
				goto end_branch_96
			}
		}
		{
			__t96 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_96:
		_dollar___unused_65_95 := __t96
		_ = _dollar___unused_65_95
		_dollar___unused_65_94 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_63_91), gopurs_runtime.Bool((gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(echoed_52_76), "active").IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_65_94
		result_66_97 := ((gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(echoed_52_76), "active").IntVal) != (0)) != (true)
		_ = result_66_97
		var __t99 string
		{
			if (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V3
					}
				}
				return gopurs_runtime.RecordGet(_rec, "right")
			}(echoed_52_76), "active").IntVal) != (0) {
				__t99 = "Expected: false\x0aActual:   true"
				goto end_branch_99
			}
		}
		{
			__t99 = "Expected: false\x0aActual:   false"
		}
	end_branch_99:
		message_67_98 := __t99
		__local_var_68_100 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_67_98))
		_ = __local_var_68_100
		var __t103 gopurs_runtime.Value
		if (result_66_97) != (true) {
			__t103 = gopurs_runtime.Apply(__local_var_68_100, gopurs_runtime.Value{})
		} else {
			__t103 = Get_Data_Unit_unit()
		}
		_dollar___unused_69_102 := __t103
		_ = _dollar___unused_69_102
		_dollar___unused_69_101 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_67_98), gopurs_runtime.Bool(result_66_97), gopurs_runtime.Value{})
		_ = _dollar___unused_69_101
		var __t112 gopurs_runtime.Value
		{
			var __t_tag_106 gopurs_runtime.Value = gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "left")
			}(echoed_52_76), "note")
			_ = __t_tag_106
			if __t_tag_106.Type == 9 && __t_tag_106.IntVal == 4153609677 {
				result_70_107 := ((*Constructor_Worker_Payload[gopurs_runtime.Value])(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "left")
				}(echoed_52_76), "note").UnsafePtr).V0.IntVal) == (int64(6))
				_ = result_70_107
				message_71_108 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(6)), "\x0aActual:   ", Data_Show_ShowIntImpl((*Constructor_Worker_Payload[gopurs_runtime.Value])(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "left")
				}(echoed_52_76), "note").UnsafePtr).V0.IntVal))
				__local_var_72_109 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_71_108))
				_ = __local_var_72_109
				var __t111 gopurs_runtime.Value
				if (result_70_107) != (true) {
					__t111 = gopurs_runtime.Apply(__local_var_72_109, gopurs_runtime.Value{})
				} else {
					__t111 = Get_Data_Unit_unit()
				}
				_dollar___unused_73_110 := __t111
				_ = _dollar___unused_73_110
				__t112 = gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_71_108), gopurs_runtime.Bool(result_70_107), gopurs_runtime.Value{})
				goto end_branch_112
			}
		}
		{
			_dollar___unused_70_105 := gopurs_runtime.Apply2(Get_Effect_Console_error(), gopurs_runtime.StrWithCodeUnits("Expected: true\x0aActual:   false", 30), gopurs_runtime.Value{})
			_ = _dollar___unused_70_105
			__t112 = gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("Expected: true\x0aActual:   false", 30), gopurs_runtime.Bool(false), gopurs_runtime.Value{})
		}
	end_branch_112:
		_dollar___unused_70_104 := __t112
		_ = _dollar___unused_70_104
		other_71_113 := Call_Worker_invoke(gopurs_runtime.Apply(Get_Worker_advance(), gopurs_runtime.Int(int64(-2))), original_3_3)
		__local_var_72_114 := Call_Worker_score(other_71_113)
		result_73_115 := (__local_var_72_114) == (int64(39))
		_ = result_73_115
		message_74_116 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(39)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_72_114))
		__local_var_75_117 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_74_116))
		_ = __local_var_75_117
		var __t120 gopurs_runtime.Value
		if (result_73_115) != (true) {
			__t120 = gopurs_runtime.Apply(__local_var_75_117, gopurs_runtime.Value{})
		} else {
			__t120 = Get_Data_Unit_unit()
		}
		_dollar___unused_76_119 := __t120
		_ = _dollar___unused_76_119
		_dollar___unused_76_118 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_74_116), gopurs_runtime.Bool(result_73_115), gopurs_runtime.Value{})
		_ = _dollar___unused_76_118
		__local_var_77_121 := Call_Worker_score(changed_7_8)
		result_78_122 := (__local_var_77_121) == (int64(49))
		_ = result_78_122
		message_79_123 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(49)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_77_121))
		__local_var_80_124 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_79_123))
		_ = __local_var_80_124
		var __t127 gopurs_runtime.Value
		if (result_78_122) != (true) {
			__t127 = gopurs_runtime.Apply(__local_var_80_124, gopurs_runtime.Value{})
		} else {
			__t127 = Get_Data_Unit_unit()
		}
		_dollar___unused_81_126 := __t127
		_ = _dollar___unused_81_126
		_dollar___unused_81_125 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_79_123), gopurs_runtime.Bool(result_78_122), gopurs_runtime.Value{})
		_ = _dollar___unused_81_125
		refRd_st_129 := gopurs_runtime.AsEffectRef(originalRef_4_4)
		refRd_st_129.Mu.Lock()
		refRd_val_129 := refRd_st_129.Val
		refRd_st_129.Mu.Unlock()
		preserved_82_128 := refRd_val_129
		__local_var_83_130 := Call_Worker_score(preserved_82_128)
		result_84_131 := (__local_var_83_130) == (int64(35))
		_ = result_84_131
		message_85_132 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(35)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_83_130))
		__local_var_86_133 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_85_132))
		_ = __local_var_86_133
		var __t136 gopurs_runtime.Value
		if (result_84_131) != (true) {
			__t136 = gopurs_runtime.Apply(__local_var_86_133, gopurs_runtime.Value{})
		} else {
			__t136 = Get_Data_Unit_unit()
		}
		_dollar___unused_87_135 := __t136
		_ = _dollar___unused_87_135
		_dollar___unused_87_134 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_85_132), gopurs_runtime.Bool(result_84_131), gopurs_runtime.Value{})
		_ = _dollar___unused_87_134
		result_88_137 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(other_71_113), "column").IntVal) == (int64(3))
		_ = result_88_137
		message_89_138 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(3)), "\x0aActual:   ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "left")
		}(other_71_113), "column").IntVal))
		__local_var_90_139 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_89_138))
		_ = __local_var_90_139
		var __t142 gopurs_runtime.Value
		if (result_88_137) != (true) {
			__t142 = gopurs_runtime.Apply(__local_var_90_139, gopurs_runtime.Value{})
		} else {
			__t142 = Get_Data_Unit_unit()
		}
		_dollar___unused_91_141 := __t142
		_ = _dollar___unused_91_141
		_dollar___unused_91_140 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_89_138), gopurs_runtime.Bool(result_88_137), gopurs_runtime.Value{})
		_ = _dollar___unused_91_140
		cell_92_143 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(7)))
		retainedRef_93_144 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_keep__2475384899(), gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_0, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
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
		}(original_3_3), "line"), gopurs_runtime.Value{Type: 9, IntVal: 4153609677, UnsafePtr: unsafe.Pointer((&Constructor_Worker_Payload[gopurs_runtime.Value]{1, cell_92_143}))}), gopurs_runtime.Value{Type: 9, IntVal: 4153609677, UnsafePtr: unsafe.Pointer((&Constructor_Worker_Payload[gopurs_runtime.Value]{1, cell_92_143}))}, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V3
				}
			}
			return gopurs_runtime.RecordGet(_rec, "right")
		}(original_3_3))))
		refRd_st_146 := gopurs_runtime.AsEffectRef(retainedRef_93_144)
		refRd_st_146.Mu.Lock()
		refRd_val_146 := refRd_st_146.Val
		refRd_st_146.Mu.Unlock()
		retained_94_145 := refRd_val_146
		returned_95_147 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Apply(retained_94_145, Get_Data_Unit_unit()))
		_ = returned_95_147
		var __t151 gopurs_runtime.Value
		{
			var __t_tag_150 gopurs_runtime.Value = func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V2
					}
				}
				return gopurs_runtime.RecordGet(_rec, "payload")
			}(returned_95_147)
			_ = __t_tag_150
			if __t_tag_150.Type == 9 && __t_tag_150.IntVal == 4153609677 {
				__t151 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.Int(int64(23)), (*Constructor_Worker_Payload[gopurs_runtime.Value])(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "payload")
				}(returned_95_147).UnsafePtr).V0), gopurs_runtime.Value{})
				goto end_branch_151
			}
		}
		{
			_dollar___unused_96_149 := gopurs_runtime.Apply2(Get_Effect_Console_error(), gopurs_runtime.StrWithCodeUnits("Expected: true\x0aActual:   false", 30), gopurs_runtime.Value{})
			_ = _dollar___unused_96_149
			__t151 = gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("Expected: true\x0aActual:   false", 30), gopurs_runtime.Bool(false), gopurs_runtime.Value{})
		}
	end_branch_151:
		_dollar___unused_96_148 := __t151
		_ = _dollar___unused_96_148
		var __t162 gopurs_runtime.Value
		{
			var __t_tag_154 gopurs_runtime.Value = gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
					if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "left")
			}(returned_95_147), "note")
			_ = __t_tag_154
			if __t_tag_154.Type == 9 && __t_tag_154.IntVal == 4153609677 {
				refRd_st_156 := gopurs_runtime.AsEffectRef((*Constructor_Worker_Payload[gopurs_runtime.Value])(gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "left")
				}(returned_95_147), "note").UnsafePtr).V0)
				refRd_st_156.Mu.Lock()
				refRd_val_156 := refRd_st_156.Val
				refRd_st_156.Mu.Unlock()
				sharedValue_97_155 := refRd_val_156
				result_98_157 := (sharedValue_97_155.IntVal) == (int64(23))
				_ = result_98_157
				message_99_158 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(23)), "\x0aActual:   ", Data_Show_ShowIntImpl(sharedValue_97_155.IntVal))
				__local_var_100_159 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_99_158))
				_ = __local_var_100_159
				var __t161 gopurs_runtime.Value
				if (result_98_157) != (true) {
					__t161 = gopurs_runtime.Apply(__local_var_100_159, gopurs_runtime.Value{})
				} else {
					__t161 = Get_Data_Unit_unit()
				}
				_dollar___unused_101_160 := __t161
				_ = _dollar___unused_101_160
				__t162 = gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_99_158), gopurs_runtime.Bool(result_98_157), gopurs_runtime.Value{})
				goto end_branch_162
			}
		}
		{
			_dollar___unused_97_153 := gopurs_runtime.Apply2(Get_Effect_Console_error(), gopurs_runtime.StrWithCodeUnits("Expected: true\x0aActual:   false", 30), gopurs_runtime.Value{})
			_ = _dollar___unused_97_153
			__t162 = gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("Expected: true\x0aActual:   false", 30), gopurs_runtime.Bool(false), gopurs_runtime.Value{})
		}
	end_branch_162:
		_dollar___unused_97_152 := __t162
		_ = _dollar___unused_97_152
		refRd_st_164 := gopurs_runtime.AsEffectRef(cell_92_143)
		refRd_st_164.Mu.Lock()
		refRd_val_164 := refRd_st_164.Val
		refRd_st_164.Mu.Unlock()
		observed_98_163 := refRd_val_164
		result_99_165 := (observed_98_163.IntVal) == (int64(23))
		_ = result_99_165
		message_100_166 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(23)), "\x0aActual:   ", Data_Show_ShowIntImpl(observed_98_163.IntVal))
		__local_var_101_167 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_100_166))
		_ = __local_var_101_167
		var __t170 gopurs_runtime.Value
		if (result_99_165) != (true) {
			__t170 = gopurs_runtime.Apply(__local_var_101_167, gopurs_runtime.Value{})
		} else {
			__t170 = Get_Data_Unit_unit()
		}
		_dollar___unused_102_169 := __t170
		_ = _dollar___unused_102_169
		_dollar___unused_102_168 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_100_166), gopurs_runtime.Bool(result_99_165), gopurs_runtime.Value{})
		_ = _dollar___unused_102_168
		genericRef_103_171 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(x_103 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_103
		}))
		refRd_st_173 := gopurs_runtime.AsEffectRef(genericRef_103_171)
		refRd_st_173.Mu.Lock()
		refRd_val_173 := refRd_st_173.Val
		refRd_st_173.Mu.Unlock()
		generic_104_172 := refRd_val_173
		roundtrip_105_174 := gopurs_runtime.Apply(Get_Main_echoPayload(), Call_Worker_invoke__1334230857(generic_104_172, gopurs_runtime.RecordShape5(GopursRecordKeys_4d61696e_2, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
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
		__local_var_106_175 := Call_Worker_readColumn__3384532789(roundtrip_105_174)
		result_107_176 := (__local_var_106_175) == (int64(5))
		_ = result_107_176
		message_108_177 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(5)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_106_175))
		__local_var_109_178 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_108_177))
		_ = __local_var_109_178
		var __t181 gopurs_runtime.Value
		if (result_107_176) != (true) {
			__t181 = gopurs_runtime.Apply(__local_var_109_178, gopurs_runtime.Value{})
		} else {
			__t181 = Get_Data_Unit_unit()
		}
		_dollar___unused_110_180 := __t181
		_ = _dollar___unused_110_180
		_dollar___unused_110_179 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_108_177), gopurs_runtime.Bool(result_107_176), gopurs_runtime.Value{})
		_ = _dollar___unused_110_179
		result_111_182 := (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord5 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData5)(_rec.UnsafePtr)
				if (_d.RecordKeys5) == (Get___gopurs_record_keys_Main_1()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "extra")
		}(roundtrip_105_174).StrVal()) == ("retained")
		_ = result_111_182
		message_112_183 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("retained"), "\x0aActual:   ", Data_Show_ShowStringImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord5 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData5)(_rec.UnsafePtr)
				if (_d.RecordKeys5) == (Get___gopurs_record_keys_Main_1()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "extra")
		}(roundtrip_105_174).StrVal()))
		__local_var_113_184 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_112_183))
		_ = __local_var_113_184
		var __t187 gopurs_runtime.Value
		if (result_111_182) != (true) {
			__t187 = gopurs_runtime.Apply(__local_var_113_184, gopurs_runtime.Value{})
		} else {
			__t187 = Get_Data_Unit_unit()
		}
		_dollar___unused_114_186 := __t187
		_ = _dollar___unused_114_186
		_dollar___unused_114_185 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_112_183), gopurs_runtime.Bool(result_111_182), gopurs_runtime.Value{})
		_ = _dollar___unused_114_185
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
