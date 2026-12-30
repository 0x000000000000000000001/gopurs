package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Main_1065360854 = struct {
	P_absent  bool
	P_payload int64
	P_present bool
	P_zero    int64
}

type GRec_Main_2321795892 = struct {
	P_init []int64
	P_rest []int64
}

func Get_Main_makeMaybe() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(present_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_makeMaybe((present_0_box.IntVal) != (0), value_1_box.IntVal)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_checkMaybe() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkMaybe(label_0_box.StrVal(), expected_1_box.StrVal(), Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](value_2_box)))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused4_1_0 := Exec_Main_checkMaybe("Nothing roundtrip", "Nothing", (*Constructor_Data_Maybe_Just[int64])(nil))
		_ = _unused4_1_0
		_unused9_2_1 := Exec_Main_checkMaybe("Just zero roundtrip", "(Just 0)", (&Constructor_Data_Maybe_Just[int64]{1, int64(0)}))
		_ = _unused9_2_1
		_unused14_3_2 := Exec_Main_checkMaybe("Just payload roundtrip", "(Just 7)", (&Constructor_Data_Maybe_Just[int64]{1, int64(7)}))
		_ = _unused14_3_2
		savedCases_4_3 := gopurs_runtime.NewEffectRef(BoxRec_Main_1065360854(GRec_Main_1065360854{false, int64(7), true, int64(0)}))
		refRd_st_5 := gopurs_runtime.AsEffectRef(savedCases_4_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		cases_5_4 := refRd_val_5
		_ = cases_5_4
		_unused30_6_6 := Exec_Main_checkMaybe("constructed Nothing", "Nothing", func() *Constructor_Data_Maybe_Just[int64] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_4, "absent").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_4, "payload").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[int64]{Rc: 1, V0: _v.V0}
			}
			return nil
		}())
		_ = _unused30_6_6
		_unused38_7_7 := Exec_Main_checkMaybe("constructed Just zero", "(Just 0)", func() *Constructor_Data_Maybe_Just[int64] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_4, "present").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_4, "zero").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[int64]{Rc: 1, V0: _v.V0}
			}
			return nil
		}())
		_ = _unused38_7_7
		_unused46_8_8 := Exec_Main_checkMaybe("constructed Just payload", "(Just 7)", func() *Constructor_Data_Maybe_Just[int64] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_4, "present").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_4, "payload").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[int64]{Rc: 1, V0: _v.V0}
			}
			return nil
		}())
		_ = _unused46_8_8
		saved_9_10 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_12 := gopurs_runtime.AsEffectRef(saved_9_10)
		refRd_st_12.Mu.Lock()
		refRd_val_12 := refRd_st_12.Val
		refRd_st_12.Mu.Unlock()
		input_10_11 := refRd_val_12
		_unused52_9_9 := Exec_Main_checkMaybe("empty, false", "Nothing", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(_unused50_11 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_10_11))))
		_ = _unused52_9_9
		saved_10_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_16 := gopurs_runtime.AsEffectRef(saved_10_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		input_11_15 := refRd_val_16
		_unused58_10_13 := Exec_Main_checkMaybe("empty, true", "Nothing", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(_unused56_12 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), input_11_15))))
		_ = _unused58_10_13
		saved_11_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(0)}))
		refRd_st_20 := gopurs_runtime.AsEffectRef(saved_11_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		input_12_19 := refRd_val_20
		_unused64_11_17 := Exec_Main_checkMaybe("singleton, false", "Nothing", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(_unused62_13 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_12_19))))
		_ = _unused64_11_17
		saved_12_22 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(0)}))
		refRd_st_24 := gopurs_runtime.AsEffectRef(saved_12_22)
		refRd_st_24.Mu.Lock()
		refRd_val_24 := refRd_st_24.Val
		refRd_st_24.Mu.Unlock()
		input_13_23 := refRd_val_24
		_unused70_12_21 := Exec_Main_checkMaybe("singleton, true", "(Just 0)", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(_unused68_14 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), input_13_23))))
		_ = _unused70_12_21
		saved_13_26 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_28 := gopurs_runtime.AsEffectRef(saved_13_26)
		refRd_st_28.Mu.Lock()
		refRd_val_28 := refRd_st_28.Val
		refRd_st_28.Mu.Unlock()
		input_14_27 := refRd_val_28
		_unused76_13_25 := Exec_Main_checkMaybe("later match", "(Just 2)", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(_dollar_w0_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_15.IntVal) == (int64(3)))
		}), input_14_27))))
		_ = _unused76_13_25
		saved_14_30 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_32 := gopurs_runtime.AsEffectRef(saved_14_30)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		input_15_31 := refRd_val_32
		_unused82_14_29 := Exec_Main_checkMaybe("no match", "Nothing", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(_dollar_w0_16 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_16.IntVal) == (int64(4)))
		}), input_15_31))))
		_ = _unused82_14_29
		saved_15_34 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_36 := gopurs_runtime.AsEffectRef(saved_15_34)
		refRd_st_36.Mu.Lock()
		refRd_val_36 := refRd_st_36.Val
		refRd_st_36.Mu.Unlock()
		input_16_35 := refRd_val_36
		breakIndex_17_37 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_17 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_16_35)
		_ = breakIndex_17_37
		var __t40 struct {
			P_init []int64
			P_rest []int64
		}
		{
			if breakIndex_17_37.Type == 9 && breakIndex_17_37.IntVal == 930809136 && breakIndex_17_37.UnsafePtr != nil {
				var __t39 struct {
					P_init []int64
					P_rest []int64
				}
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(breakIndex_17_37.UnsafePtr).V0.IntVal) == (int64(0)) {
						__t39 = GRec_Main_2321795892{[]int64{}, gopurs_runtime.UnboxIntArray(input_16_35)}
						goto end_branch_39
					}
				}
				__t39 = Call_Main___gopurs_cold_branch_0(breakIndex_17_37, input_16_35)
			end_branch_39:
				__t40 = __t39
				goto end_branch_40
			}
		}
		{
			if breakIndex_17_37.Type == 9 && breakIndex_17_37.IntVal == 930809136 && breakIndex_17_37.UnsafePtr == nil {
				__t40 = GRec_Main_2321795892{gopurs_runtime.UnboxIntArray(input_16_35), []int64{}}
				goto end_branch_40
			}
		}
		{
			__t40 = gopurs_runtime.Fail[struct {
				P_init []int64
				P_rest []int64
			}]("Failed pattern match")
		}
	end_branch_40:
		actual_18_38 := __t40
		message_19_41 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_18_38.P_init)).StrVal())
		arrayEq_arg_43 := actual_18_38.P_init
		_ = arrayEq_arg_43
		arrayEq_arg_44 := []int64{}
		_ = arrayEq_arg_44
		result_20_42 := func() bool {
			arrayEq_leftValue := arrayEq_arg_43
			arrayEq_rightValue := arrayEq_arg_44
			arrayEq_left_45 := arrayEq_leftValue
			_ = arrayEq_left_45
			arrayEq_right_45 := arrayEq_rightValue
			_ = arrayEq_right_45
			return gopurs_runtime.EqualIntArray(arrayEq_left_45, arrayEq_right_45)
			return true
		}()
		_ = result_20_42
		__local_var_21_45 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_41))
		_ = __local_var_21_45
		var __t48 gopurs_runtime.Value
		if (result_20_42) != (true) {
			__t48 = gopurs_runtime.Apply(__local_var_21_45, gopurs_runtime.Value{})
		} else {
			__t48 = Get_Data_Unit_unit()
		}
		_unused21_22_47 := __t48
		_ = _unused21_22_47
		__ffi_effect_arg_50 := message_19_41
		__ffi_effect_arg_51 := result_20_42
		_unused16_22_46 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_50, __ffi_effect_arg_51)
		_ = _unused16_22_46
		message_23_52 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_18_38.P_rest)).StrVal())
		arrayEq_arg_54 := actual_18_38.P_rest
		_ = arrayEq_arg_54
		arrayEq_arg_55 := []int64{}
		_ = arrayEq_arg_55
		result_24_53 := func() bool {
			arrayEq_leftValue := arrayEq_arg_54
			arrayEq_rightValue := arrayEq_arg_55
			arrayEq_left_56 := arrayEq_leftValue
			_ = arrayEq_left_56
			arrayEq_right_56 := arrayEq_rightValue
			_ = arrayEq_right_56
			return gopurs_runtime.EqualIntArray(arrayEq_left_56, arrayEq_right_56)
			return true
		}()
		_ = result_24_53
		__local_var_25_56 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_52))
		_ = __local_var_25_56
		var __t59 gopurs_runtime.Value
		if (result_24_53) != (true) {
			__t59 = gopurs_runtime.Apply(__local_var_25_56, gopurs_runtime.Value{})
		} else {
			__t59 = Get_Data_Unit_unit()
		}
		_unused21_26_58 := __t59
		_ = _unused21_26_58
		__ffi_effect_arg_61 := message_23_52
		__ffi_effect_arg_62 := result_24_53
		_unused23_26_57 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_61, __ffi_effect_arg_62)
		_ = _unused23_26_57
		__ffi_effect_arg_64 := "span empty"
		_unused90_15_33 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_64)
		_ = _unused90_15_33
		saved_16_66 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1)}))
		refRd_st_68 := gopurs_runtime.AsEffectRef(saved_16_66)
		refRd_st_68.Mu.Lock()
		refRd_val_68 := refRd_st_68.Val
		refRd_st_68.Mu.Unlock()
		input_17_67 := refRd_val_68
		breakIndex_18_69 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_18 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_17_67)
		_ = breakIndex_18_69
		var __t72 struct {
			P_init []int64
			P_rest []int64
		}
		{
			if breakIndex_18_69.Type == 9 && breakIndex_18_69.IntVal == 930809136 && breakIndex_18_69.UnsafePtr != nil {
				var __t71 struct {
					P_init []int64
					P_rest []int64
				}
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(breakIndex_18_69.UnsafePtr).V0.IntVal) == (int64(0)) {
						__t71 = GRec_Main_2321795892{[]int64{}, gopurs_runtime.UnboxIntArray(input_17_67)}
						goto end_branch_71
					}
				}
				__t71 = Call_Main___gopurs_cold_branch_1(breakIndex_18_69, input_17_67)
			end_branch_71:
				__t72 = __t71
				goto end_branch_72
			}
		}
		{
			if breakIndex_18_69.Type == 9 && breakIndex_18_69.IntVal == 930809136 && breakIndex_18_69.UnsafePtr == nil {
				__t72 = GRec_Main_2321795892{gopurs_runtime.UnboxIntArray(input_17_67), []int64{}}
				goto end_branch_72
			}
		}
		{
			__t72 = gopurs_runtime.Fail[struct {
				P_init []int64
				P_rest []int64
			}]("Failed pattern match")
		}
	end_branch_72:
		actual_19_70 := __t72
		message_20_73 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(1)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_19_70.P_init)).StrVal())
		arrayEq_arg_75 := actual_19_70.P_init
		_ = arrayEq_arg_75
		arrayEq_arg_76 := []int64{int64(1)}
		_ = arrayEq_arg_76
		result_21_74 := func() bool {
			arrayEq_leftValue := arrayEq_arg_75
			arrayEq_rightValue := arrayEq_arg_76
			arrayEq_left_77 := arrayEq_leftValue
			_ = arrayEq_left_77
			arrayEq_right_77 := arrayEq_rightValue
			_ = arrayEq_right_77
			return gopurs_runtime.EqualIntArray(arrayEq_left_77, arrayEq_right_77)
			return true
		}()
		_ = result_21_74
		__local_var_22_77 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_73))
		_ = __local_var_22_77
		var __t80 gopurs_runtime.Value
		if (result_21_74) != (true) {
			__t80 = gopurs_runtime.Apply(__local_var_22_77, gopurs_runtime.Value{})
		} else {
			__t80 = Get_Data_Unit_unit()
		}
		_unused21_23_79 := __t80
		_ = _unused21_23_79
		__ffi_effect_arg_82 := message_20_73
		__ffi_effect_arg_83 := result_21_74
		_unused16_23_78 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_82, __ffi_effect_arg_83)
		_ = _unused16_23_78
		message_24_84 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_19_70.P_rest)).StrVal())
		arrayEq_arg_86 := actual_19_70.P_rest
		_ = arrayEq_arg_86
		arrayEq_arg_87 := []int64{}
		_ = arrayEq_arg_87
		result_25_85 := func() bool {
			arrayEq_leftValue := arrayEq_arg_86
			arrayEq_rightValue := arrayEq_arg_87
			arrayEq_left_88 := arrayEq_leftValue
			_ = arrayEq_left_88
			arrayEq_right_88 := arrayEq_rightValue
			_ = arrayEq_right_88
			return gopurs_runtime.EqualIntArray(arrayEq_left_88, arrayEq_right_88)
			return true
		}()
		_ = result_25_85
		__local_var_26_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_84))
		_ = __local_var_26_88
		var __t91 gopurs_runtime.Value
		if (result_25_85) != (true) {
			__t91 = gopurs_runtime.Apply(__local_var_26_88, gopurs_runtime.Value{})
		} else {
			__t91 = Get_Data_Unit_unit()
		}
		_unused21_27_90 := __t91
		_ = _unused21_27_90
		__ffi_effect_arg_93 := message_24_84
		__ffi_effect_arg_94 := result_25_85
		_unused23_27_89 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_93, __ffi_effect_arg_94)
		_ = _unused23_27_89
		__ffi_effect_arg_96 := "span singleton all"
		_unused98_16_65 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_96)
		_ = _unused98_16_65
		saved_17_98 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1)}))
		refRd_st_100 := gopurs_runtime.AsEffectRef(saved_17_98)
		refRd_st_100.Mu.Lock()
		refRd_val_100 := refRd_st_100.Val
		refRd_st_100.Mu.Unlock()
		input_18_99 := refRd_val_100
		breakIndex_19_101 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_19 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), input_18_99)
		_ = breakIndex_19_101
		var __t104 struct {
			P_init []int64
			P_rest []int64
		}
		{
			if breakIndex_19_101.Type == 9 && breakIndex_19_101.IntVal == 930809136 && breakIndex_19_101.UnsafePtr != nil {
				var __t103 struct {
					P_init []int64
					P_rest []int64
				}
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(breakIndex_19_101.UnsafePtr).V0.IntVal) == (int64(0)) {
						__t103 = GRec_Main_2321795892{[]int64{}, gopurs_runtime.UnboxIntArray(input_18_99)}
						goto end_branch_103
					}
				}
				__t103 = Call_Main___gopurs_cold_branch_2(breakIndex_19_101, input_18_99)
			end_branch_103:
				__t104 = __t103
				goto end_branch_104
			}
		}
		{
			if breakIndex_19_101.Type == 9 && breakIndex_19_101.IntVal == 930809136 && breakIndex_19_101.UnsafePtr == nil {
				__t104 = GRec_Main_2321795892{gopurs_runtime.UnboxIntArray(input_18_99), []int64{}}
				goto end_branch_104
			}
		}
		{
			__t104 = gopurs_runtime.Fail[struct {
				P_init []int64
				P_rest []int64
			}]("Failed pattern match")
		}
	end_branch_104:
		actual_20_102 := __t104
		message_21_105 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_20_102.P_init)).StrVal())
		arrayEq_arg_107 := actual_20_102.P_init
		_ = arrayEq_arg_107
		arrayEq_arg_108 := []int64{}
		_ = arrayEq_arg_108
		result_22_106 := func() bool {
			arrayEq_leftValue := arrayEq_arg_107
			arrayEq_rightValue := arrayEq_arg_108
			arrayEq_left_109 := arrayEq_leftValue
			_ = arrayEq_left_109
			arrayEq_right_109 := arrayEq_rightValue
			_ = arrayEq_right_109
			return gopurs_runtime.EqualIntArray(arrayEq_left_109, arrayEq_right_109)
			return true
		}()
		_ = result_22_106
		__local_var_23_109 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_105))
		_ = __local_var_23_109
		var __t112 gopurs_runtime.Value
		if (result_22_106) != (true) {
			__t112 = gopurs_runtime.Apply(__local_var_23_109, gopurs_runtime.Value{})
		} else {
			__t112 = Get_Data_Unit_unit()
		}
		_unused21_24_111 := __t112
		_ = _unused21_24_111
		__ffi_effect_arg_114 := message_21_105
		__ffi_effect_arg_115 := result_22_106
		_unused16_24_110 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
		_ = _unused16_24_110
		message_25_116 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(1)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_20_102.P_rest)).StrVal())
		arrayEq_arg_118 := actual_20_102.P_rest
		_ = arrayEq_arg_118
		arrayEq_arg_119 := []int64{int64(1)}
		_ = arrayEq_arg_119
		result_26_117 := func() bool {
			arrayEq_leftValue := arrayEq_arg_118
			arrayEq_rightValue := arrayEq_arg_119
			arrayEq_left_120 := arrayEq_leftValue
			_ = arrayEq_left_120
			arrayEq_right_120 := arrayEq_rightValue
			_ = arrayEq_right_120
			return gopurs_runtime.EqualIntArray(arrayEq_left_120, arrayEq_right_120)
			return true
		}()
		_ = result_26_117
		__local_var_27_120 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_116))
		_ = __local_var_27_120
		var __t123 gopurs_runtime.Value
		if (result_26_117) != (true) {
			__t123 = gopurs_runtime.Apply(__local_var_27_120, gopurs_runtime.Value{})
		} else {
			__t123 = Get_Data_Unit_unit()
		}
		_unused21_28_122 := __t123
		_ = _unused21_28_122
		__ffi_effect_arg_125 := message_25_116
		__ffi_effect_arg_126 := result_26_117
		_unused23_28_121 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_125, __ffi_effect_arg_126)
		_ = _unused23_28_121
		__ffi_effect_arg_128 := "span singleton none"
		_unused106_17_97 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_128)
		_ = _unused106_17_97
		saved_18_130 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_132 := gopurs_runtime.AsEffectRef(saved_18_130)
		refRd_st_132.Mu.Lock()
		refRd_val_132 := refRd_st_132.Val
		refRd_st_132.Mu.Unlock()
		input_19_131 := refRd_val_132
		breakIndex_20_133 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_20 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_19_131)
		_ = breakIndex_20_133
		var __t136 struct {
			P_init []int64
			P_rest []int64
		}
		{
			if breakIndex_20_133.Type == 9 && breakIndex_20_133.IntVal == 930809136 && breakIndex_20_133.UnsafePtr != nil {
				var __t135 struct {
					P_init []int64
					P_rest []int64
				}
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(breakIndex_20_133.UnsafePtr).V0.IntVal) == (int64(0)) {
						__t135 = GRec_Main_2321795892{[]int64{}, gopurs_runtime.UnboxIntArray(input_19_131)}
						goto end_branch_135
					}
				}
				__t135 = Call_Main___gopurs_cold_branch_3(breakIndex_20_133, input_19_131)
			end_branch_135:
				__t136 = __t135
				goto end_branch_136
			}
		}
		{
			if breakIndex_20_133.Type == 9 && breakIndex_20_133.IntVal == 930809136 && breakIndex_20_133.UnsafePtr == nil {
				__t136 = GRec_Main_2321795892{gopurs_runtime.UnboxIntArray(input_19_131), []int64{}}
				goto end_branch_136
			}
		}
		{
			__t136 = gopurs_runtime.Fail[struct {
				P_init []int64
				P_rest []int64
			}]("Failed pattern match")
		}
	end_branch_136:
		actual_21_134 := __t136
		message_22_137 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_21_134.P_init)).StrVal())
		arrayEq_arg_139 := actual_21_134.P_init
		_ = arrayEq_arg_139
		arrayEq_arg_140 := []int64{int64(1), int64(2), int64(3)}
		_ = arrayEq_arg_140
		result_23_138 := func() bool {
			arrayEq_leftValue := arrayEq_arg_139
			arrayEq_rightValue := arrayEq_arg_140
			arrayEq_left_141 := arrayEq_leftValue
			_ = arrayEq_left_141
			arrayEq_right_141 := arrayEq_rightValue
			_ = arrayEq_right_141
			return gopurs_runtime.EqualIntArray(arrayEq_left_141, arrayEq_right_141)
			return true
		}()
		_ = result_23_138
		__local_var_24_141 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_137))
		_ = __local_var_24_141
		var __t144 gopurs_runtime.Value
		if (result_23_138) != (true) {
			__t144 = gopurs_runtime.Apply(__local_var_24_141, gopurs_runtime.Value{})
		} else {
			__t144 = Get_Data_Unit_unit()
		}
		_unused21_25_143 := __t144
		_ = _unused21_25_143
		__ffi_effect_arg_146 := message_22_137
		__ffi_effect_arg_147 := result_23_138
		_unused16_25_142 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_146, __ffi_effect_arg_147)
		_ = _unused16_25_142
		message_26_148 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_21_134.P_rest)).StrVal())
		arrayEq_arg_150 := actual_21_134.P_rest
		_ = arrayEq_arg_150
		arrayEq_arg_151 := []int64{}
		_ = arrayEq_arg_151
		result_27_149 := func() bool {
			arrayEq_leftValue := arrayEq_arg_150
			arrayEq_rightValue := arrayEq_arg_151
			arrayEq_left_152 := arrayEq_leftValue
			_ = arrayEq_left_152
			arrayEq_right_152 := arrayEq_rightValue
			_ = arrayEq_right_152
			return gopurs_runtime.EqualIntArray(arrayEq_left_152, arrayEq_right_152)
			return true
		}()
		_ = result_27_149
		__local_var_28_152 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_148))
		_ = __local_var_28_152
		var __t155 gopurs_runtime.Value
		if (result_27_149) != (true) {
			__t155 = gopurs_runtime.Apply(__local_var_28_152, gopurs_runtime.Value{})
		} else {
			__t155 = Get_Data_Unit_unit()
		}
		_unused21_29_154 := __t155
		_ = _unused21_29_154
		__ffi_effect_arg_157 := message_26_148
		__ffi_effect_arg_158 := result_27_149
		_unused23_29_153 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_157, __ffi_effect_arg_158)
		_ = _unused23_29_153
		__ffi_effect_arg_160 := "span all"
		_unused114_18_129 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_160)
		_ = _unused114_18_129
		saved_19_162 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_164 := gopurs_runtime.AsEffectRef(saved_19_162)
		refRd_st_164.Mu.Lock()
		refRd_val_164 := refRd_st_164.Val
		refRd_st_164.Mu.Unlock()
		input_20_163 := refRd_val_164
		breakIndex_21_165 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_21 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((x_21.IntVal) < (int64(3))) != (true))
		}), input_20_163)
		_ = breakIndex_21_165
		var __t168 struct {
			P_init []int64
			P_rest []int64
		}
		{
			if breakIndex_21_165.Type == 9 && breakIndex_21_165.IntVal == 930809136 && breakIndex_21_165.UnsafePtr != nil {
				var __t167 struct {
					P_init []int64
					P_rest []int64
				}
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(breakIndex_21_165.UnsafePtr).V0.IntVal) == (int64(0)) {
						__t167 = GRec_Main_2321795892{[]int64{}, gopurs_runtime.UnboxIntArray(input_20_163)}
						goto end_branch_167
					}
				}
				__t167 = Call_Main___gopurs_cold_branch_4(breakIndex_21_165, input_20_163)
			end_branch_167:
				__t168 = __t167
				goto end_branch_168
			}
		}
		{
			if breakIndex_21_165.Type == 9 && breakIndex_21_165.IntVal == 930809136 && breakIndex_21_165.UnsafePtr == nil {
				__t168 = GRec_Main_2321795892{gopurs_runtime.UnboxIntArray(input_20_163), []int64{}}
				goto end_branch_168
			}
		}
		{
			__t168 = gopurs_runtime.Fail[struct {
				P_init []int64
				P_rest []int64
			}]("Failed pattern match")
		}
	end_branch_168:
		actual_22_166 := __t168
		message_23_169 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(1), int64(2)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_22_166.P_init)).StrVal())
		arrayEq_arg_171 := actual_22_166.P_init
		_ = arrayEq_arg_171
		arrayEq_arg_172 := []int64{int64(1), int64(2)}
		_ = arrayEq_arg_172
		result_24_170 := func() bool {
			arrayEq_leftValue := arrayEq_arg_171
			arrayEq_rightValue := arrayEq_arg_172
			arrayEq_left_173 := arrayEq_leftValue
			_ = arrayEq_left_173
			arrayEq_right_173 := arrayEq_rightValue
			_ = arrayEq_right_173
			return gopurs_runtime.EqualIntArray(arrayEq_left_173, arrayEq_right_173)
			return true
		}()
		_ = result_24_170
		__local_var_25_173 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_169))
		_ = __local_var_25_173
		var __t176 gopurs_runtime.Value
		if (result_24_170) != (true) {
			__t176 = gopurs_runtime.Apply(__local_var_25_173, gopurs_runtime.Value{})
		} else {
			__t176 = Get_Data_Unit_unit()
		}
		_unused21_26_175 := __t176
		_ = _unused21_26_175
		__ffi_effect_arg_178 := message_23_169
		__ffi_effect_arg_179 := result_24_170
		_unused16_26_174 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_178, __ffi_effect_arg_179)
		_ = _unused16_26_174
		message_27_180 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(3)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_22_166.P_rest)).StrVal())
		arrayEq_arg_182 := actual_22_166.P_rest
		_ = arrayEq_arg_182
		arrayEq_arg_183 := []int64{int64(3)}
		_ = arrayEq_arg_183
		result_28_181 := func() bool {
			arrayEq_leftValue := arrayEq_arg_182
			arrayEq_rightValue := arrayEq_arg_183
			arrayEq_left_184 := arrayEq_leftValue
			_ = arrayEq_left_184
			arrayEq_right_184 := arrayEq_rightValue
			_ = arrayEq_right_184
			return gopurs_runtime.EqualIntArray(arrayEq_left_184, arrayEq_right_184)
			return true
		}()
		_ = result_28_181
		__local_var_29_184 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_180))
		_ = __local_var_29_184
		var __t187 gopurs_runtime.Value
		if (result_28_181) != (true) {
			__t187 = gopurs_runtime.Apply(__local_var_29_184, gopurs_runtime.Value{})
		} else {
			__t187 = Get_Data_Unit_unit()
		}
		_unused21_30_186 := __t187
		_ = _unused21_30_186
		__ffi_effect_arg_189 := message_27_180
		__ffi_effect_arg_190 := result_28_181
		_unused23_30_185 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_189, __ffi_effect_arg_190)
		_ = _unused23_30_185
		__ffi_effect_arg_192 := "span prefix"
		_unused122_19_161 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_192)
		_ = _unused122_19_161
		saved_20_193 := gopurs_runtime.NewEffectRef(gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(10000))))
		refRd_st_195 := gopurs_runtime.AsEffectRef(saved_20_193)
		refRd_st_195.Mu.Lock()
		refRd_val_195 := refRd_st_195.Val
		refRd_st_195.Mu.Unlock()
		input_21_194 := refRd_val_195
		breakIndex_22_196 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_21_194)
		_ = breakIndex_22_196
		var __t199 struct {
			P_init []int64
			P_rest []int64
		}
		{
			if breakIndex_22_196.Type == 9 && breakIndex_22_196.IntVal == 930809136 && breakIndex_22_196.UnsafePtr != nil {
				var __t198 struct {
					P_init []int64
					P_rest []int64
				}
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(breakIndex_22_196.UnsafePtr).V0.IntVal) == (int64(0)) {
						__t198 = GRec_Main_2321795892{[]int64{}, gopurs_runtime.UnboxIntArray(input_21_194)}
						goto end_branch_198
					}
				}
				__t198 = Call_Main___gopurs_cold_branch_5(breakIndex_22_196, input_21_194)
			end_branch_198:
				__t199 = __t198
				goto end_branch_199
			}
		}
		{
			if breakIndex_22_196.Type == 9 && breakIndex_22_196.IntVal == 930809136 && breakIndex_22_196.UnsafePtr == nil {
				__t199 = GRec_Main_2321795892{gopurs_runtime.UnboxIntArray(input_21_194), []int64{}}
				goto end_branch_199
			}
		}
		{
			__t199 = gopurs_runtime.Fail[struct {
				P_init []int64
				P_rest []int64
			}]("Failed pattern match")
		}
	end_branch_199:
		result_23_197 := __t199
		__local_var_24_200 := int64(len(result_23_197.P_init))
		message_25_201 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_24_200))
		result_26_202 := (__local_var_24_200) == (int64(10000))
		_ = result_26_202
		__local_var_27_203 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_201))
		_ = __local_var_27_203
		var __t206 gopurs_runtime.Value
		if (result_26_202) != (true) {
			__t206 = gopurs_runtime.Apply(__local_var_27_203, gopurs_runtime.Value{})
		} else {
			__t206 = Get_Data_Unit_unit()
		}
		_unused21_28_205 := __t206
		_ = _unused21_28_205
		__ffi_effect_arg_208 := message_25_201
		__ffi_effect_arg_209 := result_26_202
		_unused141_28_204 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_208, __ffi_effect_arg_209)
		_ = _unused141_28_204
		__local_var_29_210 := int64(len(result_23_197.P_rest))
		message_30_211 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_29_210))
		result_31_212 := (__local_var_29_210) == (int64(0))
		_ = result_31_212
		__local_var_32_213 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_211))
		_ = __local_var_32_213
		var __t216 gopurs_runtime.Value
		if (result_31_212) != (true) {
			__t216 = gopurs_runtime.Apply(__local_var_32_213, gopurs_runtime.Value{})
		} else {
			__t216 = Get_Data_Unit_unit()
		}
		_unused21_33_215 := __t216
		_ = _unused21_33_215
		__ffi_effect_arg_218 := message_30_211
		__ffi_effect_arg_219 := result_31_212
		_unused149_33_214 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_218, __ffi_effect_arg_219)
		_ = _unused149_33_214
		__ffi_effect_arg_221 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_221)
	})
}

func Call_Main_makeMaybe(present_0 bool, value_1 int64) struct {
	V0 int64
	V1 bool
} {
	{
		if present_0 {
			return struct {
				V0 int64
				V1 bool
			}{value_1, true}
		}
	}
	{
		return struct {
			V0 int64
			V1 bool
		}{int64(0), false}
	}
}

func Exec_Main_checkMaybe(label_0 string, expected_1 string, value_2 *Constructor_Data_Maybe_Just[int64]) gopurs_runtime.Value {
	saved_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_1170268447_3094389156(value_2))})
	refRd_st_2 := gopurs_runtime.AsEffectRef(saved_4_0)
	refRd_st_2.Mu.Lock()
	refRd_val_2 := refRd_st_2.Val
	refRd_st_2.Mu.Unlock()
	actual_5_1 := refRd_val_2
	_ = actual_5_1
	var __t4 string
	{
		if actual_5_1.Type == 9 && actual_5_1.IntVal == 930809136 && actual_5_1.UnsafePtr != nil {
			__t4 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(actual_5_1.UnsafePtr).V0.IntVal), ")")
			goto end_branch_4
		}
	}
	{
		if actual_5_1.Type == 9 && actual_5_1.IntVal == 930809136 && actual_5_1.UnsafePtr == nil {
			__t4 = "Nothing"
			goto end_branch_4
		}
	}
	{
		__t4 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_4:
	__local_var_6_3 := __t4
	message_7_5 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_1), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_6_3))
	result_8_6 := (__local_var_6_3) == (expected_1)
	_ = result_8_6
	__local_var_9_7 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_5))
	_ = __local_var_9_7
	var __t10 gopurs_runtime.Value
	if (result_8_6) != (true) {
		__t10 = gopurs_runtime.Apply(__local_var_9_7, gopurs_runtime.Value{})
	} else {
		__t10 = Get_Data_Unit_unit()
	}
	_unused21_10_9 := __t10
	_ = _unused21_10_9
	__ffi_effect_arg_12 := message_7_5
	__ffi_effect_arg_13 := result_8_6
	_unused13_10_8 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_12, __ffi_effect_arg_13)
	_ = _unused13_10_8
	__ffi_effect_arg_15 := label_0
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_15)
}

func Call_Main_checkMaybe(label_0 string, expected_1 string, value_2 *Constructor_Data_Maybe_Just[int64]) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkMaybe(label_0, expected_1, value_2)
	})
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) GRec_Main_2321795892 {
	return GRec_Main_2321795892{gopurs_runtime.UnboxIntArraySlice(int64(0), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0.IntVal, cold_arg_1), gopurs_runtime.UnboxIntArraySlice((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0.IntVal, int64(gopurs_runtime.ArrayLength(cold_arg_1)), cold_arg_1)}
}

//go:noinline
func Call_Main___gopurs_cold_branch_1(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) GRec_Main_2321795892 {
	return GRec_Main_2321795892{gopurs_runtime.UnboxIntArraySlice(int64(0), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0.IntVal, cold_arg_1), gopurs_runtime.UnboxIntArraySlice((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0.IntVal, int64(gopurs_runtime.ArrayLength(cold_arg_1)), cold_arg_1)}
}

//go:noinline
func Call_Main___gopurs_cold_branch_2(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) GRec_Main_2321795892 {
	return GRec_Main_2321795892{gopurs_runtime.UnboxIntArraySlice(int64(0), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0.IntVal, cold_arg_1), gopurs_runtime.UnboxIntArraySlice((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0.IntVal, int64(gopurs_runtime.ArrayLength(cold_arg_1)), cold_arg_1)}
}

//go:noinline
func Call_Main___gopurs_cold_branch_3(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) GRec_Main_2321795892 {
	return GRec_Main_2321795892{gopurs_runtime.UnboxIntArraySlice(int64(0), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0.IntVal, cold_arg_1), gopurs_runtime.UnboxIntArraySlice((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0.IntVal, int64(gopurs_runtime.ArrayLength(cold_arg_1)), cold_arg_1)}
}

//go:noinline
func Call_Main___gopurs_cold_branch_4(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) GRec_Main_2321795892 {
	return GRec_Main_2321795892{gopurs_runtime.UnboxIntArraySlice(int64(0), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0.IntVal, cold_arg_1), gopurs_runtime.UnboxIntArraySlice((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0.IntVal, int64(gopurs_runtime.ArrayLength(cold_arg_1)), cold_arg_1)}
}

//go:noinline
func Call_Main___gopurs_cold_branch_5(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) GRec_Main_2321795892 {
	return GRec_Main_2321795892{gopurs_runtime.UnboxIntArraySlice(int64(0), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0.IntVal, cold_arg_1), gopurs_runtime.UnboxIntArraySlice((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0.IntVal, int64(gopurs_runtime.ArrayLength(cold_arg_1)), cold_arg_1)}
}

func Rebox_Main_1170268447_3094389156(in *Constructor_Data_Maybe_Just[int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	return out
}

func Rebox_Main_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[int64]{}
	out.V0 = in.V0.IntVal
	return out
}

func BoxRec_Main_1065360854(orig GRec_Main_1065360854) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_absent), gopurs_runtime.Int(orig.P_payload), gopurs_runtime.Bool(orig.P_present), gopurs_runtime.Int(orig.P_zero))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys4("absent", "payload", "present", "zero")
