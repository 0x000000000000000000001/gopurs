package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main__dollar_dict_1
}

//go:noinline
func Get_Main_checkConsumer() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(consume_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkConsumer(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(consume_0_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Main_ReturnInt64(int64(0))), gopurs_runtime.Int(int64(0))))
		_unused4_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused4_1_1
		_unused9_2_2 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Main_ReturnInt64(int64(-7))), gopurs_runtime.Int(int64(-7))), gopurs_runtime.Value{})
		_ = _unused9_2_2
		_unused14_3_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Main_ReturnInt64(int64(42))), gopurs_runtime.Int(int64(42))), gopurs_runtime.Value{})
		_ = _unused14_3_3
		_unused19_4_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Main_ReturnInt64(int64(-2147483648))), gopurs_runtime.Int(int64(-2147483648))), gopurs_runtime.Value{})
		_ = _unused19_4_4
		_unused24_5_5 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Main_ReturnInt64(int64(2147483647))), gopurs_runtime.Int(int64(2147483647))), gopurs_runtime.Value{})
		_ = _unused24_5_5
		_unused29_6_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(0))), gopurs_runtime.Int(int64(0))), gopurs_runtime.Value{})
		_ = _unused29_6_6
		_unused34_7_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(-7))), gopurs_runtime.Int(int64(-7))), gopurs_runtime.Value{})
		_ = _unused34_7_7
		_unused39_8_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(42))), gopurs_runtime.Int(int64(42))), gopurs_runtime.Value{})
		_ = _unused39_8_8
		_unused44_9_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(-2147483648))), gopurs_runtime.Int(int64(-2147483648))), gopurs_runtime.Value{})
		_ = _unused44_9_9
		_unused49_10_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(2147483647))), gopurs_runtime.Int(int64(2147483647))), gopurs_runtime.Value{})
		_ = _unused49_10_10
		nativeArray_arg_12 := []int64{}
		_unused56_11_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_1())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.IntArray(Main_ReturnInt64Array(nativeArray_arg_12)), gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _unused56_11_11
		nativeArray_arg_14 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
		_unused63_12_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_1())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.IntArray(Main_ReturnInt64Array(nativeArray_arg_14)), gopurs_runtime.IntArray([]int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)})), gopurs_runtime.Value{})
		_ = _unused63_12_13
		_unused70_13_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_1())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Get_Main_returnIntArray(), gopurs_runtime.IntArray([]int64{})), gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _unused70_13_15
		_unused77_14_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_1())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Get_Main_returnIntArray(), gopurs_runtime.IntArray([]int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)})), gopurs_runtime.IntArray([]int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)})), gopurs_runtime.Value{})
		_ = _unused77_14_16
		_unused82_15_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", Main_DynamicInt64_nativeWorker(int64(0)), gopurs_runtime.Int(int64(0))), gopurs_runtime.Value{})
		_ = _unused82_15_17
		_unused87_16_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", Main_DynamicInt64_nativeWorker(int64(-2147483648)), gopurs_runtime.Int(int64(-2147483648))), gopurs_runtime.Value{})
		_ = _unused87_16_18
		_unused92_17_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", Main_DynamicInt64_nativeWorker(int64(2147483647)), gopurs_runtime.Int(int64(2147483647))), gopurs_runtime.Value{})
		_ = _unused92_17_19
		_unused97_18_20 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(-7))), gopurs_runtime.Int(int64(-7))), gopurs_runtime.Value{})
		_ = _unused97_18_20
		_unused102_19_21 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(-2147483648))), gopurs_runtime.Int(int64(-2147483648))), gopurs_runtime.Value{})
		_ = _unused102_19_21
		_unused107_20_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(2147483647))), gopurs_runtime.Int(int64(2147483647))), gopurs_runtime.Value{})
		_ = _unused107_20_22
		_unused112_21_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", Main_DynamicString_nativeWorker("fallback"), gopurs_runtime.StrWithCodeUnits("fallback", 8)), gopurs_runtime.Value{})
		_ = _unused112_21_23
		_unused117_22_24 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", Main_DynamicBoolean_nativeWorker(false), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused117_22_24
		_unused122_23_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", Main_DynamicBoolean_nativeWorker(true), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _unused122_23_25
		__native_fn_27 := func(value_24 int64) int64 {
			return gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_24, value_24), int64(1))
		}
		consumerRef_24_26 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_24 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_27(value_24.IntVal))
		}), __native_fn_27))
		refRd_st_29 := gopurs_runtime.AsEffectRef(consumerRef_24_26)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		consumer_25_28 := refRd_val_29
		_unused137_26_30 := Exec_Main_checkConsumer(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(consumer_25_28))
		_ = _unused137_26_30
		__ffi_effect_arg_32 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_32)
	})
}

func Exec_Main_checkConsumer(consume_0 func(int64) int64) gopurs_runtime.Value {
	__local_var_1_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(consume_0(Main_ReturnInt64(int64(-7)))), gopurs_runtime.Int(int64(50))))
	_unused4_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
	_ = _unused4_2_1
	_unused9_3_2 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(consume_0(gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(5))).IntVal)), gopurs_runtime.Int(int64(26))), gopurs_runtime.Value{})
	_ = _unused9_3_2
	_unused14_4_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(consume_0(Main_DynamicInt64_nativeWorker(int64(-3)).IntVal)), gopurs_runtime.Int(int64(10))), gopurs_runtime.Value{})
	_ = _unused14_4_3
	return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(consume_0(gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Int(int64(1))), gopurs_runtime.Value{})
}

func Call_Main_checkConsumer(consume_0 func(int64) int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkConsumer(consume_0)
	})
}

func Get_Main_dynamicBoolean() gopurs_runtime.Value {
	return _Gopurs_Main_DynamicBoolean
}

func Get_Main_dynamicInt() gopurs_runtime.Value {
	return _Gopurs_Main_DynamicInt
}

func Get_Main_dynamicInt64() gopurs_runtime.Value {
	return _Gopurs_Main_DynamicInt64
}

func Get_Main_dynamicString() gopurs_runtime.Value {
	return _Gopurs_Main_DynamicString
}

func Get_Main_returnInt() gopurs_runtime.Value {
	return _Gopurs_Main_ReturnInt
}

func Get_Main_returnInt64() gopurs_runtime.Value {
	return _Gopurs_Main_ReturnInt64
}

func Get_Main_returnInt64Array() gopurs_runtime.Value {
	return _Gopurs_Main_ReturnInt64Array
}

func Get_Main_returnIntArray() gopurs_runtime.Value {
	return _Gopurs_Main_ReturnIntArray
}
