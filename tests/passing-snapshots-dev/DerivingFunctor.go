package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_map6 gopurs_runtime.Value
var once_Main_map6 sync.Once

func Get_Main_map6() gopurs_runtime.Value {
	once_Main_map6.Do(func() {
		cache_Main_map6 = gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0
	})
	return cache_Main_map6
}

var cache_Main_map7 gopurs_runtime.Value
var once_Main_map7 sync.Once

func Get_Main_map7() gopurs_runtime.Value {
	once_Main_map7.Do(func() {
		cache_Main_map7 = gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0
	})
	return cache_Main_map7
}

var cache_Main_map10 gopurs_runtime.Value
var once_Main_map10 sync.Once

func Get_Main_map10() gopurs_runtime.Value {
	once_Main_map10.Do(func() {
		cache_Main_map10 = gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0
	})
	return cache_Main_map10
}

var cache_Main_map11 gopurs_runtime.Value
var once_Main_map11 sync.Once

func Get_Main_map11() gopurs_runtime.Value {
	once_Main_map11.Do(func() {
		cache_Main_map11 = gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0
	})
	return cache_Main_map11
}

func Get_Main_T() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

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

func Get_Main_Fun3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_Fun2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_Fun1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_functorFun3() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_functorFun3)
}

var cache_Main_functorFun2 gopurs_runtime.Value
var once_Main_functorFun2 sync.Once

func Get_Main_functorFun2() gopurs_runtime.Value {
	once_Main_functorFun2.Do(func() {
		cache_Main_functorFun2 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
			map21_1_0 := gopurs_runtime.Apply(Get_Main_map6(), gopurs_runtime.Apply(Get_Main_map7(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_0))))
			return gopurs_runtime.Func(func(m_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(map21_1_0, m_2)
			})
		})}))}
	})
	return cache_Main_functorFun2
}

var cache_Main_functorFun1 gopurs_runtime.Value
var once_Main_functorFun1 sync.Once

func Get_Main_functorFun1() gopurs_runtime.Value {
	once_Main_functorFun1.Do(func() {
		cache_Main_functorFun1 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
			map21_1_0 := gopurs_runtime.Apply(Get_Main_map10(), gopurs_runtime.Apply(Get_Main_map11(), f_0))
			return gopurs_runtime.Func(func(m_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(map21_1_0, m_2)
			})
		})}))}
	})
	return cache_Main_functorFun1
}

var cache_Main_recordValueR gopurs_runtime.Value
var once_Main_recordValueR sync.Once

func Get_Main_recordValueR() gopurs_runtime.Value {
	once_Main_recordValueR.Do(func() {
		cache_Main_recordValueR = gopurs_runtime.RecordDictInterned([]string{"a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.StrWithCodeUnits("71", 2), gopurs_runtime.IntArray([]int64{int64(92), int64(93)}), gopurs_runtime.RecordDict0(), gopurs_runtime.IntArray([]int64{int64(94)}), gopurs_runtime.StringArray([]string{"73"}), gopurs_runtime.Int(int64(91)), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1)), gopurs_runtime.StringArray([]string{"1"})}), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), gopurs_runtime.StringArray([]string{"2"})})}, 2339352186), gopurs_runtime.StringArray([]string{"72"})})
	})
	return cache_Main_recordValueR
}

var cache_Main_recordValueL gopurs_runtime.Value
var once_Main_recordValueL sync.Once

func Get_Main_recordValueL() gopurs_runtime.Value {
	once_Main_recordValueL.Do(func() {
		cache_Main_recordValueL = gopurs_runtime.RecordDictInterned([]string{"a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Int(int64(71)), gopurs_runtime.IntArray([]int64{int64(92), int64(93)}), gopurs_runtime.RecordDict0(), gopurs_runtime.IntArray([]int64{int64(94)}), gopurs_runtime.IntArray([]int64{int64(73)}), gopurs_runtime.Int(int64(91)), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1)), gopurs_runtime.IntArray([]int64{int64(1)})}), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), gopurs_runtime.IntArray([]int64{int64(2)})})}, 2339352186), gopurs_runtime.IntArray([]int64{int64(72)})})
	})
	return cache_Main_recordValueL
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

var cache_Main_m5R gopurs_runtime.Value
var once_Main_m5R sync.Once

func Get_Main_m5R() gopurs_runtime.Value {
	once_Main_m5R.Do(func() {
		cache_Main_m5R = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.StrWithCodeUnits("1", 1), []int64{int64(2), int64(3)}, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"3", "4"})), gopurs_runtime.StringArray([]string{"5", "6"}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), Get_Main_recordValueR(), gopurs_runtime.RecordDict1("nested", Get_Main_recordValueR())}))}
	})
	return cache_Main_m5R
}

var cache_Main_m5L gopurs_runtime.Value
var once_Main_m5L sync.Once

func Get_Main_m5L() gopurs_runtime.Value {
	once_Main_m5L.Do(func() {
		cache_Main_m5L = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.Int(int64(1)), []int64{int64(2), int64(3)}, gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{int64(3), int64(4)})), gopurs_runtime.IntArray([]int64{int64(5), int64(6)}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), Get_Main_recordValueL(), gopurs_runtime.RecordDict1("nested", Get_Main_recordValueL())}))}
	})
	return cache_Main_m5L
}

var cache_Main_m4R gopurs_runtime.Value
var once_Main_m4R sync.Once

func Get_Main_m4R() gopurs_runtime.Value {
	once_Main_m4R.Do(func() {
		cache_Main_m4R = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("nested", Get_Main_recordValueR())}))}
	})
	return cache_Main_m4R
}

var cache_Main_m4L gopurs_runtime.Value
var once_Main_m4L sync.Once

func Get_Main_m4L() gopurs_runtime.Value {
	once_Main_m4L.Do(func() {
		cache_Main_m4L = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("nested", Get_Main_recordValueL())}))}
	})
	return cache_Main_m4L
}

var cache_Main_m3R gopurs_runtime.Value
var once_Main_m3R sync.Once

func Get_Main_m3R() gopurs_runtime.Value {
	once_Main_m3R.Do(func() {
		cache_Main_m3R = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Main_recordValueR()}))}
	})
	return cache_Main_m3R
}

var cache_Main_m3L gopurs_runtime.Value
var once_Main_m3L sync.Once

func Get_Main_m3L() gopurs_runtime.Value {
	once_Main_m3L.Do(func() {
		cache_Main_m3L = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Main_recordValueL()}))}
	})
	return cache_Main_m3L
}

var cache_Main_m2R gopurs_runtime.Value
var once_Main_m2R sync.Once

func Get_Main_m2R() gopurs_runtime.Value {
	once_Main_m2R.Do(func() {
		cache_Main_m2R = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray([]string{"0", "1"})}))}
	})
	return cache_Main_m2R
}

var cache_Main_m2L gopurs_runtime.Value
var once_Main_m2L sync.Once

func Get_Main_m2L() gopurs_runtime.Value {
	once_Main_m2L.Do(func() {
		cache_Main_m2L = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.IntArray([]int64{int64(0), int64(1)})}))}
	})
	return cache_Main_m2L
}

var cache_Main_m1R gopurs_runtime.Value
var once_Main_m1R sync.Once

func Get_Main_m1R() gopurs_runtime.Value {
	once_Main_m1R.Do(func() {
		cache_Main_m1R = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}
	})
	return cache_Main_m1R
}

var cache_Main_m1L gopurs_runtime.Value
var once_Main_m1L sync.Once

func Get_Main_m1L() gopurs_runtime.Value {
	once_Main_m1L.Do(func() {
		cache_Main_m1L = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}
	})
	return cache_Main_m1L
}

var cache_Main_m0R gopurs_runtime.Value
var once_Main_m0R sync.Once

func Get_Main_m0R() gopurs_runtime.Value {
	once_Main_m0R.Do(func() {
		cache_Main_m0R = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("0", 1), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"1", "2"}))}))}
	})
	return cache_Main_m0R
}

var cache_Main_m0L gopurs_runtime.Value
var once_Main_m0L sync.Once

func Get_Main_m0L() gopurs_runtime.Value {
	once_Main_m0L.Do(func() {
		cache_Main_m0L = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(0)), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{int64(1), int64(2)}))}))}
	})
	return cache_Main_m0L
}

var cache_Main_functorT gopurs_runtime.Value
var once_Main_functorT sync.Once

func Get_Main_functorT() gopurs_runtime.Value {
	once_Main_functorT.Do(func() {
		cache_Main_functorT = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(dictShow_2 gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_3_0 := gopurs_runtime.Apply(m_1, dictShow_2)
				return gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(f_0, gopurs_runtime.Apply(__local_var_3_0, x_4))
				})
			})
		})}))}
	})
	return cache_Main_functorT
}

var cache_Main_taTests gopurs_runtime.Value
var once_Main_taTests sync.Once

func Get_Main_taTests() gopurs_runtime.Value {
	once_Main_taTests.Do(func() {
		cache_Main_taTests = gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map show T", 10), gopurs_runtime.Bool((func(dictShow_0 gopurs_runtime.Value, x_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(Data_Show_ShowIntImpl(int64(42)))
		}(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}, gopurs_runtime.StrWithCodeUnits("hello", 5)).StrVal()) == ("42")))
	})
	return cache_Main_taTests
}

func Get_Main_functorM() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_functorM)
}

var cache_Main_f3Test gopurs_runtime.Value
var once_Main_f3Test sync.Once

func Get_Main_f3Test() gopurs_runtime.Value {
	once_Main_f3Test.Do(func() {
		cache_Main_f3Test = gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - Fun3", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("nested", 6)
		}))), Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("zArrayA", 7)
		}))), Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("recursiveA", 10)
		}))), Call_Data_Eq_eqArray(Call_Data_Tuple_eqTuple(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})))), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("ignore", 6)
		}))), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("fa", 2)
		}))), Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("fIgnore", 7)
		}))), Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("empty", 5)
		}))), Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Get_Data_Eq_eqRowNil())), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("arrayIgnore", 11)
		}))), Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		}))), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}))))))), "eq"), gopurs_runtime.Apply(gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Call_Main_functorFun3(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}))), Get_Data_Show_showIntImpl(), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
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

var cache_Main_f2Test gopurs_runtime.Value
var once_Main_f2Test sync.Once

func Get_Main_f2Test() gopurs_runtime.Value {
	once_Main_f2Test.Do(func() {
		cache_Main_f2Test = func() gopurs_runtime.Value {
			arrayIntrinsic_arg_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
			_ = arrayIntrinsic_arg_0
			arrayIntrinsic_arg_1 := [][]int64{[]int64{int64(3)}}
			_ = arrayIntrinsic_arg_1
			return gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - Fun2", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Apply2(gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorFun2()).V0, Get_Data_Show_showIntImpl(), gopurs_runtime.Func2(func(a_0 gopurs_runtime.Value, b_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return func() gopurs_runtime.Value {
					arr := [][]int64{[]int64{gopurs_runtime.IntAdd(a_0.IntVal, b_1.IntVal)}}
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						boxed[i] = gopurs_runtime.IntArray(v)
					}
					return gopurs_runtime.Array(boxed)
				}()
			})), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2))), func() gopurs_runtime.Value {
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
			}()).IntVal) != (0)))
		}()
	})
	return cache_Main_f2Test
}

var cache_Main_f1Test gopurs_runtime.Value
var once_Main_f1Test sync.Once

func Get_Main_f1Test() gopurs_runtime.Value {
	once_Main_f1Test.Do(func() {
		cache_Main_f1Test = gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - Fun1", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorFun1()).V0, Get_Data_Show_showIntImpl(), gopurs_runtime.Func2(func(a_0 gopurs_runtime.Value, b_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(a_0.IntVal, b_1.IntVal))
		})), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2))).StrVal()) == (Data_Show_ShowIntImpl(int64(3)))))
	})
	return cache_Main_f1Test
}

func Get_Main_funTests() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_0_0 := gopurs_runtime.Apply(Get_Main_f1Test(), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		_dollar___unused_1_1 := gopurs_runtime.Apply(Get_Main_f2Test(), gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Get_Main_f3Test(), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		return gopurs_runtime.Apply(Get_Main_taTests(), gopurs_runtime.Value{})
	})
}

func Get_Main_eqM() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_eqM)
}

func Get_Main_maTests() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M0", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}))), Get_Data_Show_showIntImpl(), Get_Main_m0L()), Get_Main_m0R()).IntVal) != (0)))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M1", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}))), Get_Data_Show_showIntImpl(), gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}), gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M2", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}))), Get_Data_Show_showIntImpl(), Get_Main_m2L()), Get_Main_m2R()).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M3", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}))), Get_Data_Show_showIntImpl(), gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Main_recordValueL()}))}), gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Main_recordValueR()}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M4", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}))), Get_Data_Show_showIntImpl(), Get_Main_m4L()), Get_Main_m4R()).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M5", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}))), Get_Data_Show_showIntImpl(), Get_Main_m5L()), Get_Main_m5R()).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		return gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M6", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}))), Get_Data_Show_showIntImpl(), Get_Main_m6L()), Get_Main_m6R()).IntVal) != (0)), gopurs_runtime.Value{})
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_0_0 := gopurs_runtime.Apply(Get_Main_maTests(), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		_dollar___unused_1_1 := gopurs_runtime.Apply(Get_Main_funTests(), gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_T[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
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

type Constructor_Main_Fun3[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Fun2[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Fun1[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

func Call_Main_functorFun3(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
	map21_1_0 := Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0))
	map22_2_1 := Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0))
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_3 gopurs_runtime.Value) gopurs_runtime.Value {
		map23_4_2 := gopurs_runtime.Apply(map22_2_1, f_3)
		map24_5_3 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_3)
		map25_6_4 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(m_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0, gopurs_runtime.Apply(map24_5_3, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V1)}))}
		}))
		return gopurs_runtime.Func(func(m_7 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_8_5 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(map21_1_0, gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(v1_8 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.RecordUpdate1(v1_8, "nested", gopurs_runtime.RecordSetDict(gopurs_runtime.RecordGet(v1_8, "nested"), []string{"a", "fa", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Apply(f_3, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_8, "nested"), "a")), gopurs_runtime.Apply(map23_4_2, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_8, "nested"), "fa")), gopurs_runtime.Apply(map25_6_4, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_8, "nested"), "recursiveA")), gopurs_runtime.Apply(map24_5_3, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_8, "nested"), "zArrayA"))}))
			}))))
			return gopurs_runtime.Func(func(x_9 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(__local_var_8_5, gopurs_runtime.Apply(m_7, x_9))
			})
		})
	})}))}
}

func Call_Main_functorM(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
	map21_1_0 := Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0))
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_2 gopurs_runtime.Value) gopurs_runtime.Value {
		map22_3_1 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_2)
		map23_4_2 := gopurs_runtime.Apply(map21_1_0, f_2)
		_ = map23_4_2
		map24_5_3 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(m_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0, gopurs_runtime.Apply(map22_3_1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V1)}))}
		}))
		_ = map24_5_3
		map25_6_4 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), map22_3_1))
		_ = map25_6_4
		return gopurs_runtime.Func(func(m_7 gopurs_runtime.Value) gopurs_runtime.Value {
			if m_7.Type == 9 {
				switch m_7.IntVal {
				case 3852365315:
					return gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(f_2, (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0), gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_3_1, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V1)))}))}
				case 769986722:
					return m_7
				case 2727978561:
					return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(map23_4_2, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0)}))}
				case 1830062304:
					return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordSetDict((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, []string{"a", "fa", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Apply(f_2, gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, "a")), gopurs_runtime.Apply(map23_4_2, gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, "fa")), gopurs_runtime.Apply(map24_5_3, gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, "recursiveA")), gopurs_runtime.Apply(map22_3_1, gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, "zArrayA"))})}))}
				case 3190619783:
					return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate1((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, "nested", gopurs_runtime.RecordSetDict(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, "nested"), []string{"a", "fa", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Apply(f_2, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, "nested"), "a")), gopurs_runtime.Apply(map23_4_2, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, "nested"), "fa")), gopurs_runtime.Apply(map24_5_3, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, "nested"), "recursiveA")), gopurs_runtime.Apply(map22_3_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, "nested"), "zArrayA"))}))}))}
				case 108241190:
					return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, gopurs_runtime.Apply(f_2, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V1), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_3_1, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V3))), gopurs_runtime.Apply(map23_4_2, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V5, gopurs_runtime.RecordSetDict((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V6, []string{"a", "fa", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Apply(f_2, gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V6, "a")), gopurs_runtime.Apply(map23_4_2, gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V6, "fa")), gopurs_runtime.Apply(map24_5_3, gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V6, "recursiveA")), gopurs_runtime.Apply(map22_3_1, gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V6, "zArrayA"))}), gopurs_runtime.RecordUpdate1((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7, "nested", gopurs_runtime.RecordSetDict(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7, "nested"), []string{"a", "fa", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Apply(f_2, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7, "nested"), "a")), gopurs_runtime.Apply(map23_4_2, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7, "nested"), "fa")), gopurs_runtime.Apply(map24_5_3, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7, "nested"), "recursiveA")), gopurs_runtime.Apply(map22_3_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7, "nested"), "zArrayA"))}))}))}
				case 2066233029:
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
						arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map25_6_4, func() gopurs_runtime.Value {
							arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0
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
		})
	})}))}
}

func Call_Main_eqM(dictEq1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	eq11_1_0 := Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dictEq1_0))
	_ = eq11_1_0
	eq12_2_1 := gopurs_runtime.Apply(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dictEq1_0)), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	_ = eq12_2_1
	return gopurs_runtime.Func(func(dictEq_3 gopurs_runtime.Value) gopurs_runtime.Value {
		var __local_var_4_2 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(dictEq_3))
		_ = __local_var_4_2
		eq13_5_3 := gopurs_runtime.Apply(eq11_1_0, dictEq_3)
		_ = eq13_5_3
		eqArray2_6_4 := Call_Data_Eq_eqArray(dictEq_3)
		_ = eqArray2_6_4
		var __local_var_7_5 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Tuple_eqTuple(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, eqArray2_6_4)))
		_ = __local_var_7_5
		return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_8 gopurs_runtime.Value, y_9 gopurs_runtime.Value) gopurs_runtime.Value {
			if x_8.Type == 9 {
				switch x_8.IntVal {
				case 3852365315:
					return gopurs_runtime.Bool((y_9.Type == 9 && y_9.IntVal == 3852365315) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_3, "eq"), (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply2(__local_var_4_2.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V1)).IntVal) != (0))))
				case 769986722:
					return gopurs_runtime.Bool((y_9.Type == 9 && y_9.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0)))
				case 2727978561:
					return gopurs_runtime.Bool((y_9.Type == 9 && y_9.IntVal == 2727978561) && ((gopurs_runtime.Apply2(eq13_5_3, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0).IntVal) != (0)))
				case 1830062304:
					var __t_and_9 bool = false
					if y_9.Type == 9 && y_9.IntVal == 1830062304 {
						var __t_and_8 bool = false
						if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_3, "eq"), gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "a"), gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "a")).IntVal) != (0) {
							arrayEq_arg_6 := gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "arrayIgnore")
							_ = arrayEq_arg_6
							arrayEq_arg_7 := gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "arrayIgnore")
							_ = arrayEq_arg_7
							__t_and_8 = func() bool {
								arrayEq_leftValue := arrayEq_arg_6
								arrayEq_rightValue := arrayEq_arg_7
								if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
									return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
								} else {
									return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								}
								return true
							}()
						}
						__t_and_9 = (((((__t_and_8) && ((gopurs_runtime.Apply2(eq12_2_1, gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "fIgnore"), gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "fIgnore")).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_5_3, gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "fa"), gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "fa")).IntVal) != (0))) && ((gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "ignore").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "ignore").IntVal))) && ((gopurs_runtime.Apply2(__local_var_7_5.V0, gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "recursiveA"), gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "recursiveA")).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_4_2.V0, gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "zArrayA"), gopurs_runtime.RecordGet((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "zArrayA")).IntVal) != (0))
					}
					return gopurs_runtime.Bool(__t_and_9)
				case 3190619783:
					var __t_and_13 bool = false
					if y_9.Type == 9 && y_9.IntVal == 3190619783 {
						var __t_and_12 bool = false
						if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "nested"), "a"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "nested"), "a")).IntVal) != (0) {
							arrayEq_arg_10 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "nested"), "arrayIgnore")
							_ = arrayEq_arg_10
							arrayEq_arg_11 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "nested"), "arrayIgnore")
							_ = arrayEq_arg_11
							__t_and_12 = func() bool {
								arrayEq_leftValue := arrayEq_arg_10
								arrayEq_rightValue := arrayEq_arg_11
								if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
									return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
								} else {
									return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								}
								return true
							}()
						}
						__t_and_13 = (((((__t_and_12) && ((gopurs_runtime.Apply2(eq12_2_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "nested"), "fIgnore")).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_5_3, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "nested"), "fa")).IntVal) != (0))) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "nested"), "ignore").IntVal))) && ((gopurs_runtime.Apply2(__local_var_7_5.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "nested"), "recursiveA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "nested"), "recursiveA")).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_4_2.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0, "nested"), "zArrayA")).IntVal) != (0))
					}
					return gopurs_runtime.Bool(__t_and_13)
				case 108241190:
					var __t_and_25 bool = false
					if y_9.Type == 9 && y_9.IntVal == 108241190 {
						var __t_and_16 bool = false
						if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_3, "eq"), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V1).IntVal) != (0)) {
							arrayEq_arg_14 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V2
							_ = arrayEq_arg_14
							arrayEq_arg_15 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V2
							_ = arrayEq_arg_15
							__t_and_16 = func() bool {
								arrayEq_leftValue := arrayEq_arg_14
								arrayEq_rightValue := arrayEq_arg_15
								arrayEq_left_16 := arrayEq_leftValue
								_ = arrayEq_left_16
								arrayEq_right_16 := arrayEq_rightValue
								_ = arrayEq_right_16
								return gopurs_runtime.EqualIntArray(arrayEq_left_16, arrayEq_right_16)
								return true
							}()
						}
						var __t_and_20 bool = false
						if (((__t_and_16) && ((gopurs_runtime.Apply2(__local_var_4_2.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_5_3, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq12_2_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V5).IntVal) != (0)) {
							var __t_and_19 bool = false
							if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_3, "eq"), gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V6, "a"), gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V6, "a")).IntVal) != (0) {
								arrayEq_arg_17 := gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V6, "arrayIgnore")
								_ = arrayEq_arg_17
								arrayEq_arg_18 := gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V6, "arrayIgnore")
								_ = arrayEq_arg_18
								__t_and_19 = func() bool {
									arrayEq_leftValue := arrayEq_arg_17
									arrayEq_rightValue := arrayEq_arg_18
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
									return true
								}()
							}
							__t_and_20 = (((((__t_and_19) && ((gopurs_runtime.Apply2(eq12_2_1, gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V6, "fIgnore"), gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V6, "fIgnore")).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_5_3, gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V6, "fa"), gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V6, "fa")).IntVal) != (0))) && ((gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V6, "ignore").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V6, "ignore").IntVal))) && ((gopurs_runtime.Apply2(__local_var_7_5.V0, gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V6, "recursiveA"), gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V6, "recursiveA")).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_4_2.V0, gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V6, "zArrayA"), gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V6, "zArrayA")).IntVal) != (0))
						}
						var __t_and_24 bool = false
						if __t_and_20 {
							var __t_and_23 bool = false
							if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V7, "nested"), "a"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V7, "nested"), "a")).IntVal) != (0) {
								arrayEq_arg_21 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V7, "nested"), "arrayIgnore")
								_ = arrayEq_arg_21
								arrayEq_arg_22 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V7, "nested"), "arrayIgnore")
								_ = arrayEq_arg_22
								__t_and_23 = func() bool {
									arrayEq_leftValue := arrayEq_arg_21
									arrayEq_rightValue := arrayEq_arg_22
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
									return true
								}()
							}
							__t_and_24 = (((((__t_and_23) && ((gopurs_runtime.Apply2(eq12_2_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V7, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V7, "nested"), "fIgnore")).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_5_3, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V7, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V7, "nested"), "fa")).IntVal) != (0))) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V7, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V7, "nested"), "ignore").IntVal))) && ((gopurs_runtime.Apply2(__local_var_7_5.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V7, "nested"), "recursiveA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V7, "nested"), "recursiveA")).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_4_2.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V7, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V7, "nested"), "zArrayA")).IntVal) != (0))
						}
						__t_and_25 = __t_and_24
					}
					return gopurs_runtime.Bool(__t_and_25)
				}
			}
			{
				return gopurs_runtime.Bool((x_8.Type == 9 && x_8.IntVal == 2066233029) && ((y_9.Type == 9 && y_9.IntVal == 2066233029) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(eqArray2_6_4)), "eq"), func() gopurs_runtime.Value {
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0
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
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0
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
	})
}
