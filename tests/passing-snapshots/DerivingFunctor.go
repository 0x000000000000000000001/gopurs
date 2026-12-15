package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1615181700 = struct {
	P_nested GRec_Main_2333658174
}

type GRec_Main_2033327781 = struct {
	P_a           string
	P_arrayIgnore []int64
	P_empty       struct{}
	P_fIgnore     []int64
	P_fa          []string
	P_ignore      int64
	P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []string]
	P_zArrayA     []string
}

type GRec_Main_2333658174 = struct {
	P_a           gopurs_runtime.Value
	P_arrayIgnore []int64
	P_empty       struct{}
	P_fIgnore     gopurs_runtime.Value
	P_fa          gopurs_runtime.Value
	P_ignore      int64
	P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
	P_zArrayA     []gopurs_runtime.Value
}

type GRec_Main_2937441285 = struct {
	P_a           int64
	P_arrayIgnore []int64
	P_empty       struct{}
	P_fIgnore     []int64
	P_fa          []int64
	P_ignore      int64
	P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []int64]
	P_zArrayA     []int64
}

type GRec_Main_4067345895 = struct {
	P_a           string
	P_arrayIgnore []int64
	P_empty       struct{}
	P_fIgnore     gopurs_runtime.Value
	P_fa          []gopurs_runtime.Value
	P_ignore      int64
	P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
	P_zArrayA     []gopurs_runtime.Value
}

type GRec_Main_799729626 = struct {
	P_a           string
	P_arrayIgnore []int64
	P_empty       struct{}
	P_fIgnore     []int64
	P_fa          []gopurs_runtime.Value
	P_ignore      int64
	P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
	P_zArrayA     []gopurs_runtime.Value
}

func Get_Main_show() gopurs_runtime.Value {
	return Get_Data_Show_showIntImpl()
}

var cache_Main_eqRec gopurs_runtime.Value
var once_Main_eqRec sync.Once

func Get_Main_eqRec() gopurs_runtime.Value {
	once_Main_eqRec.Do(func() {
		cache_Main_eqRec = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main_eqRec
}

var cache_Main_eqRowCons gopurs_runtime.Value
var once_Main_eqRowCons sync.Once

func Get_Main_eqRowCons() gopurs_runtime.Value {
	once_Main_eqRowCons.Do(func() {
		cache_Main_eqRowCons = gopurs_runtime.Apply2(Get_Data_Eq_eqRowCons(), Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{})
	})
	return cache_Main_eqRowCons
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main_eqArray
}

func Get_Main_eqTuple() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_eqTuple)
}

var cache_Main_eqArray1 gopurs_runtime.Value
var once_Main_eqArray1 sync.Once

func Get_Main_eqArray1() gopurs_runtime.Value {
	once_Main_eqArray1.Do(func() {
		cache_Main_eqArray1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray1
}

var cache_Main_eqArray2 gopurs_runtime.Value
var once_Main_eqArray2 sync.Once

func Get_Main_eqArray2() gopurs_runtime.Value {
	once_Main_eqArray2.Do(func() {
		cache_Main_eqArray2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray2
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
		return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, UnboxRec_Main_2333658174(value0)}))}
	})
}

func Get_Main_M4() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() struct {
			P_nested struct {
				P_a           gopurs_runtime.Value
				P_arrayIgnore []int64
				P_empty       struct {
				}
				P_fIgnore    gopurs_runtime.Value
				P_fa         gopurs_runtime.Value
				P_ignore     int64
				P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
				P_zArrayA    []gopurs_runtime.Value
			}
		} {
			orig := value0
			_ = orig
			clone := struct {
				P_nested struct {
					P_a           gopurs_runtime.Value
					P_arrayIgnore []int64
					P_empty       struct {
					}
					P_fIgnore    gopurs_runtime.Value
					P_fa         gopurs_runtime.Value
					P_ignore     int64
					P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
					P_zArrayA    []gopurs_runtime.Value
				}
			}{}
			clone.P_nested = UnboxRec_Main_2333658174(gopurs_runtime.RecordGet(orig, "nested"))
			return clone
		}()}))}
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
									return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1, gopurs_runtime.UnboxIntArray(value2), gopurs_runtime.ArrayValues(value3), value4, value5, UnboxRec_Main_2333658174(value6), func() struct {
										P_nested struct {
											P_a           gopurs_runtime.Value
											P_arrayIgnore []int64
											P_empty       struct {
											}
											P_fIgnore    gopurs_runtime.Value
											P_fa         gopurs_runtime.Value
											P_ignore     int64
											P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
											P_zArrayA    []gopurs_runtime.Value
										}
									} {
										orig := value7
										_ = orig
										clone := struct {
											P_nested struct {
												P_a           gopurs_runtime.Value
												P_arrayIgnore []int64
												P_empty       struct {
												}
												P_fIgnore    gopurs_runtime.Value
												P_fa         gopurs_runtime.Value
												P_ignore     int64
												P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
												P_zArrayA    []gopurs_runtime.Value
											}
										}{}
										clone.P_nested = UnboxRec_Main_2333658174(gopurs_runtime.RecordGet(orig, "nested"))
										return clone
									}()}))}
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
		cache_Main_functorFun2 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_2_0 := gopurs_runtime.Apply(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_0)))
			return gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Apply(m_1, x_3))
			})
		})}))}
	})
	return cache_Main_functorFun2
}

var cache_Main_functorFun1 gopurs_runtime.Value
var once_Main_functorFun1 sync.Once

func Get_Main_functorFun1() gopurs_runtime.Value {
	once_Main_functorFun1.Do(func() {
		cache_Main_functorFun1 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_3_0 := gopurs_runtime.Apply(m_1, x_2)
				return gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(f_0, gopurs_runtime.Apply(__local_var_3_0, x_4))
				})
			})
		})}))}
	})
	return cache_Main_functorFun1
}

var cache_Main_recordValueR gopurs_runtime.Value
var once_Main_recordValueR sync.Once

func Get_Main_recordValueR() gopurs_runtime.Value {
	once_Main_recordValueR.Do(func() {
		cache_Main_recordValueR = BoxRec_Main_2033327781(GRec_Main_2033327781{"71", []int64{int64(92), int64(93)}, struct{}{}, []int64{int64(94)}, []string{"73"}, int64(91), []*Constructor_Data_Tuple_Tuple[int64, []string]{(&Constructor_Data_Tuple_Tuple[int64, []string]{1, int64(1), []string{"1"}}), (&Constructor_Data_Tuple_Tuple[int64, []string]{1, int64(2), []string{"2"}})}, []string{"72"}})
	})
	return cache_Main_recordValueR
}

var cache_Main_recordValueL gopurs_runtime.Value
var once_Main_recordValueL sync.Once

func Get_Main_recordValueL() gopurs_runtime.Value {
	once_Main_recordValueL.Do(func() {
		cache_Main_recordValueL = BoxRec_Main_2937441285(GRec_Main_2937441285{int64(71), []int64{int64(92), int64(93)}, struct{}{}, []int64{int64(94)}, []int64{int64(73)}, int64(91), []*Constructor_Data_Tuple_Tuple[int64, []int64]{(&Constructor_Data_Tuple_Tuple[int64, []int64]{1, int64(1), []int64{int64(1)}}), (&Constructor_Data_Tuple_Tuple[int64, []int64]{1, int64(2), []int64{int64(2)}})}, []int64{int64(72)}})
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
		cache_Main_m5R = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.StrWithCodeUnits("1", 1), []int64{int64(2), int64(3)}, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"3", "4"})), gopurs_runtime.StringArray([]string{"5", "6"}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR())), GRec_Main_1615181700{func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}}))}
	})
	return cache_Main_m5R
}

var cache_Main_m5L gopurs_runtime.Value
var once_Main_m5L sync.Once

func Get_Main_m5L() gopurs_runtime.Value {
	once_Main_m5L.Do(func() {
		cache_Main_m5L = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.Int(int64(1)), []int64{int64(2), int64(3)}, gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{int64(3), int64(4)})), gopurs_runtime.IntArray([]int64{int64(5), int64(6)}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL())), GRec_Main_1615181700{func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL()))}}))}
	})
	return cache_Main_m5L
}

var cache_Main_m4R gopurs_runtime.Value
var once_Main_m4R sync.Once

func Get_Main_m4R() gopurs_runtime.Value {
	once_Main_m4R.Do(func() {
		cache_Main_m4R = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}}))}
	})
	return cache_Main_m4R
}

var cache_Main_m4L gopurs_runtime.Value
var once_Main_m4L sync.Once

func Get_Main_m4L() gopurs_runtime.Value {
	once_Main_m4L.Do(func() {
		cache_Main_m4L = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL()))}}))}
	})
	return cache_Main_m4L
}

var cache_Main_m3R gopurs_runtime.Value
var once_Main_m3R sync.Once

func Get_Main_m3R() gopurs_runtime.Value {
	once_Main_m3R.Do(func() {
		cache_Main_m3R = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}))}
	})
	return cache_Main_m3R
}

var cache_Main_m3L gopurs_runtime.Value
var once_Main_m3L sync.Once

func Get_Main_m3L() gopurs_runtime.Value {
	once_Main_m3L.Do(func() {
		cache_Main_m3L = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL()))}))}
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
		cache_Main_taTests = gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map show T", 10), gopurs_runtime.Bool((Data_Show_ShowIntImpl(int64(42))) == ("42")))
	})
	return cache_Main_taTests
}

func Get_Main_functorM() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_functorM)
}

var cache_Main_functorM1 gopurs_runtime.Value
var once_Main_functorM1 sync.Once

func Get_Main_functorM1() gopurs_runtime.Value {
	once_Main_functorM1.Do(func() {
		cache_Main_functorM1 = Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))})
	})
	return cache_Main_functorM1
}

var cache_Main_f3Test gopurs_runtime.Value
var once_Main_f3Test sync.Once

func Get_Main_f3Test() gopurs_runtime.Value {
	once_Main_f3Test.Do(func() {
		cache_Main_f3Test = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_0_0
			var __local_var_1_2 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_1_2
			__local_var_1_1 := Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
				orig := struct {
					P_eq gopurs_runtime.Value
				}{gopurs_runtime.Func2(func(x_2 gopurs_runtime.Value, y_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_2.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_3.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(__local_var_1_2.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_2.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_3.UnsafePtr).V1).IntVal) != (0)))
				})}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
			}())
			_ = __local_var_1_1
			var __local_var_2_3 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_2_3
			__local_var_3_4 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray2()))
			_ = __local_var_3_4
			__local_var_4_5 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray2()))
			_ = __local_var_4_5
			__native_fn_14 := func(v1_0 GRec_Main_1615181700) gopurs_runtime.Value {
				arrayIntrinsic_arg_6 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_6
				arrayIntrinsic_arg_7 := v1_0.P_nested.P_fa
				_ = arrayIntrinsic_arg_7
				arrayIntrinsic_arg_10 := func(m_1 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_8 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_8
					arrayIntrinsic_arg_9 := (m_1).V1
					_ = arrayIntrinsic_arg_9
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_1).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap10 := arrayIntrinsic_arg_9
						_ = arr_val_arrayMap10
						arr_go_arrayMap10 := arr_val_arrayMap10
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
						}
						return res_go_arrayMap10
					}())})
				}
				_ = arrayIntrinsic_arg_10
				arrayIntrinsic_arg_11 := v1_0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_11
				arrayIntrinsic_arg_12 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_12
				arrayIntrinsic_arg_13 := v1_0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_13
				return func() gopurs_runtime.Value {
					orig := func() struct {
						P_nested struct {
							P_a           gopurs_runtime.Value
							P_arrayIgnore []int64
							P_empty       struct{}
							P_fIgnore     gopurs_runtime.Value
							P_fa          gopurs_runtime.Value
							P_ignore      int64
							P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
							P_zArrayA     []gopurs_runtime.Value
						}
					} {
						clone := v1_0
						clone.P_nested.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl(v1_0.P_nested.P_a.IntVal))
						clone.P_nested.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap8 := arrayIntrinsic_arg_7
							_ = arr_val_arrayMap8
							arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
							_ = arr_go_arrayMap8
							res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
							for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
								res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
							}
							return res_go_arrayMap8
						}())
						clone.P_nested.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap8 := arrayIntrinsic_arg_11
							_ = arr_val_arrayMap8
							arr_go_arrayMap8 := arr_val_arrayMap8
							_ = arr_go_arrayMap8
							res_go_arrayMap8 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap8))
							for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
								res_go_arrayMap8[i_arrayMap8] = arrayIntrinsic_arg_10(v_arrayMap8)
							}
							return res_go_arrayMap8
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap8 := arrayIntrinsic_arg_13
							_ = arr_val_arrayMap8
							arr_go_arrayMap8 := arr_val_arrayMap8
							_ = arr_go_arrayMap8
							res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
							for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
								res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
							}
							return res_go_arrayMap8
						}()))
						return clone
					}()
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2333658174(orig.P_nested))
				}()
			}
			arrayIntrinsic_arg_15 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_0 gopurs_runtime.Value) gopurs_runtime.Value {
				return __native_fn_14(func() struct {
					P_nested struct {
						P_a           gopurs_runtime.Value
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA    []gopurs_runtime.Value
					}
				} {
					orig := v1_0
					_ = orig
					clone := struct {
						P_nested struct {
							P_a           gopurs_runtime.Value
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
							P_zArrayA    []gopurs_runtime.Value
						}
					}{}
					clone.P_nested = UnboxRec_Main_2333658174(gopurs_runtime.RecordGet(orig, "nested"))
					return clone
				}())
			}), __native_fn_14)))
			_ = arrayIntrinsic_arg_15
			arrayIntrinsic_arg_16 := [][][]struct {
				P_nested struct {
					P_a           int64
					P_arrayIgnore []int64
					P_empty       struct {
					}
					P_fIgnore    []int64
					P_fa         []int64
					P_ignore     int64
					P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []int64]
					P_zArrayA    []int64
				}
			}{[][]struct {
				P_nested struct {
					P_a           int64
					P_arrayIgnore []int64
					P_empty       struct {
					}
					P_fIgnore    []int64
					P_fa         []int64
					P_ignore     int64
					P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []int64]
					P_zArrayA    []int64
				}
			}{[]struct {
				P_nested struct {
					P_a           int64
					P_arrayIgnore []int64
					P_empty       struct {
					}
					P_fIgnore    []int64
					P_fa         []int64
					P_ignore     int64
					P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []int64]
					P_zArrayA    []int64
				}
			}{struct {
				P_nested struct {
					P_a           int64
					P_arrayIgnore []int64
					P_empty       struct{}
					P_fIgnore     []int64
					P_fa          []int64
					P_ignore      int64
					P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []int64]
					P_zArrayA     []int64
				}
			}{UnboxRec_Main_2937441285(Get_Main_recordValueL())}}}}
			_ = arrayIntrinsic_arg_16
			return gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - Fun3", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
				orig := struct {
					P_eq gopurs_runtime.Value
				}{gopurs_runtime.Func2(func(ra_5 gopurs_runtime.Value, rb_6 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_4_5.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_3_4.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_2_3.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "recursiveA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "zArrayA")).IntVal) != (0))))))))
				})}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
			}()))), "eq"), func() gopurs_runtime.Value {
				arr := func() [][][]struct {
					P_nested struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    []int64
						P_fa         []string
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []string]
						P_zArrayA    []string
					}
				} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap2 := arrayIntrinsic_arg_16
						_ = arr_val_arrayMap2
						arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
						arr_go_arrayMap2 := arr_val_arrayMap2
						_ = arr_go_arrayMap2
						res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
						for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
							res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, func() gopurs_runtime.Value {
								arr := v_arrayMap2
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = func() gopurs_runtime.Value {
										arr := v
										boxed := make([]gopurs_runtime.Value, len(arr))
										for i, v := range arr {
											boxed[i] = func() gopurs_runtime.Value {
												orig := v
												_ = orig
												return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2937441285(orig.P_nested))
											}()
										}
										return gopurs_runtime.Array(boxed)
									}()
								}
								return gopurs_runtime.Array(boxed)
							}())
						}
						return res_go_arrayMap2
					}()))
					unboxed := make([][][]struct {
						P_nested struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    []int64
							P_fa         []string
							P_ignore     int64
							P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []string]
							P_zArrayA    []string
						}
					}, len(arr))
					for i, v := range arr {
						unboxed[i] = func() [][]struct {
							P_nested struct {
								P_a           string
								P_arrayIgnore []int64
								P_empty       struct {
								}
								P_fIgnore    []int64
								P_fa         []string
								P_ignore     int64
								P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []string]
								P_zArrayA    []string
							}
						} {
							arr := gopurs_runtime.ArrayValues(v)
							unboxed := make([][]struct {
								P_nested struct {
									P_a           string
									P_arrayIgnore []int64
									P_empty       struct {
									}
									P_fIgnore    []int64
									P_fa         []string
									P_ignore     int64
									P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []string]
									P_zArrayA    []string
								}
							}, len(arr))
							for i, v := range arr {
								unboxed[i] = func() []struct {
									P_nested struct {
										P_a           string
										P_arrayIgnore []int64
										P_empty       struct {
										}
										P_fIgnore    []int64
										P_fa         []string
										P_ignore     int64
										P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []string]
										P_zArrayA    []string
									}
								} {
									arr := gopurs_runtime.ArrayValues(v)
									unboxed := make([]struct {
										P_nested struct {
											P_a           string
											P_arrayIgnore []int64
											P_empty       struct {
											}
											P_fIgnore    []int64
											P_fa         []string
											P_ignore     int64
											P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []string]
											P_zArrayA    []string
										}
									}, len(arr))
									for i, v := range arr {
										unboxed[i] = func() struct {
											P_nested struct {
												P_a           string
												P_arrayIgnore []int64
												P_empty       struct {
												}
												P_fIgnore    []int64
												P_fa         []string
												P_ignore     int64
												P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []string]
												P_zArrayA    []string
											}
										} {
											orig := v
											_ = orig
											clone := struct {
												P_nested struct {
													P_a           string
													P_arrayIgnore []int64
													P_empty       struct {
													}
													P_fIgnore    []int64
													P_fa         []string
													P_ignore     int64
													P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []string]
													P_zArrayA    []string
												}
											}{}
											clone.P_nested = UnboxRec_Main_2033327781(gopurs_runtime.RecordGet(orig, "nested"))
											return clone
										}()
									}
									return unboxed
								}()
							}
							return unboxed
						}()
					}
					return unboxed
				}()
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = func() gopurs_runtime.Value {
						arr := v
						boxed := make([]gopurs_runtime.Value, len(arr))
						for i, v := range arr {
							boxed[i] = func() gopurs_runtime.Value {
								arr := v
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = func() gopurs_runtime.Value {
										orig := v
										_ = orig
										return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2033327781(orig.P_nested))
									}()
								}
								return gopurs_runtime.Array(boxed)
							}()
						}
						return gopurs_runtime.Array(boxed)
					}()
				}
				return gopurs_runtime.Array(boxed)
			}(), func() gopurs_runtime.Value {
				arr := [][][]struct {
					P_nested struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    []int64
						P_fa         []string
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []string]
						P_zArrayA    []string
					}
				}{[][]struct {
					P_nested struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    []int64
						P_fa         []string
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []string]
						P_zArrayA    []string
					}
				}{[]struct {
					P_nested struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    []int64
						P_fa         []string
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []string]
						P_zArrayA    []string
					}
				}{struct {
					P_nested struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct{}
						P_fIgnore     []int64
						P_fa          []string
						P_ignore      int64
						P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []string]
						P_zArrayA     []string
					}
				}{UnboxRec_Main_2033327781(Get_Main_recordValueR())}}}}
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = func() gopurs_runtime.Value {
						arr := v
						boxed := make([]gopurs_runtime.Value, len(arr))
						for i, v := range arr {
							boxed[i] = func() gopurs_runtime.Value {
								arr := v
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = func() gopurs_runtime.Value {
										orig := v
										_ = orig
										return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2033327781(orig.P_nested))
									}()
								}
								return gopurs_runtime.Array(boxed)
							}()
						}
						return gopurs_runtime.Array(boxed)
					}()
				}
				return gopurs_runtime.Array(boxed)
			}()).IntVal) != (0)))
		}()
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
			arrayIntrinsic_arg_2 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := [][]int64{[]int64{int64(3)}}
			_ = arrayIntrinsic_arg_3
			return gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - Fun2", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()).V0, func() gopurs_runtime.Value {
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

var cache_Main_f1Test gopurs_runtime.Value
var once_Main_f1Test sync.Once

func Get_Main_f1Test() gopurs_runtime.Value {
	once_Main_f1Test.Do(func() {
		cache_Main_f1Test = gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - Fun1", 10), gopurs_runtime.Bool((Data_Show_ShowIntImpl(int64(3))) == (Data_Show_ShowIntImpl(int64(3)))))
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
	return gopurs_runtime.Func2(Call_Main_eqM)
}

var cache_Main_eqM1 gopurs_runtime.Value
var once_Main_eqM1 sync.Once

func Get_Main_eqM1() gopurs_runtime.Value {
	once_Main_eqM1.Do(func() {
		cache_Main_eqM1 = Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main_eqM1
}

//go:noinline
func Get_Main_maTests() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "map - M0"
		_ = __ffi_effect_arg_1
		var __t51 gopurs_runtime.Value
		{
			var __t_tag_2 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_2
			if __t_tag_2.Type == 9 && __t_tag_2.IntVal == 3852365315 {
				arrayIntrinsic_arg_3 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_3
				arrayIntrinsic_arg_4 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V1
				_ = arrayIntrinsic_arg_4
				__t51 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap4 := arrayIntrinsic_arg_4
					_ = arr_val_arrayMap4
					arr_go_arrayMap4 := arr_val_arrayMap4
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]string, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = Data_Show_ShowIntImpl(v_arrayMap4.IntVal)
					}
					return res_go_arrayMap4
				}()))}))}
				goto end_branch_51
			}
		}
		{
			var __t_tag_5 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_5
			if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 769986722 {
				__t51 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0}))}
				goto end_branch_51
			}
		}
		{
			var __t_tag_6 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_6
			if __t_tag_6.Type == 9 && __t_tag_6.IntVal == 2727978561 {
				arrayIntrinsic_arg_7 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_7
				arrayIntrinsic_arg_8 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_8
				__t51 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap4 := arrayIntrinsic_arg_8
					_ = arr_val_arrayMap4
					arr_go_arrayMap4 := gopurs_runtime.ArrayValues(arr_val_arrayMap4)
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]string, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = Data_Show_ShowIntImpl(v_arrayMap4.IntVal)
					}
					return res_go_arrayMap4
				}())}))}
				goto end_branch_51
			}
		}
		{
			var __t_tag_9 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_9
			if __t_tag_9.Type == 9 && __t_tag_9.IntVal == 1830062304 {
				arrayIntrinsic_arg_10 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_10
				arrayIntrinsic_arg_11 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_fa
				_ = arrayIntrinsic_arg_11
				arrayIntrinsic_arg_14 := func(m_0 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_12 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_12
					arrayIntrinsic_arg_13 := (m_0).V1
					_ = arrayIntrinsic_arg_13
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_0).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap7 := arrayIntrinsic_arg_13
						_ = arr_val_arrayMap7
						arr_go_arrayMap7 := arr_val_arrayMap7
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7.IntVal)
						}
						return res_go_arrayMap7
					}())})
				}
				_ = arrayIntrinsic_arg_14
				arrayIntrinsic_arg_15 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_15
				arrayIntrinsic_arg_16 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_16
				arrayIntrinsic_arg_17 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_17
				__t51 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
					return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
				}(func() GRec_Main_4067345895 {
					originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         []gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA    []gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_empty = originalRecord.P_empty
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_a.IntVal)
					clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap5 := arrayIntrinsic_arg_11
						_ = arr_val_arrayMap5
						arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]string, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = Data_Show_ShowIntImpl(v_arrayMap5.IntVal)
						}
						return res_go_arrayMap5
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap5 := arrayIntrinsic_arg_15
						_ = arr_val_arrayMap5
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_14(v_arrayMap5)
						}
						return res_go_arrayMap5
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap5 := arrayIntrinsic_arg_17
						_ = arr_val_arrayMap5
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]string, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = Data_Show_ShowIntImpl(v_arrayMap5.IntVal)
						}
						return res_go_arrayMap5
					}()))
					return clone
				}())}))}
				goto end_branch_51
			}
		}
		{
			var __t_tag_18 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_18
			if __t_tag_18.Type == 9 && __t_tag_18.IntVal == 3190619783 {
				arrayIntrinsic_arg_19 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_20 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_fa
				_ = arrayIntrinsic_arg_20
				arrayIntrinsic_arg_23 := func(m_0 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_21 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_21
					arrayIntrinsic_arg_22 := (m_0).V1
					_ = arrayIntrinsic_arg_22
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_0).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap8 := arrayIntrinsic_arg_22
						_ = arr_val_arrayMap8
						arr_go_arrayMap8 := arr_val_arrayMap8
						_ = arr_go_arrayMap8
						res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
						for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
							res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
						}
						return res_go_arrayMap8
					}())})
				}
				_ = arrayIntrinsic_arg_23
				arrayIntrinsic_arg_24 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_24
				arrayIntrinsic_arg_25 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_25
				arrayIntrinsic_arg_26 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_26
				__t51 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap6 := arrayIntrinsic_arg_20
							_ = arr_val_arrayMap6
							arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
							}
							return res_go_arrayMap6
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap6 := arrayIntrinsic_arg_24
							_ = arr_val_arrayMap6
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_23(v_arrayMap6)
							}
							return res_go_arrayMap6
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap6 := arrayIntrinsic_arg_26
							_ = arr_val_arrayMap6
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
							}
							return res_go_arrayMap6
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_51
			}
		}
		{
			var __t_tag_27 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_27
			if __t_tag_27.Type == 9 && __t_tag_27.IntVal == 108241190 {
				arrayIntrinsic_arg_28 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_28
				arrayIntrinsic_arg_29 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V3
				_ = arrayIntrinsic_arg_29
				arrayIntrinsic_arg_30 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_30
				arrayIntrinsic_arg_31 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V4
				_ = arrayIntrinsic_arg_31
				arrayIntrinsic_arg_32 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_32
				arrayIntrinsic_arg_33 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_fa
				_ = arrayIntrinsic_arg_33
				arrayIntrinsic_arg_36 := func(m_0 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_34 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_34
					arrayIntrinsic_arg_35 := (m_0).V1
					_ = arrayIntrinsic_arg_35
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_0).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap7 := arrayIntrinsic_arg_35
						_ = arr_val_arrayMap7
						arr_go_arrayMap7 := arr_val_arrayMap7
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7.IntVal)
						}
						return res_go_arrayMap7
					}())})
				}
				_ = arrayIntrinsic_arg_36
				arrayIntrinsic_arg_37 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_37
				arrayIntrinsic_arg_38 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_38
				arrayIntrinsic_arg_39 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_39
				arrayIntrinsic_arg_40 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_40
				arrayIntrinsic_arg_41 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_fa
				_ = arrayIntrinsic_arg_41
				arrayIntrinsic_arg_44 := func(m_0 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_42 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_42
					arrayIntrinsic_arg_43 := (m_0).V1
					_ = arrayIntrinsic_arg_43
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_0).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap8 := arrayIntrinsic_arg_43
						_ = arr_val_arrayMap8
						arr_go_arrayMap8 := arr_val_arrayMap8
						_ = arr_go_arrayMap8
						res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
						for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
							res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
						}
						return res_go_arrayMap8
					}())})
				}
				_ = arrayIntrinsic_arg_44
				arrayIntrinsic_arg_45 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_45
				arrayIntrinsic_arg_46 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_46
				arrayIntrinsic_arg_47 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_47
				__t51 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap4 := arrayIntrinsic_arg_29
					_ = arr_val_arrayMap4
					arr_go_arrayMap4 := arr_val_arrayMap4
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]string, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = Data_Show_ShowIntImpl(v_arrayMap4.IntVal)
					}
					return res_go_arrayMap4
				}())), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap4 := arrayIntrinsic_arg_31
					_ = arr_val_arrayMap4
					arr_go_arrayMap4 := gopurs_runtime.ArrayValues(arr_val_arrayMap4)
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]string, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = Data_Show_ShowIntImpl(v_arrayMap4.IntVal)
					}
					return res_go_arrayMap4
				}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V5, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
					return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
				}(func() GRec_Main_4067345895 {
					originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         []gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA    []gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_empty = originalRecord.P_empty
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_a.IntVal)
					clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap5 := arrayIntrinsic_arg_33
						_ = arr_val_arrayMap5
						arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]string, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = Data_Show_ShowIntImpl(v_arrayMap5.IntVal)
						}
						return res_go_arrayMap5
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap5 := arrayIntrinsic_arg_37
						_ = arr_val_arrayMap5
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_36(v_arrayMap5)
						}
						return res_go_arrayMap5
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap5 := arrayIntrinsic_arg_39
						_ = arr_val_arrayMap5
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]string, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = Data_Show_ShowIntImpl(v_arrayMap5.IntVal)
						}
						return res_go_arrayMap5
					}()))
					return clone
				}()), func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap6 := arrayIntrinsic_arg_41
							_ = arr_val_arrayMap6
							arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
							}
							return res_go_arrayMap6
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap6 := arrayIntrinsic_arg_45
							_ = arr_val_arrayMap6
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_44(v_arrayMap6)
							}
							return res_go_arrayMap6
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap6 := arrayIntrinsic_arg_47
							_ = arr_val_arrayMap6
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
							}
							return res_go_arrayMap6
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_51
			}
		}
		{
			var __t_tag_48 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_48
			if __t_tag_48.Type == 9 && __t_tag_48.IntVal == 2066233029 {
				arrayIntrinsic_arg_49 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
				_ = arrayIntrinsic_arg_49
				arrayIntrinsic_arg_50 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_50
				__t51 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap4 := arrayIntrinsic_arg_50
						_ = arr_val_arrayMap4
						arrayIntrinsic_callback_51 := arrayIntrinsic_arg_49
						arr_go_arrayMap4 := arr_val_arrayMap4
						_ = arr_go_arrayMap4
						res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
						for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
							res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_51, func() gopurs_runtime.Value {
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
				goto end_branch_51
			}
		}
		{
			__t51 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_51:
		__ffi_effect_arg_52 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t51, Get_Main_m0R()).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_52)
		__ffi_effect_arg_54 := "map - M1"
		__ffi_effect_arg_55 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}, gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_54, __ffi_effect_arg_55)
		__ffi_effect_arg_57 := "map - M2"
		_ = __ffi_effect_arg_57
		var __t107 gopurs_runtime.Value
		{
			var __t_tag_58 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_58
			if __t_tag_58.Type == 9 && __t_tag_58.IntVal == 3852365315 {
				arrayIntrinsic_arg_59 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_59
				arrayIntrinsic_arg_60 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V1
				_ = arrayIntrinsic_arg_60
				__t107 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap6 := arrayIntrinsic_arg_60
					_ = arr_val_arrayMap6
					arr_go_arrayMap6 := arr_val_arrayMap6
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
					}
					return res_go_arrayMap6
				}()))}))}
				goto end_branch_107
			}
		}
		{
			var __t_tag_61 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_61
			if __t_tag_61.Type == 9 && __t_tag_61.IntVal == 769986722 {
				__t107 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0}))}
				goto end_branch_107
			}
		}
		{
			var __t_tag_62 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_62
			if __t_tag_62.Type == 9 && __t_tag_62.IntVal == 2727978561 {
				arrayIntrinsic_arg_63 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_63
				arrayIntrinsic_arg_64 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_64
				__t107 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap6 := arrayIntrinsic_arg_64
					_ = arr_val_arrayMap6
					arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
					}
					return res_go_arrayMap6
				}())}))}
				goto end_branch_107
			}
		}
		{
			var __t_tag_65 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_65
			if __t_tag_65.Type == 9 && __t_tag_65.IntVal == 1830062304 {
				arrayIntrinsic_arg_66 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_66
				arrayIntrinsic_arg_67 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_fa
				_ = arrayIntrinsic_arg_67
				arrayIntrinsic_arg_70 := func(m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_68 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_68
					arrayIntrinsic_arg_69 := (m_3).V1
					_ = arrayIntrinsic_arg_69
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_3).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap9 := arrayIntrinsic_arg_69
						_ = arr_val_arrayMap9
						arr_go_arrayMap9 := arr_val_arrayMap9
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]string, len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = Data_Show_ShowIntImpl(v_arrayMap9.IntVal)
						}
						return res_go_arrayMap9
					}())})
				}
				_ = arrayIntrinsic_arg_70
				arrayIntrinsic_arg_71 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_71
				arrayIntrinsic_arg_72 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_72
				arrayIntrinsic_arg_73 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_73
				__t107 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
					return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
				}(func() GRec_Main_4067345895 {
					originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         []gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA    []gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_empty = originalRecord.P_empty
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_a.IntVal)
					clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap7 := arrayIntrinsic_arg_67
						_ = arr_val_arrayMap7
						arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7.IntVal)
						}
						return res_go_arrayMap7
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap7 := arrayIntrinsic_arg_71
						_ = arr_val_arrayMap7
						arr_go_arrayMap7 := arr_val_arrayMap7
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = arrayIntrinsic_arg_70(v_arrayMap7)
						}
						return res_go_arrayMap7
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap7 := arrayIntrinsic_arg_73
						_ = arr_val_arrayMap7
						arr_go_arrayMap7 := arr_val_arrayMap7
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7.IntVal)
						}
						return res_go_arrayMap7
					}()))
					return clone
				}())}))}
				goto end_branch_107
			}
		}
		{
			var __t_tag_74 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_74
			if __t_tag_74.Type == 9 && __t_tag_74.IntVal == 3190619783 {
				arrayIntrinsic_arg_75 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_75
				arrayIntrinsic_arg_76 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_fa
				_ = arrayIntrinsic_arg_76
				arrayIntrinsic_arg_79 := func(m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_77 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_77
					arrayIntrinsic_arg_78 := (m_3).V1
					_ = arrayIntrinsic_arg_78
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_3).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap10 := arrayIntrinsic_arg_78
						_ = arr_val_arrayMap10
						arr_go_arrayMap10 := arr_val_arrayMap10
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
						}
						return res_go_arrayMap10
					}())})
				}
				_ = arrayIntrinsic_arg_79
				arrayIntrinsic_arg_80 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_80
				arrayIntrinsic_arg_81 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_81
				arrayIntrinsic_arg_82 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_82
				__t107 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap8 := arrayIntrinsic_arg_76
							_ = arr_val_arrayMap8
							arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
							_ = arr_go_arrayMap8
							res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
							for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
								res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
							}
							return res_go_arrayMap8
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap8 := arrayIntrinsic_arg_80
							_ = arr_val_arrayMap8
							arr_go_arrayMap8 := arr_val_arrayMap8
							_ = arr_go_arrayMap8
							res_go_arrayMap8 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap8))
							for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
								res_go_arrayMap8[i_arrayMap8] = arrayIntrinsic_arg_79(v_arrayMap8)
							}
							return res_go_arrayMap8
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap8 := arrayIntrinsic_arg_82
							_ = arr_val_arrayMap8
							arr_go_arrayMap8 := arr_val_arrayMap8
							_ = arr_go_arrayMap8
							res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
							for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
								res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
							}
							return res_go_arrayMap8
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_107
			}
		}
		{
			var __t_tag_83 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_83
			if __t_tag_83.Type == 9 && __t_tag_83.IntVal == 108241190 {
				arrayIntrinsic_arg_84 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_84
				arrayIntrinsic_arg_85 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V3
				_ = arrayIntrinsic_arg_85
				arrayIntrinsic_arg_86 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_86
				arrayIntrinsic_arg_87 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V4
				_ = arrayIntrinsic_arg_87
				arrayIntrinsic_arg_88 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_88
				arrayIntrinsic_arg_89 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_fa
				_ = arrayIntrinsic_arg_89
				arrayIntrinsic_arg_92 := func(m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_90 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_90
					arrayIntrinsic_arg_91 := (m_3).V1
					_ = arrayIntrinsic_arg_91
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_3).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap9 := arrayIntrinsic_arg_91
						_ = arr_val_arrayMap9
						arr_go_arrayMap9 := arr_val_arrayMap9
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]string, len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = Data_Show_ShowIntImpl(v_arrayMap9.IntVal)
						}
						return res_go_arrayMap9
					}())})
				}
				_ = arrayIntrinsic_arg_92
				arrayIntrinsic_arg_93 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_93
				arrayIntrinsic_arg_94 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_94
				arrayIntrinsic_arg_95 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_95
				arrayIntrinsic_arg_96 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_96
				arrayIntrinsic_arg_97 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_fa
				_ = arrayIntrinsic_arg_97
				arrayIntrinsic_arg_100 := func(m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_98 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_98
					arrayIntrinsic_arg_99 := (m_3).V1
					_ = arrayIntrinsic_arg_99
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_3).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap10 := arrayIntrinsic_arg_99
						_ = arr_val_arrayMap10
						arr_go_arrayMap10 := arr_val_arrayMap10
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
						}
						return res_go_arrayMap10
					}())})
				}
				_ = arrayIntrinsic_arg_100
				arrayIntrinsic_arg_101 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_101
				arrayIntrinsic_arg_102 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_102
				arrayIntrinsic_arg_103 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_103
				__t107 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap6 := arrayIntrinsic_arg_85
					_ = arr_val_arrayMap6
					arr_go_arrayMap6 := arr_val_arrayMap6
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
					}
					return res_go_arrayMap6
				}())), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap6 := arrayIntrinsic_arg_87
					_ = arr_val_arrayMap6
					arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
					}
					return res_go_arrayMap6
				}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V5, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
					return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
				}(func() GRec_Main_4067345895 {
					originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         []gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA    []gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_empty = originalRecord.P_empty
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_a.IntVal)
					clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap7 := arrayIntrinsic_arg_89
						_ = arr_val_arrayMap7
						arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7.IntVal)
						}
						return res_go_arrayMap7
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap7 := arrayIntrinsic_arg_93
						_ = arr_val_arrayMap7
						arr_go_arrayMap7 := arr_val_arrayMap7
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = arrayIntrinsic_arg_92(v_arrayMap7)
						}
						return res_go_arrayMap7
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap7 := arrayIntrinsic_arg_95
						_ = arr_val_arrayMap7
						arr_go_arrayMap7 := arr_val_arrayMap7
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7.IntVal)
						}
						return res_go_arrayMap7
					}()))
					return clone
				}()), func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap8 := arrayIntrinsic_arg_97
							_ = arr_val_arrayMap8
							arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
							_ = arr_go_arrayMap8
							res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
							for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
								res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
							}
							return res_go_arrayMap8
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap8 := arrayIntrinsic_arg_101
							_ = arr_val_arrayMap8
							arr_go_arrayMap8 := arr_val_arrayMap8
							_ = arr_go_arrayMap8
							res_go_arrayMap8 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap8))
							for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
								res_go_arrayMap8[i_arrayMap8] = arrayIntrinsic_arg_100(v_arrayMap8)
							}
							return res_go_arrayMap8
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap8 := arrayIntrinsic_arg_103
							_ = arr_val_arrayMap8
							arr_go_arrayMap8 := arr_val_arrayMap8
							_ = arr_go_arrayMap8
							res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
							for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
								res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
							}
							return res_go_arrayMap8
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_107
			}
		}
		{
			var __t_tag_104 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_104
			if __t_tag_104.Type == 9 && __t_tag_104.IntVal == 2066233029 {
				arrayIntrinsic_arg_105 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
				_ = arrayIntrinsic_arg_105
				arrayIntrinsic_arg_106 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_106
				__t107 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap6 := arrayIntrinsic_arg_106
						_ = arr_val_arrayMap6
						arrayIntrinsic_callback_107 := arrayIntrinsic_arg_105
						arr_go_arrayMap6 := arr_val_arrayMap6
						_ = arr_go_arrayMap6
						res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
						for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
							res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_107, func() gopurs_runtime.Value {
								arr := v_arrayMap6
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = gopurs_runtime.Array(v)
								}
								return gopurs_runtime.Array(boxed)
							}())
						}
						return res_go_arrayMap6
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
				goto end_branch_107
			}
		}
		{
			__t107 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_107:
		__ffi_effect_arg_108 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t107, Get_Main_m2R()).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_57, __ffi_effect_arg_108)
		__ffi_effect_arg_110 := "map - M3"
		arrayIntrinsic_arg_111 := Get_Data_Show_showIntImpl()
		_ = arrayIntrinsic_arg_111
		arrayIntrinsic_arg_112 := []int64{int64(73)}
		_ = arrayIntrinsic_arg_112
		arrayIntrinsic_arg_115 := func(m_4 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
			arrayIntrinsic_arg_113 := Get_Data_Show_showIntImpl()
			_ = arrayIntrinsic_arg_113
			arrayIntrinsic_arg_114 := (m_4).V1
			_ = arrayIntrinsic_arg_114
			return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_4).V0, gopurs_runtime.StringArray(func() []string {
				arr_val_arrayMap9 := arrayIntrinsic_arg_114
				_ = arr_val_arrayMap9
				arr_go_arrayMap9 := arr_val_arrayMap9
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]string, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = Data_Show_ShowIntImpl(v_arrayMap9.IntVal)
				}
				return res_go_arrayMap9
			}())})
		}
		_ = arrayIntrinsic_arg_115
		arrayIntrinsic_arg_116 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(UnboxRec_Main_2937441285(Get_Main_recordValueL()).P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413)
		_ = arrayIntrinsic_arg_116
		arrayIntrinsic_arg_117 := Get_Data_Show_showIntImpl()
		_ = arrayIntrinsic_arg_117
		arrayIntrinsic_arg_118 := gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{int64(72)}))
		_ = arrayIntrinsic_arg_118
		__ffi_effect_arg_119 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_799729626) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
		}(func() GRec_Main_799729626 {
			originalRecord := UnboxRec_Main_2937441285(Get_Main_recordValueL())
			_ = originalRecord
			_ = originalRecord
			var clone struct {
				P_a           string
				P_arrayIgnore []int64
				P_empty       struct {
				}
				P_fIgnore    []int64
				P_fa         []gopurs_runtime.Value
				P_ignore     int64
				P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
				P_zArrayA    []gopurs_runtime.Value
			}
			clone.P_arrayIgnore = originalRecord.P_arrayIgnore
			clone.P_empty = originalRecord.P_empty
			clone.P_fIgnore = originalRecord.P_fIgnore
			clone.P_ignore = originalRecord.P_ignore
			clone.P_a = Data_Show_ShowIntImpl(int64(71))
			clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
				arr_val_arrayMap7 := arrayIntrinsic_arg_112
				_ = arr_val_arrayMap7
				arr_go_arrayMap7 := arr_val_arrayMap7
				_ = arr_go_arrayMap7
				res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
				for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
					res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7)
				}
				return res_go_arrayMap7
			}()))
			clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
				arr_val_arrayMap7 := arrayIntrinsic_arg_116
				_ = arr_val_arrayMap7
				arr_go_arrayMap7 := arr_val_arrayMap7
				_ = arr_go_arrayMap7
				res_go_arrayMap7 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap7))
				for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
					res_go_arrayMap7[i_arrayMap7] = arrayIntrinsic_arg_115(v_arrayMap7)
				}
				return res_go_arrayMap7
			}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
			clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
				arr_val_arrayMap7 := arrayIntrinsic_arg_118
				_ = arr_val_arrayMap7
				arr_go_arrayMap7 := arr_val_arrayMap7
				_ = arr_go_arrayMap7
				res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
				for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
					res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7.IntVal)
				}
				return res_go_arrayMap7
			}()))
			return clone
		}())}))}, gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}))}).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_110, __ffi_effect_arg_119)
		__ffi_effect_arg_121 := "map - M4"
		_ = __ffi_effect_arg_121
		var __t171 gopurs_runtime.Value
		{
			var __t_tag_122 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_122
			if __t_tag_122.Type == 9 && __t_tag_122.IntVal == 3852365315 {
				arrayIntrinsic_arg_123 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_123
				arrayIntrinsic_arg_124 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V1
				_ = arrayIntrinsic_arg_124
				__t171 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_124
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := arr_val_arrayMap8
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
				}()))}))}
				goto end_branch_171
			}
		}
		{
			var __t_tag_125 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_125
			if __t_tag_125.Type == 9 && __t_tag_125.IntVal == 769986722 {
				__t171 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0}))}
				goto end_branch_171
			}
		}
		{
			var __t_tag_126 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_126
			if __t_tag_126.Type == 9 && __t_tag_126.IntVal == 2727978561 {
				arrayIntrinsic_arg_127 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_127
				arrayIntrinsic_arg_128 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_128
				__t171 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_128
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
				}())}))}
				goto end_branch_171
			}
		}
		{
			var __t_tag_129 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_129
			if __t_tag_129.Type == 9 && __t_tag_129.IntVal == 1830062304 {
				arrayIntrinsic_arg_130 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_130
				arrayIntrinsic_arg_131 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_fa
				_ = arrayIntrinsic_arg_131
				arrayIntrinsic_arg_134 := func(m_5 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_132 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_132
					arrayIntrinsic_arg_133 := (m_5).V1
					_ = arrayIntrinsic_arg_133
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_5).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap11 := arrayIntrinsic_arg_133
						_ = arr_val_arrayMap11
						arr_go_arrayMap11 := arr_val_arrayMap11
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
						}
						return res_go_arrayMap11
					}())})
				}
				_ = arrayIntrinsic_arg_134
				arrayIntrinsic_arg_135 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_135
				arrayIntrinsic_arg_136 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_136
				arrayIntrinsic_arg_137 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_137
				__t171 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
					return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
				}(func() GRec_Main_4067345895 {
					originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         []gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA    []gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_empty = originalRecord.P_empty
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_a.IntVal)
					clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap9 := arrayIntrinsic_arg_131
						_ = arr_val_arrayMap9
						arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]string, len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = Data_Show_ShowIntImpl(v_arrayMap9.IntVal)
						}
						return res_go_arrayMap9
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap9 := arrayIntrinsic_arg_135
						_ = arr_val_arrayMap9
						arr_go_arrayMap9 := arr_val_arrayMap9
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = arrayIntrinsic_arg_134(v_arrayMap9)
						}
						return res_go_arrayMap9
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap9 := arrayIntrinsic_arg_137
						_ = arr_val_arrayMap9
						arr_go_arrayMap9 := arr_val_arrayMap9
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]string, len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = Data_Show_ShowIntImpl(v_arrayMap9.IntVal)
						}
						return res_go_arrayMap9
					}()))
					return clone
				}())}))}
				goto end_branch_171
			}
		}
		{
			var __t_tag_138 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_138
			if __t_tag_138.Type == 9 && __t_tag_138.IntVal == 3190619783 {
				arrayIntrinsic_arg_139 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_139
				arrayIntrinsic_arg_140 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_fa
				_ = arrayIntrinsic_arg_140
				arrayIntrinsic_arg_143 := func(m_5 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_141 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_141
					arrayIntrinsic_arg_142 := (m_5).V1
					_ = arrayIntrinsic_arg_142
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_5).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap12 := arrayIntrinsic_arg_142
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := arr_val_arrayMap12
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
						}
						return res_go_arrayMap12
					}())})
				}
				_ = arrayIntrinsic_arg_143
				arrayIntrinsic_arg_144 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_144
				arrayIntrinsic_arg_145 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_145
				arrayIntrinsic_arg_146 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_146
				__t171 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap10 := arrayIntrinsic_arg_140
							_ = arr_val_arrayMap10
							arr_go_arrayMap10 := gopurs_runtime.ArrayValues(arr_val_arrayMap10)
							_ = arr_go_arrayMap10
							res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
							for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
								res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
							}
							return res_go_arrayMap10
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap10 := arrayIntrinsic_arg_144
							_ = arr_val_arrayMap10
							arr_go_arrayMap10 := arr_val_arrayMap10
							_ = arr_go_arrayMap10
							res_go_arrayMap10 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap10))
							for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
								res_go_arrayMap10[i_arrayMap10] = arrayIntrinsic_arg_143(v_arrayMap10)
							}
							return res_go_arrayMap10
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap10 := arrayIntrinsic_arg_146
							_ = arr_val_arrayMap10
							arr_go_arrayMap10 := arr_val_arrayMap10
							_ = arr_go_arrayMap10
							res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
							for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
								res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
							}
							return res_go_arrayMap10
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_171
			}
		}
		{
			var __t_tag_147 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_147
			if __t_tag_147.Type == 9 && __t_tag_147.IntVal == 108241190 {
				arrayIntrinsic_arg_148 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_148
				arrayIntrinsic_arg_149 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V3
				_ = arrayIntrinsic_arg_149
				arrayIntrinsic_arg_150 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_150
				arrayIntrinsic_arg_151 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V4
				_ = arrayIntrinsic_arg_151
				arrayIntrinsic_arg_152 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_152
				arrayIntrinsic_arg_153 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_fa
				_ = arrayIntrinsic_arg_153
				arrayIntrinsic_arg_156 := func(m_5 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_154 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_154
					arrayIntrinsic_arg_155 := (m_5).V1
					_ = arrayIntrinsic_arg_155
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_5).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap11 := arrayIntrinsic_arg_155
						_ = arr_val_arrayMap11
						arr_go_arrayMap11 := arr_val_arrayMap11
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
						}
						return res_go_arrayMap11
					}())})
				}
				_ = arrayIntrinsic_arg_156
				arrayIntrinsic_arg_157 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_157
				arrayIntrinsic_arg_158 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_158
				arrayIntrinsic_arg_159 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_159
				arrayIntrinsic_arg_160 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_160
				arrayIntrinsic_arg_161 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_fa
				_ = arrayIntrinsic_arg_161
				arrayIntrinsic_arg_164 := func(m_5 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_162 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_162
					arrayIntrinsic_arg_163 := (m_5).V1
					_ = arrayIntrinsic_arg_163
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_5).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap12 := arrayIntrinsic_arg_163
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := arr_val_arrayMap12
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
						}
						return res_go_arrayMap12
					}())})
				}
				_ = arrayIntrinsic_arg_164
				arrayIntrinsic_arg_165 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_165
				arrayIntrinsic_arg_166 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_166
				arrayIntrinsic_arg_167 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_167
				__t171 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_149
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := arr_val_arrayMap8
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
				}())), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_151
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
				}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V5, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
					return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
				}(func() GRec_Main_4067345895 {
					originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         []gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA    []gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_empty = originalRecord.P_empty
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_a.IntVal)
					clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap9 := arrayIntrinsic_arg_153
						_ = arr_val_arrayMap9
						arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]string, len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = Data_Show_ShowIntImpl(v_arrayMap9.IntVal)
						}
						return res_go_arrayMap9
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap9 := arrayIntrinsic_arg_157
						_ = arr_val_arrayMap9
						arr_go_arrayMap9 := arr_val_arrayMap9
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = arrayIntrinsic_arg_156(v_arrayMap9)
						}
						return res_go_arrayMap9
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap9 := arrayIntrinsic_arg_159
						_ = arr_val_arrayMap9
						arr_go_arrayMap9 := arr_val_arrayMap9
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]string, len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = Data_Show_ShowIntImpl(v_arrayMap9.IntVal)
						}
						return res_go_arrayMap9
					}()))
					return clone
				}()), func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap10 := arrayIntrinsic_arg_161
							_ = arr_val_arrayMap10
							arr_go_arrayMap10 := gopurs_runtime.ArrayValues(arr_val_arrayMap10)
							_ = arr_go_arrayMap10
							res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
							for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
								res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
							}
							return res_go_arrayMap10
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap10 := arrayIntrinsic_arg_165
							_ = arr_val_arrayMap10
							arr_go_arrayMap10 := arr_val_arrayMap10
							_ = arr_go_arrayMap10
							res_go_arrayMap10 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap10))
							for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
								res_go_arrayMap10[i_arrayMap10] = arrayIntrinsic_arg_164(v_arrayMap10)
							}
							return res_go_arrayMap10
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap10 := arrayIntrinsic_arg_167
							_ = arr_val_arrayMap10
							arr_go_arrayMap10 := arr_val_arrayMap10
							_ = arr_go_arrayMap10
							res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
							for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
								res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
							}
							return res_go_arrayMap10
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_171
			}
		}
		{
			var __t_tag_168 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_168
			if __t_tag_168.Type == 9 && __t_tag_168.IntVal == 2066233029 {
				arrayIntrinsic_arg_169 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
				_ = arrayIntrinsic_arg_169
				arrayIntrinsic_arg_170 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_170
				__t171 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap8 := arrayIntrinsic_arg_170
						_ = arr_val_arrayMap8
						arrayIntrinsic_callback_171 := arrayIntrinsic_arg_169
						arr_go_arrayMap8 := arr_val_arrayMap8
						_ = arr_go_arrayMap8
						res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
						for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
							res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_171, func() gopurs_runtime.Value {
								arr := v_arrayMap8
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = gopurs_runtime.Array(v)
								}
								return gopurs_runtime.Array(boxed)
							}())
						}
						return res_go_arrayMap8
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
				goto end_branch_171
			}
		}
		{
			__t171 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_171:
		__ffi_effect_arg_172 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t171, Get_Main_m4R()).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_121, __ffi_effect_arg_172)
		__ffi_effect_arg_174 := "map - M5"
		_ = __ffi_effect_arg_174
		var __t224 gopurs_runtime.Value
		{
			var __t_tag_175 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_175
			if __t_tag_175.Type == 9 && __t_tag_175.IntVal == 3852365315 {
				arrayIntrinsic_arg_176 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_176
				arrayIntrinsic_arg_177 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V1
				_ = arrayIntrinsic_arg_177
				__t224 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap9 := arrayIntrinsic_arg_177
					_ = arr_val_arrayMap9
					arr_go_arrayMap9 := arr_val_arrayMap9
					_ = arr_go_arrayMap9
					res_go_arrayMap9 := make([]string, len(arr_go_arrayMap9))
					for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
						res_go_arrayMap9[i_arrayMap9] = Data_Show_ShowIntImpl(v_arrayMap9.IntVal)
					}
					return res_go_arrayMap9
				}()))}))}
				goto end_branch_224
			}
		}
		{
			var __t_tag_178 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_178
			if __t_tag_178.Type == 9 && __t_tag_178.IntVal == 769986722 {
				__t224 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0}))}
				goto end_branch_224
			}
		}
		{
			var __t_tag_179 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_179
			if __t_tag_179.Type == 9 && __t_tag_179.IntVal == 2727978561 {
				arrayIntrinsic_arg_180 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_180
				arrayIntrinsic_arg_181 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_181
				__t224 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap9 := arrayIntrinsic_arg_181
					_ = arr_val_arrayMap9
					arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
					_ = arr_go_arrayMap9
					res_go_arrayMap9 := make([]string, len(arr_go_arrayMap9))
					for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
						res_go_arrayMap9[i_arrayMap9] = Data_Show_ShowIntImpl(v_arrayMap9.IntVal)
					}
					return res_go_arrayMap9
				}())}))}
				goto end_branch_224
			}
		}
		{
			var __t_tag_182 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_182
			if __t_tag_182.Type == 9 && __t_tag_182.IntVal == 1830062304 {
				arrayIntrinsic_arg_183 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_183
				arrayIntrinsic_arg_184 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_fa
				_ = arrayIntrinsic_arg_184
				arrayIntrinsic_arg_187 := func(m_6 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_185 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_185
					arrayIntrinsic_arg_186 := (m_6).V1
					_ = arrayIntrinsic_arg_186
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_6).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap12 := arrayIntrinsic_arg_186
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := arr_val_arrayMap12
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
						}
						return res_go_arrayMap12
					}())})
				}
				_ = arrayIntrinsic_arg_187
				arrayIntrinsic_arg_188 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_188
				arrayIntrinsic_arg_189 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_189
				arrayIntrinsic_arg_190 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_190
				__t224 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
					return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
				}(func() GRec_Main_4067345895 {
					originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         []gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA    []gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_empty = originalRecord.P_empty
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_a.IntVal)
					clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap10 := arrayIntrinsic_arg_184
						_ = arr_val_arrayMap10
						arr_go_arrayMap10 := gopurs_runtime.ArrayValues(arr_val_arrayMap10)
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
						}
						return res_go_arrayMap10
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap10 := arrayIntrinsic_arg_188
						_ = arr_val_arrayMap10
						arr_go_arrayMap10 := arr_val_arrayMap10
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = arrayIntrinsic_arg_187(v_arrayMap10)
						}
						return res_go_arrayMap10
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap10 := arrayIntrinsic_arg_190
						_ = arr_val_arrayMap10
						arr_go_arrayMap10 := arr_val_arrayMap10
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
						}
						return res_go_arrayMap10
					}()))
					return clone
				}())}))}
				goto end_branch_224
			}
		}
		{
			var __t_tag_191 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_191
			if __t_tag_191.Type == 9 && __t_tag_191.IntVal == 3190619783 {
				arrayIntrinsic_arg_192 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_192
				arrayIntrinsic_arg_193 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_fa
				_ = arrayIntrinsic_arg_193
				arrayIntrinsic_arg_196 := func(m_6 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_194 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_194
					arrayIntrinsic_arg_195 := (m_6).V1
					_ = arrayIntrinsic_arg_195
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_6).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap13 := arrayIntrinsic_arg_195
						_ = arr_val_arrayMap13
						arr_go_arrayMap13 := arr_val_arrayMap13
						_ = arr_go_arrayMap13
						res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
						for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
							res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
						}
						return res_go_arrayMap13
					}())})
				}
				_ = arrayIntrinsic_arg_196
				arrayIntrinsic_arg_197 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_197
				arrayIntrinsic_arg_198 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_198
				arrayIntrinsic_arg_199 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_199
				__t224 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap11 := arrayIntrinsic_arg_193
							_ = arr_val_arrayMap11
							arr_go_arrayMap11 := gopurs_runtime.ArrayValues(arr_val_arrayMap11)
							_ = arr_go_arrayMap11
							res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
							for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
								res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
							}
							return res_go_arrayMap11
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap11 := arrayIntrinsic_arg_197
							_ = arr_val_arrayMap11
							arr_go_arrayMap11 := arr_val_arrayMap11
							_ = arr_go_arrayMap11
							res_go_arrayMap11 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap11))
							for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
								res_go_arrayMap11[i_arrayMap11] = arrayIntrinsic_arg_196(v_arrayMap11)
							}
							return res_go_arrayMap11
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap11 := arrayIntrinsic_arg_199
							_ = arr_val_arrayMap11
							arr_go_arrayMap11 := arr_val_arrayMap11
							_ = arr_go_arrayMap11
							res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
							for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
								res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
							}
							return res_go_arrayMap11
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_224
			}
		}
		{
			var __t_tag_200 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_200
			if __t_tag_200.Type == 9 && __t_tag_200.IntVal == 108241190 {
				arrayIntrinsic_arg_201 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_201
				arrayIntrinsic_arg_202 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V3
				_ = arrayIntrinsic_arg_202
				arrayIntrinsic_arg_203 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_203
				arrayIntrinsic_arg_204 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V4
				_ = arrayIntrinsic_arg_204
				arrayIntrinsic_arg_205 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_205
				arrayIntrinsic_arg_206 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_fa
				_ = arrayIntrinsic_arg_206
				arrayIntrinsic_arg_209 := func(m_6 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_207 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_207
					arrayIntrinsic_arg_208 := (m_6).V1
					_ = arrayIntrinsic_arg_208
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_6).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap12 := arrayIntrinsic_arg_208
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := arr_val_arrayMap12
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
						}
						return res_go_arrayMap12
					}())})
				}
				_ = arrayIntrinsic_arg_209
				arrayIntrinsic_arg_210 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_210
				arrayIntrinsic_arg_211 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_211
				arrayIntrinsic_arg_212 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_212
				arrayIntrinsic_arg_213 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_213
				arrayIntrinsic_arg_214 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_fa
				_ = arrayIntrinsic_arg_214
				arrayIntrinsic_arg_217 := func(m_6 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_215 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_215
					arrayIntrinsic_arg_216 := (m_6).V1
					_ = arrayIntrinsic_arg_216
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_6).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap13 := arrayIntrinsic_arg_216
						_ = arr_val_arrayMap13
						arr_go_arrayMap13 := arr_val_arrayMap13
						_ = arr_go_arrayMap13
						res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
						for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
							res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
						}
						return res_go_arrayMap13
					}())})
				}
				_ = arrayIntrinsic_arg_217
				arrayIntrinsic_arg_218 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_218
				arrayIntrinsic_arg_219 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_219
				arrayIntrinsic_arg_220 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_220
				__t224 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap9 := arrayIntrinsic_arg_202
					_ = arr_val_arrayMap9
					arr_go_arrayMap9 := arr_val_arrayMap9
					_ = arr_go_arrayMap9
					res_go_arrayMap9 := make([]string, len(arr_go_arrayMap9))
					for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
						res_go_arrayMap9[i_arrayMap9] = Data_Show_ShowIntImpl(v_arrayMap9.IntVal)
					}
					return res_go_arrayMap9
				}())), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap9 := arrayIntrinsic_arg_204
					_ = arr_val_arrayMap9
					arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
					_ = arr_go_arrayMap9
					res_go_arrayMap9 := make([]string, len(arr_go_arrayMap9))
					for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
						res_go_arrayMap9[i_arrayMap9] = Data_Show_ShowIntImpl(v_arrayMap9.IntVal)
					}
					return res_go_arrayMap9
				}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V5, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
					return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
				}(func() GRec_Main_4067345895 {
					originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         []gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA    []gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_empty = originalRecord.P_empty
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_a.IntVal)
					clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap10 := arrayIntrinsic_arg_206
						_ = arr_val_arrayMap10
						arr_go_arrayMap10 := gopurs_runtime.ArrayValues(arr_val_arrayMap10)
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
						}
						return res_go_arrayMap10
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap10 := arrayIntrinsic_arg_210
						_ = arr_val_arrayMap10
						arr_go_arrayMap10 := arr_val_arrayMap10
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = arrayIntrinsic_arg_209(v_arrayMap10)
						}
						return res_go_arrayMap10
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap10 := arrayIntrinsic_arg_212
						_ = arr_val_arrayMap10
						arr_go_arrayMap10 := arr_val_arrayMap10
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
						}
						return res_go_arrayMap10
					}()))
					return clone
				}()), func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap11 := arrayIntrinsic_arg_214
							_ = arr_val_arrayMap11
							arr_go_arrayMap11 := gopurs_runtime.ArrayValues(arr_val_arrayMap11)
							_ = arr_go_arrayMap11
							res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
							for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
								res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
							}
							return res_go_arrayMap11
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap11 := arrayIntrinsic_arg_218
							_ = arr_val_arrayMap11
							arr_go_arrayMap11 := arr_val_arrayMap11
							_ = arr_go_arrayMap11
							res_go_arrayMap11 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap11))
							for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
								res_go_arrayMap11[i_arrayMap11] = arrayIntrinsic_arg_217(v_arrayMap11)
							}
							return res_go_arrayMap11
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap11 := arrayIntrinsic_arg_220
							_ = arr_val_arrayMap11
							arr_go_arrayMap11 := arr_val_arrayMap11
							_ = arr_go_arrayMap11
							res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
							for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
								res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
							}
							return res_go_arrayMap11
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_224
			}
		}
		{
			var __t_tag_221 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_221
			if __t_tag_221.Type == 9 && __t_tag_221.IntVal == 2066233029 {
				arrayIntrinsic_arg_222 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
				_ = arrayIntrinsic_arg_222
				arrayIntrinsic_arg_223 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_223
				__t224 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap9 := arrayIntrinsic_arg_223
						_ = arr_val_arrayMap9
						arrayIntrinsic_callback_224 := arrayIntrinsic_arg_222
						arr_go_arrayMap9 := arr_val_arrayMap9
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_224, func() gopurs_runtime.Value {
								arr := v_arrayMap9
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = gopurs_runtime.Array(v)
								}
								return gopurs_runtime.Array(boxed)
							}())
						}
						return res_go_arrayMap9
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
				goto end_branch_224
			}
		}
		{
			__t224 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_224:
		__ffi_effect_arg_225 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t224, Get_Main_m5R()).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_174, __ffi_effect_arg_225)
		__ffi_effect_arg_227 := "map - M6"
		_ = __ffi_effect_arg_227
		var __t277 gopurs_runtime.Value
		{
			var __t_tag_228 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_228
			if __t_tag_228.Type == 9 && __t_tag_228.IntVal == 3852365315 {
				arrayIntrinsic_arg_229 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_229
				arrayIntrinsic_arg_230 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V1
				_ = arrayIntrinsic_arg_230
				__t277 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap10 := arrayIntrinsic_arg_230
					_ = arr_val_arrayMap10
					arr_go_arrayMap10 := arr_val_arrayMap10
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
					}
					return res_go_arrayMap10
				}()))}))}
				goto end_branch_277
			}
		}
		{
			var __t_tag_231 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_231
			if __t_tag_231.Type == 9 && __t_tag_231.IntVal == 769986722 {
				__t277 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0}))}
				goto end_branch_277
			}
		}
		{
			var __t_tag_232 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_232
			if __t_tag_232.Type == 9 && __t_tag_232.IntVal == 2727978561 {
				arrayIntrinsic_arg_233 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_233
				arrayIntrinsic_arg_234 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_234
				__t277 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap10 := arrayIntrinsic_arg_234
					_ = arr_val_arrayMap10
					arr_go_arrayMap10 := gopurs_runtime.ArrayValues(arr_val_arrayMap10)
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
					}
					return res_go_arrayMap10
				}())}))}
				goto end_branch_277
			}
		}
		{
			var __t_tag_235 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_235
			if __t_tag_235.Type == 9 && __t_tag_235.IntVal == 1830062304 {
				arrayIntrinsic_arg_236 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_236
				arrayIntrinsic_arg_237 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_fa
				_ = arrayIntrinsic_arg_237
				arrayIntrinsic_arg_240 := func(m_7 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_238 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_238
					arrayIntrinsic_arg_239 := (m_7).V1
					_ = arrayIntrinsic_arg_239
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_7).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap13 := arrayIntrinsic_arg_239
						_ = arr_val_arrayMap13
						arr_go_arrayMap13 := arr_val_arrayMap13
						_ = arr_go_arrayMap13
						res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
						for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
							res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
						}
						return res_go_arrayMap13
					}())})
				}
				_ = arrayIntrinsic_arg_240
				arrayIntrinsic_arg_241 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_241
				arrayIntrinsic_arg_242 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_242
				arrayIntrinsic_arg_243 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_243
				__t277 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
					return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
				}(func() GRec_Main_4067345895 {
					originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         []gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA    []gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_empty = originalRecord.P_empty
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_a.IntVal)
					clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap11 := arrayIntrinsic_arg_237
						_ = arr_val_arrayMap11
						arr_go_arrayMap11 := gopurs_runtime.ArrayValues(arr_val_arrayMap11)
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
						}
						return res_go_arrayMap11
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap11 := arrayIntrinsic_arg_241
						_ = arr_val_arrayMap11
						arr_go_arrayMap11 := arr_val_arrayMap11
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = arrayIntrinsic_arg_240(v_arrayMap11)
						}
						return res_go_arrayMap11
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap11 := arrayIntrinsic_arg_243
						_ = arr_val_arrayMap11
						arr_go_arrayMap11 := arr_val_arrayMap11
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
						}
						return res_go_arrayMap11
					}()))
					return clone
				}())}))}
				goto end_branch_277
			}
		}
		{
			var __t_tag_244 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_244
			if __t_tag_244.Type == 9 && __t_tag_244.IntVal == 3190619783 {
				arrayIntrinsic_arg_245 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_245
				arrayIntrinsic_arg_246 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_fa
				_ = arrayIntrinsic_arg_246
				arrayIntrinsic_arg_249 := func(m_7 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_247 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_247
					arrayIntrinsic_arg_248 := (m_7).V1
					_ = arrayIntrinsic_arg_248
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_7).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_248
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := arr_val_arrayMap14
						_ = arr_go_arrayMap14
						res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
						for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
							res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14.IntVal)
						}
						return res_go_arrayMap14
					}())})
				}
				_ = arrayIntrinsic_arg_249
				arrayIntrinsic_arg_250 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_250
				arrayIntrinsic_arg_251 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_251
				arrayIntrinsic_arg_252 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_252
				__t277 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap12 := arrayIntrinsic_arg_246
							_ = arr_val_arrayMap12
							arr_go_arrayMap12 := gopurs_runtime.ArrayValues(arr_val_arrayMap12)
							_ = arr_go_arrayMap12
							res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
							for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
								res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
							}
							return res_go_arrayMap12
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap12 := arrayIntrinsic_arg_250
							_ = arr_val_arrayMap12
							arr_go_arrayMap12 := arr_val_arrayMap12
							_ = arr_go_arrayMap12
							res_go_arrayMap12 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap12))
							for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
								res_go_arrayMap12[i_arrayMap12] = arrayIntrinsic_arg_249(v_arrayMap12)
							}
							return res_go_arrayMap12
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap12 := arrayIntrinsic_arg_252
							_ = arr_val_arrayMap12
							arr_go_arrayMap12 := arr_val_arrayMap12
							_ = arr_go_arrayMap12
							res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
							for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
								res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
							}
							return res_go_arrayMap12
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_277
			}
		}
		{
			var __t_tag_253 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_253
			if __t_tag_253.Type == 9 && __t_tag_253.IntVal == 108241190 {
				arrayIntrinsic_arg_254 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_254
				arrayIntrinsic_arg_255 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V3
				_ = arrayIntrinsic_arg_255
				arrayIntrinsic_arg_256 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_256
				arrayIntrinsic_arg_257 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V4
				_ = arrayIntrinsic_arg_257
				arrayIntrinsic_arg_258 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_258
				arrayIntrinsic_arg_259 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_fa
				_ = arrayIntrinsic_arg_259
				arrayIntrinsic_arg_262 := func(m_7 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_260 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_260
					arrayIntrinsic_arg_261 := (m_7).V1
					_ = arrayIntrinsic_arg_261
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_7).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap13 := arrayIntrinsic_arg_261
						_ = arr_val_arrayMap13
						arr_go_arrayMap13 := arr_val_arrayMap13
						_ = arr_go_arrayMap13
						res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
						for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
							res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
						}
						return res_go_arrayMap13
					}())})
				}
				_ = arrayIntrinsic_arg_262
				arrayIntrinsic_arg_263 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_263
				arrayIntrinsic_arg_264 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_264
				arrayIntrinsic_arg_265 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_265
				arrayIntrinsic_arg_266 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_266
				arrayIntrinsic_arg_267 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_fa
				_ = arrayIntrinsic_arg_267
				arrayIntrinsic_arg_270 := func(m_7 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_268 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_268
					arrayIntrinsic_arg_269 := (m_7).V1
					_ = arrayIntrinsic_arg_269
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_7).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_269
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := arr_val_arrayMap14
						_ = arr_go_arrayMap14
						res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
						for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
							res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14.IntVal)
						}
						return res_go_arrayMap14
					}())})
				}
				_ = arrayIntrinsic_arg_270
				arrayIntrinsic_arg_271 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_271
				arrayIntrinsic_arg_272 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_272
				arrayIntrinsic_arg_273 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_273
				__t277 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap10 := arrayIntrinsic_arg_255
					_ = arr_val_arrayMap10
					arr_go_arrayMap10 := arr_val_arrayMap10
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
					}
					return res_go_arrayMap10
				}())), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap10 := arrayIntrinsic_arg_257
					_ = arr_val_arrayMap10
					arr_go_arrayMap10 := gopurs_runtime.ArrayValues(arr_val_arrayMap10)
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
					}
					return res_go_arrayMap10
				}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V5, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
					return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
				}(func() GRec_Main_4067345895 {
					originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         []gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA    []gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_empty = originalRecord.P_empty
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_a.IntVal)
					clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap11 := arrayIntrinsic_arg_259
						_ = arr_val_arrayMap11
						arr_go_arrayMap11 := gopurs_runtime.ArrayValues(arr_val_arrayMap11)
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
						}
						return res_go_arrayMap11
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap11 := arrayIntrinsic_arg_263
						_ = arr_val_arrayMap11
						arr_go_arrayMap11 := arr_val_arrayMap11
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = arrayIntrinsic_arg_262(v_arrayMap11)
						}
						return res_go_arrayMap11
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap11 := arrayIntrinsic_arg_265
						_ = arr_val_arrayMap11
						arr_go_arrayMap11 := arr_val_arrayMap11
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
						}
						return res_go_arrayMap11
					}()))
					return clone
				}()), func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap12 := arrayIntrinsic_arg_267
							_ = arr_val_arrayMap12
							arr_go_arrayMap12 := gopurs_runtime.ArrayValues(arr_val_arrayMap12)
							_ = arr_go_arrayMap12
							res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
							for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
								res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
							}
							return res_go_arrayMap12
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap12 := arrayIntrinsic_arg_271
							_ = arr_val_arrayMap12
							arr_go_arrayMap12 := arr_val_arrayMap12
							_ = arr_go_arrayMap12
							res_go_arrayMap12 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap12))
							for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
								res_go_arrayMap12[i_arrayMap12] = arrayIntrinsic_arg_270(v_arrayMap12)
							}
							return res_go_arrayMap12
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap12 := arrayIntrinsic_arg_273
							_ = arr_val_arrayMap12
							arr_go_arrayMap12 := arr_val_arrayMap12
							_ = arr_go_arrayMap12
							res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
							for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
								res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
							}
							return res_go_arrayMap12
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_277
			}
		}
		{
			var __t_tag_274 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_274
			if __t_tag_274.Type == 9 && __t_tag_274.IntVal == 2066233029 {
				arrayIntrinsic_arg_275 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
				_ = arrayIntrinsic_arg_275
				arrayIntrinsic_arg_276 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_276
				__t277 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap10 := arrayIntrinsic_arg_276
						_ = arr_val_arrayMap10
						arrayIntrinsic_callback_277 := arrayIntrinsic_arg_275
						arr_go_arrayMap10 := arr_val_arrayMap10
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]gopurs_runtime.Value, len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = gopurs_runtime.Apply(arrayIntrinsic_callback_277, func() gopurs_runtime.Value {
								arr := v_arrayMap10
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = gopurs_runtime.Array(v)
								}
								return gopurs_runtime.Array(boxed)
							}())
						}
						return res_go_arrayMap10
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
				goto end_branch_277
			}
		}
		{
			__t277 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_277:
		__ffi_effect_arg_278 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t277, Get_Main_m6R()).IntVal) != (0)
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_227, __ffi_effect_arg_278)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_0_0 := gopurs_runtime.Apply(Get_Main_maTests(), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		_dollar___unused_1_1 := gopurs_runtime.Apply(Get_Main_funTests(), gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}))
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_2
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
	V0 struct {
		P_a           T_a
		P_arrayIgnore []int64
		P_empty       struct{}
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
		P_zArrayA     []gopurs_runtime.Value
	}
}

type Constructor_Main_M4[T_f any, T_a any] struct {
	Rc uint32
	V0 struct {
		P_nested struct {
			P_a           T_a
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}
	}
}

type Constructor_Main_M5[T_f any, T_a any] struct {
	Rc uint32
	V0 int64
	V1 T_a
	V2 []int64
	V3 []gopurs_runtime.Value
	V4 gopurs_runtime.Value
	V5 gopurs_runtime.Value
	V6 struct {
		P_a           T_a
		P_arrayIgnore []int64
		P_empty       struct{}
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
		P_zArrayA     []gopurs_runtime.Value
	}
	V7 struct {
		P_nested struct {
			P_a           T_a
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}
	}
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

func Call_Main_eqTuple(dictEq1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2450374787_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq1_0, "eq"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V1).IntVal) != (0)))
	})})))}
}

func Call_Main_functorFun3(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		__native_fn_7 := func(v1_3 GRec_Main_1615181700) gopurs_runtime.Value {
			arrayIntrinsic_arg_3 := func(m_4 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
				arrayIntrinsic_arg_1 := f_1
				_ = arrayIntrinsic_arg_1
				arrayIntrinsic_arg_2 := (m_4).V1
				_ = arrayIntrinsic_arg_2
				return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_4).V0, gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap12 := arrayIntrinsic_arg_2
					_ = arr_val_arrayMap12
					arrayIntrinsic_callback_3 := arrayIntrinsic_arg_1
					arr_go_arrayMap12 := arr_val_arrayMap12
					_ = arr_go_arrayMap12
					res_go_arrayMap12 := make([]gopurs_runtime.Value, len(arr_go_arrayMap12))
					for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
						res_go_arrayMap12[i_arrayMap12] = gopurs_runtime.Apply(arrayIntrinsic_callback_3, v_arrayMap12)
					}
					return res_go_arrayMap12
				}())})
			}
			_ = arrayIntrinsic_arg_3
			arrayIntrinsic_arg_4 := v1_3.P_nested.P_recursiveA
			_ = arrayIntrinsic_arg_4
			arrayIntrinsic_arg_5 := f_1
			_ = arrayIntrinsic_arg_5
			arrayIntrinsic_arg_6 := v1_3.P_nested.P_zArrayA
			_ = arrayIntrinsic_arg_6
			return func() gopurs_runtime.Value {
				orig := func() struct {
					P_nested struct {
						P_a           gopurs_runtime.Value
						P_arrayIgnore []int64
						P_empty       struct{}
						P_fIgnore     gopurs_runtime.Value
						P_fa          gopurs_runtime.Value
						P_ignore      int64
						P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA     []gopurs_runtime.Value
					}
				} {
					clone := v1_3
					clone.P_nested.P_a = gopurs_runtime.Apply(f_1, v1_3.P_nested.P_a)
					clone.P_nested.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, v1_3.P_nested.P_fa)
					clone.P_nested.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap10 := arrayIntrinsic_arg_4
						_ = arr_val_arrayMap10
						arr_go_arrayMap10 := arr_val_arrayMap10
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = arrayIntrinsic_arg_3(v_arrayMap10)
						}
						return res_go_arrayMap10
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_nested.P_zArrayA = func() []gopurs_runtime.Value {
						arr_val_arrayMap10 := arrayIntrinsic_arg_6
						_ = arr_val_arrayMap10
						arrayIntrinsic_callback_7 := arrayIntrinsic_arg_5
						arr_go_arrayMap10 := arr_val_arrayMap10
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]gopurs_runtime.Value, len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = gopurs_runtime.Apply(arrayIntrinsic_callback_7, v_arrayMap10)
						}
						return res_go_arrayMap10
					}()
					return clone
				}()
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2333658174(orig.P_nested))
			}()
		}
		__local_var_3_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFunctor_0, "map"), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return __native_fn_7(func() struct {
				P_nested struct {
					P_a           gopurs_runtime.Value
					P_arrayIgnore []int64
					P_empty       struct {
					}
					P_fIgnore    gopurs_runtime.Value
					P_fa         gopurs_runtime.Value
					P_ignore     int64
					P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
					P_zArrayA    []gopurs_runtime.Value
				}
			} {
				orig := v1_3
				_ = orig
				clone := struct {
					P_nested struct {
						P_a           gopurs_runtime.Value
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA    []gopurs_runtime.Value
					}
				}{}
				clone.P_nested = UnboxRec_Main_2333658174(gopurs_runtime.RecordGet(orig, "nested"))
				return clone
			}())
		}), __native_fn_7))))
		return gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Apply(m_2, x_4))
		})
	})}))}
}

func Call_Main_functorM(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		if m_2.Type == 9 {
			switch m_2.IntVal {
			case 3852365315:
				arrayIntrinsic_arg_0 := f_1
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1
				_ = arrayIntrinsic_arg_1
				return gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(f_1, (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0), func() []gopurs_runtime.Value {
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
				return m_2
			case 2727978561:
				return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0)}))}
			case 1830062304:
				arrayIntrinsic_arg_4 := func(m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_2 := f_1
					_ = arrayIntrinsic_arg_2
					arrayIntrinsic_arg_3 := (m_3).V1
					_ = arrayIntrinsic_arg_3
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_3).V0, gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap7 := arrayIntrinsic_arg_3
						_ = arr_val_arrayMap7
						arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
						arr_go_arrayMap7 := arr_val_arrayMap7
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap7)
						}
						return res_go_arrayMap7
					}())})
				}
				_ = arrayIntrinsic_arg_4
				arrayIntrinsic_arg_5 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_5
				arrayIntrinsic_arg_6 := f_1
				_ = arrayIntrinsic_arg_6
				arrayIntrinsic_arg_7 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_7
				return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_2333658174 {
					clone := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0
					clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_a)
					clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_fa)
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap5 := arrayIntrinsic_arg_5
						_ = arr_val_arrayMap5
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_4(v_arrayMap5)
						}
						return res_go_arrayMap5
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = func() []gopurs_runtime.Value {
						arr_val_arrayMap5 := arrayIntrinsic_arg_7
						_ = arr_val_arrayMap5
						arrayIntrinsic_callback_8 := arrayIntrinsic_arg_6
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_8, v_arrayMap5)
						}
						return res_go_arrayMap5
					}()
					return clone
				}()}))}
			case 3190619783:
				arrayIntrinsic_arg_10 := func(m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_8 := f_1
					_ = arrayIntrinsic_arg_8
					arrayIntrinsic_arg_9 := (m_3).V1
					_ = arrayIntrinsic_arg_9
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_3).V0, gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap8 := arrayIntrinsic_arg_9
						_ = arr_val_arrayMap8
						arrayIntrinsic_callback_10 := arrayIntrinsic_arg_8
						arr_go_arrayMap8 := arr_val_arrayMap8
						_ = arr_go_arrayMap8
						res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
						for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
							res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_10, v_arrayMap8)
						}
						return res_go_arrayMap8
					}())})
				}
				_ = arrayIntrinsic_arg_10
				arrayIntrinsic_arg_11 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_11
				arrayIntrinsic_arg_12 := f_1
				_ = arrayIntrinsic_arg_12
				arrayIntrinsic_arg_13 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_13
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_a)
						clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_fa)
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap6 := arrayIntrinsic_arg_11
							_ = arr_val_arrayMap6
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_10(v_arrayMap6)
							}
							return res_go_arrayMap6
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = func() []gopurs_runtime.Value {
							arr_val_arrayMap6 := arrayIntrinsic_arg_13
							_ = arr_val_arrayMap6
							arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap6)
							}
							return res_go_arrayMap6
						}()
						return clone
					}()
					return clone
				}()}))}
			case 108241190:
				arrayIntrinsic_arg_14 := f_1
				_ = arrayIntrinsic_arg_14
				arrayIntrinsic_arg_15 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V3
				_ = arrayIntrinsic_arg_15
				arrayIntrinsic_arg_18 := func(m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_16 := f_1
					_ = arrayIntrinsic_arg_16
					arrayIntrinsic_arg_17 := (m_3).V1
					_ = arrayIntrinsic_arg_17
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_3).V0, gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap7 := arrayIntrinsic_arg_17
						_ = arr_val_arrayMap7
						arrayIntrinsic_callback_18 := arrayIntrinsic_arg_16
						arr_go_arrayMap7 := arr_val_arrayMap7
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_18, v_arrayMap7)
						}
						return res_go_arrayMap7
					}())})
				}
				_ = arrayIntrinsic_arg_18
				arrayIntrinsic_arg_19 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_20 := f_1
				_ = arrayIntrinsic_arg_20
				arrayIntrinsic_arg_21 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_24 := func(m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_22 := f_1
					_ = arrayIntrinsic_arg_22
					arrayIntrinsic_arg_23 := (m_3).V1
					_ = arrayIntrinsic_arg_23
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_3).V0, gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap8 := arrayIntrinsic_arg_23
						_ = arr_val_arrayMap8
						arrayIntrinsic_callback_24 := arrayIntrinsic_arg_22
						arr_go_arrayMap8 := arr_val_arrayMap8
						_ = arr_go_arrayMap8
						res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
						for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
							res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_24, v_arrayMap8)
						}
						return res_go_arrayMap8
					}())})
				}
				_ = arrayIntrinsic_arg_24
				arrayIntrinsic_arg_25 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_25
				arrayIntrinsic_arg_26 := f_1
				_ = arrayIntrinsic_arg_26
				arrayIntrinsic_arg_27 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_27
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V2, func() []gopurs_runtime.Value {
					arr_val_arrayMap4 := arrayIntrinsic_arg_15
					_ = arr_val_arrayMap4
					arrayIntrinsic_callback_16 := arrayIntrinsic_arg_14
					arr_go_arrayMap4 := arr_val_arrayMap4
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_16, v_arrayMap4)
					}
					return res_go_arrayMap4
				}(), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V5, func() GRec_Main_2333658174 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6
					clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_a)
					clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_fa)
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap5 := arrayIntrinsic_arg_19
						_ = arr_val_arrayMap5
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_18(v_arrayMap5)
						}
						return res_go_arrayMap5
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = func() []gopurs_runtime.Value {
						arr_val_arrayMap5 := arrayIntrinsic_arg_21
						_ = arr_val_arrayMap5
						arrayIntrinsic_callback_22 := arrayIntrinsic_arg_20
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_22, v_arrayMap5)
						}
						return res_go_arrayMap5
					}()
					return clone
				}(), func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_a)
						clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_fa)
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap6 := arrayIntrinsic_arg_25
							_ = arr_val_arrayMap6
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_24(v_arrayMap6)
							}
							return res_go_arrayMap6
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = func() []gopurs_runtime.Value {
							arr_val_arrayMap6 := arrayIntrinsic_arg_27
							_ = arr_val_arrayMap6
							arrayIntrinsic_callback_28 := arrayIntrinsic_arg_26
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_28, v_arrayMap6)
							}
							return res_go_arrayMap6
						}()
						return clone
					}()
					return clone
				}()}))}
			case 2066233029:
				arrayIntrinsic_arg_28 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1))
				_ = arrayIntrinsic_arg_28
				arrayIntrinsic_arg_29 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0
				_ = arrayIntrinsic_arg_29
				return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap4 := arrayIntrinsic_arg_29
						_ = arr_val_arrayMap4
						arrayIntrinsic_callback_30 := arrayIntrinsic_arg_28
						arr_go_arrayMap4 := arr_val_arrayMap4
						_ = arr_go_arrayMap4
						res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
						for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
							res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_30, func() gopurs_runtime.Value {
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

func Call_Main_eqM(dictEq1_0 gopurs_runtime.Value, dictEq_1 gopurs_runtime.Value) gopurs_runtime.Value {
	var eqArray3_2_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(dictEq_1)))
	_ = eqArray3_2_0
	eqArray4_3_1 := Call_Data_Eq_eqArray(dictEq_1)
	_ = eqArray4_3_1
	var eqArray5_4_2 *Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]] = Rebox_Main_3790796878_1871481144(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(x_4 gopurs_runtime.Value, y_5 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_4.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_5.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(eqArray4_3_1, "eq"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_4.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_5.UnsafePtr).V1).IntVal) != (0)))
	})))))
	_ = eqArray5_4_2
	var eqArray6_5_3 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(eqArray4_3_1))))
	_ = eqArray6_5_3
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_6 gopurs_runtime.Value, y_7 gopurs_runtime.Value) gopurs_runtime.Value {
		if x_6.Type == 9 {
			switch x_6.IntVal {
			case 3852365315:
				return gopurs_runtime.Bool((y_7.Type == 9 && y_7.IntVal == 3852365315) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_1, "eq"), (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0, (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply2(eqArray3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V1)).IntVal) != (0))))
			case 769986722:
				return gopurs_runtime.Bool((y_7.Type == 9 && y_7.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0)))
			case 2727978561:
				return gopurs_runtime.Bool((y_7.Type == 9 && y_7.IntVal == 2727978561) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq_1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0).IntVal) != (0)))
			case 1830062304:
				var __t_and_7 bool = false
				if y_7.Type == 9 && y_7.IntVal == 1830062304 {
					var __t_and_6 bool = false
					if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_1, "eq"), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_a, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_a).IntVal) != (0) {
						arrayEq_arg_4 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_arrayIgnore
						_ = arrayEq_arg_4
						arrayEq_arg_5 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_arrayIgnore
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
					__t_and_7 = (((((__t_and_6) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_fIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_fa, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_fa).IntVal) != (0))) && (((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_ignore) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_ignore))) && ((gopurs_runtime.Apply2(eqArray5_4_2.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eqArray3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_zArrayA)).IntVal) != (0))
				}
				return gopurs_runtime.Bool(__t_and_7)
			case 3190619783:
				var __t_and_11 bool = false
				if y_7.Type == 9 && y_7.IntVal == 3190619783 {
					var __t_and_10 bool = false
					if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_1, "eq"), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_nested.P_a, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_nested.P_a).IntVal) != (0) {
						arrayEq_arg_8 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_nested.P_arrayIgnore
						_ = arrayEq_arg_8
						arrayEq_arg_9 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_nested.P_arrayIgnore
						_ = arrayEq_arg_9
						__t_and_10 = func() bool {
							arrayEq_leftValue := arrayEq_arg_8
							arrayEq_rightValue := arrayEq_arg_9
							arrayEq_left_10 := arrayEq_leftValue
							_ = arrayEq_left_10
							arrayEq_right_10 := arrayEq_rightValue
							_ = arrayEq_right_10
							return gopurs_runtime.EqualIntArray(arrayEq_left_10, arrayEq_right_10)
							return true
						}()
					}
					__t_and_11 = (((((__t_and_10) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_nested.P_fIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_nested.P_fa, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_nested.P_ignore) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(eqArray5_4_2.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eqArray3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_nested.P_zArrayA)).IntVal) != (0))
				}
				return gopurs_runtime.Bool(__t_and_11)
			case 108241190:
				var __t_and_23 bool = false
				if y_7.Type == 9 && y_7.IntVal == 108241190 {
					var __t_and_14 bool = false
					if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_1, "eq"), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V1).IntVal) != (0)) {
						arrayEq_arg_12 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V2
						_ = arrayEq_arg_12
						arrayEq_arg_13 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V2
						_ = arrayEq_arg_13
						__t_and_14 = func() bool {
							arrayEq_leftValue := arrayEq_arg_12
							arrayEq_rightValue := arrayEq_arg_13
							arrayEq_left_14 := arrayEq_leftValue
							_ = arrayEq_left_14
							arrayEq_right_14 := arrayEq_rightValue
							_ = arrayEq_right_14
							return gopurs_runtime.EqualIntArray(arrayEq_left_14, arrayEq_right_14)
							return true
						}()
					}
					var __t_and_18 bool = false
					if (((__t_and_14) && ((gopurs_runtime.Apply2(eqArray3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V5).IntVal) != (0)) {
						var __t_and_17 bool = false
						if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_1, "eq"), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V6.P_a, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V6.P_a).IntVal) != (0) {
							arrayEq_arg_15 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V6.P_arrayIgnore
							_ = arrayEq_arg_15
							arrayEq_arg_16 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V6.P_arrayIgnore
							_ = arrayEq_arg_16
							__t_and_17 = func() bool {
								arrayEq_leftValue := arrayEq_arg_15
								arrayEq_rightValue := arrayEq_arg_16
								arrayEq_left_17 := arrayEq_leftValue
								_ = arrayEq_left_17
								arrayEq_right_17 := arrayEq_rightValue
								_ = arrayEq_right_17
								return gopurs_runtime.EqualIntArray(arrayEq_left_17, arrayEq_right_17)
								return true
							}()
						}
						__t_and_18 = (((((__t_and_17) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V6.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V6.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V6.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V6.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V6.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V6.P_ignore))) && ((gopurs_runtime.Apply2(eqArray5_4_2.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eqArray3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V6.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V6.P_zArrayA)).IntVal) != (0))
					}
					var __t_and_22 bool = false
					if __t_and_18 {
						var __t_and_21 bool = false
						if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_1, "eq"), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V7.P_nested.P_a, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V7.P_nested.P_a).IntVal) != (0) {
							arrayEq_arg_19 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V7.P_nested.P_arrayIgnore
							_ = arrayEq_arg_19
							arrayEq_arg_20 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V7.P_nested.P_arrayIgnore
							_ = arrayEq_arg_20
							__t_and_21 = func() bool {
								arrayEq_leftValue := arrayEq_arg_19
								arrayEq_rightValue := arrayEq_arg_20
								arrayEq_left_21 := arrayEq_leftValue
								_ = arrayEq_left_21
								arrayEq_right_21 := arrayEq_rightValue
								_ = arrayEq_right_21
								return gopurs_runtime.EqualIntArray(arrayEq_left_21, arrayEq_right_21)
								return true
							}()
						}
						__t_and_22 = (((((__t_and_21) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V7.P_nested.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V7.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V7.P_nested.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V7.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V7.P_nested.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V7.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(eqArray5_4_2.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eqArray3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V7.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V7.P_nested.P_zArrayA)).IntVal) != (0))
					}
					__t_and_23 = __t_and_22
				}
				return gopurs_runtime.Bool(__t_and_23)
			}
		}
		{
			return gopurs_runtime.Bool((x_6.Type == 9 && x_6.IntVal == 2066233029) && ((y_7.Type == 9 && y_7.IntVal == 2066233029) && ((gopurs_runtime.Apply2(eqArray6_5_3.V0, func() gopurs_runtime.Value {
				arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0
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
				arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0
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

func Rebox_Main_1200068938_138441832(in *Constructor_Data_Tuple_Tuple[int64, []string]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = gopurs_runtime.StringArray(in.V1)
	return out
}

func Rebox_Main_138441832_1200068938(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, []string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[int64, []string]{}
	out.V0 = in.V0.IntVal
	out.V1 = gopurs_runtime.BorrowStringArray(in.V1)
	return out
}

func Rebox_Main_138441832_690815662(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, []int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[int64, []int64]{}
	out.V0 = in.V0.IntVal
	out.V1 = gopurs_runtime.UnboxIntArray(in.V1)
	return out
}

func Rebox_Main_138441832_749979413(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{}
	out.V0 = in.V0.IntVal
	out.V1 = gopurs_runtime.ArrayValues(in.V1)
	return out
}

func Rebox_Main_1728839155_138441832(in *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = in.V1
	return out
}

func Rebox_Main_2450374787_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1161550504(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_131790935(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]string])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1871481144(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1939691112(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_378698611(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]int64])(unsafe.Pointer(in))
}

func Rebox_Main_690815662_138441832(in *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = gopurs_runtime.IntArray(in.V1)
	return out
}

func Rebox_Main_749979413_138441832(in *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = gopurs_runtime.Array(in.V1)
	return out
}

func UnboxRec_Main_2033327781(orig gopurs_runtime.Value) GRec_Main_2033327781 {
	_ = orig
	clone := struct {
		P_a           string
		P_arrayIgnore []int64
		P_empty       struct {
		}
		P_fIgnore    []int64
		P_fa         []string
		P_ignore     int64
		P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []string]
		P_zArrayA    []string
	}{}
	clone.P_a = gopurs_runtime.RecordGet(orig, "a").StrVal()
	clone.P_arrayIgnore = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "arrayIgnore"))
	clone.P_empty = func() struct {
	} {
		orig := gopurs_runtime.RecordGet(orig, "empty")
		_ = orig
		clone := struct {
		}{}

		return clone
	}()
	clone.P_fIgnore = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "fIgnore"))
	clone.P_fa = gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(orig, "fa"))
	clone.P_ignore = gopurs_runtime.RecordGet(orig, "ignore").IntVal
	clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.RecordGet(orig, "recursiveA"), Rebox_Main_138441832_1200068938)
	clone.P_zArrayA = gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(orig, "zArrayA"))
	return clone
}

func UnboxRec_Main_2333658174(orig gopurs_runtime.Value) GRec_Main_2333658174 {
	_ = orig
	clone := struct {
		P_a           gopurs_runtime.Value
		P_arrayIgnore []int64
		P_empty       struct {
		}
		P_fIgnore    gopurs_runtime.Value
		P_fa         gopurs_runtime.Value
		P_ignore     int64
		P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
		P_zArrayA    []gopurs_runtime.Value
	}{}
	clone.P_a = gopurs_runtime.RecordGet(orig, "a")
	clone.P_arrayIgnore = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "arrayIgnore"))
	clone.P_empty = func() struct {
	} {
		orig := gopurs_runtime.RecordGet(orig, "empty")
		_ = orig
		clone := struct {
		}{}

		return clone
	}()
	clone.P_fIgnore = gopurs_runtime.RecordGet(orig, "fIgnore")
	clone.P_fa = gopurs_runtime.RecordGet(orig, "fa")
	clone.P_ignore = gopurs_runtime.RecordGet(orig, "ignore").IntVal
	clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.RecordGet(orig, "recursiveA"), Rebox_Main_138441832_749979413)
	clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "zArrayA"))
	return clone
}

func UnboxRec_Main_2937441285(orig gopurs_runtime.Value) GRec_Main_2937441285 {
	_ = orig
	clone := struct {
		P_a           int64
		P_arrayIgnore []int64
		P_empty       struct {
		}
		P_fIgnore    []int64
		P_fa         []int64
		P_ignore     int64
		P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []int64]
		P_zArrayA    []int64
	}{}
	clone.P_a = gopurs_runtime.RecordGet(orig, "a").IntVal
	clone.P_arrayIgnore = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "arrayIgnore"))
	clone.P_empty = func() struct {
	} {
		orig := gopurs_runtime.RecordGet(orig, "empty")
		_ = orig
		clone := struct {
		}{}

		return clone
	}()
	clone.P_fIgnore = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "fIgnore"))
	clone.P_fa = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "fa"))
	clone.P_ignore = gopurs_runtime.RecordGet(orig, "ignore").IntVal
	clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.RecordGet(orig, "recursiveA"), Rebox_Main_138441832_690815662)
	clone.P_zArrayA = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "zArrayA"))
	return clone
}

func BoxRec_Main_2033327781(orig GRec_Main_2033327781) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(orig.P_a), gopurs_runtime.IntArray(orig.P_arrayIgnore), func() gopurs_runtime.Value {
		orig := orig.P_empty
		_ = orig
		return gopurs_runtime.RecordDict0()
	}(), gopurs_runtime.IntArray(orig.P_fIgnore), gopurs_runtime.StringArray(orig.P_fa), gopurs_runtime.Int(orig.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(orig.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(orig.P_zArrayA)})
}

func BoxRec_Main_2333658174(orig GRec_Main_2333658174) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{orig.P_a, gopurs_runtime.IntArray(orig.P_arrayIgnore), func() gopurs_runtime.Value {
		orig := orig.P_empty
		_ = orig
		return gopurs_runtime.RecordDict0()
	}(), orig.P_fIgnore, orig.P_fa, gopurs_runtime.Int(orig.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(orig.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.Array(orig.P_zArrayA)})
}

func BoxRec_Main_2937441285(orig GRec_Main_2937441285) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Int(orig.P_a), gopurs_runtime.IntArray(orig.P_arrayIgnore), func() gopurs_runtime.Value {
		orig := orig.P_empty
		_ = orig
		return gopurs_runtime.RecordDict0()
	}(), gopurs_runtime.IntArray(orig.P_fIgnore), gopurs_runtime.IntArray(orig.P_fa), gopurs_runtime.Int(orig.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(orig.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), gopurs_runtime.IntArray(orig.P_zArrayA)})
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("eq")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("nested")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA")
