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
			var __local_var_1_1 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_1_1
			__local_var_2_2 := Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(x_2 gopurs_runtime.Value, y_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_2.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_3.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(__local_var_1_1.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_2.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_3.UnsafePtr).V1).IntVal) != (0)))
			})))
			_ = __local_var_2_2
			var __local_var_3_3 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_3_3
			__local_var_4_4 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray2()))
			__local_var_5_5 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray2()))
			__native_fn_14 := func(v1_6 GRec_Main_1615181700) gopurs_runtime.Value {
				arrayIntrinsic_arg_6 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_6
				arrayIntrinsic_arg_7 := v1_6.P_nested.P_fa
				_ = arrayIntrinsic_arg_7
				arrayIntrinsic_arg_10 := func(m_7 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_8 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_8
					arrayIntrinsic_arg_9 := (m_7).V1
					_ = arrayIntrinsic_arg_9
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_7).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap16 := arrayIntrinsic_arg_9
						_ = arr_val_arrayMap16
						arr_go_arrayMap16 := arr_val_arrayMap16
						_ = arr_go_arrayMap16
						res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
						for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
							res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16.IntVal)
						}
						return res_go_arrayMap16
					}())})
				}
				_ = arrayIntrinsic_arg_10
				arrayIntrinsic_arg_11 := v1_6.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_11
				arrayIntrinsic_arg_12 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_12
				arrayIntrinsic_arg_13 := v1_6.P_nested.P_zArrayA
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
						clone := v1_6
						clone.P_nested.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl(v1_6.P_nested.P_a.IntVal))
						clone.P_nested.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap14 := arrayIntrinsic_arg_7
							_ = arr_val_arrayMap14
							arr_go_arrayMap14 := gopurs_runtime.ArrayValues(arr_val_arrayMap14)
							_ = arr_go_arrayMap14
							res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
							for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
								res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14.IntVal)
							}
							return res_go_arrayMap14
						}())
						clone.P_nested.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap14 := arrayIntrinsic_arg_11
							_ = arr_val_arrayMap14
							arr_go_arrayMap14 := arr_val_arrayMap14
							_ = arr_go_arrayMap14
							res_go_arrayMap14 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap14))
							for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
								res_go_arrayMap14[i_arrayMap14] = arrayIntrinsic_arg_10(v_arrayMap14)
							}
							return res_go_arrayMap14
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap14 := arrayIntrinsic_arg_13
							_ = arr_val_arrayMap14
							arr_go_arrayMap14 := arr_val_arrayMap14
							_ = arr_go_arrayMap14
							res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
							for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
								res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14.IntVal)
							}
							return res_go_arrayMap14
						}()))
						return clone
					}()
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2333658174(orig.P_nested))
				}()
			}
			arrayIntrinsic_arg_15 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_6 gopurs_runtime.Value) gopurs_runtime.Value {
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
					orig := v1_6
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
			return gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - Fun3", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_6 gopurs_runtime.Value, rb_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_5_5.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_4_4.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_3_3.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "recursiveA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "zArrayA")).IntVal) != (0))))))))
			}))))), "eq"), func() gopurs_runtime.Value {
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
						arr_val_arrayMap8 := arrayIntrinsic_arg_16
						_ = arr_val_arrayMap8
						arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
						arr_go_arrayMap8 := arr_val_arrayMap8
						_ = arr_go_arrayMap8
						res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
						for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
							res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, func() gopurs_runtime.Value {
								arr := v_arrayMap8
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
						return res_go_arrayMap8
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
		var __t50 gopurs_runtime.Value
		{
			var __t_tag_1 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_1
			if __t_tag_1.Type == 9 && __t_tag_1.IntVal == 3852365315 {
				arrayIntrinsic_arg_2 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_2
				arrayIntrinsic_arg_3 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V1
				_ = arrayIntrinsic_arg_3
				__t50 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap5 := arrayIntrinsic_arg_3
					_ = arr_val_arrayMap5
					arr_go_arrayMap5 := arr_val_arrayMap5
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]string, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = Data_Show_ShowIntImpl(v_arrayMap5.IntVal)
					}
					return res_go_arrayMap5
				}()))}))}
				goto end_branch_50
			}
		}
		{
			var __t_tag_4 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_4
			if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 769986722 {
				__t50 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0}))}
				goto end_branch_50
			}
		}
		{
			var __t_tag_5 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_5
			if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 2727978561 {
				arrayIntrinsic_arg_6 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_6
				arrayIntrinsic_arg_7 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_7
				__t50 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap5 := arrayIntrinsic_arg_7
					_ = arr_val_arrayMap5
					arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]string, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = Data_Show_ShowIntImpl(v_arrayMap5.IntVal)
					}
					return res_go_arrayMap5
				}())}))}
				goto end_branch_50
			}
		}
		{
			var __t_tag_8 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_8
			if __t_tag_8.Type == 9 && __t_tag_8.IntVal == 1830062304 {
				arrayIntrinsic_arg_9 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_9
				arrayIntrinsic_arg_10 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_fa
				_ = arrayIntrinsic_arg_10
				arrayIntrinsic_arg_13 := func(m_0 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_11 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_11
					arrayIntrinsic_arg_12 := (m_0).V1
					_ = arrayIntrinsic_arg_12
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_0).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap8 := arrayIntrinsic_arg_12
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
				_ = arrayIntrinsic_arg_13
				arrayIntrinsic_arg_14 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_14
				arrayIntrinsic_arg_15 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_15
				arrayIntrinsic_arg_16 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_16
				__t50 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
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
						arr_val_arrayMap6 := arrayIntrinsic_arg_10
						_ = arr_val_arrayMap6
						arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
						_ = arr_go_arrayMap6
						res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
						for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
							res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
						}
						return res_go_arrayMap6
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap6 := arrayIntrinsic_arg_14
						_ = arr_val_arrayMap6
						arr_go_arrayMap6 := arr_val_arrayMap6
						_ = arr_go_arrayMap6
						res_go_arrayMap6 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap6))
						for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
							res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_13(v_arrayMap6)
						}
						return res_go_arrayMap6
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap6 := arrayIntrinsic_arg_16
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
				}())}))}
				goto end_branch_50
			}
		}
		{
			var __t_tag_17 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_17
			if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 3190619783 {
				arrayIntrinsic_arg_18 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_18
				arrayIntrinsic_arg_19 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_fa
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_22 := func(m_0 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_20 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_20
					arrayIntrinsic_arg_21 := (m_0).V1
					_ = arrayIntrinsic_arg_21
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_0).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap9 := arrayIntrinsic_arg_21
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
				_ = arrayIntrinsic_arg_22
				arrayIntrinsic_arg_23 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_23
				arrayIntrinsic_arg_24 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_24
				arrayIntrinsic_arg_25 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_25
				__t50 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap7 := arrayIntrinsic_arg_19
							_ = arr_val_arrayMap7
							arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
							_ = arr_go_arrayMap7
							res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
							for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
								res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7.IntVal)
							}
							return res_go_arrayMap7
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap7 := arrayIntrinsic_arg_23
							_ = arr_val_arrayMap7
							arr_go_arrayMap7 := arr_val_arrayMap7
							_ = arr_go_arrayMap7
							res_go_arrayMap7 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap7))
							for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
								res_go_arrayMap7[i_arrayMap7] = arrayIntrinsic_arg_22(v_arrayMap7)
							}
							return res_go_arrayMap7
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap7 := arrayIntrinsic_arg_25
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
					}()
					return clone
				}()}))}
				goto end_branch_50
			}
		}
		{
			var __t_tag_26 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_26
			if __t_tag_26.Type == 9 && __t_tag_26.IntVal == 108241190 {
				arrayIntrinsic_arg_27 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_27
				arrayIntrinsic_arg_28 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V3
				_ = arrayIntrinsic_arg_28
				arrayIntrinsic_arg_29 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_29
				arrayIntrinsic_arg_30 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V4
				_ = arrayIntrinsic_arg_30
				arrayIntrinsic_arg_31 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_31
				arrayIntrinsic_arg_32 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_fa
				_ = arrayIntrinsic_arg_32
				arrayIntrinsic_arg_35 := func(m_0 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_33 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_33
					arrayIntrinsic_arg_34 := (m_0).V1
					_ = arrayIntrinsic_arg_34
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_0).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap8 := arrayIntrinsic_arg_34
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
				_ = arrayIntrinsic_arg_35
				arrayIntrinsic_arg_36 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_36
				arrayIntrinsic_arg_37 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_37
				arrayIntrinsic_arg_38 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_38
				arrayIntrinsic_arg_39 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_39
				arrayIntrinsic_arg_40 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_fa
				_ = arrayIntrinsic_arg_40
				arrayIntrinsic_arg_43 := func(m_0 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_41 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_41
					arrayIntrinsic_arg_42 := (m_0).V1
					_ = arrayIntrinsic_arg_42
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_0).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap9 := arrayIntrinsic_arg_42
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
				_ = arrayIntrinsic_arg_43
				arrayIntrinsic_arg_44 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_44
				arrayIntrinsic_arg_45 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_45
				arrayIntrinsic_arg_46 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_46
				__t50 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap5 := arrayIntrinsic_arg_28
					_ = arr_val_arrayMap5
					arr_go_arrayMap5 := arr_val_arrayMap5
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]string, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = Data_Show_ShowIntImpl(v_arrayMap5.IntVal)
					}
					return res_go_arrayMap5
				}())), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap5 := arrayIntrinsic_arg_30
					_ = arr_val_arrayMap5
					arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]string, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = Data_Show_ShowIntImpl(v_arrayMap5.IntVal)
					}
					return res_go_arrayMap5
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
						arr_val_arrayMap6 := arrayIntrinsic_arg_32
						_ = arr_val_arrayMap6
						arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
						_ = arr_go_arrayMap6
						res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
						for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
							res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
						}
						return res_go_arrayMap6
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap6 := arrayIntrinsic_arg_36
						_ = arr_val_arrayMap6
						arr_go_arrayMap6 := arr_val_arrayMap6
						_ = arr_go_arrayMap6
						res_go_arrayMap6 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap6))
						for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
							res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_35(v_arrayMap6)
						}
						return res_go_arrayMap6
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap6 := arrayIntrinsic_arg_38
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
				}()), func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap7 := arrayIntrinsic_arg_40
							_ = arr_val_arrayMap7
							arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
							_ = arr_go_arrayMap7
							res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
							for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
								res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7.IntVal)
							}
							return res_go_arrayMap7
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap7 := arrayIntrinsic_arg_44
							_ = arr_val_arrayMap7
							arr_go_arrayMap7 := arr_val_arrayMap7
							_ = arr_go_arrayMap7
							res_go_arrayMap7 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap7))
							for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
								res_go_arrayMap7[i_arrayMap7] = arrayIntrinsic_arg_43(v_arrayMap7)
							}
							return res_go_arrayMap7
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap7 := arrayIntrinsic_arg_46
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
					}()
					return clone
				}()}))}
				goto end_branch_50
			}
		}
		{
			var __t_tag_47 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_47
			if __t_tag_47.Type == 9 && __t_tag_47.IntVal == 2066233029 {
				arrayIntrinsic_arg_48 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
				_ = arrayIntrinsic_arg_48
				arrayIntrinsic_arg_49 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_49
				__t50 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap5 := arrayIntrinsic_arg_49
						_ = arr_val_arrayMap5
						arrayIntrinsic_callback_50 := arrayIntrinsic_arg_48
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_50, func() gopurs_runtime.Value {
								arr := v_arrayMap5
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = gopurs_runtime.Array(v)
								}
								return gopurs_runtime.Array(boxed)
							}())
						}
						return res_go_arrayMap5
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
				goto end_branch_50
			}
		}
		{
			__t50 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_50:
		__local_var_0_0 := Call_Data_Function_apply__2985256054(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M0", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t50, Get_Main_m0R()).IntVal) != (0))
		_dollar___unused_1_51 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_51
		_dollar___unused_2_52 := gopurs_runtime.Apply(Call_Data_Function_apply__932114198(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M1", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}, gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_52
		var __t103 gopurs_runtime.Value
		{
			var __t_tag_54 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_54
			if __t_tag_54.Type == 9 && __t_tag_54.IntVal == 3852365315 {
				arrayIntrinsic_arg_55 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_55
				arrayIntrinsic_arg_56 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V1
				_ = arrayIntrinsic_arg_56
				__t103 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_56
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := arr_val_arrayMap8
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
				}()))}))}
				goto end_branch_103
			}
		}
		{
			var __t_tag_57 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_57
			if __t_tag_57.Type == 9 && __t_tag_57.IntVal == 769986722 {
				__t103 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0}))}
				goto end_branch_103
			}
		}
		{
			var __t_tag_58 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_58
			if __t_tag_58.Type == 9 && __t_tag_58.IntVal == 2727978561 {
				arrayIntrinsic_arg_59 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_59
				arrayIntrinsic_arg_60 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_60
				__t103 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_60
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
				}())}))}
				goto end_branch_103
			}
		}
		{
			var __t_tag_61 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_61
			if __t_tag_61.Type == 9 && __t_tag_61.IntVal == 1830062304 {
				arrayIntrinsic_arg_62 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_62
				arrayIntrinsic_arg_63 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_fa
				_ = arrayIntrinsic_arg_63
				arrayIntrinsic_arg_66 := func(m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_64 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_64
					arrayIntrinsic_arg_65 := (m_3).V1
					_ = arrayIntrinsic_arg_65
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_3).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap11 := arrayIntrinsic_arg_65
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
				_ = arrayIntrinsic_arg_66
				arrayIntrinsic_arg_67 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_67
				arrayIntrinsic_arg_68 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_68
				arrayIntrinsic_arg_69 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_69
				__t103 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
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
						arr_val_arrayMap9 := arrayIntrinsic_arg_63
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
						arr_val_arrayMap9 := arrayIntrinsic_arg_67
						_ = arr_val_arrayMap9
						arr_go_arrayMap9 := arr_val_arrayMap9
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = arrayIntrinsic_arg_66(v_arrayMap9)
						}
						return res_go_arrayMap9
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap9 := arrayIntrinsic_arg_69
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
				goto end_branch_103
			}
		}
		{
			var __t_tag_70 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_70
			if __t_tag_70.Type == 9 && __t_tag_70.IntVal == 3190619783 {
				arrayIntrinsic_arg_71 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_71
				arrayIntrinsic_arg_72 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_fa
				_ = arrayIntrinsic_arg_72
				arrayIntrinsic_arg_75 := func(m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_73 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_73
					arrayIntrinsic_arg_74 := (m_3).V1
					_ = arrayIntrinsic_arg_74
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_3).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap12 := arrayIntrinsic_arg_74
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
				_ = arrayIntrinsic_arg_75
				arrayIntrinsic_arg_76 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_76
				arrayIntrinsic_arg_77 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_77
				arrayIntrinsic_arg_78 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_78
				__t103 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap10 := arrayIntrinsic_arg_72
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
							arr_val_arrayMap10 := arrayIntrinsic_arg_76
							_ = arr_val_arrayMap10
							arr_go_arrayMap10 := arr_val_arrayMap10
							_ = arr_go_arrayMap10
							res_go_arrayMap10 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap10))
							for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
								res_go_arrayMap10[i_arrayMap10] = arrayIntrinsic_arg_75(v_arrayMap10)
							}
							return res_go_arrayMap10
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap10 := arrayIntrinsic_arg_78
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
				goto end_branch_103
			}
		}
		{
			var __t_tag_79 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_79
			if __t_tag_79.Type == 9 && __t_tag_79.IntVal == 108241190 {
				arrayIntrinsic_arg_80 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_80
				arrayIntrinsic_arg_81 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V3
				_ = arrayIntrinsic_arg_81
				arrayIntrinsic_arg_82 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_82
				arrayIntrinsic_arg_83 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V4
				_ = arrayIntrinsic_arg_83
				arrayIntrinsic_arg_84 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_84
				arrayIntrinsic_arg_85 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_fa
				_ = arrayIntrinsic_arg_85
				arrayIntrinsic_arg_88 := func(m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_86 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_86
					arrayIntrinsic_arg_87 := (m_3).V1
					_ = arrayIntrinsic_arg_87
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_3).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap11 := arrayIntrinsic_arg_87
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
				_ = arrayIntrinsic_arg_88
				arrayIntrinsic_arg_89 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_89
				arrayIntrinsic_arg_90 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_90
				arrayIntrinsic_arg_91 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_91
				arrayIntrinsic_arg_92 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_92
				arrayIntrinsic_arg_93 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_fa
				_ = arrayIntrinsic_arg_93
				arrayIntrinsic_arg_96 := func(m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_94 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_94
					arrayIntrinsic_arg_95 := (m_3).V1
					_ = arrayIntrinsic_arg_95
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_3).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap12 := arrayIntrinsic_arg_95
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
				_ = arrayIntrinsic_arg_96
				arrayIntrinsic_arg_97 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_97
				arrayIntrinsic_arg_98 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_98
				arrayIntrinsic_arg_99 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_99
				__t103 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_81
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := arr_val_arrayMap8
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
				}())), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_83
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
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
						arr_val_arrayMap9 := arrayIntrinsic_arg_85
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
						arr_val_arrayMap9 := arrayIntrinsic_arg_89
						_ = arr_val_arrayMap9
						arr_go_arrayMap9 := arr_val_arrayMap9
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = arrayIntrinsic_arg_88(v_arrayMap9)
						}
						return res_go_arrayMap9
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap9 := arrayIntrinsic_arg_91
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
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap10 := arrayIntrinsic_arg_93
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
							arr_val_arrayMap10 := arrayIntrinsic_arg_97
							_ = arr_val_arrayMap10
							arr_go_arrayMap10 := arr_val_arrayMap10
							_ = arr_go_arrayMap10
							res_go_arrayMap10 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap10))
							for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
								res_go_arrayMap10[i_arrayMap10] = arrayIntrinsic_arg_96(v_arrayMap10)
							}
							return res_go_arrayMap10
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap10 := arrayIntrinsic_arg_99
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
				goto end_branch_103
			}
		}
		{
			var __t_tag_100 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_100
			if __t_tag_100.Type == 9 && __t_tag_100.IntVal == 2066233029 {
				arrayIntrinsic_arg_101 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
				_ = arrayIntrinsic_arg_101
				arrayIntrinsic_arg_102 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_102
				__t103 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap8 := arrayIntrinsic_arg_102
						_ = arr_val_arrayMap8
						arrayIntrinsic_callback_103 := arrayIntrinsic_arg_101
						arr_go_arrayMap8 := arr_val_arrayMap8
						_ = arr_go_arrayMap8
						res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
						for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
							res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_103, func() gopurs_runtime.Value {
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
				goto end_branch_103
			}
		}
		{
			__t103 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_103:
		_dollar___unused_3_53 := gopurs_runtime.Apply(Call_Data_Function_apply__2315596342(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M2", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t103, Get_Main_m2R()).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_53
		arrayIntrinsic_arg_105 := Get_Data_Show_showIntImpl()
		_ = arrayIntrinsic_arg_105
		arrayIntrinsic_arg_106 := []int64{int64(73)}
		_ = arrayIntrinsic_arg_106
		arrayIntrinsic_arg_109 := func(m_4 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
			arrayIntrinsic_arg_107 := Get_Data_Show_showIntImpl()
			_ = arrayIntrinsic_arg_107
			arrayIntrinsic_arg_108 := (m_4).V1
			_ = arrayIntrinsic_arg_108
			return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_4).V0, gopurs_runtime.StringArray(func() []string {
				arr_val_arrayMap11 := arrayIntrinsic_arg_108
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
		_ = arrayIntrinsic_arg_109
		arrayIntrinsic_arg_110 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(UnboxRec_Main_2937441285(Get_Main_recordValueL()).P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413)
		_ = arrayIntrinsic_arg_110
		arrayIntrinsic_arg_111 := Get_Data_Show_showIntImpl()
		_ = arrayIntrinsic_arg_111
		arrayIntrinsic_arg_112 := gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{int64(72)}))
		_ = arrayIntrinsic_arg_112
		_dollar___unused_4_104 := gopurs_runtime.Apply(Call_Data_Function_apply__3739200726(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M3", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_799729626) GRec_Main_2333658174 {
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
				arr_val_arrayMap9 := arrayIntrinsic_arg_106
				_ = arr_val_arrayMap9
				arr_go_arrayMap9 := arr_val_arrayMap9
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]string, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = Data_Show_ShowIntImpl(v_arrayMap9)
				}
				return res_go_arrayMap9
			}()))
			clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
				arr_val_arrayMap9 := arrayIntrinsic_arg_110
				_ = arr_val_arrayMap9
				arr_go_arrayMap9 := arr_val_arrayMap9
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = arrayIntrinsic_arg_109(v_arrayMap9)
				}
				return res_go_arrayMap9
			}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
			clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
				arr_val_arrayMap9 := arrayIntrinsic_arg_112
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
		}())}))}, gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_104
		var __t163 gopurs_runtime.Value
		{
			var __t_tag_114 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_114
			if __t_tag_114.Type == 9 && __t_tag_114.IntVal == 3852365315 {
				arrayIntrinsic_arg_115 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_115
				arrayIntrinsic_arg_116 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V1
				_ = arrayIntrinsic_arg_116
				__t163 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap10 := arrayIntrinsic_arg_116
					_ = arr_val_arrayMap10
					arr_go_arrayMap10 := arr_val_arrayMap10
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
					}
					return res_go_arrayMap10
				}()))}))}
				goto end_branch_163
			}
		}
		{
			var __t_tag_117 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_117
			if __t_tag_117.Type == 9 && __t_tag_117.IntVal == 769986722 {
				__t163 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0}))}
				goto end_branch_163
			}
		}
		{
			var __t_tag_118 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_118
			if __t_tag_118.Type == 9 && __t_tag_118.IntVal == 2727978561 {
				arrayIntrinsic_arg_119 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_119
				arrayIntrinsic_arg_120 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_120
				__t163 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap10 := arrayIntrinsic_arg_120
					_ = arr_val_arrayMap10
					arr_go_arrayMap10 := gopurs_runtime.ArrayValues(arr_val_arrayMap10)
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
					}
					return res_go_arrayMap10
				}())}))}
				goto end_branch_163
			}
		}
		{
			var __t_tag_121 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_121
			if __t_tag_121.Type == 9 && __t_tag_121.IntVal == 1830062304 {
				arrayIntrinsic_arg_122 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_122
				arrayIntrinsic_arg_123 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_fa
				_ = arrayIntrinsic_arg_123
				arrayIntrinsic_arg_126 := func(m_5 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_124 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_124
					arrayIntrinsic_arg_125 := (m_5).V1
					_ = arrayIntrinsic_arg_125
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_5).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap13 := arrayIntrinsic_arg_125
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
				_ = arrayIntrinsic_arg_126
				arrayIntrinsic_arg_127 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_127
				arrayIntrinsic_arg_128 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_128
				arrayIntrinsic_arg_129 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_129
				__t163 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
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
						arr_val_arrayMap11 := arrayIntrinsic_arg_123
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
						arr_val_arrayMap11 := arrayIntrinsic_arg_127
						_ = arr_val_arrayMap11
						arr_go_arrayMap11 := arr_val_arrayMap11
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = arrayIntrinsic_arg_126(v_arrayMap11)
						}
						return res_go_arrayMap11
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap11 := arrayIntrinsic_arg_129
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
				goto end_branch_163
			}
		}
		{
			var __t_tag_130 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_130
			if __t_tag_130.Type == 9 && __t_tag_130.IntVal == 3190619783 {
				arrayIntrinsic_arg_131 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_131
				arrayIntrinsic_arg_132 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_fa
				_ = arrayIntrinsic_arg_132
				arrayIntrinsic_arg_135 := func(m_5 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_133 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_133
					arrayIntrinsic_arg_134 := (m_5).V1
					_ = arrayIntrinsic_arg_134
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_5).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_134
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
				_ = arrayIntrinsic_arg_135
				arrayIntrinsic_arg_136 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_136
				arrayIntrinsic_arg_137 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_137
				arrayIntrinsic_arg_138 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_138
				__t163 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap12 := arrayIntrinsic_arg_132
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
							arr_val_arrayMap12 := arrayIntrinsic_arg_136
							_ = arr_val_arrayMap12
							arr_go_arrayMap12 := arr_val_arrayMap12
							_ = arr_go_arrayMap12
							res_go_arrayMap12 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap12))
							for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
								res_go_arrayMap12[i_arrayMap12] = arrayIntrinsic_arg_135(v_arrayMap12)
							}
							return res_go_arrayMap12
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap12 := arrayIntrinsic_arg_138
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
				goto end_branch_163
			}
		}
		{
			var __t_tag_139 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_139
			if __t_tag_139.Type == 9 && __t_tag_139.IntVal == 108241190 {
				arrayIntrinsic_arg_140 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_140
				arrayIntrinsic_arg_141 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V3
				_ = arrayIntrinsic_arg_141
				arrayIntrinsic_arg_142 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_142
				arrayIntrinsic_arg_143 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V4
				_ = arrayIntrinsic_arg_143
				arrayIntrinsic_arg_144 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_144
				arrayIntrinsic_arg_145 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_fa
				_ = arrayIntrinsic_arg_145
				arrayIntrinsic_arg_148 := func(m_5 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_146 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_146
					arrayIntrinsic_arg_147 := (m_5).V1
					_ = arrayIntrinsic_arg_147
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_5).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap13 := arrayIntrinsic_arg_147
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
				_ = arrayIntrinsic_arg_148
				arrayIntrinsic_arg_149 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_149
				arrayIntrinsic_arg_150 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_150
				arrayIntrinsic_arg_151 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_151
				arrayIntrinsic_arg_152 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_152
				arrayIntrinsic_arg_153 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_fa
				_ = arrayIntrinsic_arg_153
				arrayIntrinsic_arg_156 := func(m_5 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_154 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_154
					arrayIntrinsic_arg_155 := (m_5).V1
					_ = arrayIntrinsic_arg_155
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_5).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_155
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
				_ = arrayIntrinsic_arg_156
				arrayIntrinsic_arg_157 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_157
				arrayIntrinsic_arg_158 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_158
				arrayIntrinsic_arg_159 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_159
				__t163 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap10 := arrayIntrinsic_arg_141
					_ = arr_val_arrayMap10
					arr_go_arrayMap10 := arr_val_arrayMap10
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
					}
					return res_go_arrayMap10
				}())), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap10 := arrayIntrinsic_arg_143
					_ = arr_val_arrayMap10
					arr_go_arrayMap10 := gopurs_runtime.ArrayValues(arr_val_arrayMap10)
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
					}
					return res_go_arrayMap10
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
						arr_val_arrayMap11 := arrayIntrinsic_arg_145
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
						arr_val_arrayMap11 := arrayIntrinsic_arg_149
						_ = arr_val_arrayMap11
						arr_go_arrayMap11 := arr_val_arrayMap11
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = arrayIntrinsic_arg_148(v_arrayMap11)
						}
						return res_go_arrayMap11
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap11 := arrayIntrinsic_arg_151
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
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap12 := arrayIntrinsic_arg_153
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
							arr_val_arrayMap12 := arrayIntrinsic_arg_157
							_ = arr_val_arrayMap12
							arr_go_arrayMap12 := arr_val_arrayMap12
							_ = arr_go_arrayMap12
							res_go_arrayMap12 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap12))
							for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
								res_go_arrayMap12[i_arrayMap12] = arrayIntrinsic_arg_156(v_arrayMap12)
							}
							return res_go_arrayMap12
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap12 := arrayIntrinsic_arg_159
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
				goto end_branch_163
			}
		}
		{
			var __t_tag_160 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_160
			if __t_tag_160.Type == 9 && __t_tag_160.IntVal == 2066233029 {
				arrayIntrinsic_arg_161 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
				_ = arrayIntrinsic_arg_161
				arrayIntrinsic_arg_162 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_162
				__t163 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap10 := arrayIntrinsic_arg_162
						_ = arr_val_arrayMap10
						arrayIntrinsic_callback_163 := arrayIntrinsic_arg_161
						arr_go_arrayMap10 := arr_val_arrayMap10
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]gopurs_runtime.Value, len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = gopurs_runtime.Apply(arrayIntrinsic_callback_163, func() gopurs_runtime.Value {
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
				goto end_branch_163
			}
		}
		{
			__t163 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_163:
		_dollar___unused_5_113 := gopurs_runtime.Apply(Call_Data_Function_apply__3659178742(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M4", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t163, Get_Main_m4R()).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_5_113
		var __t214 gopurs_runtime.Value
		{
			var __t_tag_165 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_165
			if __t_tag_165.Type == 9 && __t_tag_165.IntVal == 3852365315 {
				arrayIntrinsic_arg_166 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_166
				arrayIntrinsic_arg_167 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V1
				_ = arrayIntrinsic_arg_167
				__t214 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap11 := arrayIntrinsic_arg_167
					_ = arr_val_arrayMap11
					arr_go_arrayMap11 := arr_val_arrayMap11
					_ = arr_go_arrayMap11
					res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
					for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
						res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
					}
					return res_go_arrayMap11
				}()))}))}
				goto end_branch_214
			}
		}
		{
			var __t_tag_168 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_168
			if __t_tag_168.Type == 9 && __t_tag_168.IntVal == 769986722 {
				__t214 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0}))}
				goto end_branch_214
			}
		}
		{
			var __t_tag_169 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_169
			if __t_tag_169.Type == 9 && __t_tag_169.IntVal == 2727978561 {
				arrayIntrinsic_arg_170 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_170
				arrayIntrinsic_arg_171 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_171
				__t214 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap11 := arrayIntrinsic_arg_171
					_ = arr_val_arrayMap11
					arr_go_arrayMap11 := gopurs_runtime.ArrayValues(arr_val_arrayMap11)
					_ = arr_go_arrayMap11
					res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
					for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
						res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
					}
					return res_go_arrayMap11
				}())}))}
				goto end_branch_214
			}
		}
		{
			var __t_tag_172 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_172
			if __t_tag_172.Type == 9 && __t_tag_172.IntVal == 1830062304 {
				arrayIntrinsic_arg_173 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_173
				arrayIntrinsic_arg_174 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_fa
				_ = arrayIntrinsic_arg_174
				arrayIntrinsic_arg_177 := func(m_6 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_175 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_175
					arrayIntrinsic_arg_176 := (m_6).V1
					_ = arrayIntrinsic_arg_176
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_6).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_176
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
				_ = arrayIntrinsic_arg_177
				arrayIntrinsic_arg_178 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_178
				arrayIntrinsic_arg_179 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_179
				arrayIntrinsic_arg_180 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_180
				__t214 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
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
						arr_val_arrayMap12 := arrayIntrinsic_arg_174
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := gopurs_runtime.ArrayValues(arr_val_arrayMap12)
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
						}
						return res_go_arrayMap12
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap12 := arrayIntrinsic_arg_178
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := arr_val_arrayMap12
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = arrayIntrinsic_arg_177(v_arrayMap12)
						}
						return res_go_arrayMap12
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap12 := arrayIntrinsic_arg_180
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
				}())}))}
				goto end_branch_214
			}
		}
		{
			var __t_tag_181 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_181
			if __t_tag_181.Type == 9 && __t_tag_181.IntVal == 3190619783 {
				arrayIntrinsic_arg_182 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_182
				arrayIntrinsic_arg_183 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_fa
				_ = arrayIntrinsic_arg_183
				arrayIntrinsic_arg_186 := func(m_6 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_184 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_184
					arrayIntrinsic_arg_185 := (m_6).V1
					_ = arrayIntrinsic_arg_185
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_6).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap15 := arrayIntrinsic_arg_185
						_ = arr_val_arrayMap15
						arr_go_arrayMap15 := arr_val_arrayMap15
						_ = arr_go_arrayMap15
						res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
						for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
							res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15.IntVal)
						}
						return res_go_arrayMap15
					}())})
				}
				_ = arrayIntrinsic_arg_186
				arrayIntrinsic_arg_187 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_187
				arrayIntrinsic_arg_188 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_188
				arrayIntrinsic_arg_189 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_189
				__t214 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap13 := arrayIntrinsic_arg_183
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := gopurs_runtime.ArrayValues(arr_val_arrayMap13)
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
							}
							return res_go_arrayMap13
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap13 := arrayIntrinsic_arg_187
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := arr_val_arrayMap13
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = arrayIntrinsic_arg_186(v_arrayMap13)
							}
							return res_go_arrayMap13
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap13 := arrayIntrinsic_arg_189
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := arr_val_arrayMap13
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
							}
							return res_go_arrayMap13
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_214
			}
		}
		{
			var __t_tag_190 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_190
			if __t_tag_190.Type == 9 && __t_tag_190.IntVal == 108241190 {
				arrayIntrinsic_arg_191 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_191
				arrayIntrinsic_arg_192 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V3
				_ = arrayIntrinsic_arg_192
				arrayIntrinsic_arg_193 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_193
				arrayIntrinsic_arg_194 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V4
				_ = arrayIntrinsic_arg_194
				arrayIntrinsic_arg_195 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_195
				arrayIntrinsic_arg_196 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_fa
				_ = arrayIntrinsic_arg_196
				arrayIntrinsic_arg_199 := func(m_6 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_197 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_197
					arrayIntrinsic_arg_198 := (m_6).V1
					_ = arrayIntrinsic_arg_198
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_6).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_198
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
				_ = arrayIntrinsic_arg_199
				arrayIntrinsic_arg_200 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_200
				arrayIntrinsic_arg_201 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_201
				arrayIntrinsic_arg_202 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_202
				arrayIntrinsic_arg_203 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_203
				arrayIntrinsic_arg_204 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_fa
				_ = arrayIntrinsic_arg_204
				arrayIntrinsic_arg_207 := func(m_6 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_205 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_205
					arrayIntrinsic_arg_206 := (m_6).V1
					_ = arrayIntrinsic_arg_206
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_6).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap15 := arrayIntrinsic_arg_206
						_ = arr_val_arrayMap15
						arr_go_arrayMap15 := arr_val_arrayMap15
						_ = arr_go_arrayMap15
						res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
						for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
							res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15.IntVal)
						}
						return res_go_arrayMap15
					}())})
				}
				_ = arrayIntrinsic_arg_207
				arrayIntrinsic_arg_208 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_208
				arrayIntrinsic_arg_209 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_209
				arrayIntrinsic_arg_210 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_210
				__t214 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap11 := arrayIntrinsic_arg_192
					_ = arr_val_arrayMap11
					arr_go_arrayMap11 := arr_val_arrayMap11
					_ = arr_go_arrayMap11
					res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
					for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
						res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
					}
					return res_go_arrayMap11
				}())), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap11 := arrayIntrinsic_arg_194
					_ = arr_val_arrayMap11
					arr_go_arrayMap11 := gopurs_runtime.ArrayValues(arr_val_arrayMap11)
					_ = arr_go_arrayMap11
					res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
					for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
						res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
					}
					return res_go_arrayMap11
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
						arr_val_arrayMap12 := arrayIntrinsic_arg_196
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := gopurs_runtime.ArrayValues(arr_val_arrayMap12)
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
						}
						return res_go_arrayMap12
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap12 := arrayIntrinsic_arg_200
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := arr_val_arrayMap12
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = arrayIntrinsic_arg_199(v_arrayMap12)
						}
						return res_go_arrayMap12
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap12 := arrayIntrinsic_arg_202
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
				}()), func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap13 := arrayIntrinsic_arg_204
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := gopurs_runtime.ArrayValues(arr_val_arrayMap13)
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
							}
							return res_go_arrayMap13
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap13 := arrayIntrinsic_arg_208
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := arr_val_arrayMap13
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = arrayIntrinsic_arg_207(v_arrayMap13)
							}
							return res_go_arrayMap13
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap13 := arrayIntrinsic_arg_210
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := arr_val_arrayMap13
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
							}
							return res_go_arrayMap13
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_214
			}
		}
		{
			var __t_tag_211 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_211
			if __t_tag_211.Type == 9 && __t_tag_211.IntVal == 2066233029 {
				arrayIntrinsic_arg_212 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
				_ = arrayIntrinsic_arg_212
				arrayIntrinsic_arg_213 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_213
				__t214 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap11 := arrayIntrinsic_arg_213
						_ = arr_val_arrayMap11
						arrayIntrinsic_callback_214 := arrayIntrinsic_arg_212
						arr_go_arrayMap11 := arr_val_arrayMap11
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]gopurs_runtime.Value, len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = gopurs_runtime.Apply(arrayIntrinsic_callback_214, func() gopurs_runtime.Value {
								arr := v_arrayMap11
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = gopurs_runtime.Array(v)
								}
								return gopurs_runtime.Array(boxed)
							}())
						}
						return res_go_arrayMap11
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
				goto end_branch_214
			}
		}
		{
			__t214 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_214:
		_dollar___unused_6_164 := gopurs_runtime.Apply(Call_Data_Function_apply__1606036886(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M5", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t214, Get_Main_m5R()).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_6_164
		var __t264 gopurs_runtime.Value
		{
			var __t_tag_215 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_215
			if __t_tag_215.Type == 9 && __t_tag_215.IntVal == 3852365315 {
				arrayIntrinsic_arg_216 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_216
				arrayIntrinsic_arg_217 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V1
				_ = arrayIntrinsic_arg_217
				__t264 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap11 := arrayIntrinsic_arg_217
					_ = arr_val_arrayMap11
					arr_go_arrayMap11 := arr_val_arrayMap11
					_ = arr_go_arrayMap11
					res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
					for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
						res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
					}
					return res_go_arrayMap11
				}()))}))}
				goto end_branch_264
			}
		}
		{
			var __t_tag_218 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_218
			if __t_tag_218.Type == 9 && __t_tag_218.IntVal == 769986722 {
				__t264 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0}))}
				goto end_branch_264
			}
		}
		{
			var __t_tag_219 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_219
			if __t_tag_219.Type == 9 && __t_tag_219.IntVal == 2727978561 {
				arrayIntrinsic_arg_220 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_220
				arrayIntrinsic_arg_221 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_221
				__t264 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap11 := arrayIntrinsic_arg_221
					_ = arr_val_arrayMap11
					arr_go_arrayMap11 := gopurs_runtime.ArrayValues(arr_val_arrayMap11)
					_ = arr_go_arrayMap11
					res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
					for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
						res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
					}
					return res_go_arrayMap11
				}())}))}
				goto end_branch_264
			}
		}
		{
			var __t_tag_222 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_222
			if __t_tag_222.Type == 9 && __t_tag_222.IntVal == 1830062304 {
				arrayIntrinsic_arg_223 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_223
				arrayIntrinsic_arg_224 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_fa
				_ = arrayIntrinsic_arg_224
				arrayIntrinsic_arg_227 := func(m_7 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_225 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_225
					arrayIntrinsic_arg_226 := (m_7).V1
					_ = arrayIntrinsic_arg_226
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_7).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_226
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
				_ = arrayIntrinsic_arg_227
				arrayIntrinsic_arg_228 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_228
				arrayIntrinsic_arg_229 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_229
				arrayIntrinsic_arg_230 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_230
				__t264 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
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
						arr_val_arrayMap12 := arrayIntrinsic_arg_224
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := gopurs_runtime.ArrayValues(arr_val_arrayMap12)
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
						}
						return res_go_arrayMap12
					}()))
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
						arr_val_arrayMap12 := arrayIntrinsic_arg_228
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := arr_val_arrayMap12
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = arrayIntrinsic_arg_227(v_arrayMap12)
						}
						return res_go_arrayMap12
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap12 := arrayIntrinsic_arg_230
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
				}())}))}
				goto end_branch_264
			}
		}
		{
			var __t_tag_231 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_231
			if __t_tag_231.Type == 9 && __t_tag_231.IntVal == 3190619783 {
				arrayIntrinsic_arg_232 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_232
				arrayIntrinsic_arg_233 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_fa
				_ = arrayIntrinsic_arg_233
				arrayIntrinsic_arg_236 := func(m_7 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_234 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_234
					arrayIntrinsic_arg_235 := (m_7).V1
					_ = arrayIntrinsic_arg_235
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_7).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap15 := arrayIntrinsic_arg_235
						_ = arr_val_arrayMap15
						arr_go_arrayMap15 := arr_val_arrayMap15
						_ = arr_go_arrayMap15
						res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
						for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
							res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15.IntVal)
						}
						return res_go_arrayMap15
					}())})
				}
				_ = arrayIntrinsic_arg_236
				arrayIntrinsic_arg_237 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_237
				arrayIntrinsic_arg_238 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_238
				arrayIntrinsic_arg_239 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_239
				__t264 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap13 := arrayIntrinsic_arg_233
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := gopurs_runtime.ArrayValues(arr_val_arrayMap13)
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
							}
							return res_go_arrayMap13
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap13 := arrayIntrinsic_arg_237
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := arr_val_arrayMap13
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = arrayIntrinsic_arg_236(v_arrayMap13)
							}
							return res_go_arrayMap13
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap13 := arrayIntrinsic_arg_239
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := arr_val_arrayMap13
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
							}
							return res_go_arrayMap13
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_264
			}
		}
		{
			var __t_tag_240 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_240
			if __t_tag_240.Type == 9 && __t_tag_240.IntVal == 108241190 {
				arrayIntrinsic_arg_241 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_241
				arrayIntrinsic_arg_242 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V3
				_ = arrayIntrinsic_arg_242
				arrayIntrinsic_arg_243 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_243
				arrayIntrinsic_arg_244 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V4
				_ = arrayIntrinsic_arg_244
				arrayIntrinsic_arg_245 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_245
				arrayIntrinsic_arg_246 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_fa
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
				arrayIntrinsic_arg_250 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_250
				arrayIntrinsic_arg_251 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_251
				arrayIntrinsic_arg_252 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_252
				arrayIntrinsic_arg_253 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_253
				arrayIntrinsic_arg_254 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_fa
				_ = arrayIntrinsic_arg_254
				arrayIntrinsic_arg_257 := func(m_7 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
					arrayIntrinsic_arg_255 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_255
					arrayIntrinsic_arg_256 := (m_7).V1
					_ = arrayIntrinsic_arg_256
					return (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (m_7).V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap15 := arrayIntrinsic_arg_256
						_ = arr_val_arrayMap15
						arr_go_arrayMap15 := arr_val_arrayMap15
						_ = arr_go_arrayMap15
						res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
						for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
							res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15.IntVal)
						}
						return res_go_arrayMap15
					}())})
				}
				_ = arrayIntrinsic_arg_257
				arrayIntrinsic_arg_258 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_258
				arrayIntrinsic_arg_259 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_259
				arrayIntrinsic_arg_260 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_260
				__t264 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap11 := arrayIntrinsic_arg_242
					_ = arr_val_arrayMap11
					arr_go_arrayMap11 := arr_val_arrayMap11
					_ = arr_go_arrayMap11
					res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
					for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
						res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
					}
					return res_go_arrayMap11
				}())), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap11 := arrayIntrinsic_arg_244
					_ = arr_val_arrayMap11
					arr_go_arrayMap11 := gopurs_runtime.ArrayValues(arr_val_arrayMap11)
					_ = arr_go_arrayMap11
					res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
					for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
						res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
					}
					return res_go_arrayMap11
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
						arr_val_arrayMap12 := arrayIntrinsic_arg_246
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := gopurs_runtime.ArrayValues(arr_val_arrayMap12)
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
						}
						return res_go_arrayMap12
					}()))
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
				}()), func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap13 := arrayIntrinsic_arg_254
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := gopurs_runtime.ArrayValues(arr_val_arrayMap13)
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
							}
							return res_go_arrayMap13
						}())
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
							arr_val_arrayMap13 := arrayIntrinsic_arg_258
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := arr_val_arrayMap13
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = arrayIntrinsic_arg_257(v_arrayMap13)
							}
							return res_go_arrayMap13
						}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap13 := arrayIntrinsic_arg_260
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := arr_val_arrayMap13
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
							}
							return res_go_arrayMap13
						}()))
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_264
			}
		}
		{
			var __t_tag_261 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_261
			if __t_tag_261.Type == 9 && __t_tag_261.IntVal == 2066233029 {
				arrayIntrinsic_arg_262 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
				_ = arrayIntrinsic_arg_262
				arrayIntrinsic_arg_263 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0
				_ = arrayIntrinsic_arg_263
				__t264 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap11 := arrayIntrinsic_arg_263
						_ = arr_val_arrayMap11
						arrayIntrinsic_callback_264 := arrayIntrinsic_arg_262
						arr_go_arrayMap11 := arr_val_arrayMap11
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]gopurs_runtime.Value, len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = gopurs_runtime.Apply(arrayIntrinsic_callback_264, func() gopurs_runtime.Value {
								arr := v_arrayMap11
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = gopurs_runtime.Array(v)
								}
								return gopurs_runtime.Array(boxed)
							}())
						}
						return res_go_arrayMap11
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
				goto end_branch_264
			}
		}
		{
			__t264 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_264:
		return gopurs_runtime.Apply(Call_Data_Function_apply__2989519030(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M6", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t264, Get_Main_m6R()).IntVal) != (0)), gopurs_runtime.Value{})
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
					arr_val_arrayMap11 := arrayIntrinsic_arg_2
					_ = arr_val_arrayMap11
					arrayIntrinsic_callback_3 := arrayIntrinsic_arg_1
					arr_go_arrayMap11 := arr_val_arrayMap11
					_ = arr_go_arrayMap11
					res_go_arrayMap11 := make([]gopurs_runtime.Value, len(arr_go_arrayMap11))
					for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
						res_go_arrayMap11[i_arrayMap11] = gopurs_runtime.Apply(arrayIntrinsic_callback_3, v_arrayMap11)
					}
					return res_go_arrayMap11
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
						arr_val_arrayMap9 := arrayIntrinsic_arg_4
						_ = arr_val_arrayMap9
						arr_go_arrayMap9 := arr_val_arrayMap9
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value], len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = arrayIntrinsic_arg_3(v_arrayMap9)
						}
						return res_go_arrayMap9
					}(), 2339352186, Rebox_Main_1728839155_138441832), Rebox_Main_138441832_749979413)
					clone.P_nested.P_zArrayA = func() []gopurs_runtime.Value {
						arr_val_arrayMap9 := arrayIntrinsic_arg_6
						_ = arr_val_arrayMap9
						arrayIntrinsic_callback_7 := arrayIntrinsic_arg_5
						arr_go_arrayMap9 := arr_val_arrayMap9
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_7, v_arrayMap9)
						}
						return res_go_arrayMap9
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
