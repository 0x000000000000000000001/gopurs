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

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main_showArray
}

var cache_Main_showMaybe gopurs_runtime.Value
var once_Main_showMaybe sync.Once

func Get_Main_showMaybe() gopurs_runtime.Value {
	once_Main_showMaybe.Do(func() {
		cache_Main_showMaybe = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_0.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr == nil {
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
	return cache_Main_showMaybe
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
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_checkMaybe("Nothing roundtrip", "Nothing", (*Constructor_Data_Maybe_Just[int64])(nil))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Main_checkMaybe("Just zero roundtrip", "(Just 0)", (&Constructor_Data_Maybe_Just[int64]{1, int64(0)})), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Main_checkMaybe("Just payload roundtrip", "(Just 7)", (&Constructor_Data_Maybe_Just[int64]{1, int64(7)})), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		savedCases_4_4 := gopurs_runtime.NewEffectRef(BoxRec_Main_1065360854(GRec_Main_1065360854{false, int64(7), true, int64(0)}))
		refRd_st_6 := gopurs_runtime.AsEffectRef(savedCases_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		cases_5_5 := refRd_val_6
		_ = cases_5_5
		_dollar___unused_6_7 := gopurs_runtime.Apply(Call_Main_checkMaybe("constructed Nothing", "Nothing", func() *Constructor_Data_Maybe_Just[int64] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_5, "absent").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_5, "payload").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[int64]{Rc: 1, V0: _v.V0}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_7_8 := gopurs_runtime.Apply(Call_Main_checkMaybe("constructed Just zero", "(Just 0)", func() *Constructor_Data_Maybe_Just[int64] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_5, "present").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_5, "zero").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[int64]{Rc: 1, V0: _v.V0}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		_dollar___unused_8_9 := gopurs_runtime.Apply(Call_Main_checkMaybe("constructed Just payload", "(Just 7)", func() *Constructor_Data_Maybe_Just[int64] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_5, "present").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_5, "payload").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[int64]{Rc: 1, V0: _v.V0}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		saved_9_11 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_13 := gopurs_runtime.AsEffectRef(saved_9_11)
		refRd_st_13.Mu.Lock()
		refRd_val_13 := refRd_st_13.Val
		refRd_st_13.Mu.Unlock()
		input_10_12 := refRd_val_13
		_dollar___unused_9_10 := gopurs_runtime.Apply(Call_Main_checkMaybe("empty, false", "Nothing", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(v_11 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_10_12)))), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		saved_10_15 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_17 := gopurs_runtime.AsEffectRef(saved_10_15)
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		input_11_16 := refRd_val_17
		_dollar___unused_10_14 := gopurs_runtime.Apply(Call_Main_checkMaybe("empty, true", "Nothing", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(v_12 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), input_11_16)))), gopurs_runtime.Value{})
		_ = _dollar___unused_10_14
		saved_11_19 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(0)}))
		refRd_st_21 := gopurs_runtime.AsEffectRef(saved_11_19)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		input_12_20 := refRd_val_21
		_dollar___unused_11_18 := gopurs_runtime.Apply(Call_Main_checkMaybe("singleton, false", "Nothing", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(v_13 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_12_20)))), gopurs_runtime.Value{})
		_ = _dollar___unused_11_18
		saved_12_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(0)}))
		refRd_st_25 := gopurs_runtime.AsEffectRef(saved_12_23)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		input_13_24 := refRd_val_25
		_dollar___unused_12_22 := gopurs_runtime.Apply(Call_Main_checkMaybe("singleton, true", "(Just 0)", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(v_14 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), input_13_24)))), gopurs_runtime.Value{})
		_ = _dollar___unused_12_22
		saved_13_27 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_29 := gopurs_runtime.AsEffectRef(saved_13_27)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		input_14_28 := refRd_val_29
		_dollar___unused_13_26 := gopurs_runtime.Apply(Call_Main_checkMaybe("later match", "(Just 2)", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(v_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((v_15.IntVal) == (int64(3)))
		}), input_14_28)))), gopurs_runtime.Value{})
		_ = _dollar___unused_13_26
		saved_14_31 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_33 := gopurs_runtime.AsEffectRef(saved_14_31)
		refRd_st_33.Mu.Lock()
		refRd_val_33 := refRd_st_33.Val
		refRd_st_33.Mu.Unlock()
		input_15_32 := refRd_val_33
		_dollar___unused_14_30 := gopurs_runtime.Apply(Call_Main_checkMaybe("no match", "Nothing", Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(v_16 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((v_16.IntVal) == (int64(4)))
		}), input_15_32)))), gopurs_runtime.Value{})
		_ = _dollar___unused_14_30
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
						arrayEq_arg_40 := []int64{}
						_ = arrayEq_arg_40
						arrayEq_arg_41 := []int64{}
						_ = arrayEq_arg_41
						result_18_39 := func() bool {
							arrayEq_leftValue := arrayEq_arg_40
							arrayEq_rightValue := arrayEq_arg_41
							arrayEq_left_42 := arrayEq_leftValue
							_ = arrayEq_left_42
							arrayEq_right_42 := arrayEq_rightValue
							_ = arrayEq_right_42
							return gopurs_runtime.EqualIntArray(arrayEq_left_42, arrayEq_right_42)
							return true
						}()
						_ = result_18_39
						message_19_42 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
						__local_var_20_43 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_42))
						_ = __local_var_20_43
						var __t46 gopurs_runtime.Value
						if (result_18_39) != (true) {
							__t46 = gopurs_runtime.Apply(__local_var_20_43, gopurs_runtime.Value{})
						} else {
							__t46 = Get_Data_Unit_unit()
						}
						_dollar___unused_21_45 := __t46
						_ = _dollar___unused_21_45
						__ffi_effect_arg_48 := message_19_42
						__ffi_effect_arg_49 := result_18_39
						_dollar___unused_21_44 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_48, __ffi_effect_arg_49)
						_ = _dollar___unused_21_44
						arrayEq_arg_51 := input_16_36
						_ = arrayEq_arg_51
						arrayEq_arg_52 := []int64{}
						_ = arrayEq_arg_52
						result_22_50 := func() bool {
							arrayEq_leftValue := arrayEq_arg_51
							arrayEq_rightValue := arrayEq_arg_52
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_22_50
						message_23_53 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_16_36).StrVal())
						__local_var_24_54 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_53))
						_ = __local_var_24_54
						var __t57 gopurs_runtime.Value
						if (result_22_50) != (true) {
							__t57 = gopurs_runtime.Apply(__local_var_24_54, gopurs_runtime.Value{})
						} else {
							__t57 = Get_Data_Unit_unit()
						}
						_dollar___unused_25_56 := __t57
						_ = _dollar___unused_25_56
						__ffi_effect_arg_59 := message_23_53
						__ffi_effect_arg_60 := result_22_50
						_dollar___unused_25_55 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_59, __ffi_effect_arg_60)
						_ = _dollar___unused_25_55
						__ffi_effect_arg_62 := "span empty"
						__t89 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_62)
						goto end_branch_89
					}
				}
				{
					__local_var_18_63 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_17_38.UnsafePtr).V0.IntVal), input_16_36)
					__local_var_19_64 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_17_38.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_16_36))), input_16_36)
					_ = __local_var_19_64
					arrayEq_arg_66 := __local_var_18_63
					_ = arrayEq_arg_66
					arrayEq_arg_67 := []int64{}
					_ = arrayEq_arg_67
					result_20_65 := func() bool {
						arrayEq_leftValue := arrayEq_arg_66
						arrayEq_rightValue := arrayEq_arg_67
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_20_65
					message_21_68 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_18_63).StrVal())
					__local_var_22_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_68))
					_ = __local_var_22_69
					var __t72 gopurs_runtime.Value
					if (result_20_65) != (true) {
						__t72 = gopurs_runtime.Apply(__local_var_22_69, gopurs_runtime.Value{})
					} else {
						__t72 = Get_Data_Unit_unit()
					}
					_dollar___unused_23_71 := __t72
					_ = _dollar___unused_23_71
					__ffi_effect_arg_74 := message_21_68
					__ffi_effect_arg_75 := result_20_65
					_dollar___unused_23_70 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_74, __ffi_effect_arg_75)
					_ = _dollar___unused_23_70
					arrayEq_arg_77 := __local_var_19_64
					_ = arrayEq_arg_77
					arrayEq_arg_78 := []int64{}
					_ = arrayEq_arg_78
					result_24_76 := func() bool {
						arrayEq_leftValue := arrayEq_arg_77
						arrayEq_rightValue := arrayEq_arg_78
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_24_76
					message_25_79 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_19_64).StrVal())
					__local_var_26_80 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_79))
					_ = __local_var_26_80
					var __t83 gopurs_runtime.Value
					if (result_24_76) != (true) {
						__t83 = gopurs_runtime.Apply(__local_var_26_80, gopurs_runtime.Value{})
					} else {
						__t83 = Get_Data_Unit_unit()
					}
					_dollar___unused_27_82 := __t83
					_ = _dollar___unused_27_82
					__ffi_effect_arg_85 := message_25_79
					__ffi_effect_arg_86 := result_24_76
					_dollar___unused_27_81 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_85, __ffi_effect_arg_86)
					_ = _dollar___unused_27_81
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
				arrayEq_arg_91 := input_16_36
				_ = arrayEq_arg_91
				arrayEq_arg_92 := []int64{}
				_ = arrayEq_arg_92
				result_18_90 := func() bool {
					arrayEq_leftValue := arrayEq_arg_91
					arrayEq_rightValue := arrayEq_arg_92
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_18_90
				message_19_93 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_16_36).StrVal())
				__local_var_20_94 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_93))
				_ = __local_var_20_94
				var __t97 gopurs_runtime.Value
				if (result_18_90) != (true) {
					__t97 = gopurs_runtime.Apply(__local_var_20_94, gopurs_runtime.Value{})
				} else {
					__t97 = Get_Data_Unit_unit()
				}
				_dollar___unused_21_96 := __t97
				_ = _dollar___unused_21_96
				__ffi_effect_arg_99 := message_19_93
				__ffi_effect_arg_100 := result_18_90
				_dollar___unused_21_95 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_99, __ffi_effect_arg_100)
				_ = _dollar___unused_21_95
				arrayEq_arg_102 := []int64{}
				_ = arrayEq_arg_102
				arrayEq_arg_103 := []int64{}
				_ = arrayEq_arg_103
				result_22_101 := func() bool {
					arrayEq_leftValue := arrayEq_arg_102
					arrayEq_rightValue := arrayEq_arg_103
					arrayEq_left_104 := arrayEq_leftValue
					_ = arrayEq_left_104
					arrayEq_right_104 := arrayEq_rightValue
					_ = arrayEq_right_104
					return gopurs_runtime.EqualIntArray(arrayEq_left_104, arrayEq_right_104)
					return true
				}()
				_ = result_22_101
				message_23_104 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
				__local_var_24_105 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_104))
				_ = __local_var_24_105
				var __t108 gopurs_runtime.Value
				if (result_22_101) != (true) {
					__t108 = gopurs_runtime.Apply(__local_var_24_105, gopurs_runtime.Value{})
				} else {
					__t108 = Get_Data_Unit_unit()
				}
				_dollar___unused_25_107 := __t108
				_ = _dollar___unused_25_107
				__ffi_effect_arg_110 := message_23_104
				__ffi_effect_arg_111 := result_22_101
				_dollar___unused_25_106 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_110, __ffi_effect_arg_111)
				_ = _dollar___unused_25_106
				__ffi_effect_arg_113 := "span empty"
				__t114 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_113)
				goto end_branch_114
			}
		}
		{
			__t114 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_114:
		_dollar___unused_15_34 := __t114
		_ = _dollar___unused_15_34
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
						arrayEq_arg_122 := []int64{}
						_ = arrayEq_arg_122
						arrayEq_arg_123 := __local_var_16_115
						_ = arrayEq_arg_123
						result_20_121 := func() bool {
							arrayEq_leftValue := arrayEq_arg_122
							arrayEq_rightValue := arrayEq_arg_123
							arrayEq_left_124 := arrayEq_leftValue
							_ = arrayEq_left_124
							arrayEq_right_124 := arrayEq_rightValue
							_ = arrayEq_right_124
							return gopurs_runtime.EqualIntArray(arrayEq_left_124, arrayEq_right_124)
							return true
						}()
						_ = result_20_121
						message_21_124 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_16_115)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
						__local_var_22_125 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_124))
						_ = __local_var_22_125
						var __t128 gopurs_runtime.Value
						if (result_20_121) != (true) {
							__t128 = gopurs_runtime.Apply(__local_var_22_125, gopurs_runtime.Value{})
						} else {
							__t128 = Get_Data_Unit_unit()
						}
						_dollar___unused_23_127 := __t128
						_ = _dollar___unused_23_127
						__ffi_effect_arg_130 := message_21_124
						__ffi_effect_arg_131 := result_20_121
						_dollar___unused_23_126 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_130, __ffi_effect_arg_131)
						_ = _dollar___unused_23_126
						arrayEq_arg_133 := input_18_118
						_ = arrayEq_arg_133
						arrayEq_arg_134 := []int64{}
						_ = arrayEq_arg_134
						result_24_132 := func() bool {
							arrayEq_leftValue := arrayEq_arg_133
							arrayEq_rightValue := arrayEq_arg_134
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_24_132
						message_25_135 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_18_118).StrVal())
						__local_var_26_136 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_135))
						_ = __local_var_26_136
						var __t139 gopurs_runtime.Value
						if (result_24_132) != (true) {
							__t139 = gopurs_runtime.Apply(__local_var_26_136, gopurs_runtime.Value{})
						} else {
							__t139 = Get_Data_Unit_unit()
						}
						_dollar___unused_27_138 := __t139
						_ = _dollar___unused_27_138
						__ffi_effect_arg_141 := message_25_135
						__ffi_effect_arg_142 := result_24_132
						_dollar___unused_27_137 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_141, __ffi_effect_arg_142)
						_ = _dollar___unused_27_137
						__ffi_effect_arg_144 := "span singleton all"
						__t171 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_144)
						goto end_branch_171
					}
				}
				{
					__local_var_20_145 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_19_120.UnsafePtr).V0.IntVal), input_18_118)
					__local_var_21_146 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_19_120.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_18_118))), input_18_118)
					_ = __local_var_21_146
					arrayEq_arg_148 := __local_var_20_145
					_ = arrayEq_arg_148
					arrayEq_arg_149 := __local_var_16_115
					_ = arrayEq_arg_149
					result_22_147 := func() bool {
						arrayEq_leftValue := arrayEq_arg_148
						arrayEq_rightValue := arrayEq_arg_149
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_22_147
					message_23_150 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_16_115)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_20_145).StrVal())
					__local_var_24_151 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_150))
					_ = __local_var_24_151
					var __t154 gopurs_runtime.Value
					if (result_22_147) != (true) {
						__t154 = gopurs_runtime.Apply(__local_var_24_151, gopurs_runtime.Value{})
					} else {
						__t154 = Get_Data_Unit_unit()
					}
					_dollar___unused_25_153 := __t154
					_ = _dollar___unused_25_153
					__ffi_effect_arg_156 := message_23_150
					__ffi_effect_arg_157 := result_22_147
					_dollar___unused_25_152 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_156, __ffi_effect_arg_157)
					_ = _dollar___unused_25_152
					arrayEq_arg_159 := __local_var_21_146
					_ = arrayEq_arg_159
					arrayEq_arg_160 := []int64{}
					_ = arrayEq_arg_160
					result_26_158 := func() bool {
						arrayEq_leftValue := arrayEq_arg_159
						arrayEq_rightValue := arrayEq_arg_160
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_26_158
					message_27_161 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_21_146).StrVal())
					__local_var_28_162 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_161))
					_ = __local_var_28_162
					var __t165 gopurs_runtime.Value
					if (result_26_158) != (true) {
						__t165 = gopurs_runtime.Apply(__local_var_28_162, gopurs_runtime.Value{})
					} else {
						__t165 = Get_Data_Unit_unit()
					}
					_dollar___unused_29_164 := __t165
					_ = _dollar___unused_29_164
					__ffi_effect_arg_167 := message_27_161
					__ffi_effect_arg_168 := result_26_158
					_dollar___unused_29_163 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_167, __ffi_effect_arg_168)
					_ = _dollar___unused_29_163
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
				arrayEq_arg_173 := input_18_118
				_ = arrayEq_arg_173
				arrayEq_arg_174 := __local_var_16_115
				_ = arrayEq_arg_174
				result_20_172 := func() bool {
					arrayEq_leftValue := arrayEq_arg_173
					arrayEq_rightValue := arrayEq_arg_174
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_20_172
				message_21_175 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_16_115)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_18_118).StrVal())
				__local_var_22_176 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_175))
				_ = __local_var_22_176
				var __t179 gopurs_runtime.Value
				if (result_20_172) != (true) {
					__t179 = gopurs_runtime.Apply(__local_var_22_176, gopurs_runtime.Value{})
				} else {
					__t179 = Get_Data_Unit_unit()
				}
				_dollar___unused_23_178 := __t179
				_ = _dollar___unused_23_178
				__ffi_effect_arg_181 := message_21_175
				__ffi_effect_arg_182 := result_20_172
				_dollar___unused_23_177 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_181, __ffi_effect_arg_182)
				_ = _dollar___unused_23_177
				arrayEq_arg_184 := []int64{}
				_ = arrayEq_arg_184
				arrayEq_arg_185 := []int64{}
				_ = arrayEq_arg_185
				result_24_183 := func() bool {
					arrayEq_leftValue := arrayEq_arg_184
					arrayEq_rightValue := arrayEq_arg_185
					arrayEq_left_186 := arrayEq_leftValue
					_ = arrayEq_left_186
					arrayEq_right_186 := arrayEq_rightValue
					_ = arrayEq_right_186
					return gopurs_runtime.EqualIntArray(arrayEq_left_186, arrayEq_right_186)
					return true
				}()
				_ = result_24_183
				message_25_186 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
				__local_var_26_187 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_186))
				_ = __local_var_26_187
				var __t190 gopurs_runtime.Value
				if (result_24_183) != (true) {
					__t190 = gopurs_runtime.Apply(__local_var_26_187, gopurs_runtime.Value{})
				} else {
					__t190 = Get_Data_Unit_unit()
				}
				_dollar___unused_27_189 := __t190
				_ = _dollar___unused_27_189
				__ffi_effect_arg_192 := message_25_186
				__ffi_effect_arg_193 := result_24_183
				_dollar___unused_27_188 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_192, __ffi_effect_arg_193)
				_ = _dollar___unused_27_188
				__ffi_effect_arg_195 := "span singleton all"
				__t196 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_195)
				goto end_branch_196
			}
		}
		{
			__t196 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_196:
		_dollar___unused_17_116 := __t196
		_ = _dollar___unused_17_116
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
						arrayEq_arg_204 := []int64{}
						_ = arrayEq_arg_204
						arrayEq_arg_205 := []int64{}
						_ = arrayEq_arg_205
						result_22_203 := func() bool {
							arrayEq_leftValue := arrayEq_arg_204
							arrayEq_rightValue := arrayEq_arg_205
							arrayEq_left_206 := arrayEq_leftValue
							_ = arrayEq_left_206
							arrayEq_right_206 := arrayEq_rightValue
							_ = arrayEq_right_206
							return gopurs_runtime.EqualIntArray(arrayEq_left_206, arrayEq_right_206)
							return true
						}()
						_ = result_22_203
						message_23_206 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
						__local_var_24_207 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_206))
						_ = __local_var_24_207
						var __t210 gopurs_runtime.Value
						if (result_22_203) != (true) {
							__t210 = gopurs_runtime.Apply(__local_var_24_207, gopurs_runtime.Value{})
						} else {
							__t210 = Get_Data_Unit_unit()
						}
						_dollar___unused_25_209 := __t210
						_ = _dollar___unused_25_209
						__ffi_effect_arg_212 := message_23_206
						__ffi_effect_arg_213 := result_22_203
						_dollar___unused_25_208 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_212, __ffi_effect_arg_213)
						_ = _dollar___unused_25_208
						arrayEq_arg_215 := input_20_200
						_ = arrayEq_arg_215
						arrayEq_arg_216 := __local_var_18_197
						_ = arrayEq_arg_216
						result_26_214 := func() bool {
							arrayEq_leftValue := arrayEq_arg_215
							arrayEq_rightValue := arrayEq_arg_216
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_26_214
						message_27_217 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_197)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_20_200).StrVal())
						__local_var_28_218 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_217))
						_ = __local_var_28_218
						var __t221 gopurs_runtime.Value
						if (result_26_214) != (true) {
							__t221 = gopurs_runtime.Apply(__local_var_28_218, gopurs_runtime.Value{})
						} else {
							__t221 = Get_Data_Unit_unit()
						}
						_dollar___unused_29_220 := __t221
						_ = _dollar___unused_29_220
						__ffi_effect_arg_223 := message_27_217
						__ffi_effect_arg_224 := result_26_214
						_dollar___unused_29_219 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_223, __ffi_effect_arg_224)
						_ = _dollar___unused_29_219
						__ffi_effect_arg_226 := "span singleton none"
						__t253 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_226)
						goto end_branch_253
					}
				}
				{
					__local_var_22_227 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_21_202.UnsafePtr).V0.IntVal), input_20_200)
					__local_var_23_228 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_21_202.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_20_200))), input_20_200)
					_ = __local_var_23_228
					arrayEq_arg_230 := __local_var_22_227
					_ = arrayEq_arg_230
					arrayEq_arg_231 := []int64{}
					_ = arrayEq_arg_231
					result_24_229 := func() bool {
						arrayEq_leftValue := arrayEq_arg_230
						arrayEq_rightValue := arrayEq_arg_231
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_24_229
					message_25_232 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_22_227).StrVal())
					__local_var_26_233 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_232))
					_ = __local_var_26_233
					var __t236 gopurs_runtime.Value
					if (result_24_229) != (true) {
						__t236 = gopurs_runtime.Apply(__local_var_26_233, gopurs_runtime.Value{})
					} else {
						__t236 = Get_Data_Unit_unit()
					}
					_dollar___unused_27_235 := __t236
					_ = _dollar___unused_27_235
					__ffi_effect_arg_238 := message_25_232
					__ffi_effect_arg_239 := result_24_229
					_dollar___unused_27_234 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_238, __ffi_effect_arg_239)
					_ = _dollar___unused_27_234
					arrayEq_arg_241 := __local_var_23_228
					_ = arrayEq_arg_241
					arrayEq_arg_242 := __local_var_18_197
					_ = arrayEq_arg_242
					result_28_240 := func() bool {
						arrayEq_leftValue := arrayEq_arg_241
						arrayEq_rightValue := arrayEq_arg_242
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_28_240
					message_29_243 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_197)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_23_228).StrVal())
					__local_var_30_244 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_243))
					_ = __local_var_30_244
					var __t247 gopurs_runtime.Value
					if (result_28_240) != (true) {
						__t247 = gopurs_runtime.Apply(__local_var_30_244, gopurs_runtime.Value{})
					} else {
						__t247 = Get_Data_Unit_unit()
					}
					_dollar___unused_31_246 := __t247
					_ = _dollar___unused_31_246
					__ffi_effect_arg_249 := message_29_243
					__ffi_effect_arg_250 := result_28_240
					_dollar___unused_31_245 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_249, __ffi_effect_arg_250)
					_ = _dollar___unused_31_245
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
				arrayEq_arg_255 := input_20_200
				_ = arrayEq_arg_255
				arrayEq_arg_256 := []int64{}
				_ = arrayEq_arg_256
				result_22_254 := func() bool {
					arrayEq_leftValue := arrayEq_arg_255
					arrayEq_rightValue := arrayEq_arg_256
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_22_254
				message_23_257 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_20_200).StrVal())
				__local_var_24_258 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_257))
				_ = __local_var_24_258
				var __t261 gopurs_runtime.Value
				if (result_22_254) != (true) {
					__t261 = gopurs_runtime.Apply(__local_var_24_258, gopurs_runtime.Value{})
				} else {
					__t261 = Get_Data_Unit_unit()
				}
				_dollar___unused_25_260 := __t261
				_ = _dollar___unused_25_260
				__ffi_effect_arg_263 := message_23_257
				__ffi_effect_arg_264 := result_22_254
				_dollar___unused_25_259 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_263, __ffi_effect_arg_264)
				_ = _dollar___unused_25_259
				arrayEq_arg_266 := []int64{}
				_ = arrayEq_arg_266
				arrayEq_arg_267 := __local_var_18_197
				_ = arrayEq_arg_267
				result_26_265 := func() bool {
					arrayEq_leftValue := arrayEq_arg_266
					arrayEq_rightValue := arrayEq_arg_267
					arrayEq_left_268 := arrayEq_leftValue
					_ = arrayEq_left_268
					arrayEq_right_268 := arrayEq_rightValue
					_ = arrayEq_right_268
					return gopurs_runtime.EqualIntArray(arrayEq_left_268, arrayEq_right_268)
					return true
				}()
				_ = result_26_265
				message_27_268 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_197)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
				__local_var_28_269 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_268))
				_ = __local_var_28_269
				var __t272 gopurs_runtime.Value
				if (result_26_265) != (true) {
					__t272 = gopurs_runtime.Apply(__local_var_28_269, gopurs_runtime.Value{})
				} else {
					__t272 = Get_Data_Unit_unit()
				}
				_dollar___unused_29_271 := __t272
				_ = _dollar___unused_29_271
				__ffi_effect_arg_274 := message_27_268
				__ffi_effect_arg_275 := result_26_265
				_dollar___unused_29_270 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_274, __ffi_effect_arg_275)
				_ = _dollar___unused_29_270
				__ffi_effect_arg_277 := "span singleton none"
				__t278 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_277)
				goto end_branch_278
			}
		}
		{
			__t278 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_278:
		_dollar___unused_19_198 := __t278
		_ = _dollar___unused_19_198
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
						arrayEq_arg_286 := []int64{}
						_ = arrayEq_arg_286
						arrayEq_arg_287 := __local_var_20_279
						_ = arrayEq_arg_287
						result_24_285 := func() bool {
							arrayEq_leftValue := arrayEq_arg_286
							arrayEq_rightValue := arrayEq_arg_287
							arrayEq_left_288 := arrayEq_leftValue
							_ = arrayEq_left_288
							arrayEq_right_288 := arrayEq_rightValue
							_ = arrayEq_right_288
							return gopurs_runtime.EqualIntArray(arrayEq_left_288, arrayEq_right_288)
							return true
						}()
						_ = result_24_285
						message_25_288 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_20_279)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
						__local_var_26_289 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_288))
						_ = __local_var_26_289
						var __t292 gopurs_runtime.Value
						if (result_24_285) != (true) {
							__t292 = gopurs_runtime.Apply(__local_var_26_289, gopurs_runtime.Value{})
						} else {
							__t292 = Get_Data_Unit_unit()
						}
						_dollar___unused_27_291 := __t292
						_ = _dollar___unused_27_291
						__ffi_effect_arg_294 := message_25_288
						__ffi_effect_arg_295 := result_24_285
						_dollar___unused_27_290 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_294, __ffi_effect_arg_295)
						_ = _dollar___unused_27_290
						arrayEq_arg_297 := input_22_282
						_ = arrayEq_arg_297
						arrayEq_arg_298 := []int64{}
						_ = arrayEq_arg_298
						result_28_296 := func() bool {
							arrayEq_leftValue := arrayEq_arg_297
							arrayEq_rightValue := arrayEq_arg_298
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_28_296
						message_29_299 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_22_282).StrVal())
						__local_var_30_300 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_299))
						_ = __local_var_30_300
						var __t303 gopurs_runtime.Value
						if (result_28_296) != (true) {
							__t303 = gopurs_runtime.Apply(__local_var_30_300, gopurs_runtime.Value{})
						} else {
							__t303 = Get_Data_Unit_unit()
						}
						_dollar___unused_31_302 := __t303
						_ = _dollar___unused_31_302
						__ffi_effect_arg_305 := message_29_299
						__ffi_effect_arg_306 := result_28_296
						_dollar___unused_31_301 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_305, __ffi_effect_arg_306)
						_ = _dollar___unused_31_301
						__ffi_effect_arg_308 := "span all"
						__t335 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_308)
						goto end_branch_335
					}
				}
				{
					__local_var_24_309 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_23_284.UnsafePtr).V0.IntVal), input_22_282)
					__local_var_25_310 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_23_284.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_22_282))), input_22_282)
					_ = __local_var_25_310
					arrayEq_arg_312 := __local_var_24_309
					_ = arrayEq_arg_312
					arrayEq_arg_313 := __local_var_20_279
					_ = arrayEq_arg_313
					result_26_311 := func() bool {
						arrayEq_leftValue := arrayEq_arg_312
						arrayEq_rightValue := arrayEq_arg_313
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_26_311
					message_27_314 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_20_279)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_24_309).StrVal())
					__local_var_28_315 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_314))
					_ = __local_var_28_315
					var __t318 gopurs_runtime.Value
					if (result_26_311) != (true) {
						__t318 = gopurs_runtime.Apply(__local_var_28_315, gopurs_runtime.Value{})
					} else {
						__t318 = Get_Data_Unit_unit()
					}
					_dollar___unused_29_317 := __t318
					_ = _dollar___unused_29_317
					__ffi_effect_arg_320 := message_27_314
					__ffi_effect_arg_321 := result_26_311
					_dollar___unused_29_316 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_320, __ffi_effect_arg_321)
					_ = _dollar___unused_29_316
					arrayEq_arg_323 := __local_var_25_310
					_ = arrayEq_arg_323
					arrayEq_arg_324 := []int64{}
					_ = arrayEq_arg_324
					result_30_322 := func() bool {
						arrayEq_leftValue := arrayEq_arg_323
						arrayEq_rightValue := arrayEq_arg_324
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_30_322
					message_31_325 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_25_310).StrVal())
					__local_var_32_326 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_325))
					_ = __local_var_32_326
					var __t329 gopurs_runtime.Value
					if (result_30_322) != (true) {
						__t329 = gopurs_runtime.Apply(__local_var_32_326, gopurs_runtime.Value{})
					} else {
						__t329 = Get_Data_Unit_unit()
					}
					_dollar___unused_33_328 := __t329
					_ = _dollar___unused_33_328
					__ffi_effect_arg_331 := message_31_325
					__ffi_effect_arg_332 := result_30_322
					_dollar___unused_33_327 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_331, __ffi_effect_arg_332)
					_ = _dollar___unused_33_327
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
				arrayEq_arg_337 := input_22_282
				_ = arrayEq_arg_337
				arrayEq_arg_338 := __local_var_20_279
				_ = arrayEq_arg_338
				result_24_336 := func() bool {
					arrayEq_leftValue := arrayEq_arg_337
					arrayEq_rightValue := arrayEq_arg_338
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_24_336
				message_25_339 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_20_279)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_22_282).StrVal())
				__local_var_26_340 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_339))
				_ = __local_var_26_340
				var __t343 gopurs_runtime.Value
				if (result_24_336) != (true) {
					__t343 = gopurs_runtime.Apply(__local_var_26_340, gopurs_runtime.Value{})
				} else {
					__t343 = Get_Data_Unit_unit()
				}
				_dollar___unused_27_342 := __t343
				_ = _dollar___unused_27_342
				__ffi_effect_arg_345 := message_25_339
				__ffi_effect_arg_346 := result_24_336
				_dollar___unused_27_341 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_345, __ffi_effect_arg_346)
				_ = _dollar___unused_27_341
				arrayEq_arg_348 := []int64{}
				_ = arrayEq_arg_348
				arrayEq_arg_349 := []int64{}
				_ = arrayEq_arg_349
				result_28_347 := func() bool {
					arrayEq_leftValue := arrayEq_arg_348
					arrayEq_rightValue := arrayEq_arg_349
					arrayEq_left_350 := arrayEq_leftValue
					_ = arrayEq_left_350
					arrayEq_right_350 := arrayEq_rightValue
					_ = arrayEq_right_350
					return gopurs_runtime.EqualIntArray(arrayEq_left_350, arrayEq_right_350)
					return true
				}()
				_ = result_28_347
				message_29_350 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
				__local_var_30_351 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_350))
				_ = __local_var_30_351
				var __t354 gopurs_runtime.Value
				if (result_28_347) != (true) {
					__t354 = gopurs_runtime.Apply(__local_var_30_351, gopurs_runtime.Value{})
				} else {
					__t354 = Get_Data_Unit_unit()
				}
				_dollar___unused_31_353 := __t354
				_ = _dollar___unused_31_353
				__ffi_effect_arg_356 := message_29_350
				__ffi_effect_arg_357 := result_28_347
				_dollar___unused_31_352 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_356, __ffi_effect_arg_357)
				_ = _dollar___unused_31_352
				__ffi_effect_arg_359 := "span all"
				__t360 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_359)
				goto end_branch_360
			}
		}
		{
			__t360 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_360:
		_dollar___unused_21_280 := __t360
		_ = _dollar___unused_21_280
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
						arrayEq_arg_369 := []int64{}
						_ = arrayEq_arg_369
						arrayEq_arg_370 := __local_var_22_361
						_ = arrayEq_arg_370
						result_27_368 := func() bool {
							arrayEq_leftValue := arrayEq_arg_369
							arrayEq_rightValue := arrayEq_arg_370
							arrayEq_left_371 := arrayEq_leftValue
							_ = arrayEq_left_371
							arrayEq_right_371 := arrayEq_rightValue
							_ = arrayEq_right_371
							return gopurs_runtime.EqualIntArray(arrayEq_left_371, arrayEq_right_371)
							return true
						}()
						_ = result_27_368
						message_28_371 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_22_361)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
						__local_var_29_372 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_371))
						_ = __local_var_29_372
						var __t375 gopurs_runtime.Value
						if (result_27_368) != (true) {
							__t375 = gopurs_runtime.Apply(__local_var_29_372, gopurs_runtime.Value{})
						} else {
							__t375 = Get_Data_Unit_unit()
						}
						_dollar___unused_30_374 := __t375
						_ = _dollar___unused_30_374
						__ffi_effect_arg_377 := message_28_371
						__ffi_effect_arg_378 := result_27_368
						_dollar___unused_30_373 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_377, __ffi_effect_arg_378)
						_ = _dollar___unused_30_373
						arrayEq_arg_380 := input_25_365
						_ = arrayEq_arg_380
						arrayEq_arg_381 := __local_var_23_362
						_ = arrayEq_arg_381
						result_31_379 := func() bool {
							arrayEq_leftValue := arrayEq_arg_380
							arrayEq_rightValue := arrayEq_arg_381
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_31_379
						message_32_382 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_23_362)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_25_365).StrVal())
						__local_var_33_383 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_382))
						_ = __local_var_33_383
						var __t386 gopurs_runtime.Value
						if (result_31_379) != (true) {
							__t386 = gopurs_runtime.Apply(__local_var_33_383, gopurs_runtime.Value{})
						} else {
							__t386 = Get_Data_Unit_unit()
						}
						_dollar___unused_34_385 := __t386
						_ = _dollar___unused_34_385
						__ffi_effect_arg_388 := message_32_382
						__ffi_effect_arg_389 := result_31_379
						_dollar___unused_34_384 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_388, __ffi_effect_arg_389)
						_ = _dollar___unused_34_384
						__ffi_effect_arg_391 := "span prefix"
						__t418 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_391)
						goto end_branch_418
					}
				}
				{
					__local_var_27_392 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_26_367.UnsafePtr).V0.IntVal), input_25_365)
					__local_var_28_393 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_26_367.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_25_365))), input_25_365)
					_ = __local_var_28_393
					arrayEq_arg_395 := __local_var_27_392
					_ = arrayEq_arg_395
					arrayEq_arg_396 := __local_var_22_361
					_ = arrayEq_arg_396
					result_29_394 := func() bool {
						arrayEq_leftValue := arrayEq_arg_395
						arrayEq_rightValue := arrayEq_arg_396
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_29_394
					message_30_397 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_22_361)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_27_392).StrVal())
					__local_var_31_398 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_397))
					_ = __local_var_31_398
					var __t401 gopurs_runtime.Value
					if (result_29_394) != (true) {
						__t401 = gopurs_runtime.Apply(__local_var_31_398, gopurs_runtime.Value{})
					} else {
						__t401 = Get_Data_Unit_unit()
					}
					_dollar___unused_32_400 := __t401
					_ = _dollar___unused_32_400
					__ffi_effect_arg_403 := message_30_397
					__ffi_effect_arg_404 := result_29_394
					_dollar___unused_32_399 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_403, __ffi_effect_arg_404)
					_ = _dollar___unused_32_399
					arrayEq_arg_406 := __local_var_28_393
					_ = arrayEq_arg_406
					arrayEq_arg_407 := __local_var_23_362
					_ = arrayEq_arg_407
					result_33_405 := func() bool {
						arrayEq_leftValue := arrayEq_arg_406
						arrayEq_rightValue := arrayEq_arg_407
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_33_405
					message_34_408 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_23_362)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_28_393).StrVal())
					__local_var_35_409 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_408))
					_ = __local_var_35_409
					var __t412 gopurs_runtime.Value
					if (result_33_405) != (true) {
						__t412 = gopurs_runtime.Apply(__local_var_35_409, gopurs_runtime.Value{})
					} else {
						__t412 = Get_Data_Unit_unit()
					}
					_dollar___unused_36_411 := __t412
					_ = _dollar___unused_36_411
					__ffi_effect_arg_414 := message_34_408
					__ffi_effect_arg_415 := result_33_405
					_dollar___unused_36_410 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_414, __ffi_effect_arg_415)
					_ = _dollar___unused_36_410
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
				arrayEq_arg_420 := input_25_365
				_ = arrayEq_arg_420
				arrayEq_arg_421 := __local_var_22_361
				_ = arrayEq_arg_421
				result_27_419 := func() bool {
					arrayEq_leftValue := arrayEq_arg_420
					arrayEq_rightValue := arrayEq_arg_421
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_27_419
				message_28_422 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_22_361)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), input_25_365).StrVal())
				__local_var_29_423 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_422))
				_ = __local_var_29_423
				var __t426 gopurs_runtime.Value
				if (result_27_419) != (true) {
					__t426 = gopurs_runtime.Apply(__local_var_29_423, gopurs_runtime.Value{})
				} else {
					__t426 = Get_Data_Unit_unit()
				}
				_dollar___unused_30_425 := __t426
				_ = _dollar___unused_30_425
				__ffi_effect_arg_428 := message_28_422
				__ffi_effect_arg_429 := result_27_419
				_dollar___unused_30_424 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_428, __ffi_effect_arg_429)
				_ = _dollar___unused_30_424
				arrayEq_arg_431 := []int64{}
				_ = arrayEq_arg_431
				arrayEq_arg_432 := __local_var_23_362
				_ = arrayEq_arg_432
				result_31_430 := func() bool {
					arrayEq_leftValue := arrayEq_arg_431
					arrayEq_rightValue := arrayEq_arg_432
					arrayEq_left_433 := arrayEq_leftValue
					_ = arrayEq_left_433
					arrayEq_right_433 := arrayEq_rightValue
					_ = arrayEq_right_433
					return gopurs_runtime.EqualIntArray(arrayEq_left_433, arrayEq_right_433)
					return true
				}()
				_ = result_31_430
				message_32_433 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_23_362)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal())
				__local_var_33_434 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_433))
				_ = __local_var_33_434
				var __t437 gopurs_runtime.Value
				if (result_31_430) != (true) {
					__t437 = gopurs_runtime.Apply(__local_var_33_434, gopurs_runtime.Value{})
				} else {
					__t437 = Get_Data_Unit_unit()
				}
				_dollar___unused_34_436 := __t437
				_ = _dollar___unused_34_436
				__ffi_effect_arg_439 := message_32_433
				__ffi_effect_arg_440 := result_31_430
				_dollar___unused_34_435 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_439, __ffi_effect_arg_440)
				_ = _dollar___unused_34_435
				__ffi_effect_arg_442 := "span prefix"
				__t443 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_442)
				goto end_branch_443
			}
		}
		{
			__t443 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_443:
		_dollar___unused_24_363 := __t443
		_ = _dollar___unused_24_363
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
						_dollar___unused_29_449 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_453, __ffi_effect_arg_454)
						_ = _dollar___unused_29_449
						__local_var_30_455 := int64(gopurs_runtime.ArrayLength(input_26_445))
						result_31_456 := (__local_var_30_455) == (int64(0))
						_ = result_31_456
						message_32_457 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_30_455))
						__local_var_33_458 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_457))
						_ = __local_var_33_458
						var __t461 gopurs_runtime.Value
						if (result_31_456) != (true) {
							__t461 = gopurs_runtime.Apply(__local_var_33_458, gopurs_runtime.Value{})
						} else {
							__t461 = Get_Data_Unit_unit()
						}
						_dollar___unused_34_460 := __t461
						_ = _dollar___unused_34_460
						__ffi_effect_arg_463 := message_32_457
						__ffi_effect_arg_464 := result_31_456
						_dollar___unused_34_459 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_463, __ffi_effect_arg_464)
						_ = _dollar___unused_34_459
						__ffi_effect_arg_466 := "Done"
						__t489 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_466)
						goto end_branch_489
					}
				}
				{
					__local_var_28_467 := int64(gopurs_runtime.ArrayLength(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_27_447.UnsafePtr).V0.IntVal), input_26_445)))
					result_29_468 := (__local_var_28_467) == (int64(10000))
					_ = result_29_468
					message_30_469 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_28_467))
					__local_var_31_470 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_469))
					_ = __local_var_31_470
					var __t473 gopurs_runtime.Value
					if (result_29_468) != (true) {
						__t473 = gopurs_runtime.Apply(__local_var_31_470, gopurs_runtime.Value{})
					} else {
						__t473 = Get_Data_Unit_unit()
					}
					_dollar___unused_32_472 := __t473
					_ = _dollar___unused_32_472
					__ffi_effect_arg_475 := message_30_469
					__ffi_effect_arg_476 := result_29_468
					_dollar___unused_32_471 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_475, __ffi_effect_arg_476)
					_ = _dollar___unused_32_471
					__local_var_33_477 := int64(gopurs_runtime.ArrayLength(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_27_447.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_26_445))), input_26_445)))
					result_34_478 := (__local_var_33_477) == (int64(0))
					_ = result_34_478
					message_35_479 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_33_477))
					__local_var_36_480 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_479))
					_ = __local_var_36_480
					var __t483 gopurs_runtime.Value
					if (result_34_478) != (true) {
						__t483 = gopurs_runtime.Apply(__local_var_36_480, gopurs_runtime.Value{})
					} else {
						__t483 = Get_Data_Unit_unit()
					}
					_dollar___unused_37_482 := __t483
					_ = _dollar___unused_37_482
					__ffi_effect_arg_485 := message_35_479
					__ffi_effect_arg_486 := result_34_478
					_dollar___unused_37_481 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_485, __ffi_effect_arg_486)
					_ = _dollar___unused_37_481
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
				result_29_491 := (__local_var_28_490) == (int64(10000))
				_ = result_29_491
				message_30_492 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_28_490))
				__local_var_31_493 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_492))
				_ = __local_var_31_493
				var __t496 gopurs_runtime.Value
				if (result_29_491) != (true) {
					__t496 = gopurs_runtime.Apply(__local_var_31_493, gopurs_runtime.Value{})
				} else {
					__t496 = Get_Data_Unit_unit()
				}
				_dollar___unused_32_495 := __t496
				_ = _dollar___unused_32_495
				__ffi_effect_arg_498 := message_30_492
				__ffi_effect_arg_499 := result_29_491
				_dollar___unused_32_494 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_498, __ffi_effect_arg_499)
				_ = _dollar___unused_32_494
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
		arrayEq_arg_7 := actual_8_3.P_init
		_ = arrayEq_arg_7
		arrayEq_arg_8 := expectedInit_3
		_ = arrayEq_arg_8
		result_9_6 := func() bool {
			arrayEq_leftValue := arrayEq_arg_7
			arrayEq_rightValue := arrayEq_arg_8
			arrayEq_left_9 := arrayEq_leftValue
			_ = arrayEq_left_9
			arrayEq_right_9 := arrayEq_rightValue
			_ = arrayEq_right_9
			return gopurs_runtime.EqualIntArray(arrayEq_left_9, arrayEq_right_9)
			return true
		}()
		_ = result_9_6
		message_10_9 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(expectedInit_3)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_8_3.P_init)).StrVal())
		__local_var_11_10 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_9))
		_ = __local_var_11_10
		var __t13 gopurs_runtime.Value
		if (result_9_6) != (true) {
			__t13 = gopurs_runtime.Apply(__local_var_11_10, gopurs_runtime.Value{})
		} else {
			__t13 = Get_Data_Unit_unit()
		}
		_dollar___unused_12_12 := __t13
		_ = _dollar___unused_12_12
		__ffi_effect_arg_15 := message_10_9
		__ffi_effect_arg_16 := result_9_6
		_dollar___unused_12_11 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_15, __ffi_effect_arg_16)
		_ = _dollar___unused_12_11
		arrayEq_arg_18 := actual_8_3.P_rest
		_ = arrayEq_arg_18
		arrayEq_arg_19 := expectedRest_4
		_ = arrayEq_arg_19
		result_13_17 := func() bool {
			arrayEq_leftValue := arrayEq_arg_18
			arrayEq_rightValue := arrayEq_arg_19
			arrayEq_left_20 := arrayEq_leftValue
			_ = arrayEq_left_20
			arrayEq_right_20 := arrayEq_rightValue
			_ = arrayEq_right_20
			return gopurs_runtime.EqualIntArray(arrayEq_left_20, arrayEq_right_20)
			return true
		}()
		_ = result_13_17
		message_14_20 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(expectedRest_4)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_8_3.P_rest)).StrVal())
		__local_var_15_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_20))
		_ = __local_var_15_21
		var __t24 gopurs_runtime.Value
		if (result_13_17) != (true) {
			__t24 = gopurs_runtime.Apply(__local_var_15_21, gopurs_runtime.Value{})
		} else {
			__t24 = Get_Data_Unit_unit()
		}
		_dollar___unused_16_23 := __t24
		_ = _dollar___unused_16_23
		__ffi_effect_arg_26 := message_14_20
		__ffi_effect_arg_27 := result_13_17
		_dollar___unused_16_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
		_ = _dollar___unused_16_22
		__ffi_effect_arg_29 := label_0
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_29)
	})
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
		result_7_5 := (__local_var_6_3) == (expected_1)
		_ = result_7_5
		message_8_6 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_1), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_6_3))
		__local_var_9_7 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_6))
		_ = __local_var_9_7
		var __t10 gopurs_runtime.Value
		if (result_7_5) != (true) {
			__t10 = gopurs_runtime.Apply(__local_var_9_7, gopurs_runtime.Value{})
		} else {
			__t10 = Get_Data_Unit_unit()
		}
		_dollar___unused_10_9 := __t10
		_ = _dollar___unused_10_9
		__ffi_effect_arg_12 := message_8_6
		__ffi_effect_arg_13 := result_7_5
		_dollar___unused_10_8 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_12, __ffi_effect_arg_13)
		_ = _dollar___unused_10_8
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
