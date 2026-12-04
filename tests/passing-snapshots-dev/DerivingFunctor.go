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

type GRec_Main_2757670209 = struct {
	P_a           string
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

type GRec_Main_3708391419 = struct {
	P_nested GRec_Main_2757670209
}

type GRec_Main_3906361349 = struct {
	P_a           int64
	P_arrayIgnore []int64
	P_empty       struct{}
	P_fIgnore     gopurs_runtime.Value
	P_fa          gopurs_runtime.Value
	P_ignore      int64
	P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
	P_zArrayA     []gopurs_runtime.Value
}

type GRec_Main_522545055 = struct {
	P_nested GRec_Main_3906361349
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
			__local_var_2_0 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0, gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_0)))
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
		cache_Main_m6R = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer(Rebox_Main_1554627816_4224211191((&Constructor_Main_M6[gopurs_runtime.Value, string]{1, func() [][][]gopurs_runtime.Value {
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
		}()})))}
	})
	return cache_Main_m6R
}

var cache_Main_m6L gopurs_runtime.Value
var once_Main_m6L sync.Once

func Get_Main_m6L() gopurs_runtime.Value {
	once_Main_m6L.Do(func() {
		cache_Main_m6L = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer(Rebox_Main_2628211660_4224211191((&Constructor_Main_M6[gopurs_runtime.Value, int64]{1, func() [][][]gopurs_runtime.Value {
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
		}()})))}
	})
	return cache_Main_m6L
}

var cache_Main_m5R gopurs_runtime.Value
var once_Main_m5R sync.Once

func Get_Main_m5R() gopurs_runtime.Value {
	once_Main_m5R.Do(func() {
		cache_Main_m5R = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer(Rebox_Main_1302345387_2067946548((&Constructor_Main_M5[gopurs_runtime.Value, string]{1, int64(0), "1", []int64{int64(2), int64(3)}, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"3", "4"})), gopurs_runtime.StringArray([]string{"5", "6"}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), func(record GRec_Main_2033327781) GRec_Main_2757670209 {
			return GRec_Main_2757670209{record.P_a, record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR())), GRec_Main_3708391419{func(record GRec_Main_2033327781) GRec_Main_2757670209 {
			return GRec_Main_2757670209{record.P_a, record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}})))}
	})
	return cache_Main_m5R
}

var cache_Main_m5L gopurs_runtime.Value
var once_Main_m5L sync.Once

func Get_Main_m5L() gopurs_runtime.Value {
	once_Main_m5L.Do(func() {
		cache_Main_m5L = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer(Rebox_Main_2850066319_2067946548((&Constructor_Main_M5[gopurs_runtime.Value, int64]{1, int64(0), int64(1), []int64{int64(2), int64(3)}, gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{int64(3), int64(4)})), gopurs_runtime.IntArray([]int64{int64(5), int64(6)}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), func(record GRec_Main_2937441285) GRec_Main_3906361349 {
			return GRec_Main_3906361349{record.P_a, record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL())), GRec_Main_522545055{func(record GRec_Main_2937441285) GRec_Main_3906361349 {
			return GRec_Main_3906361349{record.P_a, record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL()))}})))}
	})
	return cache_Main_m5L
}

var cache_Main_m4R gopurs_runtime.Value
var once_Main_m4R sync.Once

func Get_Main_m4R() gopurs_runtime.Value {
	once_Main_m4R.Do(func() {
		cache_Main_m4R = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer(Rebox_Main_1039524714_2770120821((&Constructor_Main_M4[gopurs_runtime.Value, string]{1, GRec_Main_3708391419{func(record GRec_Main_2033327781) GRec_Main_2757670209 {
			return GRec_Main_2757670209{record.P_a, record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}})))}
	})
	return cache_Main_m4R
}

var cache_Main_m4L gopurs_runtime.Value
var once_Main_m4L sync.Once

func Get_Main_m4L() gopurs_runtime.Value {
	once_Main_m4L.Do(func() {
		cache_Main_m4L = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer(Rebox_Main_2124045134_2770120821((&Constructor_Main_M4[gopurs_runtime.Value, int64]{1, GRec_Main_522545055{func(record GRec_Main_2937441285) GRec_Main_3906361349 {
			return GRec_Main_3906361349{record.P_a, record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL()))}})))}
	})
	return cache_Main_m4L
}

var cache_Main_m3R gopurs_runtime.Value
var once_Main_m3R sync.Once

func Get_Main_m3R() gopurs_runtime.Value {
	once_Main_m3R.Do(func() {
		cache_Main_m3R = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer(Rebox_Main_2785108781_2554376626((&Constructor_Main_M3[gopurs_runtime.Value, string]{1, func(record GRec_Main_2033327781) GRec_Main_2757670209 {
			return GRec_Main_2757670209{record.P_a, record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))})))}
	})
	return cache_Main_m3R
}

var cache_Main_m3L gopurs_runtime.Value
var once_Main_m3L sync.Once

func Get_Main_m3L() gopurs_runtime.Value {
	once_Main_m3L.Do(func() {
		cache_Main_m3L = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer(Rebox_Main_837768713_2554376626((&Constructor_Main_M3[gopurs_runtime.Value, int64]{1, func(record GRec_Main_2937441285) GRec_Main_3906361349 {
			return GRec_Main_3906361349{record.P_a, record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL()))})))}
	})
	return cache_Main_m3L
}

var cache_Main_m2R gopurs_runtime.Value
var once_Main_m2R sync.Once

func Get_Main_m2R() gopurs_runtime.Value {
	once_Main_m2R.Do(func() {
		cache_Main_m2R = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer(Rebox_Main_4256935660_1521903347((&Constructor_Main_M2[gopurs_runtime.Value, string]{1, gopurs_runtime.StringArray([]string{"0", "1"})})))}
	})
	return cache_Main_m2R
}

var cache_Main_m2L gopurs_runtime.Value
var once_Main_m2L sync.Once

func Get_Main_m2L() gopurs_runtime.Value {
	once_Main_m2L.Do(func() {
		cache_Main_m2L = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer(Rebox_Main_4220871112_1521903347((&Constructor_Main_M2[gopurs_runtime.Value, int64]{1, gopurs_runtime.IntArray([]int64{int64(0), int64(1)})})))}
	})
	return cache_Main_m2L
}

var cache_Main_m1R gopurs_runtime.Value
var once_Main_m1R sync.Once

func Get_Main_m1R() gopurs_runtime.Value {
	once_Main_m1R.Do(func() {
		cache_Main_m1R = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer(Rebox_Main_4004653231_3660606000((&Constructor_Main_M1[gopurs_runtime.Value, string]{1, int64(0)})))}
	})
	return cache_Main_m1R
}

var cache_Main_m1L gopurs_runtime.Value
var once_Main_m1L sync.Once

func Get_Main_m1L() gopurs_runtime.Value {
	once_Main_m1L.Do(func() {
		cache_Main_m1L = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer(Rebox_Main_147758475_3660606000((&Constructor_Main_M1[gopurs_runtime.Value, int64]{1, int64(0)})))}
	})
	return cache_Main_m1L
}

var cache_Main_m0R gopurs_runtime.Value
var once_Main_m0R sync.Once

func Get_Main_m0R() gopurs_runtime.Value {
	once_Main_m0R.Do(func() {
		cache_Main_m0R = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(Rebox_Main_3741832558_67812977((&Constructor_Main_M0[gopurs_runtime.Value, string]{1, "0", gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"1", "2"}))})))}
	})
	return cache_Main_m0R
}

var cache_Main_m0L gopurs_runtime.Value
var once_Main_m0L sync.Once

func Get_Main_m0L() gopurs_runtime.Value {
	once_Main_m0L.Do(func() {
		cache_Main_m0L = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(Rebox_Main_3716704586_67812977((&Constructor_Main_M0[gopurs_runtime.Value, int64]{1, int64(0), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{int64(1), int64(2)}))})))}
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
		cache_Main_f3Test = gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - Fun3", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("nested", 6)
		})), Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("zArrayA", 7)
		})), Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("recursiveA", 10)
		})), Call_Data_Eq_eqArray(Call_Data_Tuple_eqTuple(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})))), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("ignore", 6)
		})), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("fa", 2)
		})), Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("fIgnore", 7)
		})), Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("empty", 5)
		})), Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Get_Data_Eq_eqRowNil())), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("arrayIgnore", 11)
		})), Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		})), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}))))))), "eq"), gopurs_runtime.Apply(gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Call_Main_functorFun3(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}))), Get_Data_Show_showIntImpl(), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return func() gopurs_runtime.Value {
				arr := [][][]struct {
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
										return gopurs_runtime.RecordDict1("nested", BoxRec_Main_2937441285(orig.P_nested))
									}()
								}
								return gopurs_runtime.Array(boxed)
							}()
						}
						return gopurs_runtime.Array(boxed)
					}()
				}
				return gopurs_runtime.Array(boxed)
			}()
		})), Get_Data_Unit_unit()), func() gopurs_runtime.Value {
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
									return gopurs_runtime.RecordDict1("nested", BoxRec_Main_2033327781(orig.P_nested))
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
						unboxed[i] = gopurs_runtime.UnboxStringArray(v)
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
						unboxed[i] = gopurs_runtime.UnboxStringArray(v)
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
		cache_Main_f1Test = gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - Fun1", 10), gopurs_runtime.Bool((Data_Show_ShowIntImpl(int64(3))) == (Data_Show_ShowIntImpl(int64(3)))))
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

//go:noinline
func Get_Main_maTests() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M0", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), Get_Main_m0L()), Get_Main_m0R()).IntVal) != (0)))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M1", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}), gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M2", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), Get_Main_m2L()), Get_Main_m2R()).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M3", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL()))}))}), gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M4", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), Get_Main_m4L()), Get_Main_m4R()).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M5", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), Get_Main_m5L()), Get_Main_m5R()).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		return gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - M6", 8), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}), "map"), Get_Data_Show_showIntImpl(), Get_Main_m6L()), Get_Main_m6R()).IntVal) != (0)), gopurs_runtime.Value{})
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

func Call_Main_functorFun3(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0)), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_4_1 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
			_ = __local_var_4_1
			arrayIntrinsic_arg_2 := gopurs_runtime.Func(func(m_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0, V1: gopurs_runtime.Apply(__local_var_4_1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V1)})}
			})
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "recursiveA")
			_ = arrayIntrinsic_arg_3
			arrayIntrinsic_arg_4 := f_1
			_ = arrayIntrinsic_arg_4
			arrayIntrinsic_arg_5 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "zArrayA")
			_ = arrayIntrinsic_arg_5
			return gopurs_runtime.RecordUpdate1(v1_3, "nested", gopurs_runtime.RecordSetDict(gopurs_runtime.RecordGet(v1_3, "nested"), []string{"a", "fa", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Apply(f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "a")), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0)), f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "fa")), gopurs_runtime.BoxReboxedStructPtrSlice(gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap10 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap10
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap10 := gopurs_runtime.ArrayValues(arr_val_arrayMap10)
				_ = arr_go_arrayMap10
				res_go_arrayMap10 := make([]gopurs_runtime.Value, len(arr_go_arrayMap10))
				for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
					res_go_arrayMap10[i_arrayMap10] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap10)
				}
				return res_go_arrayMap10
			}()), Rebox_Main_138441832_749979413), 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap10 := arrayIntrinsic_arg_5
				_ = arr_val_arrayMap10
				arrayIntrinsic_callback_6 := arrayIntrinsic_arg_4
				arr_go_arrayMap10 := gopurs_runtime.ArrayValues(arr_val_arrayMap10)
				_ = arr_go_arrayMap10
				res_go_arrayMap10 := make([]gopurs_runtime.Value, len(arr_go_arrayMap10))
				for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
					res_go_arrayMap10[i_arrayMap10] = gopurs_runtime.Apply(arrayIntrinsic_callback_6, v_arrayMap10)
				}
				return res_go_arrayMap10
			}())}))
		}), func(v1_3 GRec_Main_1615181700) gopurs_runtime.Value {
			__local_var_4_6 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
			_ = __local_var_4_6
			arrayIntrinsic_arg_7 := gopurs_runtime.Func(func(m_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0, V1: gopurs_runtime.Apply(__local_var_4_6, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V1)})}
			})
			_ = arrayIntrinsic_arg_7
			arrayIntrinsic_arg_8 := v1_3.P_nested.P_recursiveA
			_ = arrayIntrinsic_arg_8
			arrayIntrinsic_arg_9 := f_1
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := v1_3.P_nested.P_zArrayA
			_ = arrayIntrinsic_arg_10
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
					clone.P_nested = func() struct {
						P_a           gopurs_runtime.Value
						P_arrayIgnore []int64
						P_empty       struct{}
						P_fIgnore     gopurs_runtime.Value
						P_fa          gopurs_runtime.Value
						P_ignore      int64
						P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
						P_zArrayA     []gopurs_runtime.Value
					} {
						clone := v1_3.P_nested
						clone.P_a = gopurs_runtime.Apply(f_1, v1_3.P_nested.P_a)
						clone.P_fa = gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0)), f_1, v1_3.P_nested.P_fa)
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
							arr_val_arrayMap10 := arrayIntrinsic_arg_8
							_ = arr_val_arrayMap10
							arrayIntrinsic_callback_9 := arrayIntrinsic_arg_7
							arr_go_arrayMap10 := arr_val_arrayMap10
							_ = arr_go_arrayMap10
							res_go_arrayMap10 := make([]gopurs_runtime.Value, len(arr_go_arrayMap10))
							for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
								res_go_arrayMap10[i_arrayMap10] = gopurs_runtime.Apply(arrayIntrinsic_callback_9, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap10))})
							}
							return res_go_arrayMap10
						}()), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = func() []gopurs_runtime.Value {
							arr_val_arrayMap10 := arrayIntrinsic_arg_10
							_ = arr_val_arrayMap10
							arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
							arr_go_arrayMap10 := arr_val_arrayMap10
							_ = arr_go_arrayMap10
							res_go_arrayMap10 := make([]gopurs_runtime.Value, len(arr_go_arrayMap10))
							for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
								res_go_arrayMap10[i_arrayMap10] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, v_arrayMap10)
							}
							return res_go_arrayMap10
						}()
						return clone
					}()
					return clone
				}()
				_ = orig
				return gopurs_runtime.RecordDict1("nested", BoxRec_Main_2333658174(orig.P_nested))
			}()
		}))))
		return gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Apply(m_2, x_4))
		})
	})}))}
}

func Call_Main_functorM(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		var __t26 gopurs_runtime.Value
		if m_2.Type == 9 {
			switch m_2.IntVal {
			case 3852365315:
				arrayIntrinsic_arg_0 := f_1
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1
				_ = arrayIntrinsic_arg_1
				__t26 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(f_1, (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0), func() []gopurs_runtime.Value {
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
				goto end_branch_26
			case 769986722:
				__t26 = m_2
				goto end_branch_26
			case 2727978561:
				__t26 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0)), f_1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0)}))}
				goto end_branch_26
			case 1830062304:
				__local_var_3_2 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
				_ = __local_var_3_2
				arrayIntrinsic_arg_3 := gopurs_runtime.Func(func(m_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0, V1: gopurs_runtime.Apply(__local_var_3_2, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V1)})}
				})
				_ = arrayIntrinsic_arg_3
				arrayIntrinsic_arg_4 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_4
				arrayIntrinsic_arg_5 := f_1
				_ = arrayIntrinsic_arg_5
				arrayIntrinsic_arg_6 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_6
				__t26 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_2333658174 {
					clone := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0
					clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_a)
					clone.P_fa = gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0)), f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_fa)
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap5 := arrayIntrinsic_arg_4
						_ = arr_val_arrayMap5
						arrayIntrinsic_callback_5 := arrayIntrinsic_arg_3
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_5, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap5))})
						}
						return res_go_arrayMap5
					}()), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = func() []gopurs_runtime.Value {
						arr_val_arrayMap5 := arrayIntrinsic_arg_6
						_ = arr_val_arrayMap5
						arrayIntrinsic_callback_7 := arrayIntrinsic_arg_5
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_7, v_arrayMap5)
						}
						return res_go_arrayMap5
					}()
					return clone
				}()}))}
				goto end_branch_26
			case 3190619783:
				__local_var_3_7 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
				_ = __local_var_3_7
				arrayIntrinsic_arg_8 := gopurs_runtime.Func(func(m_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0, V1: gopurs_runtime.Apply(__local_var_3_7, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V1)})}
				})
				_ = arrayIntrinsic_arg_8
				arrayIntrinsic_arg_9 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_9
				arrayIntrinsic_arg_10 := f_1
				_ = arrayIntrinsic_arg_10
				arrayIntrinsic_arg_11 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_11
				__t26 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_a)
						clone.P_fa = gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0)), f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_fa)
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
							arr_val_arrayMap6 := arrayIntrinsic_arg_9
							_ = arr_val_arrayMap6
							arrayIntrinsic_callback_10 := arrayIntrinsic_arg_8
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_10, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap6))})
							}
							return res_go_arrayMap6
						}()), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = func() []gopurs_runtime.Value {
							arr_val_arrayMap6 := arrayIntrinsic_arg_11
							_ = arr_val_arrayMap6
							arrayIntrinsic_callback_12 := arrayIntrinsic_arg_10
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_12, v_arrayMap6)
							}
							return res_go_arrayMap6
						}()
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_26
			case 108241190:
				arrayIntrinsic_arg_12 := f_1
				_ = arrayIntrinsic_arg_12
				arrayIntrinsic_arg_13 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V3
				_ = arrayIntrinsic_arg_13
				__local_var_3_14 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
				_ = __local_var_3_14
				arrayIntrinsic_arg_15 := gopurs_runtime.Func(func(m_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0, V1: gopurs_runtime.Apply(__local_var_3_14, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V1)})}
				})
				_ = arrayIntrinsic_arg_15
				arrayIntrinsic_arg_16 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_16
				arrayIntrinsic_arg_17 := f_1
				_ = arrayIntrinsic_arg_17
				arrayIntrinsic_arg_18 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_18
				__local_var_3_19 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
				_ = __local_var_3_19
				arrayIntrinsic_arg_20 := gopurs_runtime.Func(func(m_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0, V1: gopurs_runtime.Apply(__local_var_3_19, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V1)})}
				})
				_ = arrayIntrinsic_arg_20
				arrayIntrinsic_arg_21 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := f_1
				_ = arrayIntrinsic_arg_22
				arrayIntrinsic_arg_23 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_23
				__t26 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V2, func() []gopurs_runtime.Value {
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
				}(), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0)), f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V5, func() GRec_Main_2333658174 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6
					clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_a)
					clone.P_fa = gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0)), f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_fa)
					clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap5 := arrayIntrinsic_arg_16
						_ = arr_val_arrayMap5
						arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap5))})
						}
						return res_go_arrayMap5
					}()), Rebox_Main_138441832_749979413)
					clone.P_zArrayA = func() []gopurs_runtime.Value {
						arr_val_arrayMap5 := arrayIntrinsic_arg_18
						_ = arr_val_arrayMap5
						arrayIntrinsic_callback_19 := arrayIntrinsic_arg_17
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_19, v_arrayMap5)
						}
						return res_go_arrayMap5
					}()
					return clone
				}(), func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_a)
						clone.P_fa = gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0)), f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_fa)
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
							arr_val_arrayMap6 := arrayIntrinsic_arg_21
							_ = arr_val_arrayMap6
							arrayIntrinsic_callback_22 := arrayIntrinsic_arg_20
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_22, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap6))})
							}
							return res_go_arrayMap6
						}()), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = func() []gopurs_runtime.Value {
							arr_val_arrayMap6 := arrayIntrinsic_arg_23
							_ = arr_val_arrayMap6
							arrayIntrinsic_callback_24 := arrayIntrinsic_arg_22
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_24, v_arrayMap6)
							}
							return res_go_arrayMap6
						}()
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_26
			case 2066233029:
				arrayIntrinsic_arg_24 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1))
				_ = arrayIntrinsic_arg_24
				arrayIntrinsic_arg_25 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0
				_ = arrayIntrinsic_arg_25
				__t26 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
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
				goto end_branch_26
			}
		}
		{
			__t26 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_26:
		return __t26
	})}))}
}

func Call_Main_eqM(dictEq1_0 gopurs_runtime.Value, dictEq_1 gopurs_runtime.Value) gopurs_runtime.Value {
	var eqArray3_2_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(dictEq_1)))
	_ = eqArray3_2_0
	eqArray4_3_1 := Call_Data_Eq_eqArray(dictEq_1)
	_ = eqArray4_3_1
	var eqArray5_4_2 *Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]] = Rebox_Main_3790796878_1871481144(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Tuple_eqTuple(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, eqArray4_3_1))))
	_ = eqArray5_4_2
	var eqArray6_5_3 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(eqArray4_3_1))))
	_ = eqArray6_5_3
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_6 gopurs_runtime.Value, y_7 gopurs_runtime.Value) gopurs_runtime.Value {
		var __t24 gopurs_runtime.Value
		if x_6.Type == 9 {
			switch x_6.IntVal {
			case 3852365315:
				__t24 = gopurs_runtime.Bool((y_7.Type == 9 && y_7.IntVal == 3852365315) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_1, "eq"), (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0, (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply2(eqArray3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V1)).IntVal) != (0))))
				goto end_branch_24
			case 769986722:
				__t24 = gopurs_runtime.Bool((y_7.Type == 9 && y_7.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0)))
				goto end_branch_24
			case 2727978561:
				__t24 = gopurs_runtime.Bool((y_7.Type == 9 && y_7.IntVal == 2727978561) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dictEq1_0)), dictEq_1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0).IntVal) != (0)))
				goto end_branch_24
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
					__t_and_7 = (((((__t_and_6) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dictEq1_0)), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_fIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dictEq1_0)), dictEq_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_fa, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_fa).IntVal) != (0))) && (((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_ignore) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_ignore))) && ((gopurs_runtime.Apply2(eqArray5_4_2.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eqArray3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_zArrayA)).IntVal) != (0))
				}
				__t24 = gopurs_runtime.Bool(__t_and_7)
				goto end_branch_24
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
					__t_and_11 = (((((__t_and_10) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dictEq1_0)), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_nested.P_fIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dictEq1_0)), dictEq_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_nested.P_fa, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_nested.P_ignore) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(eqArray5_4_2.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eqArray3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.P_nested.P_zArrayA)).IntVal) != (0))
				}
				__t24 = gopurs_runtime.Bool(__t_and_11)
				goto end_branch_24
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
					if (((__t_and_14) && ((gopurs_runtime.Apply2(eqArray3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dictEq1_0)), dictEq_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dictEq1_0)), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V5).IntVal) != (0)) {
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
						__t_and_18 = (((((__t_and_17) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dictEq1_0)), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V6.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V6.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dictEq1_0)), dictEq_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V6.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V6.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V6.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V6.P_ignore))) && ((gopurs_runtime.Apply2(eqArray5_4_2.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eqArray3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V6.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V6.P_zArrayA)).IntVal) != (0))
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
						__t_and_22 = (((((__t_and_21) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dictEq1_0)), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V7.P_nested.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V7.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply3(Call_Data_Eq_eq1(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](dictEq1_0)), dictEq_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V7.P_nested.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V7.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V7.P_nested.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V7.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(eqArray5_4_2.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eqArray3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V7.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V7.P_nested.P_zArrayA)).IntVal) != (0))
					}
					__t_and_23 = __t_and_22
				}
				__t24 = gopurs_runtime.Bool(__t_and_23)
				goto end_branch_24
			}
		}
		{
			__t24 = gopurs_runtime.Bool((x_6.Type == 9 && x_6.IntVal == 2066233029) && ((y_7.Type == 9 && y_7.IntVal == 2066233029) && ((gopurs_runtime.Apply2(eqArray6_5_3.V0, func() gopurs_runtime.Value {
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
	end_branch_24:
		return __t24
	})}))}
}

func Rebox_Main_1039524714_2770120821(in *Constructor_Main_M4[gopurs_runtime.Value, string]) *Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = func(record struct {
		P_nested struct {
			P_a           string
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}
	}) struct {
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
		return struct {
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
		}{func(record struct {
			P_a           string
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}) struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		} {
			return struct {
				P_a           gopurs_runtime.Value
				P_arrayIgnore []int64
				P_empty       struct{}
				P_fIgnore     gopurs_runtime.Value
				P_fa          gopurs_runtime.Value
				P_ignore      int64
				P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
				P_zArrayA     []gopurs_runtime.Value
			}{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, record.P_recursiveA, record.P_zArrayA}
		}(record.P_nested)}
	}(in.V0)
	return out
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

func Rebox_Main_1302345387_2067946548(in *Constructor_Main_M5[gopurs_runtime.Value, string]) *Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = in.V0
	out.V1 = gopurs_runtime.Str(in.V1)
	out.V2 = in.V2
	out.V3 = in.V3
	out.V4 = in.V4
	out.V5 = in.V5
	out.V6 = func(record struct {
		P_a           string
		P_arrayIgnore []int64
		P_empty       struct{}
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
		P_zArrayA     []gopurs_runtime.Value
	}) struct {
		P_a           gopurs_runtime.Value
		P_arrayIgnore []int64
		P_empty       struct{}
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
		P_zArrayA     []gopurs_runtime.Value
	} {
		return struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, record.P_recursiveA, record.P_zArrayA}
	}(in.V6)
	out.V7 = func(record struct {
		P_nested struct {
			P_a           string
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}
	}) struct {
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
		return struct {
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
		}{func(record struct {
			P_a           string
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}) struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		} {
			return struct {
				P_a           gopurs_runtime.Value
				P_arrayIgnore []int64
				P_empty       struct{}
				P_fIgnore     gopurs_runtime.Value
				P_fa          gopurs_runtime.Value
				P_ignore      int64
				P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
				P_zArrayA     []gopurs_runtime.Value
			}{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, record.P_recursiveA, record.P_zArrayA}
		}(record.P_nested)}
	}(in.V7)
	return out
}

func Rebox_Main_138441832_1200068938(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, []string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[int64, []string]{}
	out.V0 = in.V0.IntVal
	out.V1 = gopurs_runtime.UnboxStringArray(in.V1)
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

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_147758475_3660606000(in *Constructor_Main_M1[gopurs_runtime.Value, int64]) *Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1554627816_4224211191(in *Constructor_Main_M6[gopurs_runtime.Value, string]) *Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2124045134_2770120821(in *Constructor_Main_M4[gopurs_runtime.Value, int64]) *Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = func(record struct {
		P_nested struct {
			P_a           int64
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}
	}) struct {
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
		return struct {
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
		}{func(record struct {
			P_a           int64
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}) struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		} {
			return struct {
				P_a           gopurs_runtime.Value
				P_arrayIgnore []int64
				P_empty       struct{}
				P_fIgnore     gopurs_runtime.Value
				P_fa          gopurs_runtime.Value
				P_ignore      int64
				P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
				P_zArrayA     []gopurs_runtime.Value
			}{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, record.P_recursiveA, record.P_zArrayA}
		}(record.P_nested)}
	}(in.V0)
	return out
}

func Rebox_Main_2628211660_4224211191(in *Constructor_Main_M6[gopurs_runtime.Value, int64]) *Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2785108781_2554376626(in *Constructor_Main_M3[gopurs_runtime.Value, string]) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = func(record struct {
		P_a           string
		P_arrayIgnore []int64
		P_empty       struct{}
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
		P_zArrayA     []gopurs_runtime.Value
	}) struct {
		P_a           gopurs_runtime.Value
		P_arrayIgnore []int64
		P_empty       struct{}
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
		P_zArrayA     []gopurs_runtime.Value
	} {
		return struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, record.P_recursiveA, record.P_zArrayA}
	}(in.V0)
	return out
}

func Rebox_Main_2850066319_2067946548(in *Constructor_Main_M5[gopurs_runtime.Value, int64]) *Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = in.V0
	out.V1 = gopurs_runtime.Int(in.V1)
	out.V2 = in.V2
	out.V3 = in.V3
	out.V4 = in.V4
	out.V5 = in.V5
	out.V6 = func(record struct {
		P_a           int64
		P_arrayIgnore []int64
		P_empty       struct{}
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
		P_zArrayA     []gopurs_runtime.Value
	}) struct {
		P_a           gopurs_runtime.Value
		P_arrayIgnore []int64
		P_empty       struct{}
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
		P_zArrayA     []gopurs_runtime.Value
	} {
		return struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, record.P_recursiveA, record.P_zArrayA}
	}(in.V6)
	out.V7 = func(record struct {
		P_nested struct {
			P_a           int64
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}
	}) struct {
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
		return struct {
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
		}{func(record struct {
			P_a           int64
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}) struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		} {
			return struct {
				P_a           gopurs_runtime.Value
				P_arrayIgnore []int64
				P_empty       struct{}
				P_fIgnore     gopurs_runtime.Value
				P_fa          gopurs_runtime.Value
				P_ignore      int64
				P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
				P_zArrayA     []gopurs_runtime.Value
			}{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, record.P_recursiveA, record.P_zArrayA}
		}(record.P_nested)}
	}(in.V7)
	return out
}

func Rebox_Main_3716704586_67812977(in *Constructor_Main_M0[gopurs_runtime.Value, int64]) *Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = in.V1
	return out
}

func Rebox_Main_3741832558_67812977(in *Constructor_Main_M0[gopurs_runtime.Value, string]) *Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Str(in.V0)
	out.V1 = in.V1
	return out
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

func Rebox_Main_4004653231_3660606000(in *Constructor_Main_M1[gopurs_runtime.Value, string]) *Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_4220871112_1521903347(in *Constructor_Main_M2[gopurs_runtime.Value, int64]) *Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_4256935660_1521903347(in *Constructor_Main_M2[gopurs_runtime.Value, string]) *Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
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

func Rebox_Main_837768713_2554376626(in *Constructor_Main_M3[gopurs_runtime.Value, int64]) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = func(record struct {
		P_a           int64
		P_arrayIgnore []int64
		P_empty       struct{}
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
		P_zArrayA     []gopurs_runtime.Value
	}) struct {
		P_a           gopurs_runtime.Value
		P_arrayIgnore []int64
		P_empty       struct{}
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
		P_zArrayA     []gopurs_runtime.Value
	} {
		return struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_empty       struct{}
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]
			P_zArrayA     []gopurs_runtime.Value
		}{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, record.P_recursiveA, record.P_zArrayA}
	}(in.V0)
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
	clone.P_arrayIgnore = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "arrayIgnore"))
	clone.P_empty = func() struct {
	} {
		orig := gopurs_runtime.RecordGet(orig, "empty")
		_ = orig
		clone := struct {
		}{}

		return clone
	}()
	clone.P_fIgnore = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "fIgnore"))
	clone.P_fa = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "fa"))
	clone.P_ignore = gopurs_runtime.RecordGet(orig, "ignore").IntVal
	clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.RecordGet(orig, "recursiveA"), Rebox_Main_138441832_1200068938)
	clone.P_zArrayA = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "zArrayA"))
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
	clone.P_arrayIgnore = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "arrayIgnore"))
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
	clone.P_arrayIgnore = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "arrayIgnore"))
	clone.P_empty = func() struct {
	} {
		orig := gopurs_runtime.RecordGet(orig, "empty")
		_ = orig
		clone := struct {
		}{}

		return clone
	}()
	clone.P_fIgnore = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "fIgnore"))
	clone.P_fa = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "fa"))
	clone.P_ignore = gopurs_runtime.RecordGet(orig, "ignore").IntVal
	clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.RecordGet(orig, "recursiveA"), Rebox_Main_138441832_690815662)
	clone.P_zArrayA = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "zArrayA"))
	return clone
}

func BoxRec_Main_2033327781(orig GRec_Main_2033327781) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictInterned([]string{"a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Str(orig.P_a), gopurs_runtime.IntArray(orig.P_arrayIgnore), func() gopurs_runtime.Value {
		orig := orig.P_empty
		_ = orig
		return gopurs_runtime.RecordDict0()
	}(), gopurs_runtime.IntArray(orig.P_fIgnore), gopurs_runtime.StringArray(orig.P_fa), gopurs_runtime.Int(orig.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(orig.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(orig.P_zArrayA)})
}

func BoxRec_Main_2333658174(orig GRec_Main_2333658174) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictInterned([]string{"a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{orig.P_a, gopurs_runtime.IntArray(orig.P_arrayIgnore), func() gopurs_runtime.Value {
		orig := orig.P_empty
		_ = orig
		return gopurs_runtime.RecordDict0()
	}(), orig.P_fIgnore, orig.P_fa, gopurs_runtime.Int(orig.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(orig.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.Array(orig.P_zArrayA)})
}

func BoxRec_Main_2937441285(orig GRec_Main_2937441285) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictInterned([]string{"a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Int(orig.P_a), gopurs_runtime.IntArray(orig.P_arrayIgnore), func() gopurs_runtime.Value {
		orig := orig.P_empty
		_ = orig
		return gopurs_runtime.RecordDict0()
	}(), gopurs_runtime.IntArray(orig.P_fIgnore), gopurs_runtime.IntArray(orig.P_fa), gopurs_runtime.Int(orig.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(orig.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), gopurs_runtime.IntArray(orig.P_zArrayA)})
}
