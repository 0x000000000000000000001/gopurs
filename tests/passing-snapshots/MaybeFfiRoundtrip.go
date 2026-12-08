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

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

type GRec_Main_885756974 = struct {
	P_actual   []int64
	P_expected []int64
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

var cache_Main_bind1 gopurs_runtime.Value
var once_Main_bind1 sync.Once

func Get_Main_bind1() gopurs_runtime.Value {
	once_Main_bind1.Do(func() {
		cache_Main_bind1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind1
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__946142709()
}

var cache_Main_bind2 gopurs_runtime.Value
var once_Main_bind2 sync.Once

func Get_Main_bind2() gopurs_runtime.Value {
	once_Main_bind2.Do(func() {
		cache_Main_bind2 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind2
}

var cache_Main_bind3 gopurs_runtime.Value
var once_Main_bind3 sync.Once

func Get_Main_bind3() gopurs_runtime.Value {
	once_Main_bind3.Do(func() {
		cache_Main_bind3 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind3
}

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__1066131861()
}

func Get_Main_show() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_show(Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_0_box))))
	})
}

var cache_Main_bind4 gopurs_runtime.Value
var once_Main_bind4 sync.Once

func Get_Main_bind4() gopurs_runtime.Value {
	once_Main_bind4.Do(func() {
		cache_Main_bind4 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind4
}

var cache_Main_bind5 gopurs_runtime.Value
var once_Main_bind5 sync.Once

func Get_Main_bind5() gopurs_runtime.Value {
	once_Main_bind5.Do(func() {
		cache_Main_bind5 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind5
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

func Get_Main_lessThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThan(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

func Get_Main_assertEqual2() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2867988789()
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
		nativePredicate_arg_11 := "empty, false"
		nativePredicate_arg_12 := "Nothing"
		nativePredicate_arg_13 := func(v_9 int64) bool {
			return false
		}
		nativePredicate_arg_14 := []int64{}
		_dollar___unused_9_10 := gopurs_runtime.Apply(Call_Main_checkFindIndex(nativePredicate_arg_11, nativePredicate_arg_12, nativePredicate_arg_13, nativePredicate_arg_14), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		nativePredicate_arg_16 := "empty, true"
		nativePredicate_arg_17 := "Nothing"
		nativePredicate_arg_18 := func(v_10 int64) bool {
			return true
		}
		nativePredicate_arg_19 := []int64{}
		_dollar___unused_10_15 := gopurs_runtime.Apply(Call_Main_checkFindIndex(nativePredicate_arg_16, nativePredicate_arg_17, nativePredicate_arg_18, nativePredicate_arg_19), gopurs_runtime.Value{})
		_ = _dollar___unused_10_15
		nativePredicate_arg_21 := "singleton, false"
		nativePredicate_arg_22 := "Nothing"
		nativePredicate_arg_23 := func(v_11 int64) bool {
			return false
		}
		nativePredicate_arg_24 := []int64{int64(0)}
		_dollar___unused_11_20 := gopurs_runtime.Apply(Call_Main_checkFindIndex(nativePredicate_arg_21, nativePredicate_arg_22, nativePredicate_arg_23, nativePredicate_arg_24), gopurs_runtime.Value{})
		_ = _dollar___unused_11_20
		nativePredicate_arg_26 := "singleton, true"
		nativePredicate_arg_27 := "(Just 0)"
		nativePredicate_arg_28 := func(v_12 int64) bool {
			return true
		}
		nativePredicate_arg_29 := []int64{int64(0)}
		_dollar___unused_12_25 := gopurs_runtime.Apply(Call_Main_checkFindIndex(nativePredicate_arg_26, nativePredicate_arg_27, nativePredicate_arg_28, nativePredicate_arg_29), gopurs_runtime.Value{})
		_ = _dollar___unused_12_25
		nativePredicate_arg_31 := "later match"
		nativePredicate_arg_32 := "(Just 2)"
		nativePredicate_arg_33 := func(v_13 int64) bool {
			return (v_13) == (int64(3))
		}
		nativePredicate_arg_34 := []int64{int64(1), int64(2), int64(3)}
		_dollar___unused_13_30 := gopurs_runtime.Apply(Call_Main_checkFindIndex(nativePredicate_arg_31, nativePredicate_arg_32, nativePredicate_arg_33, nativePredicate_arg_34), gopurs_runtime.Value{})
		_ = _dollar___unused_13_30
		nativePredicate_arg_36 := "no match"
		nativePredicate_arg_37 := "Nothing"
		nativePredicate_arg_38 := func(v_14 int64) bool {
			return (v_14) == (int64(4))
		}
		nativePredicate_arg_39 := []int64{int64(1), int64(2), int64(3)}
		_dollar___unused_14_35 := gopurs_runtime.Apply(Call_Main_checkFindIndex(nativePredicate_arg_36, nativePredicate_arg_37, nativePredicate_arg_38, nativePredicate_arg_39), gopurs_runtime.Value{})
		_ = _dollar___unused_14_35
		nativePredicate_arg_41 := "span empty"
		nativePredicate_arg_42 := func(v_15 int64) bool {
			return true
		}
		nativePredicate_arg_43 := []int64{}
		nativePredicate_arg_44 := []int64{}
		nativePredicate_arg_45 := []int64{}
		_dollar___unused_15_40 := gopurs_runtime.Apply(Call_Main_checkSpan(nativePredicate_arg_41, nativePredicate_arg_42, nativePredicate_arg_43, nativePredicate_arg_44, nativePredicate_arg_45), gopurs_runtime.Value{})
		_ = _dollar___unused_15_40
		nativePredicate_arg_47 := "span singleton all"
		nativePredicate_arg_48 := func(v_16 int64) bool {
			return true
		}
		nativePredicate_arg_49 := []int64{int64(1)}
		nativePredicate_arg_50 := []int64{int64(1)}
		nativePredicate_arg_51 := []int64{}
		_dollar___unused_16_46 := gopurs_runtime.Apply(Call_Main_checkSpan(nativePredicate_arg_47, nativePredicate_arg_48, nativePredicate_arg_49, nativePredicate_arg_50, nativePredicate_arg_51), gopurs_runtime.Value{})
		_ = _dollar___unused_16_46
		nativePredicate_arg_53 := "span singleton none"
		nativePredicate_arg_54 := func(v_17 int64) bool {
			return false
		}
		nativePredicate_arg_55 := []int64{int64(1)}
		nativePredicate_arg_56 := []int64{}
		nativePredicate_arg_57 := []int64{int64(1)}
		_dollar___unused_17_52 := gopurs_runtime.Apply(Call_Main_checkSpan(nativePredicate_arg_53, nativePredicate_arg_54, nativePredicate_arg_55, nativePredicate_arg_56, nativePredicate_arg_57), gopurs_runtime.Value{})
		_ = _dollar___unused_17_52
		nativePredicate_arg_59 := "span all"
		nativePredicate_arg_60 := func(v_18 int64) bool {
			return true
		}
		nativePredicate_arg_61 := []int64{int64(1), int64(2), int64(3)}
		nativePredicate_arg_62 := []int64{int64(1), int64(2), int64(3)}
		nativePredicate_arg_63 := []int64{}
		_dollar___unused_18_58 := gopurs_runtime.Apply(Call_Main_checkSpan(nativePredicate_arg_59, nativePredicate_arg_60, nativePredicate_arg_61, nativePredicate_arg_62, nativePredicate_arg_63), gopurs_runtime.Value{})
		_ = _dollar___unused_18_58
		nativePredicate_arg_65 := "span prefix"
		nativePredicate_arg_66 := func(v_19 int64) bool {
			return (v_19) < (int64(3))
		}
		nativePredicate_arg_67 := []int64{int64(1), int64(2), int64(3)}
		nativePredicate_arg_68 := []int64{int64(1), int64(2)}
		nativePredicate_arg_69 := []int64{int64(3)}
		_dollar___unused_19_64 := gopurs_runtime.Apply(Call_Main_checkSpan(nativePredicate_arg_65, nativePredicate_arg_66, nativePredicate_arg_67, nativePredicate_arg_68, nativePredicate_arg_69), gopurs_runtime.Value{})
		_ = _dollar___unused_19_64
		saved_20_70 := gopurs_runtime.NewEffectRef(gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(10000))))
		refRd_st_72 := gopurs_runtime.AsEffectRef(saved_20_70)
		refRd_st_72.Mu.Lock()
		refRd_val_72 := refRd_st_72.Val
		refRd_st_72.Mu.Unlock()
		input_21_71 := refRd_val_72
		nativePredicate_arg_74 := func(v_22 int64) bool {
			return true
		}
		nativePredicate_arg_75 := input_21_71
		result_22_73 := Call_Data_Array_span__2676604243(nativePredicate_arg_74, gopurs_runtime.BorrowIntArray(nativePredicate_arg_75))
		_dollar___unused_23_76 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{int64(len(result_22_73.P_init)), int64(10000)}), gopurs_runtime.Value{})
		_ = _dollar___unused_23_76
		_dollar___unused_24_77 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{int64(len(result_22_73.P_rest)), int64(0)}), gopurs_runtime.Value{})
		_ = _dollar___unused_24_77
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_show(v_0 *Constructor_Data_Maybe_Just[int64]) string {
	if v_0 != nil {
		return gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((v_0).V0), ")")
	} else {
		return "Nothing"
	}
}

func Call_Main_lessThan(a1_0 int64, a2_1 int64) bool {
	return (a1_0) < (a2_1)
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
		_dollar___unused_9_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3119790530((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())}), "", GRec_Main_885756974{actual_8_3.P_init, expectedInit_3}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_6
		_dollar___unused_10_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3119790530((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())}), "", GRec_Main_885756974{actual_8_3.P_rest, expectedRest_4}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_7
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
		_dollar___unused_6_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", struct {
			P_actual   string
			P_expected string
		}{__t4, expected_1}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_3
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

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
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
