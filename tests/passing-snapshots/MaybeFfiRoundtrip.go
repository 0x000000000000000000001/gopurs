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
		var __t94 gopurs_runtime.Value
		{
			if __local_var_17_38.Type == 9 && __local_var_17_38.IntVal == 930809136 && __local_var_17_38.UnsafePtr != nil {
				var __t75 gopurs_runtime.Value
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_17_38.UnsafePtr).V0.IntVal) == (int64(0)) {
						__local_var_18_57 := []int64{}
						__local_var_19_58 := input_16_36
						_ = __local_var_19_58
						arrayEq_arg_60 := __local_var_18_57
						_ = arrayEq_arg_60
						arrayEq_arg_61 := []int64{}
						_ = arrayEq_arg_61
						result_20_59 := func() bool {
							arrayEq_leftValue := arrayEq_arg_60
							arrayEq_rightValue := arrayEq_arg_61
							arrayEq_left_62 := arrayEq_leftValue
							_ = arrayEq_left_62
							arrayEq_right_62 := arrayEq_rightValue
							_ = arrayEq_right_62
							return gopurs_runtime.EqualIntArray(arrayEq_left_62, arrayEq_right_62)
							return true
						}()
						_ = result_20_59
						message_21_62 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_57)).StrVal())
						__local_var_22_63 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_62))
						_ = __local_var_22_63
						var __t66 gopurs_runtime.Value
						if (result_20_59) != (true) {
							__t66 = gopurs_runtime.Apply(__local_var_22_63, gopurs_runtime.Value{})
						} else {
							__t66 = Get_Data_Unit_unit()
						}
						_dollar___unused_23_65 := __t66
						_ = _dollar___unused_23_65
						_dollar___unused_23_64 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_21_62), gopurs_runtime.Bool(result_20_59), gopurs_runtime.Value{})
						_ = _dollar___unused_23_64
						arrayEq_arg_68 := __local_var_19_58
						_ = arrayEq_arg_68
						arrayEq_arg_69 := []int64{}
						_ = arrayEq_arg_69
						result_24_67 := func() bool {
							arrayEq_leftValue := arrayEq_arg_68
							arrayEq_rightValue := arrayEq_arg_69
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_24_67
						message_25_70 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_19_58).StrVal())
						__local_var_26_71 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_70))
						_ = __local_var_26_71
						var __t74 gopurs_runtime.Value
						if (result_24_67) != (true) {
							__t74 = gopurs_runtime.Apply(__local_var_26_71, gopurs_runtime.Value{})
						} else {
							__t74 = Get_Data_Unit_unit()
						}
						_dollar___unused_27_73 := __t74
						_ = _dollar___unused_27_73
						_dollar___unused_27_72 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_25_70), gopurs_runtime.Bool(result_24_67), gopurs_runtime.Value{})
						_ = _dollar___unused_27_72
						__t75 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span empty", 10), gopurs_runtime.Value{})
						goto end_branch_75
					}
				}
				{
					__local_var_18_39 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_17_38.UnsafePtr).V0.IntVal), input_16_36)
					__local_var_19_40 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_17_38.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_16_36))), input_16_36)
					_ = __local_var_19_40
					arrayEq_arg_42 := __local_var_18_39
					_ = arrayEq_arg_42
					arrayEq_arg_43 := []int64{}
					_ = arrayEq_arg_43
					result_20_41 := func() bool {
						arrayEq_leftValue := arrayEq_arg_42
						arrayEq_rightValue := arrayEq_arg_43
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_20_41
					message_21_44 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_18_39).StrVal())
					__local_var_22_45 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_44))
					_ = __local_var_22_45
					var __t48 gopurs_runtime.Value
					if (result_20_41) != (true) {
						__t48 = gopurs_runtime.Apply(__local_var_22_45, gopurs_runtime.Value{})
					} else {
						__t48 = Get_Data_Unit_unit()
					}
					_dollar___unused_23_47 := __t48
					_ = _dollar___unused_23_47
					_dollar___unused_23_46 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_21_44), gopurs_runtime.Bool(result_20_41), gopurs_runtime.Value{})
					_ = _dollar___unused_23_46
					arrayEq_arg_50 := __local_var_19_40
					_ = arrayEq_arg_50
					arrayEq_arg_51 := []int64{}
					_ = arrayEq_arg_51
					result_24_49 := func() bool {
						arrayEq_leftValue := arrayEq_arg_50
						arrayEq_rightValue := arrayEq_arg_51
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_24_49
					message_25_52 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_19_40).StrVal())
					__local_var_26_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_52))
					_ = __local_var_26_53
					var __t56 gopurs_runtime.Value
					if (result_24_49) != (true) {
						__t56 = gopurs_runtime.Apply(__local_var_26_53, gopurs_runtime.Value{})
					} else {
						__t56 = Get_Data_Unit_unit()
					}
					_dollar___unused_27_55 := __t56
					_ = _dollar___unused_27_55
					_dollar___unused_27_54 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_25_52), gopurs_runtime.Bool(result_24_49), gopurs_runtime.Value{})
					_ = _dollar___unused_27_54
					__t75 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span empty", 10), gopurs_runtime.Value{})
				}
			end_branch_75:
				__t94 = __t75
				goto end_branch_94
			}
		}
		{
			if __local_var_17_38.Type == 9 && __local_var_17_38.IntVal == 930809136 && __local_var_17_38.UnsafePtr == nil {
				__local_var_18_76 := input_16_36
				__local_var_19_77 := []int64{}
				_ = __local_var_19_77
				arrayEq_arg_79 := __local_var_18_76
				_ = arrayEq_arg_79
				arrayEq_arg_80 := []int64{}
				_ = arrayEq_arg_80
				result_20_78 := func() bool {
					arrayEq_leftValue := arrayEq_arg_79
					arrayEq_rightValue := arrayEq_arg_80
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_20_78
				message_21_81 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_18_76).StrVal())
				__local_var_22_82 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_81))
				_ = __local_var_22_82
				var __t85 gopurs_runtime.Value
				if (result_20_78) != (true) {
					__t85 = gopurs_runtime.Apply(__local_var_22_82, gopurs_runtime.Value{})
				} else {
					__t85 = Get_Data_Unit_unit()
				}
				_dollar___unused_23_84 := __t85
				_ = _dollar___unused_23_84
				_dollar___unused_23_83 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_21_81), gopurs_runtime.Bool(result_20_78), gopurs_runtime.Value{})
				_ = _dollar___unused_23_83
				arrayEq_arg_87 := __local_var_19_77
				_ = arrayEq_arg_87
				arrayEq_arg_88 := []int64{}
				_ = arrayEq_arg_88
				result_24_86 := func() bool {
					arrayEq_leftValue := arrayEq_arg_87
					arrayEq_rightValue := arrayEq_arg_88
					arrayEq_left_89 := arrayEq_leftValue
					_ = arrayEq_left_89
					arrayEq_right_89 := arrayEq_rightValue
					_ = arrayEq_right_89
					return gopurs_runtime.EqualIntArray(arrayEq_left_89, arrayEq_right_89)
					return true
				}()
				_ = result_24_86
				message_25_89 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_19_77)).StrVal())
				__local_var_26_90 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_89))
				_ = __local_var_26_90
				var __t93 gopurs_runtime.Value
				if (result_24_86) != (true) {
					__t93 = gopurs_runtime.Apply(__local_var_26_90, gopurs_runtime.Value{})
				} else {
					__t93 = Get_Data_Unit_unit()
				}
				_dollar___unused_27_92 := __t93
				_ = _dollar___unused_27_92
				_dollar___unused_27_91 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_25_89), gopurs_runtime.Bool(result_24_86), gopurs_runtime.Value{})
				_ = _dollar___unused_27_91
				__t94 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span empty", 10), gopurs_runtime.Value{})
				goto end_branch_94
			}
		}
		{
			__t94 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_94:
		_dollar___unused_15_34 := __t94
		_ = _dollar___unused_15_34
		__local_var_16_95 := []int64{int64(1)}
		_ = __local_var_16_95
		saved_17_97 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1)}))
		refRd_st_99 := gopurs_runtime.AsEffectRef(saved_17_97)
		refRd_st_99.Mu.Lock()
		refRd_val_99 := refRd_st_99.Val
		refRd_st_99.Mu.Unlock()
		input_18_98 := refRd_val_99
		__local_var_19_100 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_19 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_18_98)
		_ = __local_var_19_100
		var __t156 gopurs_runtime.Value
		{
			if __local_var_19_100.Type == 9 && __local_var_19_100.IntVal == 930809136 && __local_var_19_100.UnsafePtr != nil {
				var __t137 gopurs_runtime.Value
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_19_100.UnsafePtr).V0.IntVal) == (int64(0)) {
						__local_var_20_119 := []int64{}
						__local_var_21_120 := input_18_98
						_ = __local_var_21_120
						arrayEq_arg_122 := __local_var_20_119
						_ = arrayEq_arg_122
						arrayEq_arg_123 := __local_var_16_95
						_ = arrayEq_arg_123
						result_22_121 := func() bool {
							arrayEq_leftValue := arrayEq_arg_122
							arrayEq_rightValue := arrayEq_arg_123
							arrayEq_left_124 := arrayEq_leftValue
							_ = arrayEq_left_124
							arrayEq_right_124 := arrayEq_rightValue
							_ = arrayEq_right_124
							return gopurs_runtime.EqualIntArray(arrayEq_left_124, arrayEq_right_124)
							return true
						}()
						_ = result_22_121
						message_23_124 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_16_95)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_20_119)).StrVal())
						__local_var_24_125 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_124))
						_ = __local_var_24_125
						var __t128 gopurs_runtime.Value
						if (result_22_121) != (true) {
							__t128 = gopurs_runtime.Apply(__local_var_24_125, gopurs_runtime.Value{})
						} else {
							__t128 = Get_Data_Unit_unit()
						}
						_dollar___unused_25_127 := __t128
						_ = _dollar___unused_25_127
						_dollar___unused_25_126 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_23_124), gopurs_runtime.Bool(result_22_121), gopurs_runtime.Value{})
						_ = _dollar___unused_25_126
						arrayEq_arg_130 := __local_var_21_120
						_ = arrayEq_arg_130
						arrayEq_arg_131 := []int64{}
						_ = arrayEq_arg_131
						result_26_129 := func() bool {
							arrayEq_leftValue := arrayEq_arg_130
							arrayEq_rightValue := arrayEq_arg_131
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_26_129
						message_27_132 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_21_120).StrVal())
						__local_var_28_133 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_132))
						_ = __local_var_28_133
						var __t136 gopurs_runtime.Value
						if (result_26_129) != (true) {
							__t136 = gopurs_runtime.Apply(__local_var_28_133, gopurs_runtime.Value{})
						} else {
							__t136 = Get_Data_Unit_unit()
						}
						_dollar___unused_29_135 := __t136
						_ = _dollar___unused_29_135
						_dollar___unused_29_134 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_27_132), gopurs_runtime.Bool(result_26_129), gopurs_runtime.Value{})
						_ = _dollar___unused_29_134
						__t137 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span singleton all", 18), gopurs_runtime.Value{})
						goto end_branch_137
					}
				}
				{
					__local_var_20_101 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_19_100.UnsafePtr).V0.IntVal), input_18_98)
					__local_var_21_102 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_19_100.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_18_98))), input_18_98)
					_ = __local_var_21_102
					arrayEq_arg_104 := __local_var_20_101
					_ = arrayEq_arg_104
					arrayEq_arg_105 := __local_var_16_95
					_ = arrayEq_arg_105
					result_22_103 := func() bool {
						arrayEq_leftValue := arrayEq_arg_104
						arrayEq_rightValue := arrayEq_arg_105
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_22_103
					message_23_106 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_16_95)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_20_101).StrVal())
					__local_var_24_107 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_106))
					_ = __local_var_24_107
					var __t110 gopurs_runtime.Value
					if (result_22_103) != (true) {
						__t110 = gopurs_runtime.Apply(__local_var_24_107, gopurs_runtime.Value{})
					} else {
						__t110 = Get_Data_Unit_unit()
					}
					_dollar___unused_25_109 := __t110
					_ = _dollar___unused_25_109
					_dollar___unused_25_108 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_23_106), gopurs_runtime.Bool(result_22_103), gopurs_runtime.Value{})
					_ = _dollar___unused_25_108
					arrayEq_arg_112 := __local_var_21_102
					_ = arrayEq_arg_112
					arrayEq_arg_113 := []int64{}
					_ = arrayEq_arg_113
					result_26_111 := func() bool {
						arrayEq_leftValue := arrayEq_arg_112
						arrayEq_rightValue := arrayEq_arg_113
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_26_111
					message_27_114 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_21_102).StrVal())
					__local_var_28_115 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_114))
					_ = __local_var_28_115
					var __t118 gopurs_runtime.Value
					if (result_26_111) != (true) {
						__t118 = gopurs_runtime.Apply(__local_var_28_115, gopurs_runtime.Value{})
					} else {
						__t118 = Get_Data_Unit_unit()
					}
					_dollar___unused_29_117 := __t118
					_ = _dollar___unused_29_117
					_dollar___unused_29_116 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_27_114), gopurs_runtime.Bool(result_26_111), gopurs_runtime.Value{})
					_ = _dollar___unused_29_116
					__t137 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span singleton all", 18), gopurs_runtime.Value{})
				}
			end_branch_137:
				__t156 = __t137
				goto end_branch_156
			}
		}
		{
			if __local_var_19_100.Type == 9 && __local_var_19_100.IntVal == 930809136 && __local_var_19_100.UnsafePtr == nil {
				__local_var_20_138 := input_18_98
				__local_var_21_139 := []int64{}
				_ = __local_var_21_139
				arrayEq_arg_141 := __local_var_20_138
				_ = arrayEq_arg_141
				arrayEq_arg_142 := __local_var_16_95
				_ = arrayEq_arg_142
				result_22_140 := func() bool {
					arrayEq_leftValue := arrayEq_arg_141
					arrayEq_rightValue := arrayEq_arg_142
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_22_140
				message_23_143 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_16_95)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_20_138).StrVal())
				__local_var_24_144 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_143))
				_ = __local_var_24_144
				var __t147 gopurs_runtime.Value
				if (result_22_140) != (true) {
					__t147 = gopurs_runtime.Apply(__local_var_24_144, gopurs_runtime.Value{})
				} else {
					__t147 = Get_Data_Unit_unit()
				}
				_dollar___unused_25_146 := __t147
				_ = _dollar___unused_25_146
				_dollar___unused_25_145 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_23_143), gopurs_runtime.Bool(result_22_140), gopurs_runtime.Value{})
				_ = _dollar___unused_25_145
				arrayEq_arg_149 := __local_var_21_139
				_ = arrayEq_arg_149
				arrayEq_arg_150 := []int64{}
				_ = arrayEq_arg_150
				result_26_148 := func() bool {
					arrayEq_leftValue := arrayEq_arg_149
					arrayEq_rightValue := arrayEq_arg_150
					arrayEq_left_151 := arrayEq_leftValue
					_ = arrayEq_left_151
					arrayEq_right_151 := arrayEq_rightValue
					_ = arrayEq_right_151
					return gopurs_runtime.EqualIntArray(arrayEq_left_151, arrayEq_right_151)
					return true
				}()
				_ = result_26_148
				message_27_151 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_21_139)).StrVal())
				__local_var_28_152 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_151))
				_ = __local_var_28_152
				var __t155 gopurs_runtime.Value
				if (result_26_148) != (true) {
					__t155 = gopurs_runtime.Apply(__local_var_28_152, gopurs_runtime.Value{})
				} else {
					__t155 = Get_Data_Unit_unit()
				}
				_dollar___unused_29_154 := __t155
				_ = _dollar___unused_29_154
				_dollar___unused_29_153 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_27_151), gopurs_runtime.Bool(result_26_148), gopurs_runtime.Value{})
				_ = _dollar___unused_29_153
				__t156 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span singleton all", 18), gopurs_runtime.Value{})
				goto end_branch_156
			}
		}
		{
			__t156 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_156:
		_dollar___unused_17_96 := __t156
		_ = _dollar___unused_17_96
		__local_var_18_157 := []int64{int64(1)}
		_ = __local_var_18_157
		saved_19_159 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1)}))
		refRd_st_161 := gopurs_runtime.AsEffectRef(saved_19_159)
		refRd_st_161.Mu.Lock()
		refRd_val_161 := refRd_st_161.Val
		refRd_st_161.Mu.Unlock()
		input_20_160 := refRd_val_161
		__local_var_21_162 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_21 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), input_20_160)
		_ = __local_var_21_162
		var __t218 gopurs_runtime.Value
		{
			if __local_var_21_162.Type == 9 && __local_var_21_162.IntVal == 930809136 && __local_var_21_162.UnsafePtr != nil {
				var __t199 gopurs_runtime.Value
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_21_162.UnsafePtr).V0.IntVal) == (int64(0)) {
						__local_var_22_181 := []int64{}
						__local_var_23_182 := input_20_160
						_ = __local_var_23_182
						arrayEq_arg_184 := __local_var_22_181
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
						message_25_186 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_22_181)).StrVal())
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
						_dollar___unused_27_188 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_25_186), gopurs_runtime.Bool(result_24_183), gopurs_runtime.Value{})
						_ = _dollar___unused_27_188
						arrayEq_arg_192 := __local_var_23_182
						_ = arrayEq_arg_192
						arrayEq_arg_193 := __local_var_18_157
						_ = arrayEq_arg_193
						result_28_191 := func() bool {
							arrayEq_leftValue := arrayEq_arg_192
							arrayEq_rightValue := arrayEq_arg_193
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_28_191
						message_29_194 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_157)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_23_182).StrVal())
						__local_var_30_195 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_194))
						_ = __local_var_30_195
						var __t198 gopurs_runtime.Value
						if (result_28_191) != (true) {
							__t198 = gopurs_runtime.Apply(__local_var_30_195, gopurs_runtime.Value{})
						} else {
							__t198 = Get_Data_Unit_unit()
						}
						_dollar___unused_31_197 := __t198
						_ = _dollar___unused_31_197
						_dollar___unused_31_196 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_29_194), gopurs_runtime.Bool(result_28_191), gopurs_runtime.Value{})
						_ = _dollar___unused_31_196
						__t199 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span singleton none", 19), gopurs_runtime.Value{})
						goto end_branch_199
					}
				}
				{
					__local_var_22_163 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_21_162.UnsafePtr).V0.IntVal), input_20_160)
					__local_var_23_164 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_21_162.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_20_160))), input_20_160)
					_ = __local_var_23_164
					arrayEq_arg_166 := __local_var_22_163
					_ = arrayEq_arg_166
					arrayEq_arg_167 := []int64{}
					_ = arrayEq_arg_167
					result_24_165 := func() bool {
						arrayEq_leftValue := arrayEq_arg_166
						arrayEq_rightValue := arrayEq_arg_167
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_24_165
					message_25_168 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_22_163).StrVal())
					__local_var_26_169 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_168))
					_ = __local_var_26_169
					var __t172 gopurs_runtime.Value
					if (result_24_165) != (true) {
						__t172 = gopurs_runtime.Apply(__local_var_26_169, gopurs_runtime.Value{})
					} else {
						__t172 = Get_Data_Unit_unit()
					}
					_dollar___unused_27_171 := __t172
					_ = _dollar___unused_27_171
					_dollar___unused_27_170 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_25_168), gopurs_runtime.Bool(result_24_165), gopurs_runtime.Value{})
					_ = _dollar___unused_27_170
					arrayEq_arg_174 := __local_var_23_164
					_ = arrayEq_arg_174
					arrayEq_arg_175 := __local_var_18_157
					_ = arrayEq_arg_175
					result_28_173 := func() bool {
						arrayEq_leftValue := arrayEq_arg_174
						arrayEq_rightValue := arrayEq_arg_175
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_28_173
					message_29_176 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_157)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_23_164).StrVal())
					__local_var_30_177 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_176))
					_ = __local_var_30_177
					var __t180 gopurs_runtime.Value
					if (result_28_173) != (true) {
						__t180 = gopurs_runtime.Apply(__local_var_30_177, gopurs_runtime.Value{})
					} else {
						__t180 = Get_Data_Unit_unit()
					}
					_dollar___unused_31_179 := __t180
					_ = _dollar___unused_31_179
					_dollar___unused_31_178 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_29_176), gopurs_runtime.Bool(result_28_173), gopurs_runtime.Value{})
					_ = _dollar___unused_31_178
					__t199 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span singleton none", 19), gopurs_runtime.Value{})
				}
			end_branch_199:
				__t218 = __t199
				goto end_branch_218
			}
		}
		{
			if __local_var_21_162.Type == 9 && __local_var_21_162.IntVal == 930809136 && __local_var_21_162.UnsafePtr == nil {
				__local_var_22_200 := input_20_160
				__local_var_23_201 := []int64{}
				_ = __local_var_23_201
				arrayEq_arg_203 := __local_var_22_200
				_ = arrayEq_arg_203
				arrayEq_arg_204 := []int64{}
				_ = arrayEq_arg_204
				result_24_202 := func() bool {
					arrayEq_leftValue := arrayEq_arg_203
					arrayEq_rightValue := arrayEq_arg_204
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_24_202
				message_25_205 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_22_200).StrVal())
				__local_var_26_206 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_205))
				_ = __local_var_26_206
				var __t209 gopurs_runtime.Value
				if (result_24_202) != (true) {
					__t209 = gopurs_runtime.Apply(__local_var_26_206, gopurs_runtime.Value{})
				} else {
					__t209 = Get_Data_Unit_unit()
				}
				_dollar___unused_27_208 := __t209
				_ = _dollar___unused_27_208
				_dollar___unused_27_207 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_25_205), gopurs_runtime.Bool(result_24_202), gopurs_runtime.Value{})
				_ = _dollar___unused_27_207
				arrayEq_arg_211 := __local_var_23_201
				_ = arrayEq_arg_211
				arrayEq_arg_212 := __local_var_18_157
				_ = arrayEq_arg_212
				result_28_210 := func() bool {
					arrayEq_leftValue := arrayEq_arg_211
					arrayEq_rightValue := arrayEq_arg_212
					arrayEq_left_213 := arrayEq_leftValue
					_ = arrayEq_left_213
					arrayEq_right_213 := arrayEq_rightValue
					_ = arrayEq_right_213
					return gopurs_runtime.EqualIntArray(arrayEq_left_213, arrayEq_right_213)
					return true
				}()
				_ = result_28_210
				message_29_213 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_157)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_23_201)).StrVal())
				__local_var_30_214 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_213))
				_ = __local_var_30_214
				var __t217 gopurs_runtime.Value
				if (result_28_210) != (true) {
					__t217 = gopurs_runtime.Apply(__local_var_30_214, gopurs_runtime.Value{})
				} else {
					__t217 = Get_Data_Unit_unit()
				}
				_dollar___unused_31_216 := __t217
				_ = _dollar___unused_31_216
				_dollar___unused_31_215 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_29_213), gopurs_runtime.Bool(result_28_210), gopurs_runtime.Value{})
				_ = _dollar___unused_31_215
				__t218 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span singleton none", 19), gopurs_runtime.Value{})
				goto end_branch_218
			}
		}
		{
			__t218 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_218:
		_dollar___unused_19_158 := __t218
		_ = _dollar___unused_19_158
		__local_var_20_219 := []int64{int64(1), int64(2), int64(3)}
		_ = __local_var_20_219
		saved_21_221 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_223 := gopurs_runtime.AsEffectRef(saved_21_221)
		refRd_st_223.Mu.Lock()
		refRd_val_223 := refRd_st_223.Val
		refRd_st_223.Mu.Unlock()
		input_22_222 := refRd_val_223
		__local_var_23_224 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_22_222)
		_ = __local_var_23_224
		var __t280 gopurs_runtime.Value
		{
			if __local_var_23_224.Type == 9 && __local_var_23_224.IntVal == 930809136 && __local_var_23_224.UnsafePtr != nil {
				var __t261 gopurs_runtime.Value
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_23_224.UnsafePtr).V0.IntVal) == (int64(0)) {
						__local_var_24_243 := []int64{}
						__local_var_25_244 := input_22_222
						_ = __local_var_25_244
						arrayEq_arg_246 := __local_var_24_243
						_ = arrayEq_arg_246
						arrayEq_arg_247 := __local_var_20_219
						_ = arrayEq_arg_247
						result_26_245 := func() bool {
							arrayEq_leftValue := arrayEq_arg_246
							arrayEq_rightValue := arrayEq_arg_247
							arrayEq_left_248 := arrayEq_leftValue
							_ = arrayEq_left_248
							arrayEq_right_248 := arrayEq_rightValue
							_ = arrayEq_right_248
							return gopurs_runtime.EqualIntArray(arrayEq_left_248, arrayEq_right_248)
							return true
						}()
						_ = result_26_245
						message_27_248 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_20_219)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_24_243)).StrVal())
						__local_var_28_249 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_248))
						_ = __local_var_28_249
						var __t252 gopurs_runtime.Value
						if (result_26_245) != (true) {
							__t252 = gopurs_runtime.Apply(__local_var_28_249, gopurs_runtime.Value{})
						} else {
							__t252 = Get_Data_Unit_unit()
						}
						_dollar___unused_29_251 := __t252
						_ = _dollar___unused_29_251
						_dollar___unused_29_250 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_27_248), gopurs_runtime.Bool(result_26_245), gopurs_runtime.Value{})
						_ = _dollar___unused_29_250
						arrayEq_arg_254 := __local_var_25_244
						_ = arrayEq_arg_254
						arrayEq_arg_255 := []int64{}
						_ = arrayEq_arg_255
						result_30_253 := func() bool {
							arrayEq_leftValue := arrayEq_arg_254
							arrayEq_rightValue := arrayEq_arg_255
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_30_253
						message_31_256 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_25_244).StrVal())
						__local_var_32_257 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_256))
						_ = __local_var_32_257
						var __t260 gopurs_runtime.Value
						if (result_30_253) != (true) {
							__t260 = gopurs_runtime.Apply(__local_var_32_257, gopurs_runtime.Value{})
						} else {
							__t260 = Get_Data_Unit_unit()
						}
						_dollar___unused_33_259 := __t260
						_ = _dollar___unused_33_259
						_dollar___unused_33_258 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_31_256), gopurs_runtime.Bool(result_30_253), gopurs_runtime.Value{})
						_ = _dollar___unused_33_258
						__t261 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span all", 8), gopurs_runtime.Value{})
						goto end_branch_261
					}
				}
				{
					__local_var_24_225 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_23_224.UnsafePtr).V0.IntVal), input_22_222)
					__local_var_25_226 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_23_224.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_22_222))), input_22_222)
					_ = __local_var_25_226
					arrayEq_arg_228 := __local_var_24_225
					_ = arrayEq_arg_228
					arrayEq_arg_229 := __local_var_20_219
					_ = arrayEq_arg_229
					result_26_227 := func() bool {
						arrayEq_leftValue := arrayEq_arg_228
						arrayEq_rightValue := arrayEq_arg_229
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_26_227
					message_27_230 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_20_219)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_24_225).StrVal())
					__local_var_28_231 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_230))
					_ = __local_var_28_231
					var __t234 gopurs_runtime.Value
					if (result_26_227) != (true) {
						__t234 = gopurs_runtime.Apply(__local_var_28_231, gopurs_runtime.Value{})
					} else {
						__t234 = Get_Data_Unit_unit()
					}
					_dollar___unused_29_233 := __t234
					_ = _dollar___unused_29_233
					_dollar___unused_29_232 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_27_230), gopurs_runtime.Bool(result_26_227), gopurs_runtime.Value{})
					_ = _dollar___unused_29_232
					arrayEq_arg_236 := __local_var_25_226
					_ = arrayEq_arg_236
					arrayEq_arg_237 := []int64{}
					_ = arrayEq_arg_237
					result_30_235 := func() bool {
						arrayEq_leftValue := arrayEq_arg_236
						arrayEq_rightValue := arrayEq_arg_237
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_30_235
					message_31_238 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_25_226).StrVal())
					__local_var_32_239 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_238))
					_ = __local_var_32_239
					var __t242 gopurs_runtime.Value
					if (result_30_235) != (true) {
						__t242 = gopurs_runtime.Apply(__local_var_32_239, gopurs_runtime.Value{})
					} else {
						__t242 = Get_Data_Unit_unit()
					}
					_dollar___unused_33_241 := __t242
					_ = _dollar___unused_33_241
					_dollar___unused_33_240 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_31_238), gopurs_runtime.Bool(result_30_235), gopurs_runtime.Value{})
					_ = _dollar___unused_33_240
					__t261 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span all", 8), gopurs_runtime.Value{})
				}
			end_branch_261:
				__t280 = __t261
				goto end_branch_280
			}
		}
		{
			if __local_var_23_224.Type == 9 && __local_var_23_224.IntVal == 930809136 && __local_var_23_224.UnsafePtr == nil {
				__local_var_24_262 := input_22_222
				__local_var_25_263 := []int64{}
				_ = __local_var_25_263
				arrayEq_arg_265 := __local_var_24_262
				_ = arrayEq_arg_265
				arrayEq_arg_266 := __local_var_20_219
				_ = arrayEq_arg_266
				result_26_264 := func() bool {
					arrayEq_leftValue := arrayEq_arg_265
					arrayEq_rightValue := arrayEq_arg_266
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_26_264
				message_27_267 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_20_219)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_24_262).StrVal())
				__local_var_28_268 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_267))
				_ = __local_var_28_268
				var __t271 gopurs_runtime.Value
				if (result_26_264) != (true) {
					__t271 = gopurs_runtime.Apply(__local_var_28_268, gopurs_runtime.Value{})
				} else {
					__t271 = Get_Data_Unit_unit()
				}
				_dollar___unused_29_270 := __t271
				_ = _dollar___unused_29_270
				_dollar___unused_29_269 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_27_267), gopurs_runtime.Bool(result_26_264), gopurs_runtime.Value{})
				_ = _dollar___unused_29_269
				arrayEq_arg_273 := __local_var_25_263
				_ = arrayEq_arg_273
				arrayEq_arg_274 := []int64{}
				_ = arrayEq_arg_274
				result_30_272 := func() bool {
					arrayEq_leftValue := arrayEq_arg_273
					arrayEq_rightValue := arrayEq_arg_274
					arrayEq_left_275 := arrayEq_leftValue
					_ = arrayEq_left_275
					arrayEq_right_275 := arrayEq_rightValue
					_ = arrayEq_right_275
					return gopurs_runtime.EqualIntArray(arrayEq_left_275, arrayEq_right_275)
					return true
				}()
				_ = result_30_272
				message_31_275 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_25_263)).StrVal())
				__local_var_32_276 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_275))
				_ = __local_var_32_276
				var __t279 gopurs_runtime.Value
				if (result_30_272) != (true) {
					__t279 = gopurs_runtime.Apply(__local_var_32_276, gopurs_runtime.Value{})
				} else {
					__t279 = Get_Data_Unit_unit()
				}
				_dollar___unused_33_278 := __t279
				_ = _dollar___unused_33_278
				_dollar___unused_33_277 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_31_275), gopurs_runtime.Bool(result_30_272), gopurs_runtime.Value{})
				_ = _dollar___unused_33_277
				__t280 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span all", 8), gopurs_runtime.Value{})
				goto end_branch_280
			}
		}
		{
			__t280 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_280:
		_dollar___unused_21_220 := __t280
		_ = _dollar___unused_21_220
		__local_var_22_281 := []int64{int64(1), int64(2)}
		_ = __local_var_22_281
		__local_var_23_282 := []int64{int64(3)}
		_ = __local_var_23_282
		saved_24_284 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_286 := gopurs_runtime.AsEffectRef(saved_24_284)
		refRd_st_286.Mu.Lock()
		refRd_val_286 := refRd_st_286.Val
		refRd_st_286.Mu.Unlock()
		input_25_285 := refRd_val_286
		__local_var_26_287 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_26 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((x_26.IntVal) < (int64(3))) != (true))
		}), input_25_285)
		_ = __local_var_26_287
		var __t343 gopurs_runtime.Value
		{
			if __local_var_26_287.Type == 9 && __local_var_26_287.IntVal == 930809136 && __local_var_26_287.UnsafePtr != nil {
				var __t324 gopurs_runtime.Value
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_26_287.UnsafePtr).V0.IntVal) == (int64(0)) {
						__local_var_27_306 := []int64{}
						__local_var_28_307 := input_25_285
						_ = __local_var_28_307
						arrayEq_arg_309 := __local_var_27_306
						_ = arrayEq_arg_309
						arrayEq_arg_310 := __local_var_22_281
						_ = arrayEq_arg_310
						result_29_308 := func() bool {
							arrayEq_leftValue := arrayEq_arg_309
							arrayEq_rightValue := arrayEq_arg_310
							arrayEq_left_311 := arrayEq_leftValue
							_ = arrayEq_left_311
							arrayEq_right_311 := arrayEq_rightValue
							_ = arrayEq_right_311
							return gopurs_runtime.EqualIntArray(arrayEq_left_311, arrayEq_right_311)
							return true
						}()
						_ = result_29_308
						message_30_311 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_22_281)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_27_306)).StrVal())
						__local_var_31_312 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_311))
						_ = __local_var_31_312
						var __t315 gopurs_runtime.Value
						if (result_29_308) != (true) {
							__t315 = gopurs_runtime.Apply(__local_var_31_312, gopurs_runtime.Value{})
						} else {
							__t315 = Get_Data_Unit_unit()
						}
						_dollar___unused_32_314 := __t315
						_ = _dollar___unused_32_314
						_dollar___unused_32_313 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_30_311), gopurs_runtime.Bool(result_29_308), gopurs_runtime.Value{})
						_ = _dollar___unused_32_313
						arrayEq_arg_317 := __local_var_28_307
						_ = arrayEq_arg_317
						arrayEq_arg_318 := __local_var_23_282
						_ = arrayEq_arg_318
						result_33_316 := func() bool {
							arrayEq_leftValue := arrayEq_arg_317
							arrayEq_rightValue := arrayEq_arg_318
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_33_316
						message_34_319 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_23_282)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_28_307).StrVal())
						__local_var_35_320 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_319))
						_ = __local_var_35_320
						var __t323 gopurs_runtime.Value
						if (result_33_316) != (true) {
							__t323 = gopurs_runtime.Apply(__local_var_35_320, gopurs_runtime.Value{})
						} else {
							__t323 = Get_Data_Unit_unit()
						}
						_dollar___unused_36_322 := __t323
						_ = _dollar___unused_36_322
						_dollar___unused_36_321 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_34_319), gopurs_runtime.Bool(result_33_316), gopurs_runtime.Value{})
						_ = _dollar___unused_36_321
						__t324 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span prefix", 11), gopurs_runtime.Value{})
						goto end_branch_324
					}
				}
				{
					__local_var_27_288 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_26_287.UnsafePtr).V0.IntVal), input_25_285)
					__local_var_28_289 := gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_26_287.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_25_285))), input_25_285)
					_ = __local_var_28_289
					arrayEq_arg_291 := __local_var_27_288
					_ = arrayEq_arg_291
					arrayEq_arg_292 := __local_var_22_281
					_ = arrayEq_arg_292
					result_29_290 := func() bool {
						arrayEq_leftValue := arrayEq_arg_291
						arrayEq_rightValue := arrayEq_arg_292
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_29_290
					message_30_293 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_22_281)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_27_288).StrVal())
					__local_var_31_294 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_293))
					_ = __local_var_31_294
					var __t297 gopurs_runtime.Value
					if (result_29_290) != (true) {
						__t297 = gopurs_runtime.Apply(__local_var_31_294, gopurs_runtime.Value{})
					} else {
						__t297 = Get_Data_Unit_unit()
					}
					_dollar___unused_32_296 := __t297
					_ = _dollar___unused_32_296
					_dollar___unused_32_295 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_30_293), gopurs_runtime.Bool(result_29_290), gopurs_runtime.Value{})
					_ = _dollar___unused_32_295
					arrayEq_arg_299 := __local_var_28_289
					_ = arrayEq_arg_299
					arrayEq_arg_300 := __local_var_23_282
					_ = arrayEq_arg_300
					result_33_298 := func() bool {
						arrayEq_leftValue := arrayEq_arg_299
						arrayEq_rightValue := arrayEq_arg_300
						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
					_ = result_33_298
					message_34_301 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_23_282)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_28_289).StrVal())
					__local_var_35_302 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_301))
					_ = __local_var_35_302
					var __t305 gopurs_runtime.Value
					if (result_33_298) != (true) {
						__t305 = gopurs_runtime.Apply(__local_var_35_302, gopurs_runtime.Value{})
					} else {
						__t305 = Get_Data_Unit_unit()
					}
					_dollar___unused_36_304 := __t305
					_ = _dollar___unused_36_304
					_dollar___unused_36_303 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_34_301), gopurs_runtime.Bool(result_33_298), gopurs_runtime.Value{})
					_ = _dollar___unused_36_303
					__t324 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span prefix", 11), gopurs_runtime.Value{})
				}
			end_branch_324:
				__t343 = __t324
				goto end_branch_343
			}
		}
		{
			if __local_var_26_287.Type == 9 && __local_var_26_287.IntVal == 930809136 && __local_var_26_287.UnsafePtr == nil {
				__local_var_27_325 := input_25_285
				__local_var_28_326 := []int64{}
				_ = __local_var_28_326
				arrayEq_arg_328 := __local_var_27_325
				_ = arrayEq_arg_328
				arrayEq_arg_329 := __local_var_22_281
				_ = arrayEq_arg_329
				result_29_327 := func() bool {
					arrayEq_leftValue := arrayEq_arg_328
					arrayEq_rightValue := arrayEq_arg_329
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_29_327
				message_30_330 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_22_281)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_27_325).StrVal())
				__local_var_31_331 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_330))
				_ = __local_var_31_331
				var __t334 gopurs_runtime.Value
				if (result_29_327) != (true) {
					__t334 = gopurs_runtime.Apply(__local_var_31_331, gopurs_runtime.Value{})
				} else {
					__t334 = Get_Data_Unit_unit()
				}
				_dollar___unused_32_333 := __t334
				_ = _dollar___unused_32_333
				_dollar___unused_32_332 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_30_330), gopurs_runtime.Bool(result_29_327), gopurs_runtime.Value{})
				_ = _dollar___unused_32_332
				arrayEq_arg_336 := __local_var_28_326
				_ = arrayEq_arg_336
				arrayEq_arg_337 := __local_var_23_282
				_ = arrayEq_arg_337
				result_33_335 := func() bool {
					arrayEq_leftValue := arrayEq_arg_336
					arrayEq_rightValue := arrayEq_arg_337
					arrayEq_left_338 := arrayEq_leftValue
					_ = arrayEq_left_338
					arrayEq_right_338 := arrayEq_rightValue
					_ = arrayEq_right_338
					return gopurs_runtime.EqualIntArray(arrayEq_left_338, arrayEq_right_338)
					return true
				}()
				_ = result_33_335
				message_34_338 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_23_282)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_28_326)).StrVal())
				__local_var_35_339 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_338))
				_ = __local_var_35_339
				var __t342 gopurs_runtime.Value
				if (result_33_335) != (true) {
					__t342 = gopurs_runtime.Apply(__local_var_35_339, gopurs_runtime.Value{})
				} else {
					__t342 = Get_Data_Unit_unit()
				}
				_dollar___unused_36_341 := __t342
				_ = _dollar___unused_36_341
				_dollar___unused_36_340 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_34_338), gopurs_runtime.Bool(result_33_335), gopurs_runtime.Value{})
				_ = _dollar___unused_36_340
				__t343 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("span prefix", 11), gopurs_runtime.Value{})
				goto end_branch_343
			}
		}
		{
			__t343 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_343:
		_dollar___unused_24_283 := __t343
		_ = _dollar___unused_24_283
		saved_25_344 := gopurs_runtime.NewEffectRef(gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(10000))))
		refRd_st_346 := gopurs_runtime.AsEffectRef(saved_25_344)
		refRd_st_346.Mu.Lock()
		refRd_val_346 := refRd_st_346.Val
		refRd_st_346.Mu.Unlock()
		input_26_345 := refRd_val_346
		__local_var_27_347 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_27 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), input_26_345)
		_ = __local_var_27_347
		var __t381 gopurs_runtime.Value
		{
			if __local_var_27_347.Type == 9 && __local_var_27_347.IntVal == 930809136 && __local_var_27_347.UnsafePtr != nil {
				var __t372 gopurs_runtime.Value
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_27_347.UnsafePtr).V0.IntVal) == (int64(0)) {
						message_28_362 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10000)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(0)))
						_dollar___unused_29_364 := gopurs_runtime.Apply2(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_362), gopurs_runtime.Value{})
						_ = _dollar___unused_29_364
						_dollar___unused_29_363 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_362), gopurs_runtime.Bool(false), gopurs_runtime.Value{})
						_ = _dollar___unused_29_363
						__local_var_30_365 := int64(gopurs_runtime.ArrayLength(input_26_345))
						result_31_366 := (__local_var_30_365) == (int64(0))
						_ = result_31_366
						message_32_367 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_30_365))
						__local_var_33_368 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_367))
						_ = __local_var_33_368
						var __t371 gopurs_runtime.Value
						if (result_31_366) != (true) {
							__t371 = gopurs_runtime.Apply(__local_var_33_368, gopurs_runtime.Value{})
						} else {
							__t371 = Get_Data_Unit_unit()
						}
						_dollar___unused_34_370 := __t371
						_ = _dollar___unused_34_370
						_dollar___unused_34_369 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_32_367), gopurs_runtime.Bool(result_31_366), gopurs_runtime.Value{})
						_ = _dollar___unused_34_369
						__t372 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
						goto end_branch_372
					}
				}
				{
					__local_var_28_348 := int64(gopurs_runtime.ArrayLength(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_27_347.UnsafePtr).V0.IntVal), input_26_345)))
					result_29_349 := (__local_var_28_348) == (int64(10000))
					_ = result_29_349
					message_30_350 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_28_348))
					__local_var_31_351 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_350))
					_ = __local_var_31_351
					var __t354 gopurs_runtime.Value
					if (result_29_349) != (true) {
						__t354 = gopurs_runtime.Apply(__local_var_31_351, gopurs_runtime.Value{})
					} else {
						__t354 = Get_Data_Unit_unit()
					}
					_dollar___unused_32_353 := __t354
					_ = _dollar___unused_32_353
					_dollar___unused_32_352 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_30_350), gopurs_runtime.Bool(result_29_349), gopurs_runtime.Value{})
					_ = _dollar___unused_32_352
					__local_var_33_355 := int64(gopurs_runtime.ArrayLength(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_27_347.UnsafePtr).V0.IntVal), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(input_26_345))), input_26_345)))
					result_34_356 := (__local_var_33_355) == (int64(0))
					_ = result_34_356
					message_35_357 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_33_355))
					__local_var_36_358 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_357))
					_ = __local_var_36_358
					var __t361 gopurs_runtime.Value
					if (result_34_356) != (true) {
						__t361 = gopurs_runtime.Apply(__local_var_36_358, gopurs_runtime.Value{})
					} else {
						__t361 = Get_Data_Unit_unit()
					}
					_dollar___unused_37_360 := __t361
					_ = _dollar___unused_37_360
					_dollar___unused_37_359 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_35_357), gopurs_runtime.Bool(result_34_356), gopurs_runtime.Value{})
					_ = _dollar___unused_37_359
					__t372 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
				}
			end_branch_372:
				__t381 = __t372
				goto end_branch_381
			}
		}
		{
			if __local_var_27_347.Type == 9 && __local_var_27_347.IntVal == 930809136 && __local_var_27_347.UnsafePtr == nil {
				__local_var_28_373 := int64(gopurs_runtime.ArrayLength(input_26_345))
				result_29_374 := (__local_var_28_373) == (int64(10000))
				_ = result_29_374
				message_30_375 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_28_373))
				__local_var_31_376 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_375))
				_ = __local_var_31_376
				var __t379 gopurs_runtime.Value
				if (result_29_374) != (true) {
					__t379 = gopurs_runtime.Apply(__local_var_31_376, gopurs_runtime.Value{})
				} else {
					__t379 = Get_Data_Unit_unit()
				}
				_dollar___unused_32_378 := __t379
				_ = _dollar___unused_32_378
				_dollar___unused_32_377 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_30_375), gopurs_runtime.Bool(result_29_374), gopurs_runtime.Value{})
				_ = _dollar___unused_32_377
				_dollar___unused_33_380 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(0)))), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
				_ = _dollar___unused_33_380
				__t381 = gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
				goto end_branch_381
			}
		}
		{
			__t381 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_381:
		return __t381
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
		_dollar___unused_12_11 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_10_9), gopurs_runtime.Bool(result_9_6), gopurs_runtime.Value{})
		_ = _dollar___unused_12_11
		arrayEq_arg_15 := actual_8_3.P_rest
		_ = arrayEq_arg_15
		arrayEq_arg_16 := expectedRest_4
		_ = arrayEq_arg_16
		result_13_14 := func() bool {
			arrayEq_leftValue := arrayEq_arg_15
			arrayEq_rightValue := arrayEq_arg_16
			arrayEq_left_17 := arrayEq_leftValue
			_ = arrayEq_left_17
			arrayEq_right_17 := arrayEq_rightValue
			_ = arrayEq_right_17
			return gopurs_runtime.EqualIntArray(arrayEq_left_17, arrayEq_right_17)
			return true
		}()
		_ = result_13_14
		message_14_17 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(expectedRest_4)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(actual_8_3.P_rest)).StrVal())
		__local_var_15_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_17))
		_ = __local_var_15_18
		var __t21 gopurs_runtime.Value
		if (result_13_14) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_15_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_dollar___unused_16_20 := __t21
		_ = _dollar___unused_16_20
		_dollar___unused_16_19 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_14_17), gopurs_runtime.Bool(result_13_14), gopurs_runtime.Value{})
		_ = _dollar___unused_16_19
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(label_0), gopurs_runtime.Value{})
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
		_dollar___unused_10_8 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_8_6), gopurs_runtime.Bool(result_7_5), gopurs_runtime.Value{})
		_ = _dollar___unused_10_8
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(label_0), gopurs_runtime.Value{})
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
