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

type GRec_Main_2919827839 = struct {
	P_nested GRec_Main_2033327781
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

type GRec_Main_88827231 = struct {
	P_nested GRec_Main_2937441285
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

func Get_Main_M0__4162883579() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M0__4162883579(__eta_norm_1_0_box.IntVal, gopurs_runtime.UnboxIntArray(__eta_norm_0_1_box))
	})
}

func Get_Main_M0__203000413() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M0__203000413(__eta_norm_1_0_box.StrVal(), gopurs_runtime.BorrowStringArray(__eta_norm_0_1_box))
	})
}

func Get_Main_M1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal}))}
	})
}

func Get_Main_M1__1238571811() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M1__1238571811(__eta_norm_0_0_box.IntVal)
	})
}

func Get_Main_M1__371339077() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M1__371339077(__eta_norm_0_0_box.IntVal)
	})
}

func Get_Main_M2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_M2__3242620837() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M2__3242620837(gopurs_runtime.UnboxIntArray(__eta_norm_0_0_box))
	})
}

func Get_Main_M2__1636493957() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M2__1636493957(gopurs_runtime.BorrowStringArray(__eta_norm_0_0_box))
	})
}

func Get_Main_M3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, UnboxRec_Main_2333658174(value0)}))}
	})
}

var cache_Main_recordValueL gopurs_runtime.Value
var once_Main_recordValueL sync.Once

func Get_Main_recordValueL() gopurs_runtime.Value {
	once_Main_recordValueL.Do(func() {
		cache_Main_recordValueL = BoxRec_Main_2937441285(GRec_Main_2937441285{int64(71), []int64{int64(92), int64(93)}, struct{}{}, []int64{int64(94)}, []int64{int64(73)}, int64(91), []*Constructor_Data_Tuple_Tuple[int64, []int64]{(&Constructor_Data_Tuple_Tuple[int64, []int64]{1, int64(1), []int64{int64(1)}}), (&Constructor_Data_Tuple_Tuple[int64, []int64]{1, int64(2), []int64{int64(2)}})}, []int64{int64(72)}})
	})
	return cache_Main_recordValueL
}

func Get_Main_M3__2113221660() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M3__2113221660(UnboxRec_Main_2937441285(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_recordValueR gopurs_runtime.Value
var once_Main_recordValueR sync.Once

func Get_Main_recordValueR() gopurs_runtime.Value {
	once_Main_recordValueR.Do(func() {
		cache_Main_recordValueR = BoxRec_Main_2033327781(GRec_Main_2033327781{"71", []int64{int64(92), int64(93)}, struct{}{}, []int64{int64(94)}, []string{"73"}, int64(91), []*Constructor_Data_Tuple_Tuple[int64, []string]{(&Constructor_Data_Tuple_Tuple[int64, []string]{1, int64(1), []string{"1"}}), (&Constructor_Data_Tuple_Tuple[int64, []string]{1, int64(2), []string{"2"}})}, []string{"72"}})
	})
	return cache_Main_recordValueR
}

func Get_Main_M3__2602611844() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M3__2602611844(UnboxRec_Main_2033327781(__eta_norm_0_unused_0_box))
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

func Get_Main_M4__2041322595() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M4__2041322595(func() struct {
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
		} {
			orig := __eta_norm_0_0_box
			_ = orig
			clone := struct {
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
			}{}
			clone.P_nested = UnboxRec_Main_2937441285(gopurs_runtime.RecordGet(orig, "nested"))
			return clone
		}())
	})
}

func Get_Main_M4__3446444069() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M4__3446444069(func() struct {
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
			orig := __eta_norm_0_0_box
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
		}())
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

func Get_Main_M5__2842544566() gopurs_runtime.Value {
	return gopurs_runtime.Func8(func(__eta_norm_7_0_box gopurs_runtime.Value, __eta_norm_6_1_box gopurs_runtime.Value, __eta_norm_5_2_box gopurs_runtime.Value, __eta_norm_4_3_box gopurs_runtime.Value, __eta_norm_3_4_box gopurs_runtime.Value, __eta_norm_2_5_box gopurs_runtime.Value, __eta_norm_1_unused_6_box gopurs_runtime.Value, __eta_norm_0_7_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M5__2842544566(__eta_norm_7_0_box.IntVal, __eta_norm_6_1_box.StrVal(), gopurs_runtime.UnboxIntArray(__eta_norm_5_2_box), gopurs_runtime.BorrowStringArray(__eta_norm_4_3_box), gopurs_runtime.BorrowStringArray(__eta_norm_3_4_box), gopurs_runtime.UnboxIntArray(__eta_norm_2_5_box), UnboxRec_Main_2033327781(__eta_norm_1_unused_6_box), func() struct {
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
			orig := __eta_norm_0_7_box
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
		}())
	})
}

func Get_Main_M5__2942877928() gopurs_runtime.Value {
	return gopurs_runtime.Func8(func(__eta_norm_7_0_box gopurs_runtime.Value, __eta_norm_6_1_box gopurs_runtime.Value, __eta_norm_5_2_box gopurs_runtime.Value, __eta_norm_4_3_box gopurs_runtime.Value, __eta_norm_3_4_box gopurs_runtime.Value, __eta_norm_2_5_box gopurs_runtime.Value, __eta_norm_1_unused_6_box gopurs_runtime.Value, __eta_norm_0_7_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M5__2942877928(__eta_norm_7_0_box.IntVal, __eta_norm_6_1_box.IntVal, gopurs_runtime.UnboxIntArray(__eta_norm_5_2_box), gopurs_runtime.UnboxIntArray(__eta_norm_4_3_box), gopurs_runtime.UnboxIntArray(__eta_norm_3_4_box), gopurs_runtime.UnboxIntArray(__eta_norm_2_5_box), UnboxRec_Main_2937441285(__eta_norm_1_unused_6_box), func() struct {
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
		} {
			orig := __eta_norm_0_7_box
			_ = orig
			clone := struct {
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
			}{}
			clone.P_nested = UnboxRec_Main_2937441285(gopurs_runtime.RecordGet(orig, "nested"))
			return clone
		}())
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

func Get_Main_M6__1664895013() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M6__1664895013(func() [][][]int64 {
			arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
			unboxed := make([][][]int64, len(arr))
			for i, v := range arr {
				unboxed[i] = func() [][]int64 {
					arr := gopurs_runtime.ArrayValues(v)
					unboxed := make([][]int64, len(arr))
					for i, v := range arr {
						unboxed[i] = gopurs_runtime.BorrowIntArray(v)
					}
					return unboxed
				}()
			}
			return unboxed
		}())
	})
}

func Get_Main_M6__2005871109() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M6__2005871109(func() [][][]string {
			arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
			unboxed := make([][][]string, len(arr))
			for i, v := range arr {
				unboxed[i] = func() [][]string {
					arr := gopurs_runtime.ArrayValues(v)
					unboxed := make([][]string, len(arr))
					for i, v := range arr {
						unboxed[i] = gopurs_runtime.BorrowStringArray(v)
					}
					return unboxed
				}()
			}
			return unboxed
		}())
	})
}

func Get_Main_Fun3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_Fun3__1624463358() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Fun3__1624463358)
}

func Get_Main_Fun2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_Fun2__2445298257() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Fun2__2445298257)
}

func Get_Main_Fun1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_Fun1__2419099218() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Fun1__2419099218)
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
		cache_Main_m5R = Call_Main_M5__2842544566(int64(0), "1", []int64{int64(2), int64(3)}, []string{"3", "4"}, []string{"5", "6"}, []int64{int64(7), int64(8)}, struct {
			P_a           string
			P_arrayIgnore []int64
			P_empty       struct {
			}
			P_fIgnore    []int64
			P_fa         []string
			P_ignore     int64
			P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []string]
			P_zArrayA    []string
		}{}, GRec_Main_2919827839{UnboxRec_Main_2033327781(Get_Main_recordValueR())})
	})
	return cache_Main_m5R
}

var cache_Main_m5L gopurs_runtime.Value
var once_Main_m5L sync.Once

func Get_Main_m5L() gopurs_runtime.Value {
	once_Main_m5L.Do(func() {
		cache_Main_m5L = Call_Main_M5__2942877928(int64(0), int64(1), []int64{int64(2), int64(3)}, []int64{int64(3), int64(4)}, []int64{int64(5), int64(6)}, []int64{int64(7), int64(8)}, struct {
			P_a           int64
			P_arrayIgnore []int64
			P_empty       struct {
			}
			P_fIgnore    []int64
			P_fa         []int64
			P_ignore     int64
			P_recursiveA []*Constructor_Data_Tuple_Tuple[int64, []int64]
			P_zArrayA    []int64
		}{}, GRec_Main_88827231{UnboxRec_Main_2937441285(Get_Main_recordValueL())})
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
		cache_Main_taTests = gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map show T", 10), gopurs_runtime.Bool((func(dictShow_0 gopurs_runtime.Value, x_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(Data_Show_ShowIntImpl(int64(42)))
		}(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}, gopurs_runtime.StrWithCodeUnits("hello", 5)).StrVal()) == ("42")))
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
			arrayIntrinsic_arg_14 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_0 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_0 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_0, "nested"), "fa")
				_ = arrayIntrinsic_arg_1
				__local_var_1_2 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
				arrayIntrinsic_arg_3 := func(m_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_1_2, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1)}))}
				}
				_ = arrayIntrinsic_arg_3
				arrayIntrinsic_arg_4 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_0, "nested"), "recursiveA")
				_ = arrayIntrinsic_arg_4
				arrayIntrinsic_arg_5 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_5
				arrayIntrinsic_arg_6 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_0, "nested"), "zArrayA")
				_ = arrayIntrinsic_arg_6
				return gopurs_runtime.RecordUpdate1(v1_0, "nested", gopurs_runtime.RecordSetDict(gopurs_runtime.RecordGet(v1_0, "nested"), []string{"a", "fa", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_0, "nested"), "a").IntVal)), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_1
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
				}()), gopurs_runtime.BoxReboxedStructPtrSlice(gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap8 := arrayIntrinsic_arg_4
					_ = arr_val_arrayMap8
					arrayIntrinsic_callback_5 := arrayIntrinsic_arg_3
					arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = arrayIntrinsic_callback_5(v_arrayMap8)
					}
					return res_go_arrayMap8
				}()), Rebox_Main_138441832_749979413), 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_6
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
				}())}))
			}), func(v1_0 GRec_Main_1615181700) gopurs_runtime.Value {
				arrayIntrinsic_arg_7 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_7
				arrayIntrinsic_arg_8 := v1_0.P_nested.P_fa
				_ = arrayIntrinsic_arg_8
				__local_var_1_9 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
				arrayIntrinsic_arg_10 := func(m_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_1_9, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1)}))}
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
							clone := v1_0.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl(v1_0.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap8 := arrayIntrinsic_arg_8
								_ = arr_val_arrayMap8
								arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
								_ = arr_go_arrayMap8
								res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
								for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
									res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
								}
								return res_go_arrayMap8
							}())
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
								arr_val_arrayMap8 := arrayIntrinsic_arg_11
								_ = arr_val_arrayMap8
								arrayIntrinsic_callback_12 := arrayIntrinsic_arg_10
								arr_go_arrayMap8 := arr_val_arrayMap8
								_ = arr_go_arrayMap8
								res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
								for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
									res_go_arrayMap8[i_arrayMap8] = arrayIntrinsic_callback_12(gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap8))})
								}
								return res_go_arrayMap8
							}()), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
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
						return clone
					}()
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2333658174(orig.P_nested))
				}()
			})))
			_ = arrayIntrinsic_arg_14
			arrayIntrinsic_arg_15 := [][][]struct {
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
			_ = arrayIntrinsic_arg_15
			return gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - Fun3", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, func() gopurs_runtime.Value {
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
						arr_val_arrayMap2 := arrayIntrinsic_arg_15
						_ = arr_val_arrayMap2
						arrayIntrinsic_callback_16 := arrayIntrinsic_arg_14
						arr_go_arrayMap2 := arr_val_arrayMap2
						_ = arr_go_arrayMap2
						res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
						for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
							res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_16, func() gopurs_runtime.Value {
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
												return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2937441285(orig.P_nested))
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
										return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2033327781(orig.P_nested))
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
										return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2033327781(orig.P_nested))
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

var cache_Main_maTests gopurs_runtime.Value
var once_Main_maTests sync.Once

func Get_Main_maTests() gopurs_runtime.Value {
	once_Main_maTests.Do(func() {
		cache_Main_maTests = func() gopurs_runtime.Value {
			__local_var_0_1 := Get_Main_m0L()
			_ = __local_var_0_1
			var __t40 gopurs_runtime.Value
			if __local_var_0_1.Type == 9 {
				switch __local_var_0_1.IntVal {
				case 3852365315:
					arrayIntrinsic_arg_2 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_2
					arrayIntrinsic_arg_3 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V1
					_ = arrayIntrinsic_arg_3
					__t40 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap6 := arrayIntrinsic_arg_3
						_ = arr_val_arrayMap6
						arr_go_arrayMap6 := arr_val_arrayMap6
						_ = arr_go_arrayMap6
						res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
						for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
							res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
						}
						return res_go_arrayMap6
					}()))}))}
					goto end_branch_40
				case 769986722:
					__t40 = __local_var_0_1
					goto end_branch_40
				case 2727978561:
					arrayIntrinsic_arg_4 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_4
					arrayIntrinsic_arg_5 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0
					_ = arrayIntrinsic_arg_5
					__t40 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap6 := arrayIntrinsic_arg_5
						_ = arr_val_arrayMap6
						arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
						_ = arr_go_arrayMap6
						res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
						for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
							res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
						}
						return res_go_arrayMap6
					}())}))}
					goto end_branch_40
				case 1830062304:
					arrayIntrinsic_arg_6 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_6
					arrayIntrinsic_arg_7 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0.P_fa
					_ = arrayIntrinsic_arg_7
					__local_var_1_8 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
					arrayIntrinsic_arg_9 := gopurs_runtime.Func(func(m_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_1_8, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1)}))}
					})
					_ = arrayIntrinsic_arg_9
					arrayIntrinsic_arg_10 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0.P_recursiveA
					_ = arrayIntrinsic_arg_10
					arrayIntrinsic_arg_11 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_11
					arrayIntrinsic_arg_12 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0.P_zArrayA
					_ = arrayIntrinsic_arg_12
					__t40 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
					}(func() GRec_Main_4067345895 {
						originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0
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
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0.P_a.IntVal)
						clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap7 := arrayIntrinsic_arg_7
							_ = arr_val_arrayMap7
							arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
							_ = arr_go_arrayMap7
							res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
							for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
								res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7.IntVal)
							}
							return res_go_arrayMap7
						}()))
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
							arr_val_arrayMap7 := arrayIntrinsic_arg_10
							_ = arr_val_arrayMap7
							arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
							arr_go_arrayMap7 := arr_val_arrayMap7
							_ = arr_go_arrayMap7
							res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
							for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
								res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap7))})
							}
							return res_go_arrayMap7
						}()), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap7 := arrayIntrinsic_arg_12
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
					goto end_branch_40
				case 3190619783:
					arrayIntrinsic_arg_13 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_13
					arrayIntrinsic_arg_14 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0.P_nested.P_fa
					_ = arrayIntrinsic_arg_14
					__local_var_1_15 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
					arrayIntrinsic_arg_16 := gopurs_runtime.Func(func(m_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_1_15, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1)}))}
					})
					_ = arrayIntrinsic_arg_16
					arrayIntrinsic_arg_17 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0.P_nested.P_recursiveA
					_ = arrayIntrinsic_arg_17
					arrayIntrinsic_arg_18 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_18
					arrayIntrinsic_arg_19 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0.P_nested.P_zArrayA
					_ = arrayIntrinsic_arg_19
					__t40 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap8 := arrayIntrinsic_arg_14
								_ = arr_val_arrayMap8
								arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
								_ = arr_go_arrayMap8
								res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
								for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
									res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
								}
								return res_go_arrayMap8
							}())
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
								arr_val_arrayMap8 := arrayIntrinsic_arg_17
								_ = arr_val_arrayMap8
								arrayIntrinsic_callback_18 := arrayIntrinsic_arg_16
								arr_go_arrayMap8 := arr_val_arrayMap8
								_ = arr_go_arrayMap8
								res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
								for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
									res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_18, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap8))})
								}
								return res_go_arrayMap8
							}()), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap8 := arrayIntrinsic_arg_19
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
					goto end_branch_40
				case 108241190:
					arrayIntrinsic_arg_20 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_20
					arrayIntrinsic_arg_21 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V3
					_ = arrayIntrinsic_arg_21
					arrayIntrinsic_arg_22 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_22
					arrayIntrinsic_arg_23 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V4
					_ = arrayIntrinsic_arg_23
					arrayIntrinsic_arg_24 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_24
					arrayIntrinsic_arg_25 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V6.P_fa
					_ = arrayIntrinsic_arg_25
					__local_var_1_26 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
					arrayIntrinsic_arg_27 := gopurs_runtime.Func(func(m_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_1_26, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1)}))}
					})
					_ = arrayIntrinsic_arg_27
					arrayIntrinsic_arg_28 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V6.P_recursiveA
					_ = arrayIntrinsic_arg_28
					arrayIntrinsic_arg_29 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_29
					arrayIntrinsic_arg_30 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V6.P_zArrayA
					_ = arrayIntrinsic_arg_30
					arrayIntrinsic_arg_31 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_31
					arrayIntrinsic_arg_32 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V7.P_nested.P_fa
					_ = arrayIntrinsic_arg_32
					__local_var_1_33 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
					arrayIntrinsic_arg_34 := gopurs_runtime.Func(func(m_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_1_33, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1)}))}
					})
					_ = arrayIntrinsic_arg_34
					arrayIntrinsic_arg_35 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V7.P_nested.P_recursiveA
					_ = arrayIntrinsic_arg_35
					arrayIntrinsic_arg_36 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_36
					arrayIntrinsic_arg_37 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V7.P_nested.P_zArrayA
					_ = arrayIntrinsic_arg_37
					__t40 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap6 := arrayIntrinsic_arg_21
						_ = arr_val_arrayMap6
						arr_go_arrayMap6 := arr_val_arrayMap6
						_ = arr_go_arrayMap6
						res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
						for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
							res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
						}
						return res_go_arrayMap6
					}())), gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap6 := arrayIntrinsic_arg_23
						_ = arr_val_arrayMap6
						arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
						_ = arr_go_arrayMap6
						res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
						for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
							res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
						}
						return res_go_arrayMap6
					}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V5, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
					}(func() GRec_Main_4067345895 {
						originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V6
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
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V6.P_a.IntVal)
						clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap7 := arrayIntrinsic_arg_25
							_ = arr_val_arrayMap7
							arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
							_ = arr_go_arrayMap7
							res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
							for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
								res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7.IntVal)
							}
							return res_go_arrayMap7
						}()))
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
							arr_val_arrayMap7 := arrayIntrinsic_arg_28
							_ = arr_val_arrayMap7
							arrayIntrinsic_callback_29 := arrayIntrinsic_arg_27
							arr_go_arrayMap7 := arr_val_arrayMap7
							_ = arr_go_arrayMap7
							res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
							for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
								res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_29, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap7))})
							}
							return res_go_arrayMap7
						}()), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap7 := arrayIntrinsic_arg_30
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
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V7.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V7.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap8 := arrayIntrinsic_arg_32
								_ = arr_val_arrayMap8
								arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
								_ = arr_go_arrayMap8
								res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
								for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
									res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
								}
								return res_go_arrayMap8
							}())
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
								arr_val_arrayMap8 := arrayIntrinsic_arg_35
								_ = arr_val_arrayMap8
								arrayIntrinsic_callback_36 := arrayIntrinsic_arg_34
								arr_go_arrayMap8 := arr_val_arrayMap8
								_ = arr_go_arrayMap8
								res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
								for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
									res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_36, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap8))})
								}
								return res_go_arrayMap8
							}()), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap8 := arrayIntrinsic_arg_37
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
					goto end_branch_40
				case 2066233029:
					arrayIntrinsic_arg_38 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
					_ = arrayIntrinsic_arg_38
					arrayIntrinsic_arg_39 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_0_1.UnsafePtr).V0
					_ = arrayIntrinsic_arg_39
					__t40 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
						arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
							arr_val_arrayMap6 := arrayIntrinsic_arg_39
							_ = arr_val_arrayMap6
							arrayIntrinsic_callback_40 := arrayIntrinsic_arg_38
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_40, func() gopurs_runtime.Value {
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
					goto end_branch_40
				}
			}
			{
				__t40 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_40:
			__local_var_0_0 := Call_Data_Function_apply__2985256054(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M0", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t40, Get_Main_m0R()).IntVal) != (0))
			__local_var_1_41 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				_dollar___unused_1_42 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
				_ = _dollar___unused_1_42
				__local_var_2_43 := Call_Data_Function_apply__932114198(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M1", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}, gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}).IntVal) != (0))
				__local_var_3_44 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					_dollar___unused_3_45 := gopurs_runtime.Apply(__local_var_2_43, gopurs_runtime.Value{})
					_ = _dollar___unused_3_45
					__local_var_4_47 := Get_Main_m2L()
					_ = __local_var_4_47
					var __t86 gopurs_runtime.Value
					if __local_var_4_47.Type == 9 {
						switch __local_var_4_47.IntVal {
						case 3852365315:
							arrayIntrinsic_arg_48 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_48
							arrayIntrinsic_arg_49 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V1
							_ = arrayIntrinsic_arg_49
							__t86 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap12 := arrayIntrinsic_arg_49
								_ = arr_val_arrayMap12
								arr_go_arrayMap12 := arr_val_arrayMap12
								_ = arr_go_arrayMap12
								res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
								for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
									res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
								}
								return res_go_arrayMap12
							}()))}))}
							goto end_branch_86
						case 769986722:
							__t86 = __local_var_4_47
							goto end_branch_86
						case 2727978561:
							arrayIntrinsic_arg_50 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_50
							arrayIntrinsic_arg_51 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0
							_ = arrayIntrinsic_arg_51
							__t86 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap12 := arrayIntrinsic_arg_51
								_ = arr_val_arrayMap12
								arr_go_arrayMap12 := gopurs_runtime.ArrayValues(arr_val_arrayMap12)
								_ = arr_go_arrayMap12
								res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
								for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
									res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
								}
								return res_go_arrayMap12
							}())}))}
							goto end_branch_86
						case 1830062304:
							arrayIntrinsic_arg_52 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_52
							arrayIntrinsic_arg_53 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0.P_fa
							_ = arrayIntrinsic_arg_53
							__local_var_5_54 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
							arrayIntrinsic_arg_55 := gopurs_runtime.Func(func(m_6 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_5_54, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V1)}))}
							})
							_ = arrayIntrinsic_arg_55
							arrayIntrinsic_arg_56 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0.P_recursiveA
							_ = arrayIntrinsic_arg_56
							arrayIntrinsic_arg_57 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_57
							arrayIntrinsic_arg_58 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0.P_zArrayA
							_ = arrayIntrinsic_arg_58
							__t86 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
							}(func() GRec_Main_4067345895 {
								originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0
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
								clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0.P_a.IntVal)
								clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
									arr_val_arrayMap13 := arrayIntrinsic_arg_53
									_ = arr_val_arrayMap13
									arr_go_arrayMap13 := gopurs_runtime.ArrayValues(arr_val_arrayMap13)
									_ = arr_go_arrayMap13
									res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
									for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
										res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
									}
									return res_go_arrayMap13
								}()))
								clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
									arr_val_arrayMap13 := arrayIntrinsic_arg_56
									_ = arr_val_arrayMap13
									arrayIntrinsic_callback_57 := arrayIntrinsic_arg_55
									arr_go_arrayMap13 := arr_val_arrayMap13
									_ = arr_go_arrayMap13
									res_go_arrayMap13 := make([]gopurs_runtime.Value, len(arr_go_arrayMap13))
									for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
										res_go_arrayMap13[i_arrayMap13] = gopurs_runtime.Apply(arrayIntrinsic_callback_57, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap13))})
									}
									return res_go_arrayMap13
								}()), Rebox_Main_138441832_749979413)
								clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
									arr_val_arrayMap13 := arrayIntrinsic_arg_58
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
							}())}))}
							goto end_branch_86
						case 3190619783:
							arrayIntrinsic_arg_59 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_59
							arrayIntrinsic_arg_60 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0.P_nested.P_fa
							_ = arrayIntrinsic_arg_60
							__local_var_5_61 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
							arrayIntrinsic_arg_62 := gopurs_runtime.Func(func(m_6 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_5_61, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V1)}))}
							})
							_ = arrayIntrinsic_arg_62
							arrayIntrinsic_arg_63 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0.P_nested.P_recursiveA
							_ = arrayIntrinsic_arg_63
							arrayIntrinsic_arg_64 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_64
							arrayIntrinsic_arg_65 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0.P_nested.P_zArrayA
							_ = arrayIntrinsic_arg_65
							__t86 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
								clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0
								clone.P_nested = func() GRec_Main_2333658174 {
									clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0.P_nested
									clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0.P_nested.P_a.IntVal))
									clone.P_fa = gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap14 := arrayIntrinsic_arg_60
										_ = arr_val_arrayMap14
										arr_go_arrayMap14 := gopurs_runtime.ArrayValues(arr_val_arrayMap14)
										_ = arr_go_arrayMap14
										res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
										for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
											res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14.IntVal)
										}
										return res_go_arrayMap14
									}())
									clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
										arr_val_arrayMap14 := arrayIntrinsic_arg_63
										_ = arr_val_arrayMap14
										arrayIntrinsic_callback_64 := arrayIntrinsic_arg_62
										arr_go_arrayMap14 := arr_val_arrayMap14
										_ = arr_go_arrayMap14
										res_go_arrayMap14 := make([]gopurs_runtime.Value, len(arr_go_arrayMap14))
										for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
											res_go_arrayMap14[i_arrayMap14] = gopurs_runtime.Apply(arrayIntrinsic_callback_64, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap14))})
										}
										return res_go_arrayMap14
									}()), Rebox_Main_138441832_749979413)
									clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap14 := arrayIntrinsic_arg_65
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
								return clone
							}()}))}
							goto end_branch_86
						case 108241190:
							arrayIntrinsic_arg_66 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_66
							arrayIntrinsic_arg_67 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V3
							_ = arrayIntrinsic_arg_67
							arrayIntrinsic_arg_68 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_68
							arrayIntrinsic_arg_69 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V4
							_ = arrayIntrinsic_arg_69
							arrayIntrinsic_arg_70 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_70
							arrayIntrinsic_arg_71 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V6.P_fa
							_ = arrayIntrinsic_arg_71
							__local_var_5_72 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
							arrayIntrinsic_arg_73 := gopurs_runtime.Func(func(m_6 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_5_72, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V1)}))}
							})
							_ = arrayIntrinsic_arg_73
							arrayIntrinsic_arg_74 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V6.P_recursiveA
							_ = arrayIntrinsic_arg_74
							arrayIntrinsic_arg_75 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_75
							arrayIntrinsic_arg_76 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V6.P_zArrayA
							_ = arrayIntrinsic_arg_76
							arrayIntrinsic_arg_77 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_77
							arrayIntrinsic_arg_78 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V7.P_nested.P_fa
							_ = arrayIntrinsic_arg_78
							__local_var_5_79 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
							arrayIntrinsic_arg_80 := gopurs_runtime.Func(func(m_6 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_5_79, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V1)}))}
							})
							_ = arrayIntrinsic_arg_80
							arrayIntrinsic_arg_81 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V7.P_nested.P_recursiveA
							_ = arrayIntrinsic_arg_81
							arrayIntrinsic_arg_82 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_82
							arrayIntrinsic_arg_83 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V7.P_nested.P_zArrayA
							_ = arrayIntrinsic_arg_83
							__t86 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap12 := arrayIntrinsic_arg_67
								_ = arr_val_arrayMap12
								arr_go_arrayMap12 := arr_val_arrayMap12
								_ = arr_go_arrayMap12
								res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
								for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
									res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
								}
								return res_go_arrayMap12
							}())), gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap12 := arrayIntrinsic_arg_69
								_ = arr_val_arrayMap12
								arr_go_arrayMap12 := gopurs_runtime.ArrayValues(arr_val_arrayMap12)
								_ = arr_go_arrayMap12
								res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
								for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
									res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
								}
								return res_go_arrayMap12
							}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V5, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
							}(func() GRec_Main_4067345895 {
								originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V6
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
								clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V6.P_a.IntVal)
								clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
									arr_val_arrayMap13 := arrayIntrinsic_arg_71
									_ = arr_val_arrayMap13
									arr_go_arrayMap13 := gopurs_runtime.ArrayValues(arr_val_arrayMap13)
									_ = arr_go_arrayMap13
									res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
									for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
										res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
									}
									return res_go_arrayMap13
								}()))
								clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
									arr_val_arrayMap13 := arrayIntrinsic_arg_74
									_ = arr_val_arrayMap13
									arrayIntrinsic_callback_75 := arrayIntrinsic_arg_73
									arr_go_arrayMap13 := arr_val_arrayMap13
									_ = arr_go_arrayMap13
									res_go_arrayMap13 := make([]gopurs_runtime.Value, len(arr_go_arrayMap13))
									for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
										res_go_arrayMap13[i_arrayMap13] = gopurs_runtime.Apply(arrayIntrinsic_callback_75, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap13))})
									}
									return res_go_arrayMap13
								}()), Rebox_Main_138441832_749979413)
								clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
									arr_val_arrayMap13 := arrayIntrinsic_arg_76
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
							}()), func() GRec_Main_1615181700 {
								clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V7
								clone.P_nested = func() GRec_Main_2333658174 {
									clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V7.P_nested
									clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V7.P_nested.P_a.IntVal))
									clone.P_fa = gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap14 := arrayIntrinsic_arg_78
										_ = arr_val_arrayMap14
										arr_go_arrayMap14 := gopurs_runtime.ArrayValues(arr_val_arrayMap14)
										_ = arr_go_arrayMap14
										res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
										for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
											res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14.IntVal)
										}
										return res_go_arrayMap14
									}())
									clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
										arr_val_arrayMap14 := arrayIntrinsic_arg_81
										_ = arr_val_arrayMap14
										arrayIntrinsic_callback_82 := arrayIntrinsic_arg_80
										arr_go_arrayMap14 := arr_val_arrayMap14
										_ = arr_go_arrayMap14
										res_go_arrayMap14 := make([]gopurs_runtime.Value, len(arr_go_arrayMap14))
										for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
											res_go_arrayMap14[i_arrayMap14] = gopurs_runtime.Apply(arrayIntrinsic_callback_82, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap14))})
										}
										return res_go_arrayMap14
									}()), Rebox_Main_138441832_749979413)
									clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap14 := arrayIntrinsic_arg_83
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
								return clone
							}()}))}
							goto end_branch_86
						case 2066233029:
							arrayIntrinsic_arg_84 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
							_ = arrayIntrinsic_arg_84
							arrayIntrinsic_arg_85 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_47.UnsafePtr).V0
							_ = arrayIntrinsic_arg_85
							__t86 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
								arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
									arr_val_arrayMap12 := arrayIntrinsic_arg_85
									_ = arr_val_arrayMap12
									arrayIntrinsic_callback_86 := arrayIntrinsic_arg_84
									arr_go_arrayMap12 := arr_val_arrayMap12
									_ = arr_go_arrayMap12
									res_go_arrayMap12 := make([]gopurs_runtime.Value, len(arr_go_arrayMap12))
									for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
										res_go_arrayMap12[i_arrayMap12] = gopurs_runtime.Apply(arrayIntrinsic_callback_86, func() gopurs_runtime.Value {
											arr := v_arrayMap12
											boxed := make([]gopurs_runtime.Value, len(arr))
											for i, v := range arr {
												boxed[i] = gopurs_runtime.Array(v)
											}
											return gopurs_runtime.Array(boxed)
										}())
									}
									return res_go_arrayMap12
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
							goto end_branch_86
						}
					}
					{
						__t86 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
					}
				end_branch_86:
					__local_var_4_46 := Call_Data_Function_apply__2315596342(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M2", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t86, Get_Main_m2R()).IntVal) != (0))
					__local_var_5_87 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						_dollar___unused_5_88 := gopurs_runtime.Apply(__local_var_4_46, gopurs_runtime.Value{})
						_ = _dollar___unused_5_88
						__local_var_15_90 := UnboxRec_Main_2937441285(Get_Main_recordValueL())
						arrayIntrinsic_arg_91 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_91
						arrayIntrinsic_arg_92 := __local_var_15_90.P_fa
						_ = arrayIntrinsic_arg_92
						__local_var_7_93 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
						arrayIntrinsic_arg_94 := func(m_8 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_8.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_7_93, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_8.UnsafePtr).V1)}))}
						}
						_ = arrayIntrinsic_arg_94
						arrayIntrinsic_arg_95 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_15_90.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413)
						_ = arrayIntrinsic_arg_95
						arrayIntrinsic_arg_96 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_96
						arrayIntrinsic_arg_97 := gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(__local_var_15_90.P_zArrayA))
						_ = arrayIntrinsic_arg_97
						__local_var_6_89 := Call_Data_Function_apply__3739200726(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M3", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_799729626) GRec_Main_2333658174 {
							return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
						}(func() GRec_Main_799729626 {
							originalRecord := __local_var_15_90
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
							clone.P_a = Data_Show_ShowIntImpl(__local_var_15_90.P_a)
							clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap15 := arrayIntrinsic_arg_92
								_ = arr_val_arrayMap15
								arr_go_arrayMap15 := arr_val_arrayMap15
								_ = arr_go_arrayMap15
								res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
								for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
									res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15)
								}
								return res_go_arrayMap15
							}()))
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
								arr_val_arrayMap15 := arrayIntrinsic_arg_95
								_ = arr_val_arrayMap15
								arrayIntrinsic_callback_96 := arrayIntrinsic_arg_94
								arr_go_arrayMap15 := arr_val_arrayMap15
								_ = arr_go_arrayMap15
								res_go_arrayMap15 := make([]gopurs_runtime.Value, len(arr_go_arrayMap15))
								for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
									res_go_arrayMap15[i_arrayMap15] = arrayIntrinsic_callback_96(gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap15))})
								}
								return res_go_arrayMap15
							}()), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap15 := arrayIntrinsic_arg_97
								_ = arr_val_arrayMap15
								arr_go_arrayMap15 := arr_val_arrayMap15
								_ = arr_go_arrayMap15
								res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
								for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
									res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15.IntVal)
								}
								return res_go_arrayMap15
							}()))
							return clone
						}())}))}, gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2033327781) GRec_Main_2333658174 {
							return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
						}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}))}).IntVal) != (0))
						__local_var_7_98 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							_dollar___unused_7_99 := gopurs_runtime.Apply(__local_var_6_89, gopurs_runtime.Value{})
							_ = _dollar___unused_7_99
							__local_var_8_101 := Get_Main_m4L()
							_ = __local_var_8_101
							var __t140 gopurs_runtime.Value
							if __local_var_8_101.Type == 9 {
								switch __local_var_8_101.IntVal {
								case 3852365315:
									arrayIntrinsic_arg_102 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_102
									arrayIntrinsic_arg_103 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V1
									_ = arrayIntrinsic_arg_103
									__t140 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap18 := arrayIntrinsic_arg_103
										_ = arr_val_arrayMap18
										arr_go_arrayMap18 := arr_val_arrayMap18
										_ = arr_go_arrayMap18
										res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
										for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
											res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18.IntVal)
										}
										return res_go_arrayMap18
									}()))}))}
									goto end_branch_140
								case 769986722:
									__t140 = __local_var_8_101
									goto end_branch_140
								case 2727978561:
									arrayIntrinsic_arg_104 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_104
									arrayIntrinsic_arg_105 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0
									_ = arrayIntrinsic_arg_105
									__t140 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap18 := arrayIntrinsic_arg_105
										_ = arr_val_arrayMap18
										arr_go_arrayMap18 := gopurs_runtime.ArrayValues(arr_val_arrayMap18)
										_ = arr_go_arrayMap18
										res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
										for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
											res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18.IntVal)
										}
										return res_go_arrayMap18
									}())}))}
									goto end_branch_140
								case 1830062304:
									arrayIntrinsic_arg_106 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_106
									arrayIntrinsic_arg_107 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0.P_fa
									_ = arrayIntrinsic_arg_107
									__local_var_9_108 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
									arrayIntrinsic_arg_109 := gopurs_runtime.Func(func(m_10 gopurs_runtime.Value) gopurs_runtime.Value {
										return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_10.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_9_108, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_10.UnsafePtr).V1)}))}
									})
									_ = arrayIntrinsic_arg_109
									arrayIntrinsic_arg_110 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0.P_recursiveA
									_ = arrayIntrinsic_arg_110
									arrayIntrinsic_arg_111 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_111
									arrayIntrinsic_arg_112 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0.P_zArrayA
									_ = arrayIntrinsic_arg_112
									__t140 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
										return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
									}(func() GRec_Main_4067345895 {
										originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0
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
										clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0.P_a.IntVal)
										clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap19 := arrayIntrinsic_arg_107
											_ = arr_val_arrayMap19
											arr_go_arrayMap19 := gopurs_runtime.ArrayValues(arr_val_arrayMap19)
											_ = arr_go_arrayMap19
											res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
											for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
												res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19.IntVal)
											}
											return res_go_arrayMap19
										}()))
										clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
											arr_val_arrayMap19 := arrayIntrinsic_arg_110
											_ = arr_val_arrayMap19
											arrayIntrinsic_callback_111 := arrayIntrinsic_arg_109
											arr_go_arrayMap19 := arr_val_arrayMap19
											_ = arr_go_arrayMap19
											res_go_arrayMap19 := make([]gopurs_runtime.Value, len(arr_go_arrayMap19))
											for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
												res_go_arrayMap19[i_arrayMap19] = gopurs_runtime.Apply(arrayIntrinsic_callback_111, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap19))})
											}
											return res_go_arrayMap19
										}()), Rebox_Main_138441832_749979413)
										clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap19 := arrayIntrinsic_arg_112
											_ = arr_val_arrayMap19
											arr_go_arrayMap19 := arr_val_arrayMap19
											_ = arr_go_arrayMap19
											res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
											for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
												res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19.IntVal)
											}
											return res_go_arrayMap19
										}()))
										return clone
									}())}))}
									goto end_branch_140
								case 3190619783:
									arrayIntrinsic_arg_113 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_113
									arrayIntrinsic_arg_114 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0.P_nested.P_fa
									_ = arrayIntrinsic_arg_114
									__local_var_9_115 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
									arrayIntrinsic_arg_116 := gopurs_runtime.Func(func(m_10 gopurs_runtime.Value) gopurs_runtime.Value {
										return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_10.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_9_115, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_10.UnsafePtr).V1)}))}
									})
									_ = arrayIntrinsic_arg_116
									arrayIntrinsic_arg_117 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0.P_nested.P_recursiveA
									_ = arrayIntrinsic_arg_117
									arrayIntrinsic_arg_118 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_118
									arrayIntrinsic_arg_119 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0.P_nested.P_zArrayA
									_ = arrayIntrinsic_arg_119
									__t140 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
										clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0
										clone.P_nested = func() GRec_Main_2333658174 {
											clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0.P_nested
											clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0.P_nested.P_a.IntVal))
											clone.P_fa = gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap20 := arrayIntrinsic_arg_114
												_ = arr_val_arrayMap20
												arr_go_arrayMap20 := gopurs_runtime.ArrayValues(arr_val_arrayMap20)
												_ = arr_go_arrayMap20
												res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
												for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
													res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20.IntVal)
												}
												return res_go_arrayMap20
											}())
											clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
												arr_val_arrayMap20 := arrayIntrinsic_arg_117
												_ = arr_val_arrayMap20
												arrayIntrinsic_callback_118 := arrayIntrinsic_arg_116
												arr_go_arrayMap20 := arr_val_arrayMap20
												_ = arr_go_arrayMap20
												res_go_arrayMap20 := make([]gopurs_runtime.Value, len(arr_go_arrayMap20))
												for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
													res_go_arrayMap20[i_arrayMap20] = gopurs_runtime.Apply(arrayIntrinsic_callback_118, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap20))})
												}
												return res_go_arrayMap20
											}()), Rebox_Main_138441832_749979413)
											clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap20 := arrayIntrinsic_arg_119
												_ = arr_val_arrayMap20
												arr_go_arrayMap20 := arr_val_arrayMap20
												_ = arr_go_arrayMap20
												res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
												for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
													res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20.IntVal)
												}
												return res_go_arrayMap20
											}()))
											return clone
										}()
										return clone
									}()}))}
									goto end_branch_140
								case 108241190:
									arrayIntrinsic_arg_120 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_120
									arrayIntrinsic_arg_121 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V3
									_ = arrayIntrinsic_arg_121
									arrayIntrinsic_arg_122 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_122
									arrayIntrinsic_arg_123 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V4
									_ = arrayIntrinsic_arg_123
									arrayIntrinsic_arg_124 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_124
									arrayIntrinsic_arg_125 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V6.P_fa
									_ = arrayIntrinsic_arg_125
									__local_var_9_126 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
									arrayIntrinsic_arg_127 := gopurs_runtime.Func(func(m_10 gopurs_runtime.Value) gopurs_runtime.Value {
										return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_10.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_9_126, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_10.UnsafePtr).V1)}))}
									})
									_ = arrayIntrinsic_arg_127
									arrayIntrinsic_arg_128 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V6.P_recursiveA
									_ = arrayIntrinsic_arg_128
									arrayIntrinsic_arg_129 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_129
									arrayIntrinsic_arg_130 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V6.P_zArrayA
									_ = arrayIntrinsic_arg_130
									arrayIntrinsic_arg_131 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_131
									arrayIntrinsic_arg_132 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V7.P_nested.P_fa
									_ = arrayIntrinsic_arg_132
									__local_var_9_133 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
									arrayIntrinsic_arg_134 := gopurs_runtime.Func(func(m_10 gopurs_runtime.Value) gopurs_runtime.Value {
										return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_10.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_9_133, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_10.UnsafePtr).V1)}))}
									})
									_ = arrayIntrinsic_arg_134
									arrayIntrinsic_arg_135 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V7.P_nested.P_recursiveA
									_ = arrayIntrinsic_arg_135
									arrayIntrinsic_arg_136 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_136
									arrayIntrinsic_arg_137 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V7.P_nested.P_zArrayA
									_ = arrayIntrinsic_arg_137
									__t140 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap18 := arrayIntrinsic_arg_121
										_ = arr_val_arrayMap18
										arr_go_arrayMap18 := arr_val_arrayMap18
										_ = arr_go_arrayMap18
										res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
										for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
											res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18.IntVal)
										}
										return res_go_arrayMap18
									}())), gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap18 := arrayIntrinsic_arg_123
										_ = arr_val_arrayMap18
										arr_go_arrayMap18 := gopurs_runtime.ArrayValues(arr_val_arrayMap18)
										_ = arr_go_arrayMap18
										res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
										for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
											res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18.IntVal)
										}
										return res_go_arrayMap18
									}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V5, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
										return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
									}(func() GRec_Main_4067345895 {
										originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V6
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
										clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V6.P_a.IntVal)
										clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap19 := arrayIntrinsic_arg_125
											_ = arr_val_arrayMap19
											arr_go_arrayMap19 := gopurs_runtime.ArrayValues(arr_val_arrayMap19)
											_ = arr_go_arrayMap19
											res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
											for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
												res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19.IntVal)
											}
											return res_go_arrayMap19
										}()))
										clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
											arr_val_arrayMap19 := arrayIntrinsic_arg_128
											_ = arr_val_arrayMap19
											arrayIntrinsic_callback_129 := arrayIntrinsic_arg_127
											arr_go_arrayMap19 := arr_val_arrayMap19
											_ = arr_go_arrayMap19
											res_go_arrayMap19 := make([]gopurs_runtime.Value, len(arr_go_arrayMap19))
											for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
												res_go_arrayMap19[i_arrayMap19] = gopurs_runtime.Apply(arrayIntrinsic_callback_129, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap19))})
											}
											return res_go_arrayMap19
										}()), Rebox_Main_138441832_749979413)
										clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap19 := arrayIntrinsic_arg_130
											_ = arr_val_arrayMap19
											arr_go_arrayMap19 := arr_val_arrayMap19
											_ = arr_go_arrayMap19
											res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
											for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
												res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19.IntVal)
											}
											return res_go_arrayMap19
										}()))
										return clone
									}()), func() GRec_Main_1615181700 {
										clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V7
										clone.P_nested = func() GRec_Main_2333658174 {
											clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V7.P_nested
											clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V7.P_nested.P_a.IntVal))
											clone.P_fa = gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap20 := arrayIntrinsic_arg_132
												_ = arr_val_arrayMap20
												arr_go_arrayMap20 := gopurs_runtime.ArrayValues(arr_val_arrayMap20)
												_ = arr_go_arrayMap20
												res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
												for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
													res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20.IntVal)
												}
												return res_go_arrayMap20
											}())
											clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
												arr_val_arrayMap20 := arrayIntrinsic_arg_135
												_ = arr_val_arrayMap20
												arrayIntrinsic_callback_136 := arrayIntrinsic_arg_134
												arr_go_arrayMap20 := arr_val_arrayMap20
												_ = arr_go_arrayMap20
												res_go_arrayMap20 := make([]gopurs_runtime.Value, len(arr_go_arrayMap20))
												for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
													res_go_arrayMap20[i_arrayMap20] = gopurs_runtime.Apply(arrayIntrinsic_callback_136, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap20))})
												}
												return res_go_arrayMap20
											}()), Rebox_Main_138441832_749979413)
											clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap20 := arrayIntrinsic_arg_137
												_ = arr_val_arrayMap20
												arr_go_arrayMap20 := arr_val_arrayMap20
												_ = arr_go_arrayMap20
												res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
												for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
													res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20.IntVal)
												}
												return res_go_arrayMap20
											}()))
											return clone
										}()
										return clone
									}()}))}
									goto end_branch_140
								case 2066233029:
									arrayIntrinsic_arg_138 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
									_ = arrayIntrinsic_arg_138
									arrayIntrinsic_arg_139 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_101.UnsafePtr).V0
									_ = arrayIntrinsic_arg_139
									__t140 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
										arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
											arr_val_arrayMap18 := arrayIntrinsic_arg_139
											_ = arr_val_arrayMap18
											arrayIntrinsic_callback_140 := arrayIntrinsic_arg_138
											arr_go_arrayMap18 := arr_val_arrayMap18
											_ = arr_go_arrayMap18
											res_go_arrayMap18 := make([]gopurs_runtime.Value, len(arr_go_arrayMap18))
											for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
												res_go_arrayMap18[i_arrayMap18] = gopurs_runtime.Apply(arrayIntrinsic_callback_140, func() gopurs_runtime.Value {
													arr := v_arrayMap18
													boxed := make([]gopurs_runtime.Value, len(arr))
													for i, v := range arr {
														boxed[i] = gopurs_runtime.Array(v)
													}
													return gopurs_runtime.Array(boxed)
												}())
											}
											return res_go_arrayMap18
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
									goto end_branch_140
								}
							}
							{
								__t140 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
							}
						end_branch_140:
							__local_var_8_100 := Call_Data_Function_apply__3659178742(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M4", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t140, Get_Main_m4R()).IntVal) != (0))
							__local_var_9_141 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								_dollar___unused_9_142 := gopurs_runtime.Apply(__local_var_8_100, gopurs_runtime.Value{})
								_ = _dollar___unused_9_142
								__local_var_10_144 := Get_Main_m5L()
								_ = __local_var_10_144
								var __t183 gopurs_runtime.Value
								if __local_var_10_144.Type == 9 {
									switch __local_var_10_144.IntVal {
									case 3852365315:
										arrayIntrinsic_arg_145 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_145
										arrayIntrinsic_arg_146 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V1
										_ = arrayIntrinsic_arg_146
										__t183 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap21 := arrayIntrinsic_arg_146
											_ = arr_val_arrayMap21
											arr_go_arrayMap21 := arr_val_arrayMap21
											_ = arr_go_arrayMap21
											res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
											for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
												res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21.IntVal)
											}
											return res_go_arrayMap21
										}()))}))}
										goto end_branch_183
									case 769986722:
										__t183 = __local_var_10_144
										goto end_branch_183
									case 2727978561:
										arrayIntrinsic_arg_147 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_147
										arrayIntrinsic_arg_148 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0
										_ = arrayIntrinsic_arg_148
										__t183 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap21 := arrayIntrinsic_arg_148
											_ = arr_val_arrayMap21
											arr_go_arrayMap21 := gopurs_runtime.ArrayValues(arr_val_arrayMap21)
											_ = arr_go_arrayMap21
											res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
											for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
												res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21.IntVal)
											}
											return res_go_arrayMap21
										}())}))}
										goto end_branch_183
									case 1830062304:
										arrayIntrinsic_arg_149 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_149
										arrayIntrinsic_arg_150 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0.P_fa
										_ = arrayIntrinsic_arg_150
										__local_var_11_151 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
										arrayIntrinsic_arg_152 := gopurs_runtime.Func(func(m_12 gopurs_runtime.Value) gopurs_runtime.Value {
											return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_12.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_11_151, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_12.UnsafePtr).V1)}))}
										})
										_ = arrayIntrinsic_arg_152
										arrayIntrinsic_arg_153 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0.P_recursiveA
										_ = arrayIntrinsic_arg_153
										arrayIntrinsic_arg_154 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_154
										arrayIntrinsic_arg_155 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0.P_zArrayA
										_ = arrayIntrinsic_arg_155
										__t183 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
											return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
										}(func() GRec_Main_4067345895 {
											originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0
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
											clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0.P_a.IntVal)
											clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap22 := arrayIntrinsic_arg_150
												_ = arr_val_arrayMap22
												arr_go_arrayMap22 := gopurs_runtime.ArrayValues(arr_val_arrayMap22)
												_ = arr_go_arrayMap22
												res_go_arrayMap22 := make([]string, len(arr_go_arrayMap22))
												for i_arrayMap22, v_arrayMap22 := range arr_go_arrayMap22 {
													res_go_arrayMap22[i_arrayMap22] = Data_Show_ShowIntImpl(v_arrayMap22.IntVal)
												}
												return res_go_arrayMap22
											}()))
											clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
												arr_val_arrayMap22 := arrayIntrinsic_arg_153
												_ = arr_val_arrayMap22
												arrayIntrinsic_callback_154 := arrayIntrinsic_arg_152
												arr_go_arrayMap22 := arr_val_arrayMap22
												_ = arr_go_arrayMap22
												res_go_arrayMap22 := make([]gopurs_runtime.Value, len(arr_go_arrayMap22))
												for i_arrayMap22, v_arrayMap22 := range arr_go_arrayMap22 {
													res_go_arrayMap22[i_arrayMap22] = gopurs_runtime.Apply(arrayIntrinsic_callback_154, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap22))})
												}
												return res_go_arrayMap22
											}()), Rebox_Main_138441832_749979413)
											clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap22 := arrayIntrinsic_arg_155
												_ = arr_val_arrayMap22
												arr_go_arrayMap22 := arr_val_arrayMap22
												_ = arr_go_arrayMap22
												res_go_arrayMap22 := make([]string, len(arr_go_arrayMap22))
												for i_arrayMap22, v_arrayMap22 := range arr_go_arrayMap22 {
													res_go_arrayMap22[i_arrayMap22] = Data_Show_ShowIntImpl(v_arrayMap22.IntVal)
												}
												return res_go_arrayMap22
											}()))
											return clone
										}())}))}
										goto end_branch_183
									case 3190619783:
										arrayIntrinsic_arg_156 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_156
										arrayIntrinsic_arg_157 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0.P_nested.P_fa
										_ = arrayIntrinsic_arg_157
										__local_var_11_158 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
										arrayIntrinsic_arg_159 := gopurs_runtime.Func(func(m_12 gopurs_runtime.Value) gopurs_runtime.Value {
											return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_12.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_11_158, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_12.UnsafePtr).V1)}))}
										})
										_ = arrayIntrinsic_arg_159
										arrayIntrinsic_arg_160 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0.P_nested.P_recursiveA
										_ = arrayIntrinsic_arg_160
										arrayIntrinsic_arg_161 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_161
										arrayIntrinsic_arg_162 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0.P_nested.P_zArrayA
										_ = arrayIntrinsic_arg_162
										__t183 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
											clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0
											clone.P_nested = func() GRec_Main_2333658174 {
												clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0.P_nested
												clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0.P_nested.P_a.IntVal))
												clone.P_fa = gopurs_runtime.StringArray(func() []string {
													arr_val_arrayMap23 := arrayIntrinsic_arg_157
													_ = arr_val_arrayMap23
													arr_go_arrayMap23 := gopurs_runtime.ArrayValues(arr_val_arrayMap23)
													_ = arr_go_arrayMap23
													res_go_arrayMap23 := make([]string, len(arr_go_arrayMap23))
													for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
														res_go_arrayMap23[i_arrayMap23] = Data_Show_ShowIntImpl(v_arrayMap23.IntVal)
													}
													return res_go_arrayMap23
												}())
												clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
													arr_val_arrayMap23 := arrayIntrinsic_arg_160
													_ = arr_val_arrayMap23
													arrayIntrinsic_callback_161 := arrayIntrinsic_arg_159
													arr_go_arrayMap23 := arr_val_arrayMap23
													_ = arr_go_arrayMap23
													res_go_arrayMap23 := make([]gopurs_runtime.Value, len(arr_go_arrayMap23))
													for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
														res_go_arrayMap23[i_arrayMap23] = gopurs_runtime.Apply(arrayIntrinsic_callback_161, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap23))})
													}
													return res_go_arrayMap23
												}()), Rebox_Main_138441832_749979413)
												clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
													arr_val_arrayMap23 := arrayIntrinsic_arg_162
													_ = arr_val_arrayMap23
													arr_go_arrayMap23 := arr_val_arrayMap23
													_ = arr_go_arrayMap23
													res_go_arrayMap23 := make([]string, len(arr_go_arrayMap23))
													for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
														res_go_arrayMap23[i_arrayMap23] = Data_Show_ShowIntImpl(v_arrayMap23.IntVal)
													}
													return res_go_arrayMap23
												}()))
												return clone
											}()
											return clone
										}()}))}
										goto end_branch_183
									case 108241190:
										arrayIntrinsic_arg_163 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_163
										arrayIntrinsic_arg_164 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V3
										_ = arrayIntrinsic_arg_164
										arrayIntrinsic_arg_165 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_165
										arrayIntrinsic_arg_166 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V4
										_ = arrayIntrinsic_arg_166
										arrayIntrinsic_arg_167 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_167
										arrayIntrinsic_arg_168 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V6.P_fa
										_ = arrayIntrinsic_arg_168
										__local_var_11_169 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
										arrayIntrinsic_arg_170 := gopurs_runtime.Func(func(m_12 gopurs_runtime.Value) gopurs_runtime.Value {
											return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_12.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_11_169, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_12.UnsafePtr).V1)}))}
										})
										_ = arrayIntrinsic_arg_170
										arrayIntrinsic_arg_171 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V6.P_recursiveA
										_ = arrayIntrinsic_arg_171
										arrayIntrinsic_arg_172 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_172
										arrayIntrinsic_arg_173 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V6.P_zArrayA
										_ = arrayIntrinsic_arg_173
										arrayIntrinsic_arg_174 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_174
										arrayIntrinsic_arg_175 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V7.P_nested.P_fa
										_ = arrayIntrinsic_arg_175
										__local_var_11_176 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
										arrayIntrinsic_arg_177 := gopurs_runtime.Func(func(m_12 gopurs_runtime.Value) gopurs_runtime.Value {
											return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_12.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_11_176, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_12.UnsafePtr).V1)}))}
										})
										_ = arrayIntrinsic_arg_177
										arrayIntrinsic_arg_178 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V7.P_nested.P_recursiveA
										_ = arrayIntrinsic_arg_178
										arrayIntrinsic_arg_179 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_179
										arrayIntrinsic_arg_180 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V7.P_nested.P_zArrayA
										_ = arrayIntrinsic_arg_180
										__t183 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap21 := arrayIntrinsic_arg_164
											_ = arr_val_arrayMap21
											arr_go_arrayMap21 := arr_val_arrayMap21
											_ = arr_go_arrayMap21
											res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
											for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
												res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21.IntVal)
											}
											return res_go_arrayMap21
										}())), gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap21 := arrayIntrinsic_arg_166
											_ = arr_val_arrayMap21
											arr_go_arrayMap21 := gopurs_runtime.ArrayValues(arr_val_arrayMap21)
											_ = arr_go_arrayMap21
											res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
											for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
												res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21.IntVal)
											}
											return res_go_arrayMap21
										}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V5, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
											return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
										}(func() GRec_Main_4067345895 {
											originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V6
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
											clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V6.P_a.IntVal)
											clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap22 := arrayIntrinsic_arg_168
												_ = arr_val_arrayMap22
												arr_go_arrayMap22 := gopurs_runtime.ArrayValues(arr_val_arrayMap22)
												_ = arr_go_arrayMap22
												res_go_arrayMap22 := make([]string, len(arr_go_arrayMap22))
												for i_arrayMap22, v_arrayMap22 := range arr_go_arrayMap22 {
													res_go_arrayMap22[i_arrayMap22] = Data_Show_ShowIntImpl(v_arrayMap22.IntVal)
												}
												return res_go_arrayMap22
											}()))
											clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
												arr_val_arrayMap22 := arrayIntrinsic_arg_171
												_ = arr_val_arrayMap22
												arrayIntrinsic_callback_172 := arrayIntrinsic_arg_170
												arr_go_arrayMap22 := arr_val_arrayMap22
												_ = arr_go_arrayMap22
												res_go_arrayMap22 := make([]gopurs_runtime.Value, len(arr_go_arrayMap22))
												for i_arrayMap22, v_arrayMap22 := range arr_go_arrayMap22 {
													res_go_arrayMap22[i_arrayMap22] = gopurs_runtime.Apply(arrayIntrinsic_callback_172, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap22))})
												}
												return res_go_arrayMap22
											}()), Rebox_Main_138441832_749979413)
											clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap22 := arrayIntrinsic_arg_173
												_ = arr_val_arrayMap22
												arr_go_arrayMap22 := arr_val_arrayMap22
												_ = arr_go_arrayMap22
												res_go_arrayMap22 := make([]string, len(arr_go_arrayMap22))
												for i_arrayMap22, v_arrayMap22 := range arr_go_arrayMap22 {
													res_go_arrayMap22[i_arrayMap22] = Data_Show_ShowIntImpl(v_arrayMap22.IntVal)
												}
												return res_go_arrayMap22
											}()))
											return clone
										}()), func() GRec_Main_1615181700 {
											clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V7
											clone.P_nested = func() GRec_Main_2333658174 {
												clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V7.P_nested
												clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V7.P_nested.P_a.IntVal))
												clone.P_fa = gopurs_runtime.StringArray(func() []string {
													arr_val_arrayMap23 := arrayIntrinsic_arg_175
													_ = arr_val_arrayMap23
													arr_go_arrayMap23 := gopurs_runtime.ArrayValues(arr_val_arrayMap23)
													_ = arr_go_arrayMap23
													res_go_arrayMap23 := make([]string, len(arr_go_arrayMap23))
													for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
														res_go_arrayMap23[i_arrayMap23] = Data_Show_ShowIntImpl(v_arrayMap23.IntVal)
													}
													return res_go_arrayMap23
												}())
												clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
													arr_val_arrayMap23 := arrayIntrinsic_arg_178
													_ = arr_val_arrayMap23
													arrayIntrinsic_callback_179 := arrayIntrinsic_arg_177
													arr_go_arrayMap23 := arr_val_arrayMap23
													_ = arr_go_arrayMap23
													res_go_arrayMap23 := make([]gopurs_runtime.Value, len(arr_go_arrayMap23))
													for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
														res_go_arrayMap23[i_arrayMap23] = gopurs_runtime.Apply(arrayIntrinsic_callback_179, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap23))})
													}
													return res_go_arrayMap23
												}()), Rebox_Main_138441832_749979413)
												clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
													arr_val_arrayMap23 := arrayIntrinsic_arg_180
													_ = arr_val_arrayMap23
													arr_go_arrayMap23 := arr_val_arrayMap23
													_ = arr_go_arrayMap23
													res_go_arrayMap23 := make([]string, len(arr_go_arrayMap23))
													for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
														res_go_arrayMap23[i_arrayMap23] = Data_Show_ShowIntImpl(v_arrayMap23.IntVal)
													}
													return res_go_arrayMap23
												}()))
												return clone
											}()
											return clone
										}()}))}
										goto end_branch_183
									case 2066233029:
										arrayIntrinsic_arg_181 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
										_ = arrayIntrinsic_arg_181
										arrayIntrinsic_arg_182 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_10_144.UnsafePtr).V0
										_ = arrayIntrinsic_arg_182
										__t183 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
											arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
												arr_val_arrayMap21 := arrayIntrinsic_arg_182
												_ = arr_val_arrayMap21
												arrayIntrinsic_callback_183 := arrayIntrinsic_arg_181
												arr_go_arrayMap21 := arr_val_arrayMap21
												_ = arr_go_arrayMap21
												res_go_arrayMap21 := make([]gopurs_runtime.Value, len(arr_go_arrayMap21))
												for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
													res_go_arrayMap21[i_arrayMap21] = gopurs_runtime.Apply(arrayIntrinsic_callback_183, func() gopurs_runtime.Value {
														arr := v_arrayMap21
														boxed := make([]gopurs_runtime.Value, len(arr))
														for i, v := range arr {
															boxed[i] = gopurs_runtime.Array(v)
														}
														return gopurs_runtime.Array(boxed)
													}())
												}
												return res_go_arrayMap21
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
										goto end_branch_183
									}
								}
								{
									__t183 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
								}
							end_branch_183:
								__local_var_10_143 := Call_Data_Function_apply__1606036886(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M5", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t183, Get_Main_m5R()).IntVal) != (0))
								__local_var_11_184 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									_dollar___unused_11_185 := gopurs_runtime.Apply(__local_var_10_143, gopurs_runtime.Value{})
									_ = _dollar___unused_11_185
									__local_var_12_186 := Get_Main_m6L()
									_ = __local_var_12_186
									var __t225 gopurs_runtime.Value
									if __local_var_12_186.Type == 9 {
										switch __local_var_12_186.IntVal {
										case 3852365315:
											arrayIntrinsic_arg_187 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_187
											arrayIntrinsic_arg_188 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V1
											_ = arrayIntrinsic_arg_188
											__t225 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap23 := arrayIntrinsic_arg_188
												_ = arr_val_arrayMap23
												arr_go_arrayMap23 := arr_val_arrayMap23
												_ = arr_go_arrayMap23
												res_go_arrayMap23 := make([]string, len(arr_go_arrayMap23))
												for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
													res_go_arrayMap23[i_arrayMap23] = Data_Show_ShowIntImpl(v_arrayMap23.IntVal)
												}
												return res_go_arrayMap23
											}()))}))}
											goto end_branch_225
										case 769986722:
											__t225 = __local_var_12_186
											goto end_branch_225
										case 2727978561:
											arrayIntrinsic_arg_189 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_189
											arrayIntrinsic_arg_190 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0
											_ = arrayIntrinsic_arg_190
											__t225 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap23 := arrayIntrinsic_arg_190
												_ = arr_val_arrayMap23
												arr_go_arrayMap23 := gopurs_runtime.ArrayValues(arr_val_arrayMap23)
												_ = arr_go_arrayMap23
												res_go_arrayMap23 := make([]string, len(arr_go_arrayMap23))
												for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
													res_go_arrayMap23[i_arrayMap23] = Data_Show_ShowIntImpl(v_arrayMap23.IntVal)
												}
												return res_go_arrayMap23
											}())}))}
											goto end_branch_225
										case 1830062304:
											arrayIntrinsic_arg_191 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_191
											arrayIntrinsic_arg_192 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0.P_fa
											_ = arrayIntrinsic_arg_192
											__local_var_13_193 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
											arrayIntrinsic_arg_194 := gopurs_runtime.Func(func(m_14 gopurs_runtime.Value) gopurs_runtime.Value {
												return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_14.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_13_193, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_14.UnsafePtr).V1)}))}
											})
											_ = arrayIntrinsic_arg_194
											arrayIntrinsic_arg_195 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0.P_recursiveA
											_ = arrayIntrinsic_arg_195
											arrayIntrinsic_arg_196 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_196
											arrayIntrinsic_arg_197 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0.P_zArrayA
											_ = arrayIntrinsic_arg_197
											__t225 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
												return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
											}(func() GRec_Main_4067345895 {
												originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0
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
												clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0.P_a.IntVal)
												clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
													arr_val_arrayMap24 := arrayIntrinsic_arg_192
													_ = arr_val_arrayMap24
													arr_go_arrayMap24 := gopurs_runtime.ArrayValues(arr_val_arrayMap24)
													_ = arr_go_arrayMap24
													res_go_arrayMap24 := make([]string, len(arr_go_arrayMap24))
													for i_arrayMap24, v_arrayMap24 := range arr_go_arrayMap24 {
														res_go_arrayMap24[i_arrayMap24] = Data_Show_ShowIntImpl(v_arrayMap24.IntVal)
													}
													return res_go_arrayMap24
												}()))
												clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
													arr_val_arrayMap24 := arrayIntrinsic_arg_195
													_ = arr_val_arrayMap24
													arrayIntrinsic_callback_196 := arrayIntrinsic_arg_194
													arr_go_arrayMap24 := arr_val_arrayMap24
													_ = arr_go_arrayMap24
													res_go_arrayMap24 := make([]gopurs_runtime.Value, len(arr_go_arrayMap24))
													for i_arrayMap24, v_arrayMap24 := range arr_go_arrayMap24 {
														res_go_arrayMap24[i_arrayMap24] = gopurs_runtime.Apply(arrayIntrinsic_callback_196, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap24))})
													}
													return res_go_arrayMap24
												}()), Rebox_Main_138441832_749979413)
												clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
													arr_val_arrayMap24 := arrayIntrinsic_arg_197
													_ = arr_val_arrayMap24
													arr_go_arrayMap24 := arr_val_arrayMap24
													_ = arr_go_arrayMap24
													res_go_arrayMap24 := make([]string, len(arr_go_arrayMap24))
													for i_arrayMap24, v_arrayMap24 := range arr_go_arrayMap24 {
														res_go_arrayMap24[i_arrayMap24] = Data_Show_ShowIntImpl(v_arrayMap24.IntVal)
													}
													return res_go_arrayMap24
												}()))
												return clone
											}())}))}
											goto end_branch_225
										case 3190619783:
											arrayIntrinsic_arg_198 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_198
											arrayIntrinsic_arg_199 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0.P_nested.P_fa
											_ = arrayIntrinsic_arg_199
											__local_var_13_200 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
											arrayIntrinsic_arg_201 := gopurs_runtime.Func(func(m_14 gopurs_runtime.Value) gopurs_runtime.Value {
												return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_14.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_13_200, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_14.UnsafePtr).V1)}))}
											})
											_ = arrayIntrinsic_arg_201
											arrayIntrinsic_arg_202 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0.P_nested.P_recursiveA
											_ = arrayIntrinsic_arg_202
											arrayIntrinsic_arg_203 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_203
											arrayIntrinsic_arg_204 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0.P_nested.P_zArrayA
											_ = arrayIntrinsic_arg_204
											__t225 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
												clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0
												clone.P_nested = func() GRec_Main_2333658174 {
													clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0.P_nested
													clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0.P_nested.P_a.IntVal))
													clone.P_fa = gopurs_runtime.StringArray(func() []string {
														arr_val_arrayMap25 := arrayIntrinsic_arg_199
														_ = arr_val_arrayMap25
														arr_go_arrayMap25 := gopurs_runtime.ArrayValues(arr_val_arrayMap25)
														_ = arr_go_arrayMap25
														res_go_arrayMap25 := make([]string, len(arr_go_arrayMap25))
														for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25 {
															res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25.IntVal)
														}
														return res_go_arrayMap25
													}())
													clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
														arr_val_arrayMap25 := arrayIntrinsic_arg_202
														_ = arr_val_arrayMap25
														arrayIntrinsic_callback_203 := arrayIntrinsic_arg_201
														arr_go_arrayMap25 := arr_val_arrayMap25
														_ = arr_go_arrayMap25
														res_go_arrayMap25 := make([]gopurs_runtime.Value, len(arr_go_arrayMap25))
														for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25 {
															res_go_arrayMap25[i_arrayMap25] = gopurs_runtime.Apply(arrayIntrinsic_callback_203, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap25))})
														}
														return res_go_arrayMap25
													}()), Rebox_Main_138441832_749979413)
													clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
														arr_val_arrayMap25 := arrayIntrinsic_arg_204
														_ = arr_val_arrayMap25
														arr_go_arrayMap25 := arr_val_arrayMap25
														_ = arr_go_arrayMap25
														res_go_arrayMap25 := make([]string, len(arr_go_arrayMap25))
														for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25 {
															res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25.IntVal)
														}
														return res_go_arrayMap25
													}()))
													return clone
												}()
												return clone
											}()}))}
											goto end_branch_225
										case 108241190:
											arrayIntrinsic_arg_205 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_205
											arrayIntrinsic_arg_206 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V3
											_ = arrayIntrinsic_arg_206
											arrayIntrinsic_arg_207 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_207
											arrayIntrinsic_arg_208 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V4
											_ = arrayIntrinsic_arg_208
											arrayIntrinsic_arg_209 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_209
											arrayIntrinsic_arg_210 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V6.P_fa
											_ = arrayIntrinsic_arg_210
											__local_var_13_211 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
											arrayIntrinsic_arg_212 := gopurs_runtime.Func(func(m_14 gopurs_runtime.Value) gopurs_runtime.Value {
												return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_14.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_13_211, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_14.UnsafePtr).V1)}))}
											})
											_ = arrayIntrinsic_arg_212
											arrayIntrinsic_arg_213 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V6.P_recursiveA
											_ = arrayIntrinsic_arg_213
											arrayIntrinsic_arg_214 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_214
											arrayIntrinsic_arg_215 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V6.P_zArrayA
											_ = arrayIntrinsic_arg_215
											arrayIntrinsic_arg_216 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_216
											arrayIntrinsic_arg_217 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V7.P_nested.P_fa
											_ = arrayIntrinsic_arg_217
											__local_var_13_218 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
											arrayIntrinsic_arg_219 := gopurs_runtime.Func(func(m_14 gopurs_runtime.Value) gopurs_runtime.Value {
												return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_14.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_13_218, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_14.UnsafePtr).V1)}))}
											})
											_ = arrayIntrinsic_arg_219
											arrayIntrinsic_arg_220 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V7.P_nested.P_recursiveA
											_ = arrayIntrinsic_arg_220
											arrayIntrinsic_arg_221 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_221
											arrayIntrinsic_arg_222 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V7.P_nested.P_zArrayA
											_ = arrayIntrinsic_arg_222
											__t225 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap23 := arrayIntrinsic_arg_206
												_ = arr_val_arrayMap23
												arr_go_arrayMap23 := arr_val_arrayMap23
												_ = arr_go_arrayMap23
												res_go_arrayMap23 := make([]string, len(arr_go_arrayMap23))
												for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
													res_go_arrayMap23[i_arrayMap23] = Data_Show_ShowIntImpl(v_arrayMap23.IntVal)
												}
												return res_go_arrayMap23
											}())), gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap23 := arrayIntrinsic_arg_208
												_ = arr_val_arrayMap23
												arr_go_arrayMap23 := gopurs_runtime.ArrayValues(arr_val_arrayMap23)
												_ = arr_go_arrayMap23
												res_go_arrayMap23 := make([]string, len(arr_go_arrayMap23))
												for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
													res_go_arrayMap23[i_arrayMap23] = Data_Show_ShowIntImpl(v_arrayMap23.IntVal)
												}
												return res_go_arrayMap23
											}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V5, func(record GRec_Main_4067345895) GRec_Main_2333658174 {
												return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, gopurs_runtime.Array(record.P_fa), record.P_ignore, record.P_recursiveA, record.P_zArrayA}
											}(func() GRec_Main_4067345895 {
												originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V6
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
												clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V6.P_a.IntVal)
												clone.P_fa = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
													arr_val_arrayMap24 := arrayIntrinsic_arg_210
													_ = arr_val_arrayMap24
													arr_go_arrayMap24 := gopurs_runtime.ArrayValues(arr_val_arrayMap24)
													_ = arr_go_arrayMap24
													res_go_arrayMap24 := make([]string, len(arr_go_arrayMap24))
													for i_arrayMap24, v_arrayMap24 := range arr_go_arrayMap24 {
														res_go_arrayMap24[i_arrayMap24] = Data_Show_ShowIntImpl(v_arrayMap24.IntVal)
													}
													return res_go_arrayMap24
												}()))
												clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
													arr_val_arrayMap24 := arrayIntrinsic_arg_213
													_ = arr_val_arrayMap24
													arrayIntrinsic_callback_214 := arrayIntrinsic_arg_212
													arr_go_arrayMap24 := arr_val_arrayMap24
													_ = arr_go_arrayMap24
													res_go_arrayMap24 := make([]gopurs_runtime.Value, len(arr_go_arrayMap24))
													for i_arrayMap24, v_arrayMap24 := range arr_go_arrayMap24 {
														res_go_arrayMap24[i_arrayMap24] = gopurs_runtime.Apply(arrayIntrinsic_callback_214, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap24))})
													}
													return res_go_arrayMap24
												}()), Rebox_Main_138441832_749979413)
												clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
													arr_val_arrayMap24 := arrayIntrinsic_arg_215
													_ = arr_val_arrayMap24
													arr_go_arrayMap24 := arr_val_arrayMap24
													_ = arr_go_arrayMap24
													res_go_arrayMap24 := make([]string, len(arr_go_arrayMap24))
													for i_arrayMap24, v_arrayMap24 := range arr_go_arrayMap24 {
														res_go_arrayMap24[i_arrayMap24] = Data_Show_ShowIntImpl(v_arrayMap24.IntVal)
													}
													return res_go_arrayMap24
												}()))
												return clone
											}()), func() GRec_Main_1615181700 {
												clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V7
												clone.P_nested = func() GRec_Main_2333658174 {
													clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V7.P_nested
													clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V7.P_nested.P_a.IntVal))
													clone.P_fa = gopurs_runtime.StringArray(func() []string {
														arr_val_arrayMap25 := arrayIntrinsic_arg_217
														_ = arr_val_arrayMap25
														arr_go_arrayMap25 := gopurs_runtime.ArrayValues(arr_val_arrayMap25)
														_ = arr_go_arrayMap25
														res_go_arrayMap25 := make([]string, len(arr_go_arrayMap25))
														for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25 {
															res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25.IntVal)
														}
														return res_go_arrayMap25
													}())
													clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
														arr_val_arrayMap25 := arrayIntrinsic_arg_220
														_ = arr_val_arrayMap25
														arrayIntrinsic_callback_221 := arrayIntrinsic_arg_219
														arr_go_arrayMap25 := arr_val_arrayMap25
														_ = arr_go_arrayMap25
														res_go_arrayMap25 := make([]gopurs_runtime.Value, len(arr_go_arrayMap25))
														for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25 {
															res_go_arrayMap25[i_arrayMap25] = gopurs_runtime.Apply(arrayIntrinsic_callback_221, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap25))})
														}
														return res_go_arrayMap25
													}()), Rebox_Main_138441832_749979413)
													clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
														arr_val_arrayMap25 := arrayIntrinsic_arg_222
														_ = arr_val_arrayMap25
														arr_go_arrayMap25 := arr_val_arrayMap25
														_ = arr_go_arrayMap25
														res_go_arrayMap25 := make([]string, len(arr_go_arrayMap25))
														for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25 {
															res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25.IntVal)
														}
														return res_go_arrayMap25
													}()))
													return clone
												}()
												return clone
											}()}))}
											goto end_branch_225
										case 2066233029:
											arrayIntrinsic_arg_223 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
											_ = arrayIntrinsic_arg_223
											arrayIntrinsic_arg_224 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_186.UnsafePtr).V0
											_ = arrayIntrinsic_arg_224
											__t225 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
												arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
													arr_val_arrayMap23 := arrayIntrinsic_arg_224
													_ = arr_val_arrayMap23
													arrayIntrinsic_callback_225 := arrayIntrinsic_arg_223
													arr_go_arrayMap23 := arr_val_arrayMap23
													_ = arr_go_arrayMap23
													res_go_arrayMap23 := make([]gopurs_runtime.Value, len(arr_go_arrayMap23))
													for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
														res_go_arrayMap23[i_arrayMap23] = gopurs_runtime.Apply(arrayIntrinsic_callback_225, func() gopurs_runtime.Value {
															arr := v_arrayMap23
															boxed := make([]gopurs_runtime.Value, len(arr))
															for i, v := range arr {
																boxed[i] = gopurs_runtime.Array(v)
															}
															return gopurs_runtime.Array(boxed)
														}())
													}
													return res_go_arrayMap23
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
											goto end_branch_225
										}
									}
									{
										__t225 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
									}
								end_branch_225:
									return gopurs_runtime.Apply(Call_Data_Function_apply__2989519030(gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M6", 8)), (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __t225, Get_Main_m6R()).IntVal) != (0)), gopurs_runtime.Value{})
								})
								__local_var_12_226 := __local_var_11_184
								return gopurs_runtime.Apply(__local_var_12_226, gopurs_runtime.Value{})
							}
							__local_var_10_227 := __local_var_9_141
							return __local_var_10_227(gopurs_runtime.Value{})
						}
						__local_var_8_228 := __local_var_7_98
						return __local_var_8_228(gopurs_runtime.Value{})
					}
					__local_var_6_229 := __local_var_5_87
					return __local_var_6_229(gopurs_runtime.Value{})
				}
				__local_var_4_230 := __local_var_3_44
				return __local_var_4_230(gopurs_runtime.Value{})
			})
			__local_var_2_231 := __local_var_1_41
			return __local_var_2_231
		}()
	})
	return cache_Main_maTests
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

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = func() gopurs_runtime.Value {
			__local_var_0_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_1_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			_ = __local_var_1_3
			__local_var_1_2 := Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
				orig := struct {
					P_eq gopurs_runtime.Value
				}{gopurs_runtime.Func2(func(x_2 gopurs_runtime.Value, y_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_2.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_3.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_3, "eq"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_2.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_3.UnsafePtr).V1).IntVal) != (0)))
				})}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_eq)
			}())
			__local_var_2_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_3_5 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_4_6 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_0_0 := func(ra_5 gopurs_runtime.Value, rb_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_5, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_6, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_4_6, "eq"), gopurs_runtime.RecordGet(ra_5, "arrayIgnore"), gopurs_runtime.RecordGet(rb_6, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_5, "eq"), gopurs_runtime.RecordGet(ra_5, "fIgnore"), gopurs_runtime.RecordGet(rb_6, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_4, "eq"), gopurs_runtime.RecordGet(ra_5, "fa"), gopurs_runtime.RecordGet(rb_6, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_5, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_6, "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_2, "eq"), gopurs_runtime.RecordGet(ra_5, "recursiveA"), gopurs_runtime.RecordGet(rb_6, "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_0_1, "eq"), gopurs_runtime.RecordGet(ra_5, "zArrayA"), gopurs_runtime.RecordGet(rb_6, "zArrayA")).IntVal) != (0))))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_0_0(gopurs_runtime.RecordGet(ra_1, "nested"), gopurs_runtime.RecordGet(rb_2, "nested"))
			})))))
		}()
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

func Call_Main_M0__4162883579(__eta_norm_1_0 int64, __eta_norm_0_1 []int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(__eta_norm_1_0), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(__eta_norm_0_1))}))}
}

func Call_Main_M0__203000413(__eta_norm_1_0 string, __eta_norm_0_1 []string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(__eta_norm_1_0), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(__eta_norm_0_1))}))}
}

func Call_Main_M1__1238571811(__eta_norm_0_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_0_0}))}
}

func Call_Main_M1__371339077(__eta_norm_0_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_0_0}))}
}

func Call_Main_M2__3242620837(__eta_norm_0_0 []int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.IntArray(__eta_norm_0_0)}))}
}

func Call_Main_M2__1636493957(__eta_norm_0_0 []string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(__eta_norm_0_0)}))}
}

func Call_Main_M3__2113221660(__eta_norm_0_unused_0 GRec_Main_2937441285) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2937441285) GRec_Main_2333658174 {
		return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
	}(UnboxRec_Main_2937441285(Get_Main_recordValueL()))}))}
}

func Call_Main_M3__2602611844(__eta_norm_0_unused_0 GRec_Main_2033327781) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2033327781) GRec_Main_2333658174 {
		return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
	}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}))}
}

func Call_Main_M4__2041322595(__eta_norm_0_0 GRec_Main_88827231) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_88827231) GRec_Main_1615181700 {
		return GRec_Main_1615181700{func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(record.P_nested)}
	}(__eta_norm_0_0)}))}
}

func Call_Main_M4__3446444069(__eta_norm_0_0 GRec_Main_2919827839) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2919827839) GRec_Main_1615181700 {
		return GRec_Main_1615181700{func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(record.P_nested)}
	}(__eta_norm_0_0)}))}
}

func Call_Main_M5__2842544566(__eta_norm_7_0 int64, __eta_norm_6_1 string, __eta_norm_5_2 []int64, __eta_norm_4_3 []string, __eta_norm_3_4 []string, __eta_norm_2_5 []int64, __eta_norm_1_unused_6 GRec_Main_2033327781, __eta_norm_0_7 GRec_Main_2919827839) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_7_0, gopurs_runtime.Str(__eta_norm_6_1), __eta_norm_5_2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(__eta_norm_4_3)), gopurs_runtime.StringArray(__eta_norm_3_4), gopurs_runtime.IntArray(__eta_norm_2_5), func(record GRec_Main_2033327781) GRec_Main_2333658174 {
		return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
	}(UnboxRec_Main_2033327781(Get_Main_recordValueR())), func(record GRec_Main_2919827839) GRec_Main_1615181700 {
		return GRec_Main_1615181700{func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(record.P_nested)}
	}(__eta_norm_0_7)}))}
}

func Call_Main_M5__2942877928(__eta_norm_7_0 int64, __eta_norm_6_1 int64, __eta_norm_5_2 []int64, __eta_norm_4_3 []int64, __eta_norm_3_4 []int64, __eta_norm_2_5 []int64, __eta_norm_1_unused_6 GRec_Main_2937441285, __eta_norm_0_7 GRec_Main_88827231) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_7_0, gopurs_runtime.Int(__eta_norm_6_1), __eta_norm_5_2, gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(__eta_norm_4_3)), gopurs_runtime.IntArray(__eta_norm_3_4), gopurs_runtime.IntArray(__eta_norm_2_5), func(record GRec_Main_2937441285) GRec_Main_2333658174 {
		return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
	}(UnboxRec_Main_2937441285(Get_Main_recordValueL())), func(record GRec_Main_88827231) GRec_Main_1615181700 {
		return GRec_Main_1615181700{func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(record.P_nested)}
	}(__eta_norm_0_7)}))}
}

func Call_Main_M6__1664895013(__eta_norm_0_0 [][][]int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
		arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
			arr := __eta_norm_0_0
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
}

func Call_Main_M6__2005871109(__eta_norm_0_0 [][][]string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
		arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
			arr := __eta_norm_0_0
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
}

func Call_Main_Fun3__1624463358(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return __eta_norm_0_0
}

func Call_Main_Fun2__2445298257(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return __eta_norm_0_0
}

func Call_Main_Fun1__2419099218(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return __eta_norm_0_0
}

func Call_Main_functorFun3(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFunctor_0, "map"), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_4_1 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
			arrayIntrinsic_arg_2 := func(m_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_4_1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V1)}))}
			}
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "recursiveA")
			_ = arrayIntrinsic_arg_3
			arrayIntrinsic_arg_4 := f_1
			_ = arrayIntrinsic_arg_4
			arrayIntrinsic_arg_5 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "zArrayA")
			_ = arrayIntrinsic_arg_5
			return gopurs_runtime.RecordUpdate1(v1_3, "nested", gopurs_runtime.RecordSetDict(gopurs_runtime.RecordGet(v1_3, "nested"), []string{"a", "fa", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Apply(f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "a")), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "fa")), gopurs_runtime.BoxReboxedStructPtrSlice(gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap10 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap10
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap10 := gopurs_runtime.ArrayValues(arr_val_arrayMap10)
				_ = arr_go_arrayMap10
				res_go_arrayMap10 := make([]gopurs_runtime.Value, len(arr_go_arrayMap10))
				for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
					res_go_arrayMap10[i_arrayMap10] = arrayIntrinsic_callback_4(v_arrayMap10)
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
			arrayIntrinsic_arg_7 := func(m_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_4_6, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V1)}))}
			}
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
						clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, v1_3.P_nested.P_fa)
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(func() []gopurs_runtime.Value {
							arr_val_arrayMap10 := arrayIntrinsic_arg_8
							_ = arr_val_arrayMap10
							arrayIntrinsic_callback_9 := arrayIntrinsic_arg_7
							arr_go_arrayMap10 := arr_val_arrayMap10
							_ = arr_go_arrayMap10
							res_go_arrayMap10 := make([]gopurs_runtime.Value, len(arr_go_arrayMap10))
							for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
								res_go_arrayMap10[i_arrayMap10] = arrayIntrinsic_callback_9(gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_749979413_138441832(v_arrayMap10))})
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
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2333658174(orig.P_nested))
			}()
		}))))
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
				__local_var_3_2 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
				arrayIntrinsic_arg_3 := gopurs_runtime.Func(func(m_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_3_2, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V1)}))}
				})
				_ = arrayIntrinsic_arg_3
				arrayIntrinsic_arg_4 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_4
				arrayIntrinsic_arg_5 := f_1
				_ = arrayIntrinsic_arg_5
				arrayIntrinsic_arg_6 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_6
				return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_2333658174 {
					clone := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0
					clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_a)
					clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_fa)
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
			case 3190619783:
				__local_var_3_7 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
				arrayIntrinsic_arg_8 := gopurs_runtime.Func(func(m_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_3_7, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V1)}))}
				})
				_ = arrayIntrinsic_arg_8
				arrayIntrinsic_arg_9 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_9
				arrayIntrinsic_arg_10 := f_1
				_ = arrayIntrinsic_arg_10
				arrayIntrinsic_arg_11 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_11
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_a)
						clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_fa)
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
			case 108241190:
				arrayIntrinsic_arg_12 := f_1
				_ = arrayIntrinsic_arg_12
				arrayIntrinsic_arg_13 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V3
				_ = arrayIntrinsic_arg_13
				__local_var_3_14 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
				arrayIntrinsic_arg_15 := gopurs_runtime.Func(func(m_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_3_14, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V1)}))}
				})
				_ = arrayIntrinsic_arg_15
				arrayIntrinsic_arg_16 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_16
				arrayIntrinsic_arg_17 := f_1
				_ = arrayIntrinsic_arg_17
				arrayIntrinsic_arg_18 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_18
				__local_var_3_19 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
				arrayIntrinsic_arg_20 := gopurs_runtime.Func(func(m_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_3_19, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V1)}))}
				})
				_ = arrayIntrinsic_arg_20
				arrayIntrinsic_arg_21 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := f_1
				_ = arrayIntrinsic_arg_22
				arrayIntrinsic_arg_23 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_23
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V2, func() []gopurs_runtime.Value {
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
				}(), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V5, func() GRec_Main_2333658174 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6
					clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_a)
					clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_fa)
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
						clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_fa)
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
			case 2066233029:
				arrayIntrinsic_arg_24 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1))
				_ = arrayIntrinsic_arg_24
				arrayIntrinsic_arg_25 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0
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

func Call_Main_eqM(dictEq1_0 gopurs_runtime.Value, dictEq_1 gopurs_runtime.Value) gopurs_runtime.Value {
	var eqArray3_2_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(dictEq_1)))
	_ = eqArray3_2_0
	eqArray4_3_1 := Call_Data_Eq_eqArray(dictEq_1)
	_ = eqArray4_3_1
	var eqArray5_4_2 *Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]] = Rebox_Main_3790796878_1871481144(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(x_4 gopurs_runtime.Value, y_5 gopurs_runtime.Value) gopurs_runtime.Value {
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

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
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

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("nested")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("eq")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA")
