package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
}

type GRec_Main_885756974 = struct {
	P_actual   []int64
	P_expected []int64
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
		__local_var_0_0 := Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Main_ReturnInt64(int64(0)), int64(0)})
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Main_ReturnInt64(int64(-7)), int64(-7)}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Main_ReturnInt64(int64(42)), int64(42)}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Main_ReturnInt64(int64(-2147483648)), int64(-2147483648)}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Main_ReturnInt64(int64(2147483647)), int64(2147483647)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(0))).IntVal, int64(0)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(-7))).IntVal, int64(-7)}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(42))).IntVal, int64(42)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(-2147483648))).IntVal, int64(-2147483648)}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(2147483647))).IntVal, int64(2147483647)}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		nativeArray_arg_12 := []int64{}
		_dollar___unused_11_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{Main_ReturnInt64Array(nativeArray_arg_12), []int64{}}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		nativeArray_arg_14 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
		_dollar___unused_12_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{Main_ReturnInt64Array(nativeArray_arg_14), []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_13
		_dollar___unused_13_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply(Get_Main_returnIntArray(), gopurs_runtime.IntArray([]int64{}))), []int64{}}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_15
		_dollar___unused_14_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply(Get_Main_returnIntArray(), gopurs_runtime.IntArray([]int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}))), []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_16
		_dollar___unused_15_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Main_DynamicInt64_nativeWorker(int64(0)).IntVal, int64(0)}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_17
		_dollar___unused_16_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Main_DynamicInt64_nativeWorker(int64(-2147483648)).IntVal, int64(-2147483648)}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_18
		_dollar___unused_17_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Main_DynamicInt64_nativeWorker(int64(2147483647)).IntVal, int64(2147483647)}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_19
		_dollar___unused_18_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(-7))).IntVal, int64(-7)}), gopurs_runtime.Value{})
		_ = _dollar___unused_18_20
		_dollar___unused_19_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(-2147483648))).IntVal, int64(-2147483648)}), gopurs_runtime.Value{})
		_ = _dollar___unused_19_21
		_dollar___unused_20_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(2147483647))).IntVal, int64(2147483647)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_22
		_dollar___unused_21_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", struct {
			P_actual   string
			P_expected string
		}{Main_DynamicString_nativeWorker("fallback").StrVal(), "fallback"}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_23
		_dollar___unused_22_24 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(Main_DynamicBoolean_nativeWorker(false).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_24
		_dollar___unused_23_25 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(Main_DynamicBoolean_nativeWorker(true).IntVal) != (0), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_23_25
		consumerRef_24_26 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_24 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_24.IntVal, value_24.IntVal), int64(1)))
		}), func(value_24 int64) int64 {
			return gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_24, value_24), int64(1))
		}))
		refRd_st_28 := gopurs_runtime.AsEffectRef(consumerRef_24_26)
		refRd_st_28.Mu.Lock()
		refRd_val_28 := refRd_st_28.Val
		refRd_st_28.Mu.Unlock()
		consumer_25_27 := refRd_val_28
		_dollar___unused_26_29 := gopurs_runtime.Apply(Call_Main_checkConsumer(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(consumer_25_27)), gopurs_runtime.Value{})
		_ = _dollar___unused_26_29
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_checkConsumer(consume_0 func(int64) int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{consume_0(Main_ReturnInt64(int64(-7))), int64(50)})
		_dollar___unused_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
		_ = _dollar___unused_2_1
		_dollar___unused_3_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{consume_0(gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(5))).IntVal), int64(26)}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_2
		_dollar___unused_4_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{consume_0(Main_DynamicInt64_nativeWorker(int64(-3)).IntVal), int64(10)}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_3
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{consume_0(gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(0))).IntVal), int64(1)}), gopurs_runtime.Value{})
	})
}

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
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
