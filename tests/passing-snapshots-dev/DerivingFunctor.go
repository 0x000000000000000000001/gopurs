package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

//go:noinline
func Get_Main_M0() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0, gopurs_runtime.ArrayValues(value1)}))}
		})
	})
}

func Get_Main_M1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal}))}
	})
}

func Get_Main_M2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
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

//go:noinline
func Get_Main_M5() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(value3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Func(func(value4 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Func(func(value5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Func(func(value6 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Func(func(value7 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1, gopurs_runtime.UnboxIntArray(value2), gopurs_runtime.ArrayValues(value3), value4, value5, value6, value7}))}
								})
							})
						})
					})
				})
			})
		})
	})
}

func Get_Main_M6() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
			arr := gopurs_runtime.ArrayValues(value0)
			unboxed := make([][][]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				unboxed[i] = func() [][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(v)
					unboxed := make([][]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						unboxed[i] = gopurs_runtime.ArrayValues(v)
					}
					return unboxed
				}()
			}
			return unboxed
		}()}))}
	})
}

func Get_Main_Fun1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_Fun2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_Fun3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_T() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

var cache_Main__dollar_dict_12 gopurs_runtime.Value
var once_Main__dollar_dict_12 sync.Once

func Get_Main__dollar_dict_12() gopurs_runtime.Value {
	once_Main__dollar_dict_12.Do(func() {
		cache_Main__dollar_dict_12 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("ignore", 6)
		})}))}
	})
	return cache_Main__dollar_dict_12
}

var cache_Main__dollar_dict_14 gopurs_runtime.Value
var once_Main__dollar_dict_14 sync.Once

func Get_Main__dollar_dict_14() gopurs_runtime.Value {
	once_Main__dollar_dict_14.Do(func() {
		cache_Main__dollar_dict_14 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("fa", 2)
		})}))}
	})
	return cache_Main__dollar_dict_14
}

var cache_Main__dollar_dict_16 gopurs_runtime.Value
var once_Main__dollar_dict_16 sync.Once

func Get_Main__dollar_dict_16() gopurs_runtime.Value {
	once_Main__dollar_dict_16.Do(func() {
		cache_Main__dollar_dict_16 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("fIgnore", 7)
		})}))}
	})
	return cache_Main__dollar_dict_16
}

var cache_Main__dollar_dict_19 gopurs_runtime.Value
var once_Main__dollar_dict_19 sync.Once

func Get_Main__dollar_dict_19() gopurs_runtime.Value {
	once_Main__dollar_dict_19.Do(func() {
		cache_Main__dollar_dict_19 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("empty", 5)
		})}))}
	})
	return cache_Main__dollar_dict_19
}

var cache_Main__dollar_dict_20 gopurs_runtime.Value
var once_Main__dollar_dict_20 sync.Once

func Get_Main__dollar_dict_20() gopurs_runtime.Value {
	once_Main__dollar_dict_20.Do(func() {
		cache_Main__dollar_dict_20 = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Get_Data_Eq_eqRowNil())
	})
	return cache_Main__dollar_dict_20
}

var cache_Main__dollar_dict_22 gopurs_runtime.Value
var once_Main__dollar_dict_22 sync.Once

func Get_Main__dollar_dict_22() gopurs_runtime.Value {
	once_Main__dollar_dict_22.Do(func() {
		cache_Main__dollar_dict_22 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("arrayIgnore", 11)
		})}))}
	})
	return cache_Main__dollar_dict_22
}

var cache_Main__dollar_dict_24 gopurs_runtime.Value
var once_Main__dollar_dict_24 sync.Once

func Get_Main__dollar_dict_24() gopurs_runtime.Value {
	once_Main__dollar_dict_24.Do(func() {
		cache_Main__dollar_dict_24 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		})}))}
	})
	return cache_Main__dollar_dict_24
}

var cache_Main__dollar_dict_5 gopurs_runtime.Value
var once_Main__dollar_dict_5 sync.Once

func Get_Main__dollar_dict_5() gopurs_runtime.Value {
	once_Main__dollar_dict_5.Do(func() {
		cache_Main__dollar_dict_5 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("nested", 6)
		})}))}
	})
	return cache_Main__dollar_dict_5
}

var cache_Main__dollar_dict_6 gopurs_runtime.Value
var once_Main__dollar_dict_6 sync.Once

func Get_Main__dollar_dict_6() gopurs_runtime.Value {
	once_Main__dollar_dict_6.Do(func() {
		cache_Main__dollar_dict_6 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("zArrayA", 7)
		})}))}
	})
	return cache_Main__dollar_dict_6
}

var cache_Main__dollar_dict_8 gopurs_runtime.Value
var once_Main__dollar_dict_8 sync.Once

func Get_Main__dollar_dict_8() gopurs_runtime.Value {
	once_Main__dollar_dict_8.Do(func() {
		cache_Main__dollar_dict_8 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("recursiveA", 10)
		})}))}
	})
	return cache_Main__dollar_dict_8
}

func Get_Main_eqM() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_eqM)
}

func Get_Main_functorM() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_functorM)
}

func Get_Main_derived_Functor_98() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Functor_98)
}

var cache_Main_derived_Functor_74 gopurs_runtime.Value
var once_Main_derived_Functor_74 sync.Once

func Get_Main_derived_Functor_74() gopurs_runtime.Value {
	once_Main_derived_Functor_74.Do(func() {
		cache_Main_derived_Functor_74 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func2(func(_dollar_arg0_2 gopurs_runtime.Value, _dollar_arg1_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(_dollar_f_0, gopurs_runtime.Apply2(_dollar_m_1, gopurs_runtime.Int(_dollar_arg0_2.IntVal), gopurs_runtime.Int(_dollar_arg1_3.IntVal)))
			})
		})}))}
	})
	return cache_Main_derived_Functor_74
}

var cache_Main_derived_Functor_86 gopurs_runtime.Value
var once_Main_derived_Functor_86 sync.Once

func Get_Main_derived_Functor_86() gopurs_runtime.Value {
	once_Main_derived_Functor_86.Do(func() {
		cache_Main_derived_Functor_86 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func2(func(_dollar_arg0_2 gopurs_runtime.Value, _dollar_arg1_3 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), _dollar_f_0)
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := gopurs_runtime.Apply2(_dollar_m_1, gopurs_runtime.Int(_dollar_arg0_2.IntVal), gopurs_runtime.Int(_dollar_arg1_3.IntVal))
				_ = arrayIntrinsic_arg_1
				return gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap4 := arrayIntrinsic_arg_1
					_ = arr_val_arrayMap4
					arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
					arr_go_arrayMap4 := gopurs_runtime.ArrayValues(arr_val_arrayMap4)
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, v_arrayMap4)
					}
					return res_go_arrayMap4
				}())
			})
		})}))}
	})
	return cache_Main_derived_Functor_86
}

var cache_Main_functorT gopurs_runtime.Value
var once_Main_functorT sync.Once

func Get_Main_functorT() gopurs_runtime.Value {
	once_Main_functorT.Do(func() {
		cache_Main_functorT = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func2(func(_dollar_rdict_0_0_2 gopurs_runtime.Value, _dollar_arg0_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(_dollar_f_0, gopurs_runtime.Apply2(_dollar_m_1, _dollar_rdict_0_0_2, _dollar_arg0_3))
			})
		})}))}
	})
	return cache_Main_functorT
}

var cache_Main_m0L gopurs_runtime.Value
var once_Main_m0L sync.Once

func Get_Main_m0L() gopurs_runtime.Value {
	once_Main_m0L.Do(func() {
		cache_Main_m0L = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(0)), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{int64(1), int64(2)}))}))}
	})
	return cache_Main_m0L
}

var cache_Main_m0R gopurs_runtime.Value
var once_Main_m0R sync.Once

func Get_Main_m0R() gopurs_runtime.Value {
	once_Main_m0R.Do(func() {
		cache_Main_m0R = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("0", 1), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"1", "2"}))}))}
	})
	return cache_Main_m0R
}

var cache_Main_m1L gopurs_runtime.Value
var once_Main_m1L sync.Once

func Get_Main_m1L() gopurs_runtime.Value {
	once_Main_m1L.Do(func() {
		cache_Main_m1L = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}
	})
	return cache_Main_m1L
}

var cache_Main_m1R gopurs_runtime.Value
var once_Main_m1R sync.Once

func Get_Main_m1R() gopurs_runtime.Value {
	once_Main_m1R.Do(func() {
		cache_Main_m1R = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}
	})
	return cache_Main_m1R
}

var cache_Main_m2L gopurs_runtime.Value
var once_Main_m2L sync.Once

func Get_Main_m2L() gopurs_runtime.Value {
	once_Main_m2L.Do(func() {
		cache_Main_m2L = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.IntArray([]int64{int64(0), int64(1)})}))}
	})
	return cache_Main_m2L
}

var cache_Main_m2R gopurs_runtime.Value
var once_Main_m2R sync.Once

func Get_Main_m2R() gopurs_runtime.Value {
	once_Main_m2R.Do(func() {
		cache_Main_m2R = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray([]string{"0", "1"})}))}
	})
	return cache_Main_m2R
}

var cache_Main_recordValueL gopurs_runtime.Value
var once_Main_recordValueL sync.Once

func Get_Main_recordValueL() gopurs_runtime.Value {
	once_Main_recordValueL.Do(func() {
		cache_Main_recordValueL = gopurs_runtime.RecordDictInterned([]string{"a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Int(int64(71)), gopurs_runtime.IntArray([]int64{int64(92), int64(93)}), gopurs_runtime.RecordDict0(), gopurs_runtime.IntArray([]int64{int64(94)}), gopurs_runtime.IntArray([]int64{int64(73)}), gopurs_runtime.Int(int64(91)), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1)), gopurs_runtime.IntArray([]int64{int64(1)})}), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), gopurs_runtime.IntArray([]int64{int64(2)})})}, 2339352186), gopurs_runtime.IntArray([]int64{int64(72)})})
	})
	return cache_Main_recordValueL
}

var cache_Main_m3L gopurs_runtime.Value
var once_Main_m3L sync.Once

func Get_Main_m3L() gopurs_runtime.Value {
	once_Main_m3L.Do(func() {
		cache_Main_m3L = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Main_recordValueL()}))}
	})
	return cache_Main_m3L
}

var cache_Main_recordValueR gopurs_runtime.Value
var once_Main_recordValueR sync.Once

func Get_Main_recordValueR() gopurs_runtime.Value {
	once_Main_recordValueR.Do(func() {
		cache_Main_recordValueR = gopurs_runtime.RecordDictInterned([]string{"a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.StrWithCodeUnits("71", 2), gopurs_runtime.IntArray([]int64{int64(92), int64(93)}), gopurs_runtime.RecordDict0(), gopurs_runtime.IntArray([]int64{int64(94)}), gopurs_runtime.StringArray([]string{"73"}), gopurs_runtime.Int(int64(91)), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1)), gopurs_runtime.StringArray([]string{"1"})}), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), gopurs_runtime.StringArray([]string{"2"})})}, 2339352186), gopurs_runtime.StringArray([]string{"72"})})
	})
	return cache_Main_recordValueR
}

var cache_Main_m3R gopurs_runtime.Value
var once_Main_m3R sync.Once

func Get_Main_m3R() gopurs_runtime.Value {
	once_Main_m3R.Do(func() {
		cache_Main_m3R = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Main_recordValueR()}))}
	})
	return cache_Main_m3R
}

var cache_Main_m4L gopurs_runtime.Value
var once_Main_m4L sync.Once

func Get_Main_m4L() gopurs_runtime.Value {
	once_Main_m4L.Do(func() {
		cache_Main_m4L = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("nested", Get_Main_recordValueL())}))}
	})
	return cache_Main_m4L
}

var cache_Main_m4R gopurs_runtime.Value
var once_Main_m4R sync.Once

func Get_Main_m4R() gopurs_runtime.Value {
	once_Main_m4R.Do(func() {
		cache_Main_m4R = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("nested", Get_Main_recordValueR())}))}
	})
	return cache_Main_m4R
}

var cache_Main_m5L gopurs_runtime.Value
var once_Main_m5L sync.Once

func Get_Main_m5L() gopurs_runtime.Value {
	once_Main_m5L.Do(func() {
		cache_Main_m5L = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.Int(int64(1)), []int64{int64(2), int64(3)}, gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{int64(3), int64(4)})), gopurs_runtime.IntArray([]int64{int64(5), int64(6)}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), Get_Main_recordValueL(), gopurs_runtime.RecordDict1("nested", Get_Main_recordValueL())}))}
	})
	return cache_Main_m5L
}

var cache_Main_m5R gopurs_runtime.Value
var once_Main_m5R sync.Once

func Get_Main_m5R() gopurs_runtime.Value {
	once_Main_m5R.Do(func() {
		cache_Main_m5R = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.StrWithCodeUnits("1", 1), []int64{int64(2), int64(3)}, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"3", "4"})), gopurs_runtime.StringArray([]string{"5", "6"}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), Get_Main_recordValueR(), gopurs_runtime.RecordDict1("nested", Get_Main_recordValueR())}))}
	})
	return cache_Main_m5R
}

var cache_Main_m6L gopurs_runtime.Value
var once_Main_m6L sync.Once

func Get_Main_m6L() gopurs_runtime.Value {
	once_Main_m6L.Do(func() {
		cache_Main_m6L = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
			arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
				arr := [][][]int64{[][]int64{[]int64{int64(1), int64(2)}}}
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = func() gopurs_runtime.Value {
						arr := v
						boxed := make([]gopurs_runtime.Value, len(arr))
						for i, v := range arr {
							boxed[i] = gopurs_runtime.IntArray(v)
						}
						return gopurs_runtime.Array(boxed)
					}()
				}
				return gopurs_runtime.Array(boxed)
			}())
			unboxed := make([][][]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				unboxed[i] = func() [][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(v)
					unboxed := make([][]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						unboxed[i] = gopurs_runtime.ArrayValues(v)
					}
					return unboxed
				}()
			}
			return unboxed
		}()}))}
	})
	return cache_Main_m6L
}

var cache_Main_m6R gopurs_runtime.Value
var once_Main_m6R sync.Once

func Get_Main_m6R() gopurs_runtime.Value {
	once_Main_m6R.Do(func() {
		cache_Main_m6R = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
			arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
				arr := [][][]string{[][]string{[]string{"1", "2"}}}
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = func() gopurs_runtime.Value {
						arr := v
						boxed := make([]gopurs_runtime.Value, len(arr))
						for i, v := range arr {
							boxed[i] = gopurs_runtime.StringArray(v)
						}
						return gopurs_runtime.Array(boxed)
					}()
				}
				return gopurs_runtime.Array(boxed)
			}())
			unboxed := make([][][]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				unboxed[i] = func() [][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(v)
					unboxed := make([][]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						unboxed[i] = gopurs_runtime.ArrayValues(v)
					}
					return unboxed
				}()
			}
			return unboxed
		}()}))}
	})
	return cache_Main_m6R
}

func Get_Main_maTests() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M0", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), Get_Main_m0L()), Get_Main_m0R()).IntVal) != (0)))
		_unused11_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused11_1_1
		_unused22_2_2 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M1", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}), gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused22_2_2
		_unused33_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M2", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), Get_Main_m2L()), Get_Main_m2R()).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused33_3_3
		_unused44_4_4 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M3", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Main_recordValueL()}))}), gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Main_recordValueR()}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused44_4_4
		_unused55_5_5 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M4", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), Get_Main_m4L()), Get_Main_m4R()).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused55_5_5
		_unused66_6_6 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M5", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), Get_Main_m5L()), Get_Main_m5R()).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused66_6_6
		return gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M6", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), Get_Main_m6L()), Get_Main_m6R()).IntVal) != (0)), gopurs_runtime.Value{})
	})
}

var cache_Main_f1Test gopurs_runtime.Value
var once_Main_f1Test sync.Once

func Get_Main_f1Test() gopurs_runtime.Value {
	once_Main_f1Test.Do(func() {
		cache_Main_f1Test = gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - Fun1", 10), gopurs_runtime.Bool((Data_Show_ShowIntImpl(int64(3))) == (Data_Show_ShowIntImpl(int64(3)))))
	})
	return cache_Main_f1Test
}

var cache_Main_f2Test gopurs_runtime.Value
var once_Main_f2Test sync.Once

func Get_Main_f2Test() gopurs_runtime.Value {
	once_Main_f2Test.Do(func() {
		cache_Main_f2Test = func() gopurs_runtime.Value {
			arrayIntrinsic_arg_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
			_ = arrayIntrinsic_arg_0
			arrayIntrinsic_arg_1 := [][]int64{[]int64{int64(3)}}
			_ = arrayIntrinsic_arg_1
			arrayIntrinsic_arg_2 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := [][]int64{[]int64{int64(3)}}
			_ = arrayIntrinsic_arg_3
			return gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - Fun2", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), func() gopurs_runtime.Value {
				arr := func() [][]string {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap2 := arrayIntrinsic_arg_1
						_ = arr_val_arrayMap2
						arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
						arr_go_arrayMap2 := arr_val_arrayMap2
						_ = arr_go_arrayMap2
						res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
						for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
							res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, gopurs_runtime.IntArray(v_arrayMap2))
						}
						return res_go_arrayMap2
					}()))
					unboxed := make([][]string, len(arr))
					for i, v := range arr {
						unboxed[i] = gopurs_runtime.BorrowStringArray(v)
					}
					return unboxed
				}()
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}(), func() gopurs_runtime.Value {
				arr := func() [][]string {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap2 := arrayIntrinsic_arg_3
						_ = arr_val_arrayMap2
						arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
						arr_go_arrayMap2 := arr_val_arrayMap2
						_ = arr_go_arrayMap2
						res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
						for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
							res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, gopurs_runtime.IntArray(v_arrayMap2))
						}
						return res_go_arrayMap2
					}()))
					unboxed := make([][]string, len(arr))
					for i, v := range arr {
						unboxed[i] = gopurs_runtime.BorrowStringArray(v)
					}
					return unboxed
				}()
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}()).IntVal) != (0)))
		}()
	})
	return cache_Main_f2Test
}

var cache_Main_f3Test gopurs_runtime.Value
var once_Main_f3Test sync.Once

func Get_Main_f3Test() gopurs_runtime.Value {
	once_Main_f3Test.Do(func() {
		cache_Main_f3Test = gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - Fun3", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))}, Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}, Call_Data_Eq_eqArray(Call_Data_Tuple_eqTuple(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})))), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_12()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_14()))}, Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_20()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_22()))}, Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_24()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}))))))), "eq"), gopurs_runtime.Apply(gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Call_Main_derived_Functor_98(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}))), Get_Data_Show_showIntImpl(), gopurs_runtime.Func(func(_unused3_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return func() gopurs_runtime.Value {
				arr := [][][]gopurs_runtime.Value{[][]gopurs_runtime.Value{gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.RecordDict1("nested", Get_Main_recordValueL())))}}
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = func() gopurs_runtime.Value {
						arr := v
						boxed := make([]gopurs_runtime.Value, len(arr))
						for i, v := range arr {
							boxed[i] = gopurs_runtime.Array(v)
						}
						return gopurs_runtime.Array(boxed)
					}()
				}
				return gopurs_runtime.Array(boxed)
			}()
		})), Get_Data_Unit_unit()), func() gopurs_runtime.Value {
			arr := [][][]gopurs_runtime.Value{[][]gopurs_runtime.Value{gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.RecordDict1("nested", Get_Main_recordValueR())))}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					arr := v
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						boxed[i] = gopurs_runtime.Array(v)
					}
					return gopurs_runtime.Array(boxed)
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()).IntVal) != (0)))
	})
	return cache_Main_f3Test
}

var cache_Main_taTests gopurs_runtime.Value
var once_Main_taTests sync.Once

func Get_Main_taTests() gopurs_runtime.Value {
	once_Main_taTests.Do(func() {
		cache_Main_taTests = gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map show T", 10), gopurs_runtime.Bool((Data_Show_ShowIntImpl(int64(42))) == ("42")))
	})
	return cache_Main_taTests
}

func Get_Main_funTests() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused4_0_0 := gopurs_runtime.Apply(Get_Main_f1Test(), gopurs_runtime.Value{})
		_ = _unused4_0_0
		_unused8_1_1 := gopurs_runtime.Apply(Get_Main_f2Test(), gopurs_runtime.Value{})
		_ = _unused8_1_1
		_unused12_2_2 := gopurs_runtime.Apply(Get_Main_f3Test(), gopurs_runtime.Value{})
		_ = _unused12_2_2
		return gopurs_runtime.Apply(Get_Main_taTests(), gopurs_runtime.Value{})
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused4_0_0 := gopurs_runtime.Apply(Get_Main_maTests(), gopurs_runtime.Value{})
		_ = _unused4_0_0
		_unused8_1_1 := gopurs_runtime.Apply(Get_Main_funTests(), gopurs_runtime.Value{})
		_ = _unused8_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

type Constructor_Main_M0[T_f any, T_a any] struct {
	Rc uint32
	V0 T_a
	V1 []gopurs_runtime.Value
}

type Constructor_Main_M1[T_f any, T_a any] struct {
	Rc uint32
	V0 int64
}

type Constructor_Main_M2[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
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
	V0 int64
	V1 T_a
	V2 []int64
	V3 []gopurs_runtime.Value
	V4 gopurs_runtime.Value
	V5 gopurs_runtime.Value
	V6 gopurs_runtime.Value
	V7 gopurs_runtime.Value
}

type Constructor_Main_M6[T_f any, T_a any] struct {
	Rc uint32
	V0 [][][]gopurs_runtime.Value
}

type Constructor_Main_Fun1[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Fun2[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Fun3[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_T[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

func Call_Main_eqM(dict_0_0 gopurs_runtime.Value, dict_1_1 gopurs_runtime.Value) gopurs_runtime.Value {
	var _dollar_cse_3_2_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(dict_1_1))
	_ = _dollar_cse_3_2_0
	var _dollar_cse_39_3_1 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(_dollar_cse_3_2_0)}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}, Call_Data_Eq_eqArray(Call_Data_Tuple_eqTuple(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(_dollar_cse_3_2_0)}))), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_12()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_14()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dict_0_0)), dict_1_1)}))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dict_0_0)), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})}))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_20()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_22()))}, Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_24()))}, dict_1_1)))
	_ = _dollar_cse_39_3_1
	var _dollar_cse_44_4_2 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(_dollar_cse_39_3_1)})))
	_ = _dollar_cse_44_4_2
	var _dollar_cse_46_5_3 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(_dollar_cse_3_2_0)})))
	_ = _dollar_cse_46_5_3
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_6 gopurs_runtime.Value, _dollar_y_7 gopurs_runtime.Value) gopurs_runtime.Value {
		if _dollar_x_6.Type == 9 {
			switch _dollar_x_6.IntVal {
			case 3852365315:
				return gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 3852365315) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_1_1, "eq"), (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0, (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply2(_dollar_cse_3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V1)).IntVal) != (0))))
			case 769986722:
				return gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0)))
			case 2727978561:
				return gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 2727978561) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dict_0_0)), dict_1_1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0).IntVal) != (0)))
			case 1830062304:
				return gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 1830062304) && ((gopurs_runtime.Apply2(_dollar_cse_39_3_1.V0, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0).IntVal) != (0)))
			case 3190619783:
				return gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 3190619783) && ((gopurs_runtime.Apply2(_dollar_cse_44_4_2.V0, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0).IntVal) != (0)))
			case 108241190:
				var __t_and_7 bool = false
				if _dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 108241190 {
					var __t_and_6 bool = false
					if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_1_1, "eq"), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V1).IntVal) != (0)) {
						arrayEq_arg_4 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V2
						_ = arrayEq_arg_4
						arrayEq_arg_5 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V2
						_ = arrayEq_arg_5
						__t_and_6 = func() bool {
							arrayEq_leftValue := arrayEq_arg_4
							arrayEq_rightValue := arrayEq_arg_5
							arrayEq_left_6 := arrayEq_leftValue
							_ = arrayEq_left_6
							arrayEq_right_6 := arrayEq_rightValue
							_ = arrayEq_right_6
							return gopurs_runtime.EqualIntArray(arrayEq_left_6, arrayEq_right_6)
							return true
						}()
					}
					__t_and_7 = (((((__t_and_6) && ((gopurs_runtime.Apply2(_dollar_cse_3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dict_0_0)), dict_1_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dict_0_0)), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V5).IntVal) != (0))) && ((gopurs_runtime.Apply2(_dollar_cse_39_3_1.V0, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V6, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V6).IntVal) != (0))) && ((gopurs_runtime.Apply2(_dollar_cse_44_4_2.V0, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V7, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V7).IntVal) != (0))
				}
				return gopurs_runtime.Bool(__t_and_7)
			}
		}
		{
			return gopurs_runtime.Bool((_dollar_x_6.Type == 9 && _dollar_x_6.IntVal == 2066233029) && ((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 2066233029) && ((gopurs_runtime.Apply2(_dollar_cse_46_5_3.V0, func() gopurs_runtime.Value {
				arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = func() gopurs_runtime.Value {
						arr := v
						boxed := make([]gopurs_runtime.Value, len(arr))
						for i, v := range arr {
							boxed[i] = gopurs_runtime.Array(v)
						}
						return gopurs_runtime.Array(boxed)
					}()
				}
				return gopurs_runtime.Array(boxed)
			}(), func() gopurs_runtime.Value {
				arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = func() gopurs_runtime.Value {
						arr := v
						boxed := make([]gopurs_runtime.Value, len(arr))
						for i, v := range arr {
							boxed[i] = gopurs_runtime.Array(v)
						}
						return gopurs_runtime.Array(boxed)
					}()
				}
				return gopurs_runtime.Array(boxed)
			}()).IntVal) != (0))))
		}
	})}))}
}

func Call_Main_functorM(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		if _dollar_m_2.Type == 9 {
			switch _dollar_m_2.IntVal {
			case 3852365315:
				arrayIntrinsic_arg_0 := _dollar_f_1
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1
				_ = arrayIntrinsic_arg_1
				return gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0), func() []gopurs_runtime.Value {
					arr_val_arrayMap4 := arrayIntrinsic_arg_1
					_ = arr_val_arrayMap4
					arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
					arr_go_arrayMap4 := arr_val_arrayMap4
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, v_arrayMap4)
					}
					return res_go_arrayMap4
				}()}))}
			case 769986722:
				return _dollar_m_2
			case 2727978561:
				return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_0)), _dollar_f_1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0)}))}
			case 1830062304:
				__local_var_3_2 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), _dollar_f_1)
				arrayIntrinsic_arg_3 := gopurs_runtime.Func(func(_dollar_m_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_3_2, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V1)}))}
				})
				_ = arrayIntrinsic_arg_3
				arrayIntrinsic_arg_4 := gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "recursiveA")
				_ = arrayIntrinsic_arg_4
				arrayIntrinsic_arg_5 := _dollar_f_1
				_ = arrayIntrinsic_arg_5
				arrayIntrinsic_arg_6 := gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "zArrayA")
				_ = arrayIntrinsic_arg_6
				return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDictInterned([]string{"a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Apply(_dollar_f_1, gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "a")), gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "arrayIgnore"), gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "empty"), gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "fIgnore"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_0)), _dollar_f_1, gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "fa")), gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "ignore"), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap5 := arrayIntrinsic_arg_4
					_ = arr_val_arrayMap5
					arrayIntrinsic_callback_5 := arrayIntrinsic_arg_3
					arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_5, v_arrayMap5)
					}
					return res_go_arrayMap5
				}()), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap5 := arrayIntrinsic_arg_6
					_ = arr_val_arrayMap5
					arrayIntrinsic_callback_7 := arrayIntrinsic_arg_5
					arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_7, v_arrayMap5)
					}
					return res_go_arrayMap5
				}())})}))}
			case 3190619783:
				__local_var_3_7 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), _dollar_f_1)
				arrayIntrinsic_arg_8 := gopurs_runtime.Func(func(_dollar_m_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_3_7, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V1)}))}
				})
				_ = arrayIntrinsic_arg_8
				arrayIntrinsic_arg_9 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "nested"), "recursiveA")
				_ = arrayIntrinsic_arg_9
				arrayIntrinsic_arg_10 := _dollar_f_1
				_ = arrayIntrinsic_arg_10
				arrayIntrinsic_arg_11 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "nested"), "zArrayA")
				_ = arrayIntrinsic_arg_11
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("nested", gopurs_runtime.RecordDictInterned([]string{"a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Apply(_dollar_f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "nested"), "a")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "nested"), "empty"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "nested"), "fIgnore"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_0)), _dollar_f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "nested"), "fa")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "nested"), "ignore"), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap6 := arrayIntrinsic_arg_9
					_ = arr_val_arrayMap6
					arrayIntrinsic_callback_10 := arrayIntrinsic_arg_8
					arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_10, v_arrayMap6)
					}
					return res_go_arrayMap6
				}()), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap6 := arrayIntrinsic_arg_11
					_ = arr_val_arrayMap6
					arrayIntrinsic_callback_12 := arrayIntrinsic_arg_10
					arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_12, v_arrayMap6)
					}
					return res_go_arrayMap6
				}())}))}))}
			case 108241190:
				arrayIntrinsic_arg_12 := _dollar_f_1
				_ = arrayIntrinsic_arg_12
				arrayIntrinsic_arg_13 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V3
				_ = arrayIntrinsic_arg_13
				__local_var_3_14 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), _dollar_f_1)
				arrayIntrinsic_arg_15 := gopurs_runtime.Func(func(_dollar_m_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_3_14, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V1)}))}
				})
				_ = arrayIntrinsic_arg_15
				arrayIntrinsic_arg_16 := gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6, "recursiveA")
				_ = arrayIntrinsic_arg_16
				arrayIntrinsic_arg_17 := _dollar_f_1
				_ = arrayIntrinsic_arg_17
				arrayIntrinsic_arg_18 := gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6, "zArrayA")
				_ = arrayIntrinsic_arg_18
				__local_var_3_19 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), _dollar_f_1)
				arrayIntrinsic_arg_20 := gopurs_runtime.Func(func(_dollar_m_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_3_19, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V1)}))}
				})
				_ = arrayIntrinsic_arg_20
				arrayIntrinsic_arg_21 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7, "nested"), "recursiveA")
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := _dollar_f_1
				_ = arrayIntrinsic_arg_22
				arrayIntrinsic_arg_23 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7, "nested"), "zArrayA")
				_ = arrayIntrinsic_arg_23
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V2, func() []gopurs_runtime.Value {
					arr_val_arrayMap4 := arrayIntrinsic_arg_13
					_ = arr_val_arrayMap4
					arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
					arr_go_arrayMap4 := arr_val_arrayMap4
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap4)
					}
					return res_go_arrayMap4
				}(), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_0)), _dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V5, gopurs_runtime.RecordDictInterned([]string{"a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Apply(_dollar_f_1, gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6, "a")), gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6, "arrayIgnore"), gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6, "empty"), gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6, "fIgnore"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_0)), _dollar_f_1, gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6, "fa")), gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6, "ignore"), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap5 := arrayIntrinsic_arg_16
					_ = arr_val_arrayMap5
					arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
					arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, v_arrayMap5)
					}
					return res_go_arrayMap5
				}()), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap5 := arrayIntrinsic_arg_18
					_ = arr_val_arrayMap5
					arrayIntrinsic_callback_19 := arrayIntrinsic_arg_17
					arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_19, v_arrayMap5)
					}
					return res_go_arrayMap5
				}())}), gopurs_runtime.RecordDict1("nested", gopurs_runtime.RecordDictInterned([]string{"a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Apply(_dollar_f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7, "nested"), "a")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7, "nested"), "empty"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7, "nested"), "fIgnore"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_0)), _dollar_f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7, "nested"), "fa")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7, "nested"), "ignore"), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap6 := arrayIntrinsic_arg_21
					_ = arr_val_arrayMap6
					arrayIntrinsic_callback_22 := arrayIntrinsic_arg_20
					arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_22, v_arrayMap6)
					}
					return res_go_arrayMap6
				}()), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap6 := arrayIntrinsic_arg_23
					_ = arr_val_arrayMap6
					arrayIntrinsic_callback_24 := arrayIntrinsic_arg_22
					arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_24, v_arrayMap6)
					}
					return res_go_arrayMap6
				}())}))}))}
			case 2066233029:
				arrayIntrinsic_arg_24 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), _dollar_f_1))
				_ = arrayIntrinsic_arg_24
				arrayIntrinsic_arg_25 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0
				_ = arrayIntrinsic_arg_25
				return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap4 := arrayIntrinsic_arg_25
						_ = arr_val_arrayMap4
						arrayIntrinsic_callback_26 := arrayIntrinsic_arg_24
						arr_go_arrayMap4 := arr_val_arrayMap4
						_ = arr_go_arrayMap4
						res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
						for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
							res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_26, func() gopurs_runtime.Value {
								arr := v_arrayMap4
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = gopurs_runtime.Array(v)
								}
								return gopurs_runtime.Array(boxed)
							}())
						}
						return res_go_arrayMap4
					}()))
					unboxed := make([][][]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						unboxed[i] = func() [][]gopurs_runtime.Value {
							arr := gopurs_runtime.ArrayValues(v)
							unboxed := make([][]gopurs_runtime.Value, len(arr))
							for i, v := range arr {
								unboxed[i] = gopurs_runtime.ArrayValues(v)
							}
							return unboxed
						}()
					}
					return unboxed
				}()}))}
			}
		}
		{
			return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	})}))}
}

func Call_Main_derived_Functor_98(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_dollar_arg0_3 gopurs_runtime.Value) gopurs_runtime.Value {
			arrayIntrinsic_arg_5 := gopurs_runtime.Apply(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_0)), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(_dollar_v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_5_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), _dollar_f_1)
				arrayIntrinsic_arg_1 := gopurs_runtime.Func(func(_dollar_m_6 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_5_0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V1)}))}
				})
				_ = arrayIntrinsic_arg_1
				arrayIntrinsic_arg_2 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(_dollar_v4_4, "nested"), "recursiveA")
				_ = arrayIntrinsic_arg_2
				arrayIntrinsic_arg_3 := _dollar_f_1
				_ = arrayIntrinsic_arg_3
				arrayIntrinsic_arg_4 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(_dollar_v4_4, "nested"), "zArrayA")
				_ = arrayIntrinsic_arg_4
				return gopurs_runtime.RecordDict1("nested", gopurs_runtime.RecordDictInterned([]string{"a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Apply(_dollar_f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(_dollar_v4_4, "nested"), "a")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(_dollar_v4_4, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(_dollar_v4_4, "nested"), "empty"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(_dollar_v4_4, "nested"), "fIgnore"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_0)), _dollar_f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(_dollar_v4_4, "nested"), "fa")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(_dollar_v4_4, "nested"), "ignore"), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap10 := arrayIntrinsic_arg_2
					_ = arr_val_arrayMap10
					arrayIntrinsic_callback_3 := arrayIntrinsic_arg_1
					arr_go_arrayMap10 := gopurs_runtime.ArrayValues(arr_val_arrayMap10)
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]gopurs_runtime.Value, len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						res_go_arrayMap10[i_arrayMap10] = gopurs_runtime.Apply(arrayIntrinsic_callback_3, v_arrayMap10)
					}
					return res_go_arrayMap10
				}()), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap10 := arrayIntrinsic_arg_4
					_ = arr_val_arrayMap10
					arrayIntrinsic_callback_5 := arrayIntrinsic_arg_3
					arr_go_arrayMap10 := gopurs_runtime.ArrayValues(arr_val_arrayMap10)
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]gopurs_runtime.Value, len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						res_go_arrayMap10[i_arrayMap10] = gopurs_runtime.Apply(arrayIntrinsic_callback_5, v_arrayMap10)
					}
					return res_go_arrayMap10
				}())}))
			})))
			_ = arrayIntrinsic_arg_5
			arrayIntrinsic_arg_6 := gopurs_runtime.Apply(_dollar_m_2, _dollar_arg0_3)
			_ = arrayIntrinsic_arg_6
			return gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap4 := arrayIntrinsic_arg_6
				_ = arr_val_arrayMap4
				arrayIntrinsic_callback_7 := arrayIntrinsic_arg_5
				arr_go_arrayMap4 := gopurs_runtime.ArrayValues(arr_val_arrayMap4)
				_ = arr_go_arrayMap4
				res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
				for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
					res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_7, v_arrayMap4)
				}
				return res_go_arrayMap4
			}())
		})
	})}))}
}
