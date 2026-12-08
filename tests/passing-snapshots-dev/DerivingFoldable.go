package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_M0 gopurs_runtime.Value
var once_Main_M0 sync.Once

func Get_Main_M0() gopurs_runtime.Value {
	once_Main_M0.Do(func() {
		cache_Main_M0 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_M0
}

//go:noinline
func Get_Main_M1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0, gopurs_runtime.ArrayValues(value1)}))}
		})
	})
}

//go:noinline
func Get_Main_M2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1}))}
		})
	})
}

func Get_Main_M3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_M4() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_M5() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

//go:noinline
func Get_Main_M6() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(value3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Func(func(value4 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Func(func(value5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Func(func(value6 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Func(func(value7 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1, gopurs_runtime.UnboxIntArray(value2), gopurs_runtime.ArrayValues(value3), value4, value5, value6, value7}))}
								})
							})
						})
					})
				})
			})
		})
	})
}

func Get_Main_M7() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

var cache_Main_recordValue gopurs_runtime.Value
var once_Main_recordValue sync.Once

func Get_Main_recordValue() gopurs_runtime.Value {
	once_Main_recordValue.Do(func() {
		cache_Main_recordValue = gopurs_runtime.RecordDictInterned([]string{"a", "arrayIgnore", "fIgnore", "fa", "ignore", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.StrWithCodeUnits("a", 1), gopurs_runtime.IntArray([]int64{int64(2), int64(3)}), gopurs_runtime.IntArray([]int64{int64(4)}), gopurs_runtime.StringArray([]string{"b"}), gopurs_runtime.Int(int64(1)), gopurs_runtime.StringArray([]string{"c"})})
	})
	return cache_Main_recordValue
}

var cache_Main_m7 gopurs_runtime.Value
var once_Main_m7 sync.Once

func Get_Main_m7() gopurs_runtime.Value {
	once_Main_m7.Do(func() {
		cache_Main_m7 = gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
			arr := [][]gopurs_runtime.Value{gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.RecordDict1("nested", Get_Main_recordValue())))}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.Array(v)
			}
			return gopurs_runtime.Array(boxed)
		}()}))}
	})
	return cache_Main_m7
}

var cache_Main_m6 gopurs_runtime.Value
var once_Main_m6 sync.Once

func Get_Main_m6() gopurs_runtime.Value {
	once_Main_m6.Do(func() {
		cache_Main_m6 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(1), gopurs_runtime.StrWithCodeUnits("a", 1), []int64{}, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"b"})), gopurs_runtime.StringArray([]string{"c"}), gopurs_runtime.IntArray([]int64{}), Get_Main_recordValue(), gopurs_runtime.RecordDict1("nested", Get_Main_recordValue())}))}
	})
	return cache_Main_m6
}

var cache_Main_m5 gopurs_runtime.Value
var once_Main_m5 sync.Once

func Get_Main_m5() gopurs_runtime.Value {
	once_Main_m5.Do(func() {
		cache_Main_m5 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("nested", Get_Main_recordValue())}))}
	})
	return cache_Main_m5
}

var cache_Main_m4 gopurs_runtime.Value
var once_Main_m4 sync.Once

func Get_Main_m4() gopurs_runtime.Value {
	once_Main_m4.Do(func() {
		cache_Main_m4 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Main_recordValue()}))}
	})
	return cache_Main_m4
}

var cache_Main_m3 gopurs_runtime.Value
var once_Main_m3 sync.Once

func Get_Main_m3() gopurs_runtime.Value {
	once_Main_m3.Do(func() {
		cache_Main_m3 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray([]string{"a", "b", "c"})}))}
	})
	return cache_Main_m3
}

var cache_Main_m2 gopurs_runtime.Value
var once_Main_m2 sync.Once

func Get_Main_m2() gopurs_runtime.Value {
	once_Main_m2.Do(func() {
		cache_Main_m2 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_0
		})}))}
	})
	return cache_Main_m2
}

var cache_Main_m1 gopurs_runtime.Value
var once_Main_m1 sync.Once

func Get_Main_m1() gopurs_runtime.Value {
	once_Main_m1.Do(func() {
		cache_Main_m1 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("a", 1), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"b", "c"}))}))}
	})
	return cache_Main_m1
}

var cache_Main_m0 gopurs_runtime.Value
var once_Main_m0 sync.Once

func Get_Main_m0() gopurs_runtime.Value {
	once_Main_m0.Do(func() {
		cache_Main_m0 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_m0
}

func Get_Main_foldrStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foldrStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box))
	})
}

func Get_Main_foldlStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foldlStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box))
	})
}

func Get_Main_foldableM() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_foldableM)
}

func Get_Main_foldMapStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foldMapStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldl - M0", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(acc_0 gopurs_runtime.Value, next_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_0.StrVal(), "<", next_1.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}), gopurs_runtime.StrWithCodeUnits("Start", 5)))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldl - M1", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(acc_2 gopurs_runtime.Value, next_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_2.StrVal(), "<", next_3.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m1()), gopurs_runtime.StrWithCodeUnits("Start<a<b<c", 11)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldl - M2", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(acc_3 gopurs_runtime.Value, next_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_3.StrVal(), "<", next_4.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m2()), gopurs_runtime.StrWithCodeUnits("Start", 5)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldl - M3", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(acc_4 gopurs_runtime.Value, next_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_4.StrVal(), "<", next_5.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m3()), gopurs_runtime.StrWithCodeUnits("Start<a<b<c", 11)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldl - M4", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(acc_5 gopurs_runtime.Value, next_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_5.StrVal(), "<", next_6.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Main_recordValue()}))}), gopurs_runtime.StrWithCodeUnits("Start<a<b<c", 11)), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldl - M5", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(acc_6 gopurs_runtime.Value, next_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_6.StrVal(), "<", next_7.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m5()), gopurs_runtime.StrWithCodeUnits("Start<a<b<c", 11)), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldl - M6", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(acc_7 gopurs_runtime.Value, next_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_7.StrVal(), "<", next_8.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m6()), gopurs_runtime.StrWithCodeUnits("Start<a<b<c<a<b<c<a<b<c", 23)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldl - M7", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(acc_8 gopurs_runtime.Value, next_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_8.StrVal(), "<", next_9.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m7()), gopurs_runtime.StrWithCodeUnits("Start<a<b<c", 11)), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldr - M0", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(next_9 gopurs_runtime.Value, acc_10 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_9.StrVal(), ">", acc_10.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}), gopurs_runtime.StrWithCodeUnits("Start", 5)), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldr - M1", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(next_10 gopurs_runtime.Value, acc_11 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_10.StrVal(), ">", acc_11.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m1()), gopurs_runtime.StrWithCodeUnits("a>b>c>Start", 11)), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldr - M2", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(next_11 gopurs_runtime.Value, acc_12 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_11.StrVal(), ">", acc_12.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m2()), gopurs_runtime.StrWithCodeUnits("Start", 5)), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldr - M3", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(next_12 gopurs_runtime.Value, acc_13 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_12.StrVal(), ">", acc_13.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m3()), gopurs_runtime.StrWithCodeUnits("a>b>c>Start", 11)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		_dollar___unused_13_13 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldr - M4", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(next_13 gopurs_runtime.Value, acc_14 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_13.StrVal(), ">", acc_14.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Main_recordValue()}))}), gopurs_runtime.StrWithCodeUnits("a>b>c>Start", 11)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		_dollar___unused_14_14 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldr - M5", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(next_14 gopurs_runtime.Value, acc_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_14.StrVal(), ">", acc_15.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m5()), gopurs_runtime.StrWithCodeUnits("a>b>c>Start", 11)), gopurs_runtime.Value{})
		_ = _dollar___unused_14_14
		_dollar___unused_15_15 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldr - M6", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(next_15 gopurs_runtime.Value, acc_16 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_15.StrVal(), ">", acc_16.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m6()), gopurs_runtime.StrWithCodeUnits("a>b>c>a>b>c>a>b>c>Start", 23)), gopurs_runtime.Value{})
		_ = _dollar___unused_15_15
		_dollar___unused_16_16 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldr - M7", 10), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Func2(func(next_16 gopurs_runtime.Value, acc_17 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_16.StrVal(), ">", acc_17.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m7()), gopurs_runtime.StrWithCodeUnits("a>b>c>Start", 11)), gopurs_runtime.Value{})
		_ = _dollar___unused_16_16
		_dollar___unused_17_17 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldMap - M0", 12), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))}, gopurs_runtime.Func(func(x_17 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_17
		}), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}), gopurs_runtime.StrWithCodeUnits("", 0)), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		_dollar___unused_18_18 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldMap - M1", 12), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))}, gopurs_runtime.Func(func(x_18 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_18
		}), Get_Main_m1()), gopurs_runtime.StrWithCodeUnits("abc", 3)), gopurs_runtime.Value{})
		_ = _dollar___unused_18_18
		_dollar___unused_19_19 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldMap - M2", 12), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))}, gopurs_runtime.Func(func(x_19 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_19
		}), Get_Main_m2()), gopurs_runtime.StrWithCodeUnits("", 0)), gopurs_runtime.Value{})
		_ = _dollar___unused_19_19
		_dollar___unused_20_20 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldMap - M3", 12), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))}, gopurs_runtime.Func(func(x_20 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_20
		}), Get_Main_m3()), gopurs_runtime.StrWithCodeUnits("abc", 3)), gopurs_runtime.Value{})
		_ = _dollar___unused_20_20
		_dollar___unused_21_21 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldMap - M4", 12), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))}, gopurs_runtime.Func(func(x_21 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_21
		}), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Main_recordValue()}))}), gopurs_runtime.StrWithCodeUnits("abc", 3)), gopurs_runtime.Value{})
		_ = _dollar___unused_21_21
		_dollar___unused_22_22 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldMap - M5", 12), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))}, gopurs_runtime.Func(func(x_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_22
		}), Get_Main_m5()), gopurs_runtime.StrWithCodeUnits("abc", 3)), gopurs_runtime.Value{})
		_ = _dollar___unused_22_22
		_dollar___unused_23_23 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldMap - M6", 12), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))}, gopurs_runtime.Func(func(x_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_23
		}), Get_Main_m6()), gopurs_runtime.StrWithCodeUnits("abcabcabc", 9)), gopurs_runtime.Value{})
		_ = _dollar___unused_23_23
		_dollar___unused_24_24 := gopurs_runtime.Apply3(Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("foldMap - M7", 12), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))}, gopurs_runtime.Func(func(x_24 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_24
		}), Get_Main_m7()), gopurs_runtime.StrWithCodeUnits("abc", 3)), gopurs_runtime.Value{})
		_ = _dollar___unused_24_24
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_M0[T_f any, T_a any] struct {
	Rc uint32
}

type Constructor_Main_M1[T_f any, T_a any] struct {
	Rc uint32
	V0 T_a
	V1 []gopurs_runtime.Value
}

type Constructor_Main_M2[T_f any, T_a any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
}

type Constructor_Main_M3[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_M4[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_M5[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_M6[T_f any, T_a any] struct {
	Rc uint32
	V0 int64
	V1 T_a
	V2 []int64
	V3 []gopurs_runtime.Value
	V4 gopurs_runtime.Value
	V5 gopurs_runtime.Value
	V6 gopurs_runtime.Value
	V7 gopurs_runtime.Value
}

type Constructor_Main_M7[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

func Call_Main_foldrStr(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Call_Data_Foldable_foldr(dictFoldable_0), gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5))
}

func Call_Main_foldlStr(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Call_Data_Foldable_foldl(dictFoldable_0), gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5))
}

func Call_Main_foldableM(dictFoldable_0 gopurs_runtime.Value) gopurs_runtime.Value {
	foldl1_1_0 := Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0))
	foldl2_2_1 := Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0))
	_ = foldl2_2_1
	foldl3_3_2 := Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0))
	_ = foldl3_3_2
	foldr1_4_3 := Call_Data_Foldable_foldr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0))
	foldr2_5_4 := Call_Data_Foldable_foldr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0))
	_ = foldr2_5_4
	foldr3_6_5 := Call_Data_Foldable_foldr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0))
	_ = foldr3_6_5
	foldMap1_7_6 := Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0))
	foldMap2_8_7 := Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0))
	foldMap3_9_8 := Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0))
	return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictMonoid_10 gopurs_runtime.Value) gopurs_runtime.Value {
		mempty_11_9 := Call_Data_Monoid_mempty(dictMonoid_10)
		_ = mempty_11_9
		append1_12_10 := Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_10, "Semigroup0"), gopurs_runtime.Value{})))
		_ = append1_12_10
		foldMap4_13_11 := Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_10))
		foldMap5_14_12 := gopurs_runtime.Apply(foldMap1_7_6, dictMonoid_10)
		foldMap6_15_13 := gopurs_runtime.Apply(foldMap2_8_7, dictMonoid_10)
		_ = foldMap6_15_13
		foldMap7_16_14 := gopurs_runtime.Apply(foldMap3_9_8, dictMonoid_10)
		_ = foldMap7_16_14
		return gopurs_runtime.Func(func(f_17 gopurs_runtime.Value) gopurs_runtime.Value {
			foldMap8_18_15 := gopurs_runtime.Apply(foldMap4_13_11, f_17)
			_ = foldMap8_18_15
			foldMap9_19_16 := gopurs_runtime.Apply(foldMap5_14_12, f_17)
			_ = foldMap9_19_16
			return gopurs_runtime.Func(func(m_20 gopurs_runtime.Value) gopurs_runtime.Value {
				if m_20.Type == 9 {
					switch m_20.IntVal {
					case 3852365315:
						return mempty_11_9
					case 769986722:
						return gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(f_17, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V0), gopurs_runtime.Apply(foldMap8_18_15, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V1)))
					case 2727978561:
						return mempty_11_9
					case 1830062304:
						return gopurs_runtime.Apply(foldMap9_19_16, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V0)
					case 3190619783:
						return gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(f_17, gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V0, "a")), gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(foldMap9_19_16, gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V0, "fa")), gopurs_runtime.Apply(foldMap8_18_15, gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V0, "zArrayA"))))
					case 108241190:
						return gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(f_17, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V0, "nested"), "a")), gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(foldMap9_19_16, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V0, "nested"), "fa")), gopurs_runtime.Apply(foldMap8_18_15, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V0, "nested"), "zArrayA"))))
					case 2066233029:
						return gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(f_17, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V1), gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(foldMap8_18_15, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V3)), gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(foldMap9_19_16, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V4), gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(f_17, gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V6, "a")), gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(foldMap9_19_16, gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V6, "fa")), gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(foldMap8_18_15, gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V6, "zArrayA")), gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(f_17, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V7, "nested"), "a")), gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(foldMap9_19_16, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V7, "nested"), "fa")), gopurs_runtime.Apply(foldMap8_18_15, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V7, "nested"), "zArrayA"))))))))))
					case 1168316772:
						return gopurs_runtime.Apply2(foldMap6_15_13, gopurs_runtime.Apply(foldMap7_16_14, gopurs_runtime.Func(func(v1_21 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(f_17, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_21, "nested"), "a")), gopurs_runtime.Apply2(append1_12_10, gopurs_runtime.Apply(foldMap9_19_16, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_21, "nested"), "fa")), gopurs_runtime.Apply(foldMap8_18_15, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_21, "nested"), "zArrayA"))))
						})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_20.UnsafePtr).V0)
					}
				}
				{
					return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			})
		})
	}), gopurs_runtime.Func(func(f_10 gopurs_runtime.Value) gopurs_runtime.Value {
		foldl4_11_18 := gopurs_runtime.Apply(Get_Data_Foldable_foldlArray(), f_10)
		_ = foldl4_11_18
		foldl5_12_19 := gopurs_runtime.Apply(foldl1_1_0, f_10)
		return gopurs_runtime.Func(func(z_13 gopurs_runtime.Value) gopurs_runtime.Value {
			f1_14_20 := gopurs_runtime.Apply(f_10, z_13)
			_ = f1_14_20
			foldl6_15_21 := gopurs_runtime.Apply(foldl5_12_19, z_13)
			_ = foldl6_15_21
			return gopurs_runtime.Func(func(m_16 gopurs_runtime.Value) gopurs_runtime.Value {
				if m_16.Type == 9 {
					switch m_16.IntVal {
					case 3852365315:
						return z_13
					case 769986722:
						return gopurs_runtime.Apply2(foldl4_11_18, gopurs_runtime.Apply(f1_14_20, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V1))
					case 2727978561:
						return z_13
					case 1830062304:
						return gopurs_runtime.Apply(foldl6_15_21, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0)
					case 3190619783:
						return gopurs_runtime.Apply2(foldl4_11_18, gopurs_runtime.Apply2(foldl5_12_19, gopurs_runtime.Apply(f1_14_20, gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0, "a")), gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0, "fa")), gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0, "zArrayA"))
					case 108241190:
						return gopurs_runtime.Apply2(foldl4_11_18, gopurs_runtime.Apply2(foldl5_12_19, gopurs_runtime.Apply(f1_14_20, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0, "nested"), "a")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0, "nested"), "fa")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0, "nested"), "zArrayA"))
					case 2066233029:
						return gopurs_runtime.Apply2(foldl4_11_18, gopurs_runtime.Apply2(foldl5_12_19, gopurs_runtime.Apply2(f_10, gopurs_runtime.Apply2(foldl4_11_18, gopurs_runtime.Apply2(foldl5_12_19, gopurs_runtime.Apply2(f_10, gopurs_runtime.Apply2(foldl5_12_19, gopurs_runtime.Apply2(foldl4_11_18, gopurs_runtime.Apply(f1_14_20, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V3)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V4), gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V6, "a")), gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V6, "fa")), gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V6, "zArrayA")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V7, "nested"), "a")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V7, "nested"), "fa")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V7, "nested"), "zArrayA"))
					case 1168316772:
						return gopurs_runtime.Apply3(foldl2_2_1, gopurs_runtime.Apply(foldl3_3_2, gopurs_runtime.Func(func(v1_17 gopurs_runtime.Value) gopurs_runtime.Value {
							f2_18_22 := gopurs_runtime.Apply(f_10, v1_17)
							return gopurs_runtime.Func(func(v2_19 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply2(foldl4_11_18, gopurs_runtime.Apply2(foldl5_12_19, gopurs_runtime.Apply(f2_18_22, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v2_19, "nested"), "a")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v2_19, "nested"), "fa")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v2_19, "nested"), "zArrayA"))
							})
						})), z_13, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0)
					}
				}
				{
					return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			})
		})
	}), gopurs_runtime.Func(func(f_10 gopurs_runtime.Value) gopurs_runtime.Value {
		foldr4_11_24 := gopurs_runtime.Apply(Get_Data_Foldable_foldrArray(), f_10)
		foldr5_12_25 := gopurs_runtime.Apply(foldr1_4_3, f_10)
		return gopurs_runtime.Func(func(z_13 gopurs_runtime.Value) gopurs_runtime.Value {
			foldr6_14_26 := gopurs_runtime.Apply(foldr4_11_24, z_13)
			_ = foldr6_14_26
			foldr7_15_27 := gopurs_runtime.Apply(foldr5_12_25, z_13)
			_ = foldr7_15_27
			return gopurs_runtime.Func(func(m_16 gopurs_runtime.Value) gopurs_runtime.Value {
				if m_16.Type == 9 {
					switch m_16.IntVal {
					case 3852365315:
						return z_13
					case 769986722:
						return gopurs_runtime.Apply2(f_10, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0, gopurs_runtime.Apply(foldr6_14_26, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V1)))
					case 2727978561:
						return z_13
					case 1830062304:
						return gopurs_runtime.Apply(foldr7_15_27, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0)
					case 3190619783:
						return gopurs_runtime.Apply2(f_10, gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0, "a"), gopurs_runtime.Apply2(foldr5_12_25, gopurs_runtime.Apply(foldr6_14_26, gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0, "zArrayA")), gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0, "fa")))
					case 108241190:
						return gopurs_runtime.Apply2(f_10, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0, "nested"), "a"), gopurs_runtime.Apply2(foldr5_12_25, gopurs_runtime.Apply(foldr6_14_26, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0, "nested"), "zArrayA")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0, "nested"), "fa")))
					case 2066233029:
						return gopurs_runtime.Apply2(f_10, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V1, gopurs_runtime.Apply2(foldr4_11_24, gopurs_runtime.Apply2(foldr5_12_25, gopurs_runtime.Apply2(f_10, gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V6, "a"), gopurs_runtime.Apply2(foldr5_12_25, gopurs_runtime.Apply2(foldr4_11_24, gopurs_runtime.Apply2(f_10, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V7, "nested"), "a"), gopurs_runtime.Apply2(foldr5_12_25, gopurs_runtime.Apply(foldr6_14_26, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V7, "nested"), "zArrayA")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V7, "nested"), "fa"))), gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V6, "zArrayA")), gopurs_runtime.RecordGet((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V6, "fa"))), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V4), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V3)))
					case 1168316772:
						__local_var_17_28 := gopurs_runtime.Apply(foldr3_6_5, gopurs_runtime.Func(func(v1_17 gopurs_runtime.Value) gopurs_runtime.Value {
							f1_18_29 := gopurs_runtime.Apply(f_10, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_17, "nested"), "a"))
							return gopurs_runtime.Func(func(v2_19 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply(f1_18_29, gopurs_runtime.Apply2(foldr5_12_25, gopurs_runtime.Apply2(foldr4_11_24, v2_19, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_17, "nested"), "zArrayA")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_17, "nested"), "fa")))
							})
						}))
						return gopurs_runtime.Apply3(foldr2_5_4, gopurs_runtime.Func2(func(b_18 gopurs_runtime.Value, a_19 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(__local_var_17_28, a_19, b_18)
						}), z_13, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_16.UnsafePtr).V0)
					}
				}
				{
					return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			})
		})
	})}))}
}

func Call_Main_foldMapStr(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Call_Data_Foldable_foldMap(dictFoldable_0), gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}))
}
