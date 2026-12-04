package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Main_3436753617 = struct {
	P_end   int64
	P_start int64
}

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

func Get_Main_go__range() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(start_0_box gopurs_runtime.Value, end_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.IntArray(Call_Main_go__range(start_0_box.IntVal, end_1_box.IntVal))
	})
}

func Get_Main_filterEvens() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(arr_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.IntArray(Call_Main_filterEvens(gopurs_runtime.UnboxIntArray(arr_0_box)))
	})
}

func Get_Main_sumArrayEvens() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(values_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_sumArrayEvens(gopurs_runtime.UnboxIntArray(values_0_box)))
	})
}

func Get_Main_sumEvens() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_sumEvens(n_0_box.IntVal))
	})
}

func Get_Main_sumRangeEvens() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(start_0_box gopurs_runtime.Value, end_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_sumRangeEvens(start_0_box.IntVal, end_1_box.IntVal))
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, actual_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(label_0_box.StrVal(), expected_1_box.IntVal, actual_2_box.IntVal)
	})
}

func Get_Main_checkArray() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, values_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkArray(label_0_box.StrVal(), expected_1_box.IntVal, gopurs_runtime.UnboxIntArray(values_2_box))
	})
}

func Get_Main_checkBenchmark() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, n_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkBenchmark(label_0_box.StrVal(), expected_1_box.IntVal, n_2_box.IntVal)
	})
}

func Get_Main_checkRange() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, start_2_box gopurs_runtime.Value, end_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkRange(label_0_box.StrVal(), expected_1_box.IntVal, start_2_box.IntVal, end_3_box.IntVal)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_checkArray("empty", int64(0), []int64{})
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Main_checkArray("singleton odd", int64(0), []int64{int64(7)}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Main_checkArray("singleton even", int64(8), []int64{int64(8)}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Call_Main_checkArray("singleton zero", int64(0), []int64{int64(0)}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply(Call_Main_checkArray("even only", int64(12), []int64{int64(2), int64(4), int64(6)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply(Call_Main_checkArray("odd only", int64(0), []int64{int64(1), int64(3), int64(5)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply(Call_Main_checkArray("mixed parity", int64(12), []int64{int64(1), int64(2), int64(3), int64(4), int64(5), int64(6)}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply(Call_Main_checkArray("negative values", int64(-6), []int64{int64(-5), int64(-4), int64(-3), int64(-2), int64(-1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply(Call_Main_checkArray("mixed signs", int64(-2), []int64{int64(-5), int64(-4), int64(-1), int64(0), int64(2), int64(7)}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply(Call_Main_checkArray("duplicates", int64(-4), []int64{int64(2), int64(-4), int64(2), int64(-4)}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply(Call_Main_checkArray("minimum int", int64(-2147483648), []int64{int64(-2147483648)}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := gopurs_runtime.Apply(Call_Main_checkArray("maximum int is odd", int64(0), []int64{int64(2147483647)}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		_dollar___unused_13_13 := gopurs_runtime.Apply(Call_Main_checkArray("maximum even int", int64(2147483646), []int64{int64(2147483646)}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		_dollar___unused_14_14 := gopurs_runtime.Apply(Call_Main_checkArray("bounds with cancellation", int64(0), []int64{int64(2147483646), int64(-2147483648), int64(2)}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_14
		_dollar___unused_15_15 := gopurs_runtime.Apply(Call_Main_checkRange("ascending range", int64(12), int64(1), int64(6)), gopurs_runtime.Value{})
		_ = _dollar___unused_15_15
		_dollar___unused_16_16 := gopurs_runtime.Apply(Call_Main_checkRange("descending range", int64(12), int64(6), int64(1)), gopurs_runtime.Value{})
		_ = _dollar___unused_16_16
		_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Main_checkRange("negative ascending range", int64(-6), int64(-5), int64(-1)), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		_dollar___unused_18_18 := gopurs_runtime.Apply(Call_Main_checkRange("negative descending range", int64(-6), int64(-1), int64(-5)), gopurs_runtime.Value{})
		_ = _dollar___unused_18_18
		_dollar___unused_19_19 := gopurs_runtime.Apply(Call_Main_checkRange("range crossing zero", int64(0), int64(-3), int64(3)), gopurs_runtime.Value{})
		_ = _dollar___unused_19_19
		_dollar___unused_20_20 := gopurs_runtime.Apply(Call_Main_checkRange("minimum boundary range", int64(-2147483648), int64(-2147483648), int64(-2147483647)), gopurs_runtime.Value{})
		_ = _dollar___unused_20_20
		_dollar___unused_21_21 := gopurs_runtime.Apply(Call_Main_checkRange("minimum boundary reversed", int64(-2147483648), int64(-2147483647), int64(-2147483648)), gopurs_runtime.Value{})
		_ = _dollar___unused_21_21
		_dollar___unused_22_22 := gopurs_runtime.Apply(Call_Main_checkRange("maximum boundary range", int64(2147483646), int64(2147483646), int64(2147483647)), gopurs_runtime.Value{})
		_ = _dollar___unused_22_22
		_dollar___unused_23_23 := gopurs_runtime.Apply(Call_Main_checkRange("maximum boundary reversed", int64(2147483646), int64(2147483647), int64(2147483646)), gopurs_runtime.Value{})
		_ = _dollar___unused_23_23
		_dollar___unused_24_24 := gopurs_runtime.Apply(Call_Main_checkBenchmark("benchmark n=0 descends", int64(0), int64(0)), gopurs_runtime.Value{})
		_ = _dollar___unused_24_24
		_dollar___unused_25_25 := gopurs_runtime.Apply(Call_Main_checkBenchmark("benchmark n=1 filters to empty", int64(0), int64(1)), gopurs_runtime.Value{})
		_ = _dollar___unused_25_25
		_dollar___unused_26_26 := gopurs_runtime.Apply(Call_Main_checkBenchmark("benchmark n=2", int64(2), int64(2)), gopurs_runtime.Value{})
		_ = _dollar___unused_26_26
		_dollar___unused_27_27 := gopurs_runtime.Apply(Call_Main_checkBenchmark("benchmark negative n", int64(-6), int64(-4)), gopurs_runtime.Value{})
		_ = _dollar___unused_27_27
		_dollar___unused_28_28 := gopurs_runtime.Apply(Call_Main_checkBenchmark("benchmark n=900", int64(202950), int64(900)), gopurs_runtime.Value{})
		_ = _dollar___unused_28_28
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_go__range(start_0 int64, end_1 int64) []int64 {
	return Call_Data_Array_go__range(start_0, end_1)
}

func Call_Main_filterEvens(arr_0 []int64) []int64 {
	arrayIntrinsic_arg_0 := func(x_1 int64) bool {
		return ((x_1) & (1)) == (0)
	}
	_ = arrayIntrinsic_arg_0
	arrayIntrinsic_arg_1 := arr_0
	_ = arrayIntrinsic_arg_1
	return func() []int64 {
		arr_val_filterImpl0 := arrayIntrinsic_arg_1
		_ = arr_val_filterImpl0
		arr_go_filterImpl0 := arr_val_filterImpl0
		_ = arr_go_filterImpl0
		res_go_filterImpl0 := make([]int64, 0)
		for _, v_filterImpl0 := range arr_go_filterImpl0 {
			if arrayIntrinsic_arg_0(v_filterImpl0) {
				if (len(res_go_filterImpl0)) == (0) {
					res_go_filterImpl0 = make([]int64, 0, min(256, len(arr_go_filterImpl0)))
				}
				res_go_filterImpl0 = append(res_go_filterImpl0, v_filterImpl0)
			}
		}
		return res_go_filterImpl0
	}()
}

func Call_Main_sumArrayEvens(values_0 []int64) int64 {
	scalarFold_arg_0 := Get_Data_Semiring_intAdd()
	_ = scalarFold_arg_0
	scalarFold_arg_1 := int64(0)
	_ = scalarFold_arg_1
	arrayIntrinsic_arg_2 := func(x_1 int64) bool {
		return ((x_1) & (1)) == (0)
	}
	_ = arrayIntrinsic_arg_2
	arrayIntrinsic_arg_3 := values_0
	_ = arrayIntrinsic_arg_3
	scalarFold_arg_4 := gopurs_runtime.IntArray(func() []int64 {
		arr_val_filterImpl1 := arrayIntrinsic_arg_3
		_ = arr_val_filterImpl1
		arr_go_filterImpl1 := arr_val_filterImpl1
		_ = arr_go_filterImpl1
		res_go_filterImpl1 := make([]int64, 0)
		for _, v_filterImpl1 := range arr_go_filterImpl1 {
			if arrayIntrinsic_arg_2(v_filterImpl1) {
				if (len(res_go_filterImpl1)) == (0) {
					res_go_filterImpl1 = make([]int64, 0, min(256, len(arr_go_filterImpl1)))
				}
				res_go_filterImpl1 = append(res_go_filterImpl1, v_filterImpl1)
			}
		}
		return res_go_filterImpl1
	}())
	_ = scalarFold_arg_4
	return func() int64 {
		scalarFold_input := scalarFold_arg_4
		scalarFold_result := scalarFold_arg_1
		if scalarFold_input.Type == gopurs_runtime.TypeInt32Array {
			scalarFold_ints32 := gopurs_runtime.Int32Slice(scalarFold_input)
			if (len(scalarFold_ints32)) > (0) {
				scalarFold_result = int64((int32(scalarFold_result)) + (gopurs_runtime.SumInt32(scalarFold_ints32)))
			}
		} else {
			scalarFold_result = gopurs_runtime.SumIntArraySlow(scalarFold_input, scalarFold_result)
		}
		return scalarFold_result
	}()
}

func Call_Main_sumEvens(n_0 int64) int64 {
	scalarFold_arg_0 := Get_Data_Semiring_intAdd()
	_ = scalarFold_arg_0
	scalarFold_arg_1 := int64(0)
	_ = scalarFold_arg_1
	arrayIntrinsic_arg_2 := func(x_1 int64) bool {
		return ((x_1) & (1)) == (0)
	}
	_ = arrayIntrinsic_arg_2
	arrayIntrinsic_arg_3 := Call_Data_Array_go__range(int64(1), n_0)
	_ = arrayIntrinsic_arg_3
	scalarFold_arg_4 := gopurs_runtime.IntArray(func() []int64 {
		arr_val_filterImpl1 := arrayIntrinsic_arg_3
		_ = arr_val_filterImpl1
		arr_go_filterImpl1 := arr_val_filterImpl1
		_ = arr_go_filterImpl1
		res_go_filterImpl1 := make([]int64, 0)
		for _, v_filterImpl1 := range arr_go_filterImpl1 {
			if arrayIntrinsic_arg_2(v_filterImpl1) {
				if (len(res_go_filterImpl1)) == (0) {
					res_go_filterImpl1 = make([]int64, 0, min(256, len(arr_go_filterImpl1)))
				}
				res_go_filterImpl1 = append(res_go_filterImpl1, v_filterImpl1)
			}
		}
		return res_go_filterImpl1
	}())
	_ = scalarFold_arg_4
	return func() int64 {
		scalarFold_input := scalarFold_arg_4
		scalarFold_result := scalarFold_arg_1
		if scalarFold_input.Type == gopurs_runtime.TypeInt32Array {
			scalarFold_ints32 := gopurs_runtime.Int32Slice(scalarFold_input)
			if (len(scalarFold_ints32)) > (0) {
				scalarFold_result = int64((int32(scalarFold_result)) + (gopurs_runtime.SumInt32(scalarFold_ints32)))
			}
		} else {
			scalarFold_result = gopurs_runtime.SumIntArraySlow(scalarFold_input, scalarFold_result)
		}
		return scalarFold_result
	}()
}

func Call_Main_sumRangeEvens(start_0 int64, end_1 int64) int64 {
	scalarFold_arg_0 := Get_Data_Semiring_intAdd()
	_ = scalarFold_arg_0
	scalarFold_arg_1 := int64(0)
	_ = scalarFold_arg_1
	arrayIntrinsic_arg_2 := func(x_2 int64) bool {
		return ((x_2) & (1)) == (0)
	}
	_ = arrayIntrinsic_arg_2
	arrayIntrinsic_arg_3 := Call_Data_Array_go__range(start_0, end_1)
	_ = arrayIntrinsic_arg_3
	scalarFold_arg_4 := gopurs_runtime.IntArray(func() []int64 {
		arr_val_filterImpl1 := arrayIntrinsic_arg_3
		_ = arr_val_filterImpl1
		arr_go_filterImpl1 := arr_val_filterImpl1
		_ = arr_go_filterImpl1
		res_go_filterImpl1 := make([]int64, 0)
		for _, v_filterImpl1 := range arr_go_filterImpl1 {
			if arrayIntrinsic_arg_2(v_filterImpl1) {
				if (len(res_go_filterImpl1)) == (0) {
					res_go_filterImpl1 = make([]int64, 0, min(256, len(arr_go_filterImpl1)))
				}
				res_go_filterImpl1 = append(res_go_filterImpl1, v_filterImpl1)
			}
		}
		return res_go_filterImpl1
	}())
	_ = scalarFold_arg_4
	return func() int64 {
		scalarFold_input := scalarFold_arg_4
		scalarFold_result := scalarFold_arg_1
		if scalarFold_input.Type == gopurs_runtime.TypeInt32Array {
			scalarFold_ints32 := gopurs_runtime.Int32Slice(scalarFold_input)
			if (len(scalarFold_ints32)) > (0) {
				scalarFold_result = int64((int32(scalarFold_result)) + (gopurs_runtime.SumInt32(scalarFold_ints32)))
			}
		} else {
			scalarFold_result = gopurs_runtime.SumIntArraySlow(scalarFold_input, scalarFold_result)
		}
		return scalarFold_result
	}()
}

func Call_Main_check(label_0 string, expected_1 int64, actual_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{actual_2, expected_1}))
		_dollar___unused_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		_ = _dollar___unused_4_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString3(label_0, ": ", Data_Show_ShowIntImpl(actual_2))), gopurs_runtime.Value{})
	})
}

func Call_Main_checkArray(label_0 string, expected_1 int64, values_2 []int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.IntArray(values_2))
		inputRef_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(inputRef_4_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		input_5_2 := refRd_val_3
		nativeArray_arg_4 := input_5_2
		return gopurs_runtime.Apply(Call_Main_check(label_0, expected_1, Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_4))), gopurs_runtime.Value{})
	})
}

func Call_Main_checkBenchmark(label_0 string, expected_1 int64, n_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(n_2))
		inputRef_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(inputRef_4_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		input_5_2 := refRd_val_3
		return gopurs_runtime.Apply(Call_Main_check(label_0, expected_1, Call_Main_sumEvens(input_5_2.IntVal)), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkRange(label_0 string, expected_1 int64, start_2 int64, end_3 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__callback_fn_1 := Get_Effect_Ref_go__new()
		__callback_arg_2 := GRec_Main_3436753617{end_3, start_2}
		__local_var_4_0 := func(__native_callback func(GRec_Main_3436753617) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_2)
			}
			return gopurs_runtime.Apply(__callback_fn_1, BoxRec_Main_3436753617(__callback_arg_2))
		}(gopurs_runtime.FunctionData[func(GRec_Main_3436753617) gopurs_runtime.Value](__callback_fn_1))
		inputRef_5_3 := gopurs_runtime.Apply(__local_var_4_0, gopurs_runtime.Value{})
		refRd_st_5 := gopurs_runtime.AsEffectRef(inputRef_5_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		input_6_4 := refRd_val_5
		return gopurs_runtime.Apply(Call_Main_check(label_0, expected_1, Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_4, "start").IntVal, gopurs_runtime.RecordGet(input_6_4, "end").IntVal)), gopurs_runtime.Value{})
	})
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func BoxRec_Main_3436753617(orig GRec_Main_3436753617) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("end", "start", gopurs_runtime.Int(orig.P_end), gopurs_runtime.Int(orig.P_start))
}

func BoxRec_Main_3451133678(orig GRec_Main_3451133678) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(orig.P_actual), gopurs_runtime.Int(orig.P_expected))
}
