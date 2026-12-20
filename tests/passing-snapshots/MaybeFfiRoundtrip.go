package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1065360854 = struct {
	P_absent  bool
	P_payload int64
	P_present bool
	P_zero    int64
}

var cache_Main__dollar_cse_2 gopurs_runtime.Value
var once_Main__dollar_cse_2 sync.Once

func Get_Main__dollar_cse_2() gopurs_runtime.Value {
	once_Main__dollar_cse_2.Do(func() {
		cache_Main__dollar_cse_2 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 930809136 && _dollar_clause0_0.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_0.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 930809136 && _dollar_clause0_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main__dollar_cse_2
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main__dollar_dict_1
}

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main__dollar_dict_2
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
func Get_Main_checkFindIndex() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, predicate_2_box gopurs_runtime.Value, values_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkFindIndex(label_0_box.StrVal(), expected_1_box.StrVal(), func(boxedFn gopurs_runtime.Value) func(int64) bool {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) bool](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) bool {
				return (gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal) != (0)
			}
		}(predicate_2_box), gopurs_runtime.UnboxIntArray(values_3_box))
	})
}

//go:noinline
func Get_Main_checkSpan() gopurs_runtime.Value {
	return gopurs_runtime.Func5(func(label_0_box gopurs_runtime.Value, predicate_1_box gopurs_runtime.Value, values_2_box gopurs_runtime.Value, expectedInit_3_box gopurs_runtime.Value, expectedRest_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkSpan(label_0_box.StrVal(), func(boxedFn gopurs_runtime.Value) func(int64) bool {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) bool](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) bool {
				return (gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal) != (0)
			}
		}(predicate_1_box), gopurs_runtime.UnboxIntArray(values_2_box), gopurs_runtime.UnboxIntArray(expectedInit_3_box), gopurs_runtime.UnboxIntArray(expectedRest_4_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_checkMaybe("Nothing roundtrip", "Nothing", (*Constructor_Data_Maybe_Just[int64])(nil))
		_unused4_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused4_1_1
		_unused9_2_2 := gopurs_runtime.Apply(Call_Main_checkMaybe("Just zero roundtrip", "(Just 0)", (&Constructor_Data_Maybe_Just[int64]{1, int64(0)})), gopurs_runtime.Value{})
		_ = _unused9_2_2
		_unused14_3_3 := gopurs_runtime.Apply(Call_Main_checkMaybe("Just payload roundtrip", "(Just 7)", (&Constructor_Data_Maybe_Just[int64]{1, int64(7)})), gopurs_runtime.Value{})
		_ = _unused14_3_3
		savedCases_4_4 := gopurs_runtime.NewEffectRef(BoxRec_Main_1065360854(GRec_Main_1065360854{false, int64(7), true, int64(0)}))
		refRd_st_6 := gopurs_runtime.AsEffectRef(savedCases_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		cases_5_5 := refRd_val_6
		_ = cases_5_5
		_unused30_6_7 := gopurs_runtime.Apply(Call_Main_checkMaybe("constructed Nothing", "Nothing", func() *Constructor_Data_Maybe_Just[int64] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_5, "absent").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_5, "payload").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[int64]{Rc: 1, V0: _v.V0}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _unused30_6_7
		_unused38_7_8 := gopurs_runtime.Apply(Call_Main_checkMaybe("constructed Just zero", "(Just 0)", func() *Constructor_Data_Maybe_Just[int64] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_5, "present").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_5, "zero").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[int64]{Rc: 1, V0: _v.V0}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _unused38_7_8
		_unused46_8_9 := gopurs_runtime.Apply(Call_Main_checkMaybe("constructed Just payload", "(Just 7)", func() *Constructor_Data_Maybe_Just[int64] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_5, "present").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_5, "payload").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[int64]{Rc: 1, V0: _v.V0}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _unused46_8_9
		saved_9_11 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_13 := gopurs_runtime.AsEffectRef(saved_9_11)
		refRd_st_13.Mu.Lock()
		refRd_val_13 := refRd_st_13.Val
		refRd_st_13.Mu.Unlock()
		input_10_12 := refRd_val_13
		_unused52_9_10 := gopurs_runtime.Apply(Call_Main_checkMaybe("empty, false", "Nothing", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(_unused50_11 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_10_12)))), gopurs_runtime.Value{})
		_ = _unused52_9_10
		saved_10_15 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_17 := gopurs_runtime.AsEffectRef(saved_10_15)
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		input_11_16 := refRd_val_17
		_unused58_10_14 := gopurs_runtime.Apply(Call_Main_checkMaybe("empty, true", "Nothing", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(_unused56_12 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), input_11_16)))), gopurs_runtime.Value{})
		_ = _unused58_10_14
		saved_11_19 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(0)}))
		refRd_st_21 := gopurs_runtime.AsEffectRef(saved_11_19)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		input_12_20 := refRd_val_21
		_unused64_11_18 := gopurs_runtime.Apply(Call_Main_checkMaybe("singleton, false", "Nothing", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(_unused62_13 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_12_20)))), gopurs_runtime.Value{})
		_ = _unused64_11_18
		saved_12_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(0)}))
		refRd_st_25 := gopurs_runtime.AsEffectRef(saved_12_23)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		input_13_24 := refRd_val_25
		_unused70_12_22 := gopurs_runtime.Apply(Call_Main_checkMaybe("singleton, true", "(Just 0)", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(_unused68_14 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), input_13_24)))), gopurs_runtime.Value{})
		_ = _unused70_12_22
		saved_13_27 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_29 := gopurs_runtime.AsEffectRef(saved_13_27)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		input_14_28 := refRd_val_29
		_unused76_13_26 := gopurs_runtime.Apply(Call_Main_checkMaybe("later match", "(Just 2)", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(_dollar_w0_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_15.IntVal) == (int64(3)))
		}), input_14_28)))), gopurs_runtime.Value{})
		_ = _unused76_13_26
		saved_14_31 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_33 := gopurs_runtime.AsEffectRef(saved_14_31)
		refRd_st_33.Mu.Lock()
		refRd_val_33 := refRd_st_33.Val
		refRd_st_33.Mu.Unlock()
		input_15_32 := refRd_val_33
		_unused82_14_30 := gopurs_runtime.Apply(Call_Main_checkMaybe("no match", "Nothing", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(_dollar_w0_16 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_16.IntVal) == (int64(4)))
		}), input_15_32)))), gopurs_runtime.Value{})
		_ = _unused82_14_30
		saved_15_35 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_37 := gopurs_runtime.AsEffectRef(saved_15_35)
		refRd_st_37.Mu.Lock()
		refRd_val_37 := refRd_st_37.Val
		refRd_st_37.Mu.Unlock()
		input_16_36 := refRd_val_37
		__local_var_17_38 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_17 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_16_36)
		_ = __local_var_17_38
		var __t114 gopurs_runtime.Value
		{
			if __local_var_17_38.Type == 9 && __local_var_17_38.IntVal == 930809136 && __local_var_17_38.UnsafePtr != nil {
				var __t89 gopurs_runtime.Value
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_17_38.UnsafePtr).V0.IntVal) == (int64(0)) {
						message_18_39 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
						arrayEq_arg_41 := []int64{}
						_ = arrayEq_arg_41
						arrayEq_arg_42 := []int64{}
						_ = arrayEq_arg_42
						result_19_40 := func() bool {
							arrayEq_leftValue := arrayEq_arg_41
							arrayEq_rightValue := arrayEq_arg_42
							arrayEq_left_43 := arrayEq_leftValue
							_ = arrayEq_left_43
							arrayEq_right_43 := arrayEq_rightValue
							_ = arrayEq_right_43
							return gopurs_runtime.EqualIntArray(arrayEq_left_43, arrayEq_right_43)
							return true
						}()
						_ = result_19_40
						__local_var_20_43 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_39))
						_ = __local_var_20_43
						var __t46 gopurs_runtime.Value
						if (result_19_40) != (true) {
							__t46 = gopurs_runtime.Apply(__local_var_20_43, gopurs_runtime.Value{})
						} else {
							__t46 = Get_Data_Unit_unit()
						}
						_unused21_21_45 := __t46
						_ = _unused21_21_45
						__ffi_effect_arg_48 := message_18_39
						__ffi_effect_arg_49 := result_19_40
						_unused16_21_44 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_48, __ffi_effect_arg_49)
						_ = _unused16_21_44
						message_22_50 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_16_36).StrVal())
						arrayEq_arg_52 := input_16_36
						_ = arrayEq_arg_52
						arrayEq_arg_53 := []int64{}
						_ = arrayEq_arg_53
						result_23_51 := func() bool {
							arrayEq_leftValue := arrayEq_arg_52
							arrayEq_rightValue := arrayEq_arg_53
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_23_51
						__local_var_24_54 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_50))
						_ = __local_var_24_54
						var __t57 gopurs_runtime.Value
						if (result_23_51) != (true) {
							__t57 = gopurs_runtime.Apply(__local_var_24_54, gopurs_runtime.Value{})
						} else {
							__t57 = Get_Data_Unit_unit()
						}
						_unused21_25_56 := __t57
						_ = _unused21_25_56
						__ffi_effect_arg_59 := message_22_50
						__ffi_effect_arg_60 := result_23_51
						_unused23_25_55 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_59, __ffi_effect_arg_60)
						_ = _unused23_25_55
						__ffi_effect_arg_62 := "span empty"
						__t89 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_62)
						goto end_branch_89
					}
				}
				{
					__local_var_18_63 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_17_38.UnsafePtr).V0.IntVal), input_16_36)
					__local_var_19_64 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_17_38.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_16_36))), input_16_36)
					_ = __local_var_19_64
					message_20_65 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_18_63).StrVal())
					arrayEq_arg_67 := __local_var_18_63
					_ = arrayEq_arg_67
					arrayEq_arg_68 := []int64{}
					_ = arrayEq_arg_68
					result_21_66 := func() bool {
						arrayEq_leftValue := arrayEq_arg_67
						arrayEq_rightValue := arrayEq_arg_68
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_21_66
					__local_var_22_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_65))
					_ = __local_var_22_69
					var __t72 gopurs_runtime.Value
					if (result_21_66) != (true) {
						__t72 = gopurs_runtime.Apply(__local_var_22_69, gopurs_runtime.Value{})
					} else {
						__t72 = Get_Data_Unit_unit()
					}
					_unused21_23_71 := __t72
					_ = _unused21_23_71
					__ffi_effect_arg_74 := message_20_65
					__ffi_effect_arg_75 := result_21_66
					_unused16_23_70 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_74, __ffi_effect_arg_75)
					_ = _unused16_23_70
					message_24_76 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_19_64).StrVal())
					arrayEq_arg_78 := __local_var_19_64
					_ = arrayEq_arg_78
					arrayEq_arg_79 := []int64{}
					_ = arrayEq_arg_79
					result_25_77 := func() bool {
						arrayEq_leftValue := arrayEq_arg_78
						arrayEq_rightValue := arrayEq_arg_79
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_25_77
					__local_var_26_80 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_76))
					_ = __local_var_26_80
					var __t83 gopurs_runtime.Value
					if (result_25_77) != (true) {
						__t83 = gopurs_runtime.Apply(__local_var_26_80, gopurs_runtime.Value{})
					} else {
						__t83 = Get_Data_Unit_unit()
					}
					_unused21_27_82 := __t83
					_ = _unused21_27_82
					__ffi_effect_arg_85 := message_24_76
					__ffi_effect_arg_86 := result_25_77
					_unused23_27_81 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_85, __ffi_effect_arg_86)
					_ = _unused23_27_81
					__ffi_effect_arg_88 := "span empty"
					__t89 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_88)
				}
			end_branch_89:
				__t114 = __t89
				goto end_branch_114
			}
		}
		{
			if __local_var_17_38.Type == 9 && __local_var_17_38.IntVal == 930809136 && __local_var_17_38.UnsafePtr == nil {
				message_18_90 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_16_36).StrVal())
				arrayEq_arg_92 := input_16_36
				_ = arrayEq_arg_92
				arrayEq_arg_93 := []int64{}
				_ = arrayEq_arg_93
				result_19_91 := func() bool {
					arrayEq_leftValue := arrayEq_arg_92
					arrayEq_rightValue := arrayEq_arg_93
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_19_91
				__local_var_20_94 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_90))
				_ = __local_var_20_94
				var __t97 gopurs_runtime.Value
				if (result_19_91) != (true) {
					__t97 = gopurs_runtime.Apply(__local_var_20_94, gopurs_runtime.Value{})
				} else {
					__t97 = Get_Data_Unit_unit()
				}
				_unused21_21_96 := __t97
				_ = _unused21_21_96
				__ffi_effect_arg_99 := message_18_90
				__ffi_effect_arg_100 := result_19_91
				_unused16_21_95 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_99, __ffi_effect_arg_100)
				_ = _unused16_21_95
				message_22_101 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
				arrayEq_arg_103 := []int64{}
				_ = arrayEq_arg_103
				arrayEq_arg_104 := []int64{}
				_ = arrayEq_arg_104
				result_23_102 := func() bool {
					arrayEq_leftValue := arrayEq_arg_103
					arrayEq_rightValue := arrayEq_arg_104
					arrayEq_left_105 := arrayEq_leftValue
					_ = arrayEq_left_105
					arrayEq_right_105 := arrayEq_rightValue
					_ = arrayEq_right_105
					return gopurs_runtime.EqualIntArray(arrayEq_left_105, arrayEq_right_105)
					return true
				}()
				_ = result_23_102
				__local_var_24_105 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_101))
				_ = __local_var_24_105
				var __t108 gopurs_runtime.Value
				if (result_23_102) != (true) {
					__t108 = gopurs_runtime.Apply(__local_var_24_105, gopurs_runtime.Value{})
				} else {
					__t108 = Get_Data_Unit_unit()
				}
				_unused21_25_107 := __t108
				_ = _unused21_25_107
				__ffi_effect_arg_110 := message_22_101
				__ffi_effect_arg_111 := result_23_102
				_unused23_25_106 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_110, __ffi_effect_arg_111)
				_ = _unused23_25_106
				__ffi_effect_arg_113 := "span empty"
				__t114 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_113)
				goto end_branch_114
			}
		}
		{
			__t114 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_114:
		_unused90_15_34 := __t114
		_ = _unused90_15_34
		__local_var_16_115 := []int64{int64(1)}
		_ = __local_var_16_115
		saved_17_117 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1)}))
		refRd_st_119 := gopurs_runtime.AsEffectRef(saved_17_117)
		refRd_st_119.Mu.Lock()
		refRd_val_119 := refRd_st_119.Val
		refRd_st_119.Mu.Unlock()
		input_18_118 := refRd_val_119
		__local_var_19_120 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_19 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_18_118)
		_ = __local_var_19_120
		var __t196 gopurs_runtime.Value
		{
			if __local_var_19_120.Type == 9 && __local_var_19_120.IntVal == 930809136 && __local_var_19_120.UnsafePtr != nil {
				var __t171 gopurs_runtime.Value
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_19_120.UnsafePtr).V0.IntVal) == (int64(0)) {
						message_20_121 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_16_115)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
						arrayEq_arg_123 := []int64{}
						_ = arrayEq_arg_123
						arrayEq_arg_124 := __local_var_16_115
						_ = arrayEq_arg_124
						result_21_122 := func() bool {
							arrayEq_leftValue := arrayEq_arg_123
							arrayEq_rightValue := arrayEq_arg_124
							arrayEq_left_125 := arrayEq_leftValue
							_ = arrayEq_left_125
							arrayEq_right_125 := arrayEq_rightValue
							_ = arrayEq_right_125
							return gopurs_runtime.EqualIntArray(arrayEq_left_125, arrayEq_right_125)
							return true
						}()
						_ = result_21_122
						__local_var_22_125 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_121))
						_ = __local_var_22_125
						var __t128 gopurs_runtime.Value
						if (result_21_122) != (true) {
							__t128 = gopurs_runtime.Apply(__local_var_22_125, gopurs_runtime.Value{})
						} else {
							__t128 = Get_Data_Unit_unit()
						}
						_unused21_23_127 := __t128
						_ = _unused21_23_127
						__ffi_effect_arg_130 := message_20_121
						__ffi_effect_arg_131 := result_21_122
						_unused16_23_126 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_130, __ffi_effect_arg_131)
						_ = _unused16_23_126
						message_24_132 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_18_118).StrVal())
						arrayEq_arg_134 := input_18_118
						_ = arrayEq_arg_134
						arrayEq_arg_135 := []int64{}
						_ = arrayEq_arg_135
						result_25_133 := func() bool {
							arrayEq_leftValue := arrayEq_arg_134
							arrayEq_rightValue := arrayEq_arg_135
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_25_133
						__local_var_26_136 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_132))
						_ = __local_var_26_136
						var __t139 gopurs_runtime.Value
						if (result_25_133) != (true) {
							__t139 = gopurs_runtime.Apply(__local_var_26_136, gopurs_runtime.Value{})
						} else {
							__t139 = Get_Data_Unit_unit()
						}
						_unused21_27_138 := __t139
						_ = _unused21_27_138
						__ffi_effect_arg_141 := message_24_132
						__ffi_effect_arg_142 := result_25_133
						_unused23_27_137 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_141, __ffi_effect_arg_142)
						_ = _unused23_27_137
						__ffi_effect_arg_144 := "span singleton all"
						__t171 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_144)
						goto end_branch_171
					}
				}
				{
					__local_var_20_145 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_19_120.UnsafePtr).V0.IntVal), input_18_118)
					__local_var_21_146 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_19_120.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_18_118))), input_18_118)
					_ = __local_var_21_146
					message_22_147 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_16_115)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_20_145).StrVal())
					arrayEq_arg_149 := __local_var_20_145
					_ = arrayEq_arg_149
					arrayEq_arg_150 := __local_var_16_115
					_ = arrayEq_arg_150
					result_23_148 := func() bool {
						arrayEq_leftValue := arrayEq_arg_149
						arrayEq_rightValue := arrayEq_arg_150
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_23_148
					__local_var_24_151 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_147))
					_ = __local_var_24_151
					var __t154 gopurs_runtime.Value
					if (result_23_148) != (true) {
						__t154 = gopurs_runtime.Apply(__local_var_24_151, gopurs_runtime.Value{})
					} else {
						__t154 = Get_Data_Unit_unit()
					}
					_unused21_25_153 := __t154
					_ = _unused21_25_153
					__ffi_effect_arg_156 := message_22_147
					__ffi_effect_arg_157 := result_23_148
					_unused16_25_152 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_156, __ffi_effect_arg_157)
					_ = _unused16_25_152
					message_26_158 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_21_146).StrVal())
					arrayEq_arg_160 := __local_var_21_146
					_ = arrayEq_arg_160
					arrayEq_arg_161 := []int64{}
					_ = arrayEq_arg_161
					result_27_159 := func() bool {
						arrayEq_leftValue := arrayEq_arg_160
						arrayEq_rightValue := arrayEq_arg_161
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_27_159
					__local_var_28_162 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_158))
					_ = __local_var_28_162
					var __t165 gopurs_runtime.Value
					if (result_27_159) != (true) {
						__t165 = gopurs_runtime.Apply(__local_var_28_162, gopurs_runtime.Value{})
					} else {
						__t165 = Get_Data_Unit_unit()
					}
					_unused21_29_164 := __t165
					_ = _unused21_29_164
					__ffi_effect_arg_167 := message_26_158
					__ffi_effect_arg_168 := result_27_159
					_unused23_29_163 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_167, __ffi_effect_arg_168)
					_ = _unused23_29_163
					__ffi_effect_arg_170 := "span singleton all"
					__t171 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_170)
				}
			end_branch_171:
				__t196 = __t171
				goto end_branch_196
			}
		}
		{
			if __local_var_19_120.Type == 9 && __local_var_19_120.IntVal == 930809136 && __local_var_19_120.UnsafePtr == nil {
				message_20_172 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_16_115)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_18_118).StrVal())
				arrayEq_arg_174 := input_18_118
				_ = arrayEq_arg_174
				arrayEq_arg_175 := __local_var_16_115
				_ = arrayEq_arg_175
				result_21_173 := func() bool {
					arrayEq_leftValue := arrayEq_arg_174
					arrayEq_rightValue := arrayEq_arg_175
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_21_173
				__local_var_22_176 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_172))
				_ = __local_var_22_176
				var __t179 gopurs_runtime.Value
				if (result_21_173) != (true) {
					__t179 = gopurs_runtime.Apply(__local_var_22_176, gopurs_runtime.Value{})
				} else {
					__t179 = Get_Data_Unit_unit()
				}
				_unused21_23_178 := __t179
				_ = _unused21_23_178
				__ffi_effect_arg_181 := message_20_172
				__ffi_effect_arg_182 := result_21_173
				_unused16_23_177 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_181, __ffi_effect_arg_182)
				_ = _unused16_23_177
				message_24_183 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
				arrayEq_arg_185 := []int64{}
				_ = arrayEq_arg_185
				arrayEq_arg_186 := []int64{}
				_ = arrayEq_arg_186
				result_25_184 := func() bool {
					arrayEq_leftValue := arrayEq_arg_185
					arrayEq_rightValue := arrayEq_arg_186
					arrayEq_left_187 := arrayEq_leftValue
					_ = arrayEq_left_187
					arrayEq_right_187 := arrayEq_rightValue
					_ = arrayEq_right_187
					return gopurs_runtime.EqualIntArray(arrayEq_left_187, arrayEq_right_187)
					return true
				}()
				_ = result_25_184
				__local_var_26_187 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_183))
				_ = __local_var_26_187
				var __t190 gopurs_runtime.Value
				if (result_25_184) != (true) {
					__t190 = gopurs_runtime.Apply(__local_var_26_187, gopurs_runtime.Value{})
				} else {
					__t190 = Get_Data_Unit_unit()
				}
				_unused21_27_189 := __t190
				_ = _unused21_27_189
				__ffi_effect_arg_192 := message_24_183
				__ffi_effect_arg_193 := result_25_184
				_unused23_27_188 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_192, __ffi_effect_arg_193)
				_ = _unused23_27_188
				__ffi_effect_arg_195 := "span singleton all"
				__t196 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_195)
				goto end_branch_196
			}
		}
		{
			__t196 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_196:
		_unused98_17_116 := __t196
		_ = _unused98_17_116
		__local_var_18_197 := []int64{int64(1)}
		_ = __local_var_18_197
		saved_19_199 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1)}))
		refRd_st_201 := gopurs_runtime.AsEffectRef(saved_19_199)
		refRd_st_201.Mu.Lock()
		refRd_val_201 := refRd_st_201.Val
		refRd_st_201.Mu.Unlock()
		input_20_200 := refRd_val_201
		__local_var_21_202 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_21 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), input_20_200)
		_ = __local_var_21_202
		var __t278 gopurs_runtime.Value
		{
			if __local_var_21_202.Type == 9 && __local_var_21_202.IntVal == 930809136 && __local_var_21_202.UnsafePtr != nil {
				var __t253 gopurs_runtime.Value
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_21_202.UnsafePtr).V0.IntVal) == (int64(0)) {
						message_22_203 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
						arrayEq_arg_205 := []int64{}
						_ = arrayEq_arg_205
						arrayEq_arg_206 := []int64{}
						_ = arrayEq_arg_206
						result_23_204 := func() bool {
							arrayEq_leftValue := arrayEq_arg_205
							arrayEq_rightValue := arrayEq_arg_206
							arrayEq_left_207 := arrayEq_leftValue
							_ = arrayEq_left_207
							arrayEq_right_207 := arrayEq_rightValue
							_ = arrayEq_right_207
							return gopurs_runtime.EqualIntArray(arrayEq_left_207, arrayEq_right_207)
							return true
						}()
						_ = result_23_204
						__local_var_24_207 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_203))
						_ = __local_var_24_207
						var __t210 gopurs_runtime.Value
						if (result_23_204) != (true) {
							__t210 = gopurs_runtime.Apply(__local_var_24_207, gopurs_runtime.Value{})
						} else {
							__t210 = Get_Data_Unit_unit()
						}
						_unused21_25_209 := __t210
						_ = _unused21_25_209
						__ffi_effect_arg_212 := message_22_203
						__ffi_effect_arg_213 := result_23_204
						_unused16_25_208 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_212, __ffi_effect_arg_213)
						_ = _unused16_25_208
						message_26_214 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_197)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_20_200).StrVal())
						arrayEq_arg_216 := input_20_200
						_ = arrayEq_arg_216
						arrayEq_arg_217 := __local_var_18_197
						_ = arrayEq_arg_217
						result_27_215 := func() bool {
							arrayEq_leftValue := arrayEq_arg_216
							arrayEq_rightValue := arrayEq_arg_217
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_27_215
						__local_var_28_218 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_214))
						_ = __local_var_28_218
						var __t221 gopurs_runtime.Value
						if (result_27_215) != (true) {
							__t221 = gopurs_runtime.Apply(__local_var_28_218, gopurs_runtime.Value{})
						} else {
							__t221 = Get_Data_Unit_unit()
						}
						_unused21_29_220 := __t221
						_ = _unused21_29_220
						__ffi_effect_arg_223 := message_26_214
						__ffi_effect_arg_224 := result_27_215
						_unused23_29_219 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_223, __ffi_effect_arg_224)
						_ = _unused23_29_219
						__ffi_effect_arg_226 := "span singleton none"
						__t253 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_226)
						goto end_branch_253
					}
				}
				{
					__local_var_22_227 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_21_202.UnsafePtr).V0.IntVal), input_20_200)
					__local_var_23_228 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_21_202.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_20_200))), input_20_200)
					_ = __local_var_23_228
					message_24_229 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_22_227).StrVal())
					arrayEq_arg_231 := __local_var_22_227
					_ = arrayEq_arg_231
					arrayEq_arg_232 := []int64{}
					_ = arrayEq_arg_232
					result_25_230 := func() bool {
						arrayEq_leftValue := arrayEq_arg_231
						arrayEq_rightValue := arrayEq_arg_232
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_25_230
					__local_var_26_233 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_229))
					_ = __local_var_26_233
					var __t236 gopurs_runtime.Value
					if (result_25_230) != (true) {
						__t236 = gopurs_runtime.Apply(__local_var_26_233, gopurs_runtime.Value{})
					} else {
						__t236 = Get_Data_Unit_unit()
					}
					_unused21_27_235 := __t236
					_ = _unused21_27_235
					__ffi_effect_arg_238 := message_24_229
					__ffi_effect_arg_239 := result_25_230
					_unused16_27_234 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_238, __ffi_effect_arg_239)
					_ = _unused16_27_234
					message_28_240 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_197)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_23_228).StrVal())
					arrayEq_arg_242 := __local_var_23_228
					_ = arrayEq_arg_242
					arrayEq_arg_243 := __local_var_18_197
					_ = arrayEq_arg_243
					result_29_241 := func() bool {
						arrayEq_leftValue := arrayEq_arg_242
						arrayEq_rightValue := arrayEq_arg_243
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_29_241
					__local_var_30_244 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_240))
					_ = __local_var_30_244
					var __t247 gopurs_runtime.Value
					if (result_29_241) != (true) {
						__t247 = gopurs_runtime.Apply(__local_var_30_244, gopurs_runtime.Value{})
					} else {
						__t247 = Get_Data_Unit_unit()
					}
					_unused21_31_246 := __t247
					_ = _unused21_31_246
					__ffi_effect_arg_249 := message_28_240
					__ffi_effect_arg_250 := result_29_241
					_unused23_31_245 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_249, __ffi_effect_arg_250)
					_ = _unused23_31_245
					__ffi_effect_arg_252 := "span singleton none"
					__t253 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_252)
				}
			end_branch_253:
				__t278 = __t253
				goto end_branch_278
			}
		}
		{
			if __local_var_21_202.Type == 9 && __local_var_21_202.IntVal == 930809136 && __local_var_21_202.UnsafePtr == nil {
				message_22_254 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_20_200).StrVal())
				arrayEq_arg_256 := input_20_200
				_ = arrayEq_arg_256
				arrayEq_arg_257 := []int64{}
				_ = arrayEq_arg_257
				result_23_255 := func() bool {
					arrayEq_leftValue := arrayEq_arg_256
					arrayEq_rightValue := arrayEq_arg_257
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_23_255
				__local_var_24_258 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_254))
				_ = __local_var_24_258
				var __t261 gopurs_runtime.Value
				if (result_23_255) != (true) {
					__t261 = gopurs_runtime.Apply(__local_var_24_258, gopurs_runtime.Value{})
				} else {
					__t261 = Get_Data_Unit_unit()
				}
				_unused21_25_260 := __t261
				_ = _unused21_25_260
				__ffi_effect_arg_263 := message_22_254
				__ffi_effect_arg_264 := result_23_255
				_unused16_25_259 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_263, __ffi_effect_arg_264)
				_ = _unused16_25_259
				message_26_265 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_197)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
				arrayEq_arg_267 := []int64{}
				_ = arrayEq_arg_267
				arrayEq_arg_268 := __local_var_18_197
				_ = arrayEq_arg_268
				result_27_266 := func() bool {
					arrayEq_leftValue := arrayEq_arg_267
					arrayEq_rightValue := arrayEq_arg_268
					arrayEq_left_269 := arrayEq_leftValue
					_ = arrayEq_left_269
					arrayEq_right_269 := arrayEq_rightValue
					_ = arrayEq_right_269
					return gopurs_runtime.EqualIntArray(arrayEq_left_269, arrayEq_right_269)
					return true
				}()
				_ = result_27_266
				__local_var_28_269 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_265))
				_ = __local_var_28_269
				var __t272 gopurs_runtime.Value
				if (result_27_266) != (true) {
					__t272 = gopurs_runtime.Apply(__local_var_28_269, gopurs_runtime.Value{})
				} else {
					__t272 = Get_Data_Unit_unit()
				}
				_unused21_29_271 := __t272
				_ = _unused21_29_271
				__ffi_effect_arg_274 := message_26_265
				__ffi_effect_arg_275 := result_27_266
				_unused23_29_270 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_274, __ffi_effect_arg_275)
				_ = _unused23_29_270
				__ffi_effect_arg_277 := "span singleton none"
				__t278 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_277)
				goto end_branch_278
			}
		}
		{
			__t278 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_278:
		_unused106_19_198 := __t278
		_ = _unused106_19_198
		__local_var_20_279 := []int64{int64(1), int64(2), int64(3)}
		_ = __local_var_20_279
		saved_21_281 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_283 := gopurs_runtime.AsEffectRef(saved_21_281)
		refRd_st_283.Mu.Lock()
		refRd_val_283 := refRd_st_283.Val
		refRd_st_283.Mu.Unlock()
		input_22_282 := refRd_val_283
		__local_var_23_284 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_22_282)
		_ = __local_var_23_284
		var __t360 gopurs_runtime.Value
		{
			if __local_var_23_284.Type == 9 && __local_var_23_284.IntVal == 930809136 && __local_var_23_284.UnsafePtr != nil {
				var __t335 gopurs_runtime.Value
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_23_284.UnsafePtr).V0.IntVal) == (int64(0)) {
						message_24_285 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_20_279)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
						arrayEq_arg_287 := []int64{}
						_ = arrayEq_arg_287
						arrayEq_arg_288 := __local_var_20_279
						_ = arrayEq_arg_288
						result_25_286 := func() bool {
							arrayEq_leftValue := arrayEq_arg_287
							arrayEq_rightValue := arrayEq_arg_288
							arrayEq_left_289 := arrayEq_leftValue
							_ = arrayEq_left_289
							arrayEq_right_289 := arrayEq_rightValue
							_ = arrayEq_right_289
							return gopurs_runtime.EqualIntArray(arrayEq_left_289, arrayEq_right_289)
							return true
						}()
						_ = result_25_286
						__local_var_26_289 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_285))
						_ = __local_var_26_289
						var __t292 gopurs_runtime.Value
						if (result_25_286) != (true) {
							__t292 = gopurs_runtime.Apply(__local_var_26_289, gopurs_runtime.Value{})
						} else {
							__t292 = Get_Data_Unit_unit()
						}
						_unused21_27_291 := __t292
						_ = _unused21_27_291
						__ffi_effect_arg_294 := message_24_285
						__ffi_effect_arg_295 := result_25_286
						_unused16_27_290 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_294, __ffi_effect_arg_295)
						_ = _unused16_27_290
						message_28_296 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_22_282).StrVal())
						arrayEq_arg_298 := input_22_282
						_ = arrayEq_arg_298
						arrayEq_arg_299 := []int64{}
						_ = arrayEq_arg_299
						result_29_297 := func() bool {
							arrayEq_leftValue := arrayEq_arg_298
							arrayEq_rightValue := arrayEq_arg_299
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_29_297
						__local_var_30_300 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_296))
						_ = __local_var_30_300
						var __t303 gopurs_runtime.Value
						if (result_29_297) != (true) {
							__t303 = gopurs_runtime.Apply(__local_var_30_300, gopurs_runtime.Value{})
						} else {
							__t303 = Get_Data_Unit_unit()
						}
						_unused21_31_302 := __t303
						_ = _unused21_31_302
						__ffi_effect_arg_305 := message_28_296
						__ffi_effect_arg_306 := result_29_297
						_unused23_31_301 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_305, __ffi_effect_arg_306)
						_ = _unused23_31_301
						__ffi_effect_arg_308 := "span all"
						__t335 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_308)
						goto end_branch_335
					}
				}
				{
					__local_var_24_309 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_23_284.UnsafePtr).V0.IntVal), input_22_282)
					__local_var_25_310 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_23_284.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_22_282))), input_22_282)
					_ = __local_var_25_310
					message_26_311 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_20_279)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_24_309).StrVal())
					arrayEq_arg_313 := __local_var_24_309
					_ = arrayEq_arg_313
					arrayEq_arg_314 := __local_var_20_279
					_ = arrayEq_arg_314
					result_27_312 := func() bool {
						arrayEq_leftValue := arrayEq_arg_313
						arrayEq_rightValue := arrayEq_arg_314
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_27_312
					__local_var_28_315 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_311))
					_ = __local_var_28_315
					var __t318 gopurs_runtime.Value
					if (result_27_312) != (true) {
						__t318 = gopurs_runtime.Apply(__local_var_28_315, gopurs_runtime.Value{})
					} else {
						__t318 = Get_Data_Unit_unit()
					}
					_unused21_29_317 := __t318
					_ = _unused21_29_317
					__ffi_effect_arg_320 := message_26_311
					__ffi_effect_arg_321 := result_27_312
					_unused16_29_316 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_320, __ffi_effect_arg_321)
					_ = _unused16_29_316
					message_30_322 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_25_310).StrVal())
					arrayEq_arg_324 := __local_var_25_310
					_ = arrayEq_arg_324
					arrayEq_arg_325 := []int64{}
					_ = arrayEq_arg_325
					result_31_323 := func() bool {
						arrayEq_leftValue := arrayEq_arg_324
						arrayEq_rightValue := arrayEq_arg_325
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_31_323
					__local_var_32_326 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_322))
					_ = __local_var_32_326
					var __t329 gopurs_runtime.Value
					if (result_31_323) != (true) {
						__t329 = gopurs_runtime.Apply(__local_var_32_326, gopurs_runtime.Value{})
					} else {
						__t329 = Get_Data_Unit_unit()
					}
					_unused21_33_328 := __t329
					_ = _unused21_33_328
					__ffi_effect_arg_331 := message_30_322
					__ffi_effect_arg_332 := result_31_323
					_unused23_33_327 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_331, __ffi_effect_arg_332)
					_ = _unused23_33_327
					__ffi_effect_arg_334 := "span all"
					__t335 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_334)
				}
			end_branch_335:
				__t360 = __t335
				goto end_branch_360
			}
		}
		{
			if __local_var_23_284.Type == 9 && __local_var_23_284.IntVal == 930809136 && __local_var_23_284.UnsafePtr == nil {
				message_24_336 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_20_279)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_22_282).StrVal())
				arrayEq_arg_338 := input_22_282
				_ = arrayEq_arg_338
				arrayEq_arg_339 := __local_var_20_279
				_ = arrayEq_arg_339
				result_25_337 := func() bool {
					arrayEq_leftValue := arrayEq_arg_338
					arrayEq_rightValue := arrayEq_arg_339
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_25_337
				__local_var_26_340 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_336))
				_ = __local_var_26_340
				var __t343 gopurs_runtime.Value
				if (result_25_337) != (true) {
					__t343 = gopurs_runtime.Apply(__local_var_26_340, gopurs_runtime.Value{})
				} else {
					__t343 = Get_Data_Unit_unit()
				}
				_unused21_27_342 := __t343
				_ = _unused21_27_342
				__ffi_effect_arg_345 := message_24_336
				__ffi_effect_arg_346 := result_25_337
				_unused16_27_341 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_345, __ffi_effect_arg_346)
				_ = _unused16_27_341
				message_28_347 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
				arrayEq_arg_349 := []int64{}
				_ = arrayEq_arg_349
				arrayEq_arg_350 := []int64{}
				_ = arrayEq_arg_350
				result_29_348 := func() bool {
					arrayEq_leftValue := arrayEq_arg_349
					arrayEq_rightValue := arrayEq_arg_350
					arrayEq_left_351 := arrayEq_leftValue
					_ = arrayEq_left_351
					arrayEq_right_351 := arrayEq_rightValue
					_ = arrayEq_right_351
					return gopurs_runtime.EqualIntArray(arrayEq_left_351, arrayEq_right_351)
					return true
				}()
				_ = result_29_348
				__local_var_30_351 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_347))
				_ = __local_var_30_351
				var __t354 gopurs_runtime.Value
				if (result_29_348) != (true) {
					__t354 = gopurs_runtime.Apply(__local_var_30_351, gopurs_runtime.Value{})
				} else {
					__t354 = Get_Data_Unit_unit()
				}
				_unused21_31_353 := __t354
				_ = _unused21_31_353
				__ffi_effect_arg_356 := message_28_347
				__ffi_effect_arg_357 := result_29_348
				_unused23_31_352 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_356, __ffi_effect_arg_357)
				_ = _unused23_31_352
				__ffi_effect_arg_359 := "span all"
				__t360 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_359)
				goto end_branch_360
			}
		}
		{
			__t360 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_360:
		_unused114_21_280 := __t360
		_ = _unused114_21_280
		__local_var_22_361 := []int64{int64(1), int64(2)}
		_ = __local_var_22_361
		__local_var_23_362 := []int64{int64(3)}
		_ = __local_var_23_362
		saved_24_364 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_366 := gopurs_runtime.AsEffectRef(saved_24_364)
		refRd_st_366.Mu.Lock()
		refRd_val_366 := refRd_st_366.Val
		refRd_st_366.Mu.Unlock()
		input_25_365 := refRd_val_366
		__local_var_26_367 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_26 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((x_26.IntVal) < (int64(3))) != (true))
		}), input_25_365)
		_ = __local_var_26_367
		var __t443 gopurs_runtime.Value
		{
			if __local_var_26_367.Type == 9 && __local_var_26_367.IntVal == 930809136 && __local_var_26_367.UnsafePtr != nil {
				var __t418 gopurs_runtime.Value
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_26_367.UnsafePtr).V0.IntVal) == (int64(0)) {
						message_27_368 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_22_361)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
						arrayEq_arg_370 := []int64{}
						_ = arrayEq_arg_370
						arrayEq_arg_371 := __local_var_22_361
						_ = arrayEq_arg_371
						result_28_369 := func() bool {
							arrayEq_leftValue := arrayEq_arg_370
							arrayEq_rightValue := arrayEq_arg_371
							arrayEq_left_372 := arrayEq_leftValue
							_ = arrayEq_left_372
							arrayEq_right_372 := arrayEq_rightValue
							_ = arrayEq_right_372
							return gopurs_runtime.EqualIntArray(arrayEq_left_372, arrayEq_right_372)
							return true
						}()
						_ = result_28_369
						__local_var_29_372 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_368))
						_ = __local_var_29_372
						var __t375 gopurs_runtime.Value
						if (result_28_369) != (true) {
							__t375 = gopurs_runtime.Apply(__local_var_29_372, gopurs_runtime.Value{})
						} else {
							__t375 = Get_Data_Unit_unit()
						}
						_unused21_30_374 := __t375
						_ = _unused21_30_374
						__ffi_effect_arg_377 := message_27_368
						__ffi_effect_arg_378 := result_28_369
						_unused16_30_373 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_377, __ffi_effect_arg_378)
						_ = _unused16_30_373
						message_31_379 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_23_362)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_25_365).StrVal())
						arrayEq_arg_381 := input_25_365
						_ = arrayEq_arg_381
						arrayEq_arg_382 := __local_var_23_362
						_ = arrayEq_arg_382
						result_32_380 := func() bool {
							arrayEq_leftValue := arrayEq_arg_381
							arrayEq_rightValue := arrayEq_arg_382
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_32_380
						__local_var_33_383 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_379))
						_ = __local_var_33_383
						var __t386 gopurs_runtime.Value
						if (result_32_380) != (true) {
							__t386 = gopurs_runtime.Apply(__local_var_33_383, gopurs_runtime.Value{})
						} else {
							__t386 = Get_Data_Unit_unit()
						}
						_unused21_34_385 := __t386
						_ = _unused21_34_385
						__ffi_effect_arg_388 := message_31_379
						__ffi_effect_arg_389 := result_32_380
						_unused23_34_384 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_388, __ffi_effect_arg_389)
						_ = _unused23_34_384
						__ffi_effect_arg_391 := "span prefix"
						__t418 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_391)
						goto end_branch_418
					}
				}
				{
					__local_var_27_392 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_26_367.UnsafePtr).V0.IntVal), input_25_365)
					__local_var_28_393 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_26_367.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_25_365))), input_25_365)
					_ = __local_var_28_393
					message_29_394 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_22_361)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_27_392).StrVal())
					arrayEq_arg_396 := __local_var_27_392
					_ = arrayEq_arg_396
					arrayEq_arg_397 := __local_var_22_361
					_ = arrayEq_arg_397
					result_30_395 := func() bool {
						arrayEq_leftValue := arrayEq_arg_396
						arrayEq_rightValue := arrayEq_arg_397
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_30_395
					__local_var_31_398 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_394))
					_ = __local_var_31_398
					var __t401 gopurs_runtime.Value
					if (result_30_395) != (true) {
						__t401 = gopurs_runtime.Apply(__local_var_31_398, gopurs_runtime.Value{})
					} else {
						__t401 = Get_Data_Unit_unit()
					}
					_unused21_32_400 := __t401
					_ = _unused21_32_400
					__ffi_effect_arg_403 := message_29_394
					__ffi_effect_arg_404 := result_30_395
					_unused16_32_399 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_403, __ffi_effect_arg_404)
					_ = _unused16_32_399
					message_33_405 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_23_362)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_28_393).StrVal())
					arrayEq_arg_407 := __local_var_28_393
					_ = arrayEq_arg_407
					arrayEq_arg_408 := __local_var_23_362
					_ = arrayEq_arg_408
					result_34_406 := func() bool {
						arrayEq_leftValue := arrayEq_arg_407
						arrayEq_rightValue := arrayEq_arg_408
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_34_406
					__local_var_35_409 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_405))
					_ = __local_var_35_409
					var __t412 gopurs_runtime.Value
					if (result_34_406) != (true) {
						__t412 = gopurs_runtime.Apply(__local_var_35_409, gopurs_runtime.Value{})
					} else {
						__t412 = Get_Data_Unit_unit()
					}
					_unused21_36_411 := __t412
					_ = _unused21_36_411
					__ffi_effect_arg_414 := message_33_405
					__ffi_effect_arg_415 := result_34_406
					_unused23_36_410 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_414, __ffi_effect_arg_415)
					_ = _unused23_36_410
					__ffi_effect_arg_417 := "span prefix"
					__t418 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_417)
				}
			end_branch_418:
				__t443 = __t418
				goto end_branch_443
			}
		}
		{
			if __local_var_26_367.Type == 9 && __local_var_26_367.IntVal == 930809136 && __local_var_26_367.UnsafePtr == nil {
				message_27_419 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_22_361)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_25_365).StrVal())
				arrayEq_arg_421 := input_25_365
				_ = arrayEq_arg_421
				arrayEq_arg_422 := __local_var_22_361
				_ = arrayEq_arg_422
				result_28_420 := func() bool {
					arrayEq_leftValue := arrayEq_arg_421
					arrayEq_rightValue := arrayEq_arg_422
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_28_420
				__local_var_29_423 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_419))
				_ = __local_var_29_423
				var __t426 gopurs_runtime.Value
				if (result_28_420) != (true) {
					__t426 = gopurs_runtime.Apply(__local_var_29_423, gopurs_runtime.Value{})
				} else {
					__t426 = Get_Data_Unit_unit()
				}
				_unused21_30_425 := __t426
				_ = _unused21_30_425
				__ffi_effect_arg_428 := message_27_419
				__ffi_effect_arg_429 := result_28_420
				_unused16_30_424 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_428, __ffi_effect_arg_429)
				_ = _unused16_30_424
				message_31_430 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_23_362)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
				arrayEq_arg_432 := []int64{}
				_ = arrayEq_arg_432
				arrayEq_arg_433 := __local_var_23_362
				_ = arrayEq_arg_433
				result_32_431 := func() bool {
					arrayEq_leftValue := arrayEq_arg_432
					arrayEq_rightValue := arrayEq_arg_433
					arrayEq_left_434 := arrayEq_leftValue
					_ = arrayEq_left_434
					arrayEq_right_434 := arrayEq_rightValue
					_ = arrayEq_right_434
					return gopurs_runtime.EqualIntArray(arrayEq_left_434, arrayEq_right_434)
					return true
				}()
				_ = result_32_431
				__local_var_33_434 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_430))
				_ = __local_var_33_434
				var __t437 gopurs_runtime.Value
				if (result_32_431) != (true) {
					__t437 = gopurs_runtime.Apply(__local_var_33_434, gopurs_runtime.Value{})
				} else {
					__t437 = Get_Data_Unit_unit()
				}
				_unused21_34_436 := __t437
				_ = _unused21_34_436
				__ffi_effect_arg_439 := message_31_430
				__ffi_effect_arg_440 := result_32_431
				_unused23_34_435 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_439, __ffi_effect_arg_440)
				_ = _unused23_34_435
				__ffi_effect_arg_442 := "span prefix"
				__t443 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_442)
				goto end_branch_443
			}
		}
		{
			__t443 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_443:
		_unused122_24_363 := __t443
		_ = _unused122_24_363
		saved_25_444 := gopurs_runtime.NewEffectRef(gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(10000))))
		refRd_st_446 := gopurs_runtime.AsEffectRef(saved_25_444)
		refRd_st_446.Mu.Lock()
		refRd_val_446 := refRd_st_446.Val
		refRd_st_446.Mu.Unlock()
		input_26_445 := refRd_val_446
		__local_var_27_447 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_27 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_26_445)
		_ = __local_var_27_447
		var __t505 gopurs_runtime.Value
		{
			if __local_var_27_447.Type == 9 && __local_var_27_447.IntVal == 930809136 && __local_var_27_447.UnsafePtr != nil {
				var __t489 gopurs_runtime.Value
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_27_447.UnsafePtr).V0.IntVal) == (int64(0)) {
						message_28_448 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10000)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(0)))
						__ffi_effect_arg_451 := message_28_448
						_ = Effect_Console_Error_runEffectWorker(__ffi_effect_arg_451)
						__ffi_effect_arg_453 := message_28_448
						__ffi_effect_arg_454 := false
						_unused141_29_449 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_453, __ffi_effect_arg_454)
						_ = _unused141_29_449
						__local_var_30_455 := int64(gopurs_runtime.ArrayLength(input_26_445))
						message_31_456 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_30_455))
						result_32_457 := (__local_var_30_455) == (int64(0))
						_ = result_32_457
						__local_var_33_458 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_456))
						_ = __local_var_33_458
						var __t461 gopurs_runtime.Value
						if (result_32_457) != (true) {
							__t461 = gopurs_runtime.Apply(__local_var_33_458, gopurs_runtime.Value{})
						} else {
							__t461 = Get_Data_Unit_unit()
						}
						_unused21_34_460 := __t461
						_ = _unused21_34_460
						__ffi_effect_arg_463 := message_31_456
						__ffi_effect_arg_464 := result_32_457
						_unused149_34_459 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_463, __ffi_effect_arg_464)
						_ = _unused149_34_459
						__ffi_effect_arg_466 := "Done"
						__t489 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_466)
						goto end_branch_489
					}
				}
				{
					__local_var_28_467 := int64(gopurs_runtime.ArrayLength(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_27_447.UnsafePtr).V0.IntVal), input_26_445)))
					message_29_468 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_28_467))
					result_30_469 := (__local_var_28_467) == (int64(10000))
					_ = result_30_469
					__local_var_31_470 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_468))
					_ = __local_var_31_470
					var __t473 gopurs_runtime.Value
					if (result_30_469) != (true) {
						__t473 = gopurs_runtime.Apply(__local_var_31_470, gopurs_runtime.Value{})
					} else {
						__t473 = Get_Data_Unit_unit()
					}
					_unused21_32_472 := __t473
					_ = _unused21_32_472
					__ffi_effect_arg_475 := message_29_468
					__ffi_effect_arg_476 := result_30_469
					_unused141_32_471 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_475, __ffi_effect_arg_476)
					_ = _unused141_32_471
					__local_var_33_477 := int64(gopurs_runtime.ArrayLength(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_27_447.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_26_445))), input_26_445)))
					message_34_478 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_33_477))
					result_35_479 := (__local_var_33_477) == (int64(0))
					_ = result_35_479
					__local_var_36_480 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_478))
					_ = __local_var_36_480
					var __t483 gopurs_runtime.Value
					if (result_35_479) != (true) {
						__t483 = gopurs_runtime.Apply(__local_var_36_480, gopurs_runtime.Value{})
					} else {
						__t483 = Get_Data_Unit_unit()
					}
					_unused21_37_482 := __t483
					_ = _unused21_37_482
					__ffi_effect_arg_485 := message_34_478
					__ffi_effect_arg_486 := result_35_479
					_unused149_37_481 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_485, __ffi_effect_arg_486)
					_ = _unused149_37_481
					__ffi_effect_arg_488 := "Done"
					__t489 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_488)
				}
			end_branch_489:
				__t505 = __t489
				goto end_branch_505
			}
		}
		{
			if __local_var_27_447.Type == 9 && __local_var_27_447.IntVal == 930809136 && __local_var_27_447.UnsafePtr == nil {
				__local_var_28_490 := int64(gopurs_runtime.ArrayLength(input_26_445))
				message_29_491 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_28_490))
				result_30_492 := (__local_var_28_490) == (int64(10000))
				_ = result_30_492
				__local_var_31_493 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_491))
				_ = __local_var_31_493
				var __t496 gopurs_runtime.Value
				if (result_30_492) != (true) {
					__t496 = gopurs_runtime.Apply(__local_var_31_493, gopurs_runtime.Value{})
				} else {
					__t496 = Get_Data_Unit_unit()
				}
				_unused21_32_495 := __t496
				_ = _unused21_32_495
				__ffi_effect_arg_498 := message_29_491
				__ffi_effect_arg_499 := result_30_492
				_unused141_32_494 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_498, __ffi_effect_arg_499)
				_ = _unused141_32_494
				__ffi_effect_arg_501 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(0)))
				__ffi_effect_arg_502 := true
				_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_501, __ffi_effect_arg_502)
				__ffi_effect_arg_504 := "Done"
				__t505 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_504)
				goto end_branch_505
			}
		}
		{
			__t505 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_505:
		return __t505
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

func Call_Main_checkMaybe(label_0 string, expected_1 string, value_2 *Constructor_Data_Maybe_Just[int64]) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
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
	})
}

//go:noinline
func Call_Main_checkFindIndex(label_0 string, expected_1 string, predicate_2 func(int64) bool, values_3 []int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		saved_5_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(values_3))
		refRd_st_2 := gopurs_runtime.AsEffectRef(saved_5_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		input_6_1 := refRd_val_2
		return gopurs_runtime.Apply(Call_Main_checkMaybe(label_0, expected_1, Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, func(nativeFn func(int64) bool) gopurs_runtime.Value {
			return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(nativeFn(boxFnArg0.IntVal))
			}), nativeFn)
		}(predicate_2), input_6_1)))), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkSpan(label_0 string, predicate_1 func(int64) bool, values_2 []int64, expectedInit_3 []int64, expectedRest_4 []int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		saved_6_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(values_2))
		refRd_st_2 := gopurs_runtime.AsEffectRef(saved_6_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		input_7_1 := refRd_val_2
		nativePredicate_arg_4 := predicate_1
		nativePredicate_arg_5 := input_7_1
		actual_8_3 := Call_Data_Array_span__2676604243(nativePredicate_arg_4, gopurs_runtime.BorrowIntArray(nativePredicate_arg_5))
		message_9_6 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(expectedInit_3)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_8_3.P_init)).StrVal())
		arrayEq_arg_8 := actual_8_3.P_init
		_ = arrayEq_arg_8
		arrayEq_arg_9 := expectedInit_3
		_ = arrayEq_arg_9
		result_10_7 := func() bool {
			arrayEq_leftValue := arrayEq_arg_8
			arrayEq_rightValue := arrayEq_arg_9
			arrayEq_left_10 := arrayEq_leftValue
			_ = arrayEq_left_10
			arrayEq_right_10 := arrayEq_rightValue
			_ = arrayEq_right_10
			return gopurs_runtime.EqualIntArray(arrayEq_left_10, arrayEq_right_10)
			return true
		}()
		_ = result_10_7
		__local_var_11_10 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_6))
		_ = __local_var_11_10
		var __t13 gopurs_runtime.Value
		if (result_10_7) != (true) {
			__t13 = gopurs_runtime.Apply(__local_var_11_10, gopurs_runtime.Value{})
		} else {
			__t13 = Get_Data_Unit_unit()
		}
		_unused21_12_12 := __t13
		_ = _unused21_12_12
		__ffi_effect_arg_15 := message_9_6
		__ffi_effect_arg_16 := result_10_7
		_unused16_12_11 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_15, __ffi_effect_arg_16)
		_ = _unused16_12_11
		message_13_17 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(expectedRest_4)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_8_3.P_rest)).StrVal())
		arrayEq_arg_19 := actual_8_3.P_rest
		_ = arrayEq_arg_19
		arrayEq_arg_20 := expectedRest_4
		_ = arrayEq_arg_20
		result_14_18 := func() bool {
			arrayEq_leftValue := arrayEq_arg_19
			arrayEq_rightValue := arrayEq_arg_20
			arrayEq_left_21 := arrayEq_leftValue
			_ = arrayEq_left_21
			arrayEq_right_21 := arrayEq_rightValue
			_ = arrayEq_right_21
			return gopurs_runtime.EqualIntArray(arrayEq_left_21, arrayEq_right_21)
			return true
		}()
		_ = result_14_18
		__local_var_15_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_17))
		_ = __local_var_15_21
		var __t24 gopurs_runtime.Value
		if (result_14_18) != (true) {
			__t24 = gopurs_runtime.Apply(__local_var_15_21, gopurs_runtime.Value{})
		} else {
			__t24 = Get_Data_Unit_unit()
		}
		_unused21_16_23 := __t24
		_ = _unused21_16_23
		__ffi_effect_arg_26 := message_13_17
		__ffi_effect_arg_27 := result_14_18
		_unused23_16_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
		_ = _unused23_16_22
		__ffi_effect_arg_29 := label_0
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_29)
	})
}

func Rebox_Main_1170268447_3094389156(in *Constructor_Data_Maybe_Just[int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	return out
}

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2818770644_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[int64]{}
	out.V0 = in.V0.IntVal
	return out
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func BoxRec_Main_1065360854(orig GRec_Main_1065360854) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_absent), gopurs_runtime.Int(orig.P_payload), gopurs_runtime.Bool(orig.P_present), gopurs_runtime.Int(orig.P_zero))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys4("absent", "payload", "present", "zero")
