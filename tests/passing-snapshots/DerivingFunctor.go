package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1511128110 = struct {
	P_a           gopurs_runtime.Value
	P_arrayIgnore []int64
	P_empty       struct{}
	P_fIgnore     gopurs_runtime.Value
	P_fa          gopurs_runtime.Value
	P_ignore      int64
	P_recursiveA  gopurs_runtime.Value
	P_zArrayA     gopurs_runtime.Value
}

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

type GRec_Main_3981523281 = struct {
	P_a           string
	P_arrayIgnore []int64
	P_empty       struct{}
	P_fIgnore     gopurs_runtime.Value
	P_fa          gopurs_runtime.Value
	P_ignore      int64
	P_recursiveA  gopurs_runtime.Value
	P_zArrayA     gopurs_runtime.Value
}

type GRec_Main_88827231 = struct {
	P_nested GRec_Main_2937441285
}

var cache_Main_go__map gopurs_runtime.Value
var once_Main_go__map sync.Once

func Get_Main_go__map() gopurs_runtime.Value {
	once_Main_go__map.Do(func() {
		cache_Main_go__map = gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0
	})
	return cache_Main_go__map
}

func Get_Main_map1() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

func Get_Main_map2() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

func Get_Main_map3() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

var cache_Main_map4 gopurs_runtime.Value
var once_Main_map4 sync.Once

func Get_Main_map4() gopurs_runtime.Value {
	once_Main_map4.Do(func() {
		cache_Main_map4 = gopurs_runtime.RecordGet(Get_Data_Tuple_functorTuple(), "map")
	})
	return cache_Main_map4
}

func Get_Main_map5() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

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

func Get_Main_map8() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

func Get_Main_map9() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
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

var cache_Main_map12 gopurs_runtime.Value
var once_Main_map12 sync.Once

func Get_Main_map12() gopurs_runtime.Value {
	once_Main_map12.Do(func() {
		cache_Main_map12 = gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0
	})
	return cache_Main_map12
}

func Get_Main_show() gopurs_runtime.Value {
	return Get_Data_Show_showIntImpl()
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqStringImpl()
}

func Get_Main_map13() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

func Get_Main_map14() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

var cache_Main_map15 gopurs_runtime.Value
var once_Main_map15 sync.Once

func Get_Main_map15() gopurs_runtime.Value {
	once_Main_map15.Do(func() {
		cache_Main_map15 = gopurs_runtime.RecordGet(Get_Data_Tuple_functorTuple(), "map")
	})
	return cache_Main_map15
}

func Get_Main_map16() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

func Get_Main_map17() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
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

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_map18() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

func Get_Main_map19() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_conj() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolConj()
}

func Get_Main_eq1() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

var cache_Main_eq2 gopurs_runtime.Value
var once_Main_eq2 sync.Once

func Get_Main_eq2() gopurs_runtime.Value {
	once_Main_eq2.Do(func() {
		cache_Main_eq2 = gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
	})
	return cache_Main_eq2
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

//go:noinline
func Get_Main_map20() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(f_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_map20(func(boxedFn gopurs_runtime.Value) func(int64) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) string {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).StrVal()
			}
		}(f_0_box))
	})
}

var cache_Main_f3Test gopurs_runtime.Value
var once_Main_f3Test sync.Once

func Get_Main_f3Test() gopurs_runtime.Value {
	once_Main_f3Test.Do(func() {
		cache_Main_f3Test = func() gopurs_runtime.Value {
			map23_0_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
			map24_1_1 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
			map25_2_2 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(m_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply(map24_1_1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1)}))}
			}))
			arrayIntrinsic_arg_3 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.RecordUpdate1(v1_3, "nested", gopurs_runtime.RecordSetDict(gopurs_runtime.RecordGet(v1_3, "nested"), []string{"a", "fa", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "a").IntVal)), gopurs_runtime.Apply(map23_0_0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "fa")), gopurs_runtime.Apply(map25_2_2, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "recursiveA")), gopurs_runtime.Apply(map24_1_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "zArrayA"))}))
			}), func(v1_3 GRec_Main_1615181700) gopurs_runtime.Value {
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
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl(v1_3.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_0_0, v1_3.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map25_2_2, gopurs_runtime.BoxReboxedStructPtrSlice(v1_3.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map24_1_1, gopurs_runtime.Array(v1_3.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2333658174(orig.P_nested))
				}()
			})))
			_ = arrayIntrinsic_arg_3
			arrayIntrinsic_arg_4 := [][][]struct {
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
			_ = arrayIntrinsic_arg_4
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
						arr_val_arrayMap5 := arrayIntrinsic_arg_4
						_ = arr_val_arrayMap5
						arrayIntrinsic_callback_5 := arrayIntrinsic_arg_3
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_5, func() gopurs_runtime.Value {
								arr := v_arrayMap5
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
						return res_go_arrayMap5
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
			return gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - Fun2", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()).V0, gopurs_runtime.Apply2(gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorFun2()).V0, Get_Data_Show_showIntImpl(), gopurs_runtime.Func2(func(a_0 gopurs_runtime.Value, b_1 gopurs_runtime.Value) gopurs_runtime.Value {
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
	return gopurs_runtime.Func(Call_Main_eqM)
}

var cache_Main_eq3 gopurs_runtime.Value
var once_Main_eq3 sync.Once

func Get_Main_eq3() gopurs_runtime.Value {
	once_Main_eq3.Do(func() {
		cache_Main_eq3 = func() gopurs_runtime.Value {
			eq12_0_0 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
			_ = eq12_0_0
			var __local_var_1_1 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
			_ = __local_var_1_1
			eq13_2_2 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
			_ = eq13_2_2
			var eqArray2_3_3 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
			_ = eqArray2_3_3
			var __local_var_4_4 *Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]] = Rebox_Main_3790796878_1871481144(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(x_4 gopurs_runtime.Value, y_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_4.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_5.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(eqArray2_3_3.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_4.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_5.UnsafePtr).V1).IntVal) != (0)))
			})))))
			_ = __local_var_4_4
			return gopurs_runtime.Func2(func(x_5 gopurs_runtime.Value, y_6 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t25 gopurs_runtime.Value
				if x_5.Type == 9 {
					switch x_5.IntVal {
					case 3852365315:
						__t25 = gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 3852365315) && ((((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(__local_var_1_1.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V1)).IntVal) != (0))))
						goto end_branch_25
					case 769986722:
						__t25 = gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0)))
						goto end_branch_25
					case 2727978561:
						__t25 = gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 2727978561) && ((gopurs_runtime.Apply2(eq13_2_2, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0).IntVal) != (0)))
						goto end_branch_25
					case 1830062304:
						var __t_and_8 bool = false
						if y_6.Type == 9 && y_6.IntVal == 1830062304 {
							var __t_and_7 bool = false
							if ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_a.StrVal()) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_a.StrVal()) {
								arrayEq_arg_5 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_arrayIgnore
								_ = arrayEq_arg_5
								arrayEq_arg_6 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_arrayIgnore
								_ = arrayEq_arg_6
								__t_and_7 = func() bool {
									arrayEq_leftValue := arrayEq_arg_5
									arrayEq_rightValue := arrayEq_arg_6
									arrayEq_left_7 := arrayEq_leftValue
									_ = arrayEq_left_7
									arrayEq_right_7 := arrayEq_rightValue
									_ = arrayEq_right_7
									return gopurs_runtime.EqualIntArray(arrayEq_left_7, arrayEq_right_7)
									return true
								}()
							}
							__t_and_8 = (((((__t_and_7) && ((gopurs_runtime.Apply2(eq12_0_0, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_fIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_2_2, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_fa, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_fa).IntVal) != (0))) && (((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_ignore) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_4_4.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_1_1.V0, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_zArrayA)).IntVal) != (0))
						}
						__t25 = gopurs_runtime.Bool(__t_and_8)
						goto end_branch_25
					case 3190619783:
						var __t_and_12 bool = false
						if y_6.Type == 9 && y_6.IntVal == 3190619783 {
							var __t_and_11 bool = false
							if ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_a.StrVal()) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_a.StrVal()) {
								arrayEq_arg_9 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_arrayIgnore
								_ = arrayEq_arg_9
								arrayEq_arg_10 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_arrayIgnore
								_ = arrayEq_arg_10
								__t_and_11 = func() bool {
									arrayEq_leftValue := arrayEq_arg_9
									arrayEq_rightValue := arrayEq_arg_10
									arrayEq_left_11 := arrayEq_leftValue
									_ = arrayEq_left_11
									arrayEq_right_11 := arrayEq_rightValue
									_ = arrayEq_right_11
									return gopurs_runtime.EqualIntArray(arrayEq_left_11, arrayEq_right_11)
									return true
								}()
							}
							__t_and_12 = (((((__t_and_11) && ((gopurs_runtime.Apply2(eq12_0_0, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_fIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_2_2, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_fa, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_ignore) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_4_4.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_1_1.V0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_zArrayA)).IntVal) != (0))
						}
						__t25 = gopurs_runtime.Bool(__t_and_12)
						goto end_branch_25
					case 108241190:
						var __t_and_24 bool = false
						if y_6.Type == 9 && y_6.IntVal == 108241190 {
							var __t_and_15 bool = false
							if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0)) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V1.StrVal())) {
								arrayEq_arg_13 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V2
								_ = arrayEq_arg_13
								arrayEq_arg_14 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V2
								_ = arrayEq_arg_14
								__t_and_15 = func() bool {
									arrayEq_leftValue := arrayEq_arg_13
									arrayEq_rightValue := arrayEq_arg_14
									arrayEq_left_15 := arrayEq_leftValue
									_ = arrayEq_left_15
									arrayEq_right_15 := arrayEq_rightValue
									_ = arrayEq_right_15
									return gopurs_runtime.EqualIntArray(arrayEq_left_15, arrayEq_right_15)
									return true
								}()
							}
							var __t_and_19 bool = false
							if (((__t_and_15) && ((gopurs_runtime.Apply2(__local_var_1_1.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_2_2, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq12_0_0, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V5).IntVal) != (0)) {
								var __t_and_18 bool = false
								if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_a.StrVal()) {
									arrayEq_arg_16 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_arrayIgnore
									_ = arrayEq_arg_16
									arrayEq_arg_17 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_arrayIgnore
									_ = arrayEq_arg_17
									__t_and_18 = func() bool {
										arrayEq_leftValue := arrayEq_arg_16
										arrayEq_rightValue := arrayEq_arg_17
										arrayEq_left_18 := arrayEq_leftValue
										_ = arrayEq_left_18
										arrayEq_right_18 := arrayEq_rightValue
										_ = arrayEq_right_18
										return gopurs_runtime.EqualIntArray(arrayEq_left_18, arrayEq_right_18)
										return true
									}()
								}
								__t_and_19 = (((((__t_and_18) && ((gopurs_runtime.Apply2(eq12_0_0, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_2_2, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_4_4.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_1_1.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_zArrayA)).IntVal) != (0))
							}
							var __t_and_23 bool = false
							if __t_and_19 {
								var __t_and_22 bool = false
								if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_a.StrVal()) {
									arrayEq_arg_20 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_arrayIgnore
									_ = arrayEq_arg_20
									arrayEq_arg_21 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_arrayIgnore
									_ = arrayEq_arg_21
									__t_and_22 = func() bool {
										arrayEq_leftValue := arrayEq_arg_20
										arrayEq_rightValue := arrayEq_arg_21
										arrayEq_left_22 := arrayEq_leftValue
										_ = arrayEq_left_22
										arrayEq_right_22 := arrayEq_rightValue
										_ = arrayEq_right_22
										return gopurs_runtime.EqualIntArray(arrayEq_left_22, arrayEq_right_22)
										return true
									}()
								}
								__t_and_23 = (((((__t_and_22) && ((gopurs_runtime.Apply2(eq12_0_0, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_2_2, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_4_4.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_1_1.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_zArrayA)).IntVal) != (0))
							}
							__t_and_24 = __t_and_23
						}
						__t25 = gopurs_runtime.Bool(__t_and_24)
						goto end_branch_25
					}
				}
				{
					__t25 = gopurs_runtime.Bool((x_5.Type == 9 && x_5.IntVal == 2066233029) && ((y_6.Type == 9 && y_6.IntVal == 2066233029) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_131790935_3790796878(eqArray2_3_3))})), "eq"), func() gopurs_runtime.Value {
						arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0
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
						arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0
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
			end_branch_25:
				return __t25
			})
		}()
	})
	return cache_Main_eq3
}

//go:noinline
func Get_Main_maTests() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		eq12_0_1 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = eq12_0_1
		var __local_var_1_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = __local_var_1_2
		eq13_2_3 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = eq13_2_3
		var eqArray2_3_4 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = eqArray2_3_4
		var __local_var_4_7 *Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]] = Rebox_Main_3790796878_1871481144(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(x_4 gopurs_runtime.Value, y_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_4.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_5.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(eqArray2_3_4.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_4.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_5.UnsafePtr).V1).IntVal) != (0)))
		})))))
		_ = __local_var_4_7
		__local_var_4_6 := gopurs_runtime.Func2(func(x_5 gopurs_runtime.Value, y_6 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t28 gopurs_runtime.Value
			if x_5.Type == 9 {
				switch x_5.IntVal {
				case 3852365315:
					__t28 = gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 3852365315) && ((((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(__local_var_1_2.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_28
				case 769986722:
					__t28 = gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0)))
					goto end_branch_28
				case 2727978561:
					__t28 = gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 2727978561) && ((gopurs_runtime.Apply2(eq13_2_3, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0).IntVal) != (0)))
					goto end_branch_28
				case 1830062304:
					var __t_and_11 bool = false
					if y_6.Type == 9 && y_6.IntVal == 1830062304 {
						var __t_and_10 bool = false
						if ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_a.StrVal()) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_a.StrVal()) {
							arrayEq_arg_8 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_8
							arrayEq_arg_9 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_arrayIgnore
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
						__t_and_11 = (((((__t_and_10) && ((gopurs_runtime.Apply2(eq12_0_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_fIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_2_3, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_fa, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_fa).IntVal) != (0))) && (((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_ignore) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_4_7.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_1_2.V0, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_zArrayA)).IntVal) != (0))
					}
					__t28 = gopurs_runtime.Bool(__t_and_11)
					goto end_branch_28
				case 3190619783:
					var __t_and_15 bool = false
					if y_6.Type == 9 && y_6.IntVal == 3190619783 {
						var __t_and_14 bool = false
						if ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_a.StrVal()) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_a.StrVal()) {
							arrayEq_arg_12 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_12
							arrayEq_arg_13 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_arrayIgnore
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
						__t_and_15 = (((((__t_and_14) && ((gopurs_runtime.Apply2(eq12_0_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_fIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_2_3, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_fa, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_ignore) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_4_7.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_1_2.V0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_zArrayA)).IntVal) != (0))
					}
					__t28 = gopurs_runtime.Bool(__t_and_15)
					goto end_branch_28
				case 108241190:
					var __t_and_27 bool = false
					if y_6.Type == 9 && y_6.IntVal == 108241190 {
						var __t_and_18 bool = false
						if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0)) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_16 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V2
							_ = arrayEq_arg_16
							arrayEq_arg_17 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V2
							_ = arrayEq_arg_17
							__t_and_18 = func() bool {
								arrayEq_leftValue := arrayEq_arg_16
								arrayEq_rightValue := arrayEq_arg_17
								arrayEq_left_18 := arrayEq_leftValue
								_ = arrayEq_left_18
								arrayEq_right_18 := arrayEq_rightValue
								_ = arrayEq_right_18
								return gopurs_runtime.EqualIntArray(arrayEq_left_18, arrayEq_right_18)
								return true
							}()
						}
						var __t_and_22 bool = false
						if (((__t_and_18) && ((gopurs_runtime.Apply2(__local_var_1_2.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_2_3, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq12_0_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V5).IntVal) != (0)) {
							var __t_and_21 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_a.StrVal()) {
								arrayEq_arg_19 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_19
								arrayEq_arg_20 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_arrayIgnore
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
							__t_and_22 = (((((__t_and_21) && ((gopurs_runtime.Apply2(eq12_0_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_2_3, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_4_7.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_1_2.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_zArrayA)).IntVal) != (0))
						}
						var __t_and_26 bool = false
						if __t_and_22 {
							var __t_and_25 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_a.StrVal()) {
								arrayEq_arg_23 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_23
								arrayEq_arg_24 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_24
								__t_and_25 = func() bool {
									arrayEq_leftValue := arrayEq_arg_23
									arrayEq_rightValue := arrayEq_arg_24
									arrayEq_left_25 := arrayEq_leftValue
									_ = arrayEq_left_25
									arrayEq_right_25 := arrayEq_rightValue
									_ = arrayEq_right_25
									return gopurs_runtime.EqualIntArray(arrayEq_left_25, arrayEq_right_25)
									return true
								}()
							}
							__t_and_26 = (((((__t_and_25) && ((gopurs_runtime.Apply2(eq12_0_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_2_3, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_4_7.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_1_2.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_zArrayA)).IntVal) != (0))
						}
						__t_and_27 = __t_and_26
					}
					__t28 = gopurs_runtime.Bool(__t_and_27)
					goto end_branch_28
				}
			}
			{
				__t28 = gopurs_runtime.Bool((x_5.Type == 9 && x_5.IntVal == 2066233029) && ((y_6.Type == 9 && y_6.IntVal == 2066233029) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_131790935_3790796878(eqArray2_3_4))})), "eq"), func() gopurs_runtime.Value {
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0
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
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0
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
		end_branch_28:
			return __t28
		})
		map22_5_29 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		map23_6_30 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		_ = map23_6_30
		map24_7_31 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(m_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, gopurs_runtime.Apply(map22_5_29, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V1)}))}
		}))
		_ = map24_7_31
		map25_8_33 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), map22_5_29))
		_ = map25_8_33
		__local_var_8_32 := func(m_9 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t34 gopurs_runtime.Value
			if m_9.Type == 9 {
				switch m_9.IntVal {
				case 3852365315:
					__t34 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_5_29, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V1)))}))}
					goto end_branch_34
				case 769986722:
					__t34 = m_9
					goto end_branch_34
				case 2727978561:
					__t34 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(map23_6_30, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0)}))}
					goto end_branch_34
				case 1830062304:
					__t34 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_6_30, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_7_31, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_5_29, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0.P_zArrayA))
						return clone
					}())}))}
					goto end_branch_34
				case 3190619783:
					__t34 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_6_30, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_7_31, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_5_29, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_34
				case 108241190:
					__t34 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_5_29, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V3))), gopurs_runtime.Apply(map23_6_30, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V5, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V6
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V6.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_6_30, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V6.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_7_31, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_5_29, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V6.P_zArrayA))
						return clone
					}()), func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V7.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V7.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_6_30, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V7.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_7_31, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_5_29, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V7.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_34
				case 2066233029:
					__t34 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
						arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map25_8_33, func() gopurs_runtime.Value {
							arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0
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
					goto end_branch_34
				}
			}
			{
				__t34 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_34:
			return __t34
		}
		__local_var_4_5 := gopurs_runtime.Apply(__local_var_4_6, __local_var_8_32(Get_Main_m0L()))
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M0", 8), gopurs_runtime.Bool((gopurs_runtime.Apply(__local_var_4_5, Get_Main_m0R()).IntVal) != (0)))
		_dollar___unused_1_35 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_35
		eq12_2_37 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = eq12_2_37
		var __local_var_3_38 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = __local_var_3_38
		eq13_4_39 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = eq13_4_39
		var eqArray2_5_40 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = eqArray2_5_40
		var __local_var_6_43 *Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]] = Rebox_Main_3790796878_1871481144(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(x_6 gopurs_runtime.Value, y_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(eqArray2_5_40.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V1).IntVal) != (0)))
		})))))
		_ = __local_var_6_43
		__local_var_6_42 := gopurs_runtime.Func2(func(x_7 gopurs_runtime.Value, y_8 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t64 gopurs_runtime.Value
			if x_7.Type == 9 {
				switch x_7.IntVal {
				case 3852365315:
					__t64 = gopurs_runtime.Bool((y_8.Type == 9 && y_8.IntVal == 3852365315) && ((((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(__local_var_3_38.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_64
				case 769986722:
					__t64 = gopurs_runtime.Bool((y_8.Type == 9 && y_8.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0)))
					goto end_branch_64
				case 2727978561:
					__t64 = gopurs_runtime.Bool((y_8.Type == 9 && y_8.IntVal == 2727978561) && ((gopurs_runtime.Apply2(eq13_4_39, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0).IntVal) != (0)))
					goto end_branch_64
				case 1830062304:
					var __t_and_47 bool = false
					if y_8.Type == 9 && y_8.IntVal == 1830062304 {
						var __t_and_46 bool = false
						if ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_a.StrVal()) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_a.StrVal()) {
							arrayEq_arg_44 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_44
							arrayEq_arg_45 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_45
							__t_and_46 = func() bool {
								arrayEq_leftValue := arrayEq_arg_44
								arrayEq_rightValue := arrayEq_arg_45
								arrayEq_left_46 := arrayEq_leftValue
								_ = arrayEq_left_46
								arrayEq_right_46 := arrayEq_rightValue
								_ = arrayEq_right_46
								return gopurs_runtime.EqualIntArray(arrayEq_left_46, arrayEq_right_46)
								return true
							}()
						}
						__t_and_47 = (((((__t_and_46) && ((gopurs_runtime.Apply2(eq12_2_37, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_fIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_4_39, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_fa, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_fa).IntVal) != (0))) && (((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_ignore) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_6_43.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_3_38.V0, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_zArrayA)).IntVal) != (0))
					}
					__t64 = gopurs_runtime.Bool(__t_and_47)
					goto end_branch_64
				case 3190619783:
					var __t_and_51 bool = false
					if y_8.Type == 9 && y_8.IntVal == 3190619783 {
						var __t_and_50 bool = false
						if ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_a.StrVal()) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_a.StrVal()) {
							arrayEq_arg_48 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_48
							arrayEq_arg_49 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_49
							__t_and_50 = func() bool {
								arrayEq_leftValue := arrayEq_arg_48
								arrayEq_rightValue := arrayEq_arg_49
								arrayEq_left_50 := arrayEq_leftValue
								_ = arrayEq_left_50
								arrayEq_right_50 := arrayEq_rightValue
								_ = arrayEq_right_50
								return gopurs_runtime.EqualIntArray(arrayEq_left_50, arrayEq_right_50)
								return true
							}()
						}
						__t_and_51 = (((((__t_and_50) && ((gopurs_runtime.Apply2(eq12_2_37, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_fIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_4_39, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_fa, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_ignore) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_6_43.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_3_38.V0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_zArrayA)).IntVal) != (0))
					}
					__t64 = gopurs_runtime.Bool(__t_and_51)
					goto end_branch_64
				case 108241190:
					var __t_and_63 bool = false
					if y_8.Type == 9 && y_8.IntVal == 108241190 {
						var __t_and_54 bool = false
						if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0)) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_52 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V2
							_ = arrayEq_arg_52
							arrayEq_arg_53 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V2
							_ = arrayEq_arg_53
							__t_and_54 = func() bool {
								arrayEq_leftValue := arrayEq_arg_52
								arrayEq_rightValue := arrayEq_arg_53
								arrayEq_left_54 := arrayEq_leftValue
								_ = arrayEq_left_54
								arrayEq_right_54 := arrayEq_rightValue
								_ = arrayEq_right_54
								return gopurs_runtime.EqualIntArray(arrayEq_left_54, arrayEq_right_54)
								return true
							}()
						}
						var __t_and_58 bool = false
						if (((__t_and_54) && ((gopurs_runtime.Apply2(__local_var_3_38.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_4_39, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq12_2_37, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V5).IntVal) != (0)) {
							var __t_and_57 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_a.StrVal()) {
								arrayEq_arg_55 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_55
								arrayEq_arg_56 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_56
								__t_and_57 = func() bool {
									arrayEq_leftValue := arrayEq_arg_55
									arrayEq_rightValue := arrayEq_arg_56
									arrayEq_left_57 := arrayEq_leftValue
									_ = arrayEq_left_57
									arrayEq_right_57 := arrayEq_rightValue
									_ = arrayEq_right_57
									return gopurs_runtime.EqualIntArray(arrayEq_left_57, arrayEq_right_57)
									return true
								}()
							}
							__t_and_58 = (((((__t_and_57) && ((gopurs_runtime.Apply2(eq12_2_37, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_4_39, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_6_43.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_3_38.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_zArrayA)).IntVal) != (0))
						}
						var __t_and_62 bool = false
						if __t_and_58 {
							var __t_and_61 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_a.StrVal()) {
								arrayEq_arg_59 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_59
								arrayEq_arg_60 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_60
								__t_and_61 = func() bool {
									arrayEq_leftValue := arrayEq_arg_59
									arrayEq_rightValue := arrayEq_arg_60
									arrayEq_left_61 := arrayEq_leftValue
									_ = arrayEq_left_61
									arrayEq_right_61 := arrayEq_rightValue
									_ = arrayEq_right_61
									return gopurs_runtime.EqualIntArray(arrayEq_left_61, arrayEq_right_61)
									return true
								}()
							}
							__t_and_62 = (((((__t_and_61) && ((gopurs_runtime.Apply2(eq12_2_37, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_4_39, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_6_43.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_3_38.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_zArrayA)).IntVal) != (0))
						}
						__t_and_63 = __t_and_62
					}
					__t64 = gopurs_runtime.Bool(__t_and_63)
					goto end_branch_64
				}
			}
			{
				__t64 = gopurs_runtime.Bool((x_7.Type == 9 && x_7.IntVal == 2066233029) && ((y_8.Type == 9 && y_8.IntVal == 2066233029) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_131790935_3790796878(eqArray2_5_40))})), "eq"), func() gopurs_runtime.Value {
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0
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
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0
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
		end_branch_64:
			return __t64
		})
		map22_7_65 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		map23_8_66 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		_ = map23_8_66
		map24_9_67 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(m_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V0, gopurs_runtime.Apply(map22_7_65, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_9.UnsafePtr).V1)}))}
		}))
		_ = map24_9_67
		map25_10_69 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), map22_7_65))
		_ = map25_10_69
		__local_var_10_68 := func(m_11 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t70 gopurs_runtime.Value
			if m_11.Type == 9 {
				switch m_11.IntVal {
				case 3852365315:
					__t70 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_7_65, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V1)))}))}
					goto end_branch_70
				case 769986722:
					__t70 = m_11
					goto end_branch_70
				case 2727978561:
					__t70 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(map23_8_66, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0)}))}
					goto end_branch_70
				case 1830062304:
					__t70 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_8_66, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_9_67, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_7_65, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_zArrayA))
						return clone
					}())}))}
					goto end_branch_70
				case 3190619783:
					__t70 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_8_66, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_9_67, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_7_65, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_70
				case 108241190:
					__t70 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_7_65, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V3))), gopurs_runtime.Apply(map23_8_66, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V5, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V6
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V6.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_8_66, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V6.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_9_67, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_7_65, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V6.P_zArrayA))
						return clone
					}()), func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V7.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V7.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_8_66, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V7.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_9_67, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_7_65, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V7.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_70
				case 2066233029:
					__t70 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
						arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map25_10_69, func() gopurs_runtime.Value {
							arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0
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
					goto end_branch_70
				}
			}
			{
				__t70 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_70:
			return __t70
		}
		__local_var_6_41 := gopurs_runtime.Apply(__local_var_6_42, __local_var_10_68(gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}))
		__local_var_2_36 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M1", 8), gopurs_runtime.Bool((gopurs_runtime.Apply(__local_var_6_41, gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}).IntVal) != (0)))
		_dollar___unused_3_71 := gopurs_runtime.Apply(__local_var_2_36, gopurs_runtime.Value{})
		_ = _dollar___unused_3_71
		eq12_4_73 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = eq12_4_73
		var __local_var_5_74 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = __local_var_5_74
		eq13_6_75 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = eq13_6_75
		var eqArray2_7_76 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = eqArray2_7_76
		var __local_var_8_79 *Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]] = Rebox_Main_3790796878_1871481144(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(x_8 gopurs_runtime.Value, y_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(eqArray2_7_76.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V1).IntVal) != (0)))
		})))))
		_ = __local_var_8_79
		__local_var_8_78 := gopurs_runtime.Func2(func(x_9 gopurs_runtime.Value, y_10 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t100 gopurs_runtime.Value
			if x_9.Type == 9 {
				switch x_9.IntVal {
				case 3852365315:
					__t100 = gopurs_runtime.Bool((y_10.Type == 9 && y_10.IntVal == 3852365315) && ((((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(__local_var_5_74.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_100
				case 769986722:
					__t100 = gopurs_runtime.Bool((y_10.Type == 9 && y_10.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0)))
					goto end_branch_100
				case 2727978561:
					__t100 = gopurs_runtime.Bool((y_10.Type == 9 && y_10.IntVal == 2727978561) && ((gopurs_runtime.Apply2(eq13_6_75, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0).IntVal) != (0)))
					goto end_branch_100
				case 1830062304:
					var __t_and_83 bool = false
					if y_10.Type == 9 && y_10.IntVal == 1830062304 {
						var __t_and_82 bool = false
						if ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_a.StrVal()) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_a.StrVal()) {
							arrayEq_arg_80 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_80
							arrayEq_arg_81 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_81
							__t_and_82 = func() bool {
								arrayEq_leftValue := arrayEq_arg_80
								arrayEq_rightValue := arrayEq_arg_81
								arrayEq_left_82 := arrayEq_leftValue
								_ = arrayEq_left_82
								arrayEq_right_82 := arrayEq_rightValue
								_ = arrayEq_right_82
								return gopurs_runtime.EqualIntArray(arrayEq_left_82, arrayEq_right_82)
								return true
							}()
						}
						__t_and_83 = (((((__t_and_82) && ((gopurs_runtime.Apply2(eq12_4_73, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_fIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_6_75, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_fa, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_fa).IntVal) != (0))) && (((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_ignore) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_8_79.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_5_74.V0, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_zArrayA)).IntVal) != (0))
					}
					__t100 = gopurs_runtime.Bool(__t_and_83)
					goto end_branch_100
				case 3190619783:
					var __t_and_87 bool = false
					if y_10.Type == 9 && y_10.IntVal == 3190619783 {
						var __t_and_86 bool = false
						if ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_nested.P_a.StrVal()) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_nested.P_a.StrVal()) {
							arrayEq_arg_84 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_84
							arrayEq_arg_85 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_85
							__t_and_86 = func() bool {
								arrayEq_leftValue := arrayEq_arg_84
								arrayEq_rightValue := arrayEq_arg_85
								arrayEq_left_86 := arrayEq_leftValue
								_ = arrayEq_left_86
								arrayEq_right_86 := arrayEq_rightValue
								_ = arrayEq_right_86
								return gopurs_runtime.EqualIntArray(arrayEq_left_86, arrayEq_right_86)
								return true
							}()
						}
						__t_and_87 = (((((__t_and_86) && ((gopurs_runtime.Apply2(eq12_4_73, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_nested.P_fIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_6_75, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_nested.P_fa, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_nested.P_ignore) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_8_79.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_5_74.V0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0.P_nested.P_zArrayA)).IntVal) != (0))
					}
					__t100 = gopurs_runtime.Bool(__t_and_87)
					goto end_branch_100
				case 108241190:
					var __t_and_99 bool = false
					if y_10.Type == 9 && y_10.IntVal == 108241190 {
						var __t_and_90 bool = false
						if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0)) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_88 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V2
							_ = arrayEq_arg_88
							arrayEq_arg_89 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V2
							_ = arrayEq_arg_89
							__t_and_90 = func() bool {
								arrayEq_leftValue := arrayEq_arg_88
								arrayEq_rightValue := arrayEq_arg_89
								arrayEq_left_90 := arrayEq_leftValue
								_ = arrayEq_left_90
								arrayEq_right_90 := arrayEq_rightValue
								_ = arrayEq_right_90
								return gopurs_runtime.EqualIntArray(arrayEq_left_90, arrayEq_right_90)
								return true
							}()
						}
						var __t_and_94 bool = false
						if (((__t_and_90) && ((gopurs_runtime.Apply2(__local_var_5_74.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_6_75, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq12_4_73, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V5).IntVal) != (0)) {
							var __t_and_93 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V6.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V6.P_a.StrVal()) {
								arrayEq_arg_91 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_91
								arrayEq_arg_92 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_92
								__t_and_93 = func() bool {
									arrayEq_leftValue := arrayEq_arg_91
									arrayEq_rightValue := arrayEq_arg_92
									arrayEq_left_93 := arrayEq_leftValue
									_ = arrayEq_left_93
									arrayEq_right_93 := arrayEq_rightValue
									_ = arrayEq_right_93
									return gopurs_runtime.EqualIntArray(arrayEq_left_93, arrayEq_right_93)
									return true
								}()
							}
							__t_and_94 = (((((__t_and_93) && ((gopurs_runtime.Apply2(eq12_4_73, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V6.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V6.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_6_75, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V6.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V6.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V6.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V6.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_8_79.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_5_74.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V6.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V6.P_zArrayA)).IntVal) != (0))
						}
						var __t_and_98 bool = false
						if __t_and_94 {
							var __t_and_97 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V7.P_nested.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V7.P_nested.P_a.StrVal()) {
								arrayEq_arg_95 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_95
								arrayEq_arg_96 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_96
								__t_and_97 = func() bool {
									arrayEq_leftValue := arrayEq_arg_95
									arrayEq_rightValue := arrayEq_arg_96
									arrayEq_left_97 := arrayEq_leftValue
									_ = arrayEq_left_97
									arrayEq_right_97 := arrayEq_rightValue
									_ = arrayEq_right_97
									return gopurs_runtime.EqualIntArray(arrayEq_left_97, arrayEq_right_97)
									return true
								}()
							}
							__t_and_98 = (((((__t_and_97) && ((gopurs_runtime.Apply2(eq12_4_73, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V7.P_nested.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V7.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_6_75, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V7.P_nested.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V7.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V7.P_nested.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V7.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_8_79.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_5_74.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V7.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V7.P_nested.P_zArrayA)).IntVal) != (0))
						}
						__t_and_99 = __t_and_98
					}
					__t100 = gopurs_runtime.Bool(__t_and_99)
					goto end_branch_100
				}
			}
			{
				__t100 = gopurs_runtime.Bool((x_9.Type == 9 && x_9.IntVal == 2066233029) && ((y_10.Type == 9 && y_10.IntVal == 2066233029) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_131790935_3790796878(eqArray2_7_76))})), "eq"), func() gopurs_runtime.Value {
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_9.UnsafePtr).V0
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
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_10.UnsafePtr).V0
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
		end_branch_100:
			return __t100
		})
		map22_9_101 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		map23_10_102 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		_ = map23_10_102
		map24_11_103 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(m_11 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0, gopurs_runtime.Apply(map22_9_101, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V1)}))}
		}))
		_ = map24_11_103
		map25_12_105 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), map22_9_101))
		_ = map25_12_105
		__local_var_12_104 := func(m_13 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t106 gopurs_runtime.Value
			if m_13.Type == 9 {
				switch m_13.IntVal {
				case 3852365315:
					__t106 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_9_101, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V1)))}))}
					goto end_branch_106
				case 769986722:
					__t106 = m_13
					goto end_branch_106
				case 2727978561:
					__t106 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(map23_10_102, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0)}))}
					goto end_branch_106
				case 1830062304:
					__t106 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_10_102, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_11_103, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_9_101, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0.P_zArrayA))
						return clone
					}())}))}
					goto end_branch_106
				case 3190619783:
					__t106 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_10_102, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_11_103, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_9_101, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_106
				case 108241190:
					__t106 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_9_101, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V3))), gopurs_runtime.Apply(map23_10_102, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V5, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V6
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V6.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_10_102, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V6.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_11_103, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_9_101, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V6.P_zArrayA))
						return clone
					}()), func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V7.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V7.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_10_102, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V7.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_11_103, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_9_101, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V7.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_106
				case 2066233029:
					__t106 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
						arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map25_12_105, func() gopurs_runtime.Value {
							arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0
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
					goto end_branch_106
				}
			}
			{
				__t106 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_106:
			return __t106
		}
		__local_var_8_77 := gopurs_runtime.Apply(__local_var_8_78, __local_var_12_104(Get_Main_m2L()))
		__local_var_4_72 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M2", 8), gopurs_runtime.Bool((gopurs_runtime.Apply(__local_var_8_77, Get_Main_m2R()).IntVal) != (0)))
		_dollar___unused_5_107 := gopurs_runtime.Apply(__local_var_4_72, gopurs_runtime.Value{})
		_ = _dollar___unused_5_107
		eq12_6_109 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = eq12_6_109
		var __local_var_7_110 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = __local_var_7_110
		eq13_8_111 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = eq13_8_111
		var eqArray2_9_112 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = eqArray2_9_112
		var __local_var_10_115 *Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]] = Rebox_Main_3790796878_1871481144(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(x_10 gopurs_runtime.Value, y_11 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_10.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_11.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(eqArray2_9_112.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_10.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_11.UnsafePtr).V1).IntVal) != (0)))
		})))))
		_ = __local_var_10_115
		__local_var_10_114 := gopurs_runtime.Func2(func(x_11 gopurs_runtime.Value, y_12 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t136 gopurs_runtime.Value
			if x_11.Type == 9 {
				switch x_11.IntVal {
				case 3852365315:
					__t136 = gopurs_runtime.Bool((y_12.Type == 9 && y_12.IntVal == 3852365315) && ((((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(__local_var_7_110.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_136
				case 769986722:
					__t136 = gopurs_runtime.Bool((y_12.Type == 9 && y_12.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0)))
					goto end_branch_136
				case 2727978561:
					__t136 = gopurs_runtime.Bool((y_12.Type == 9 && y_12.IntVal == 2727978561) && ((gopurs_runtime.Apply2(eq13_8_111, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0).IntVal) != (0)))
					goto end_branch_136
				case 1830062304:
					var __t_and_119 bool = false
					if y_12.Type == 9 && y_12.IntVal == 1830062304 {
						var __t_and_118 bool = false
						if ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_a.StrVal()) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_a.StrVal()) {
							arrayEq_arg_116 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_116
							arrayEq_arg_117 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_117
							__t_and_118 = func() bool {
								arrayEq_leftValue := arrayEq_arg_116
								arrayEq_rightValue := arrayEq_arg_117
								arrayEq_left_118 := arrayEq_leftValue
								_ = arrayEq_left_118
								arrayEq_right_118 := arrayEq_rightValue
								_ = arrayEq_right_118
								return gopurs_runtime.EqualIntArray(arrayEq_left_118, arrayEq_right_118)
								return true
							}()
						}
						__t_and_119 = (((((__t_and_118) && ((gopurs_runtime.Apply2(eq12_6_109, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_fIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_8_111, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_fa, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_fa).IntVal) != (0))) && (((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_ignore) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_10_115.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_7_110.V0, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_zArrayA)).IntVal) != (0))
					}
					__t136 = gopurs_runtime.Bool(__t_and_119)
					goto end_branch_136
				case 3190619783:
					var __t_and_123 bool = false
					if y_12.Type == 9 && y_12.IntVal == 3190619783 {
						var __t_and_122 bool = false
						if ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_nested.P_a.StrVal()) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_nested.P_a.StrVal()) {
							arrayEq_arg_120 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_120
							arrayEq_arg_121 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_121
							__t_and_122 = func() bool {
								arrayEq_leftValue := arrayEq_arg_120
								arrayEq_rightValue := arrayEq_arg_121
								arrayEq_left_122 := arrayEq_leftValue
								_ = arrayEq_left_122
								arrayEq_right_122 := arrayEq_rightValue
								_ = arrayEq_right_122
								return gopurs_runtime.EqualIntArray(arrayEq_left_122, arrayEq_right_122)
								return true
							}()
						}
						__t_and_123 = (((((__t_and_122) && ((gopurs_runtime.Apply2(eq12_6_109, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_nested.P_fIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_8_111, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_nested.P_fa, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_nested.P_ignore) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_10_115.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_7_110.V0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0.P_nested.P_zArrayA)).IntVal) != (0))
					}
					__t136 = gopurs_runtime.Bool(__t_and_123)
					goto end_branch_136
				case 108241190:
					var __t_and_135 bool = false
					if y_12.Type == 9 && y_12.IntVal == 108241190 {
						var __t_and_126 bool = false
						if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0)) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_124 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V2
							_ = arrayEq_arg_124
							arrayEq_arg_125 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V2
							_ = arrayEq_arg_125
							__t_and_126 = func() bool {
								arrayEq_leftValue := arrayEq_arg_124
								arrayEq_rightValue := arrayEq_arg_125
								arrayEq_left_126 := arrayEq_leftValue
								_ = arrayEq_left_126
								arrayEq_right_126 := arrayEq_rightValue
								_ = arrayEq_right_126
								return gopurs_runtime.EqualIntArray(arrayEq_left_126, arrayEq_right_126)
								return true
							}()
						}
						var __t_and_130 bool = false
						if (((__t_and_126) && ((gopurs_runtime.Apply2(__local_var_7_110.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_8_111, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq12_6_109, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V5).IntVal) != (0)) {
							var __t_and_129 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V6.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V6.P_a.StrVal()) {
								arrayEq_arg_127 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_127
								arrayEq_arg_128 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_128
								__t_and_129 = func() bool {
									arrayEq_leftValue := arrayEq_arg_127
									arrayEq_rightValue := arrayEq_arg_128
									arrayEq_left_129 := arrayEq_leftValue
									_ = arrayEq_left_129
									arrayEq_right_129 := arrayEq_rightValue
									_ = arrayEq_right_129
									return gopurs_runtime.EqualIntArray(arrayEq_left_129, arrayEq_right_129)
									return true
								}()
							}
							__t_and_130 = (((((__t_and_129) && ((gopurs_runtime.Apply2(eq12_6_109, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V6.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V6.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_8_111, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V6.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V6.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V6.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V6.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_10_115.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_7_110.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V6.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V6.P_zArrayA)).IntVal) != (0))
						}
						var __t_and_134 bool = false
						if __t_and_130 {
							var __t_and_133 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V7.P_nested.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V7.P_nested.P_a.StrVal()) {
								arrayEq_arg_131 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_131
								arrayEq_arg_132 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_132
								__t_and_133 = func() bool {
									arrayEq_leftValue := arrayEq_arg_131
									arrayEq_rightValue := arrayEq_arg_132
									arrayEq_left_133 := arrayEq_leftValue
									_ = arrayEq_left_133
									arrayEq_right_133 := arrayEq_rightValue
									_ = arrayEq_right_133
									return gopurs_runtime.EqualIntArray(arrayEq_left_133, arrayEq_right_133)
									return true
								}()
							}
							__t_and_134 = (((((__t_and_133) && ((gopurs_runtime.Apply2(eq12_6_109, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V7.P_nested.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V7.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_8_111, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V7.P_nested.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V7.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V7.P_nested.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V7.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_10_115.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_7_110.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V7.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V7.P_nested.P_zArrayA)).IntVal) != (0))
						}
						__t_and_135 = __t_and_134
					}
					__t136 = gopurs_runtime.Bool(__t_and_135)
					goto end_branch_136
				}
			}
			{
				__t136 = gopurs_runtime.Bool((x_11.Type == 9 && x_11.IntVal == 2066233029) && ((y_12.Type == 9 && y_12.IntVal == 2066233029) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_131790935_3790796878(eqArray2_9_112))})), "eq"), func() gopurs_runtime.Value {
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_11.UnsafePtr).V0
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
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_12.UnsafePtr).V0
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
		end_branch_136:
			return __t136
		})
		map22_11_137 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		map23_12_138 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		_ = map23_12_138
		map24_13_139 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(m_13 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0, gopurs_runtime.Apply(map22_11_137, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V1)}))}
		}))
		_ = map24_13_139
		map25_14_141 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), map22_11_137))
		_ = map25_14_141
		__local_var_14_140 := func(m_15 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t142 gopurs_runtime.Value
			if m_15.Type == 9 {
				switch m_15.IntVal {
				case 3852365315:
					__t142 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_11_137, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V1)))}))}
					goto end_branch_142
				case 769986722:
					__t142 = m_15
					goto end_branch_142
				case 2727978561:
					__t142 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(map23_12_138, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0)}))}
					goto end_branch_142
				case 1830062304:
					__t142 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_12_138, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_13_139, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_11_137, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0.P_zArrayA))
						return clone
					}())}))}
					goto end_branch_142
				case 3190619783:
					__t142 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_12_138, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_13_139, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_11_137, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_142
				case 108241190:
					__t142 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_11_137, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V3))), gopurs_runtime.Apply(map23_12_138, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V5, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V6
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V6.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_12_138, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V6.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_13_139, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_11_137, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V6.P_zArrayA))
						return clone
					}()), func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V7.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V7.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_12_138, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V7.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_13_139, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_11_137, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V7.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_142
				case 2066233029:
					__t142 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
						arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map25_14_141, func() gopurs_runtime.Value {
							arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0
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
					goto end_branch_142
				}
			}
			{
				__t142 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_142:
			return __t142
		}
		__local_var_10_113 := gopurs_runtime.Apply(__local_var_10_114, __local_var_14_140(gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL()))}))}))
		__local_var_6_108 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M3", 8), gopurs_runtime.Bool((gopurs_runtime.Apply(__local_var_10_113, gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}))}).IntVal) != (0)))
		_dollar___unused_7_143 := gopurs_runtime.Apply(__local_var_6_108, gopurs_runtime.Value{})
		_ = _dollar___unused_7_143
		eq12_8_145 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = eq12_8_145
		var __local_var_9_146 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = __local_var_9_146
		eq13_10_147 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = eq13_10_147
		var eqArray2_11_148 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = eqArray2_11_148
		var __local_var_12_151 *Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]] = Rebox_Main_3790796878_1871481144(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(x_12 gopurs_runtime.Value, y_13 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_12.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_13.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(eqArray2_11_148.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_12.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_13.UnsafePtr).V1).IntVal) != (0)))
		})))))
		_ = __local_var_12_151
		__local_var_12_150 := gopurs_runtime.Func2(func(x_13 gopurs_runtime.Value, y_14 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t172 gopurs_runtime.Value
			if x_13.Type == 9 {
				switch x_13.IntVal {
				case 3852365315:
					__t172 = gopurs_runtime.Bool((y_14.Type == 9 && y_14.IntVal == 3852365315) && ((((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(__local_var_9_146.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_172
				case 769986722:
					__t172 = gopurs_runtime.Bool((y_14.Type == 9 && y_14.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0)))
					goto end_branch_172
				case 2727978561:
					__t172 = gopurs_runtime.Bool((y_14.Type == 9 && y_14.IntVal == 2727978561) && ((gopurs_runtime.Apply2(eq13_10_147, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0).IntVal) != (0)))
					goto end_branch_172
				case 1830062304:
					var __t_and_155 bool = false
					if y_14.Type == 9 && y_14.IntVal == 1830062304 {
						var __t_and_154 bool = false
						if ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_a.StrVal()) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_a.StrVal()) {
							arrayEq_arg_152 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_152
							arrayEq_arg_153 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_153
							__t_and_154 = func() bool {
								arrayEq_leftValue := arrayEq_arg_152
								arrayEq_rightValue := arrayEq_arg_153
								arrayEq_left_154 := arrayEq_leftValue
								_ = arrayEq_left_154
								arrayEq_right_154 := arrayEq_rightValue
								_ = arrayEq_right_154
								return gopurs_runtime.EqualIntArray(arrayEq_left_154, arrayEq_right_154)
								return true
							}()
						}
						__t_and_155 = (((((__t_and_154) && ((gopurs_runtime.Apply2(eq12_8_145, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_fIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_10_147, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_fa, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_fa).IntVal) != (0))) && (((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_ignore) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_12_151.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_9_146.V0, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_zArrayA)).IntVal) != (0))
					}
					__t172 = gopurs_runtime.Bool(__t_and_155)
					goto end_branch_172
				case 3190619783:
					var __t_and_159 bool = false
					if y_14.Type == 9 && y_14.IntVal == 3190619783 {
						var __t_and_158 bool = false
						if ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_nested.P_a.StrVal()) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_nested.P_a.StrVal()) {
							arrayEq_arg_156 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_156
							arrayEq_arg_157 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_157
							__t_and_158 = func() bool {
								arrayEq_leftValue := arrayEq_arg_156
								arrayEq_rightValue := arrayEq_arg_157
								arrayEq_left_158 := arrayEq_leftValue
								_ = arrayEq_left_158
								arrayEq_right_158 := arrayEq_rightValue
								_ = arrayEq_right_158
								return gopurs_runtime.EqualIntArray(arrayEq_left_158, arrayEq_right_158)
								return true
							}()
						}
						__t_and_159 = (((((__t_and_158) && ((gopurs_runtime.Apply2(eq12_8_145, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_nested.P_fIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_10_147, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_nested.P_fa, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_nested.P_ignore) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_12_151.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_9_146.V0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0.P_nested.P_zArrayA)).IntVal) != (0))
					}
					__t172 = gopurs_runtime.Bool(__t_and_159)
					goto end_branch_172
				case 108241190:
					var __t_and_171 bool = false
					if y_14.Type == 9 && y_14.IntVal == 108241190 {
						var __t_and_162 bool = false
						if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0)) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_160 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V2
							_ = arrayEq_arg_160
							arrayEq_arg_161 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V2
							_ = arrayEq_arg_161
							__t_and_162 = func() bool {
								arrayEq_leftValue := arrayEq_arg_160
								arrayEq_rightValue := arrayEq_arg_161
								arrayEq_left_162 := arrayEq_leftValue
								_ = arrayEq_left_162
								arrayEq_right_162 := arrayEq_rightValue
								_ = arrayEq_right_162
								return gopurs_runtime.EqualIntArray(arrayEq_left_162, arrayEq_right_162)
								return true
							}()
						}
						var __t_and_166 bool = false
						if (((__t_and_162) && ((gopurs_runtime.Apply2(__local_var_9_146.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_10_147, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq12_8_145, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V5).IntVal) != (0)) {
							var __t_and_165 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V6.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V6.P_a.StrVal()) {
								arrayEq_arg_163 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_163
								arrayEq_arg_164 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_164
								__t_and_165 = func() bool {
									arrayEq_leftValue := arrayEq_arg_163
									arrayEq_rightValue := arrayEq_arg_164
									arrayEq_left_165 := arrayEq_leftValue
									_ = arrayEq_left_165
									arrayEq_right_165 := arrayEq_rightValue
									_ = arrayEq_right_165
									return gopurs_runtime.EqualIntArray(arrayEq_left_165, arrayEq_right_165)
									return true
								}()
							}
							__t_and_166 = (((((__t_and_165) && ((gopurs_runtime.Apply2(eq12_8_145, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V6.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V6.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_10_147, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V6.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V6.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V6.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V6.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_12_151.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_9_146.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V6.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V6.P_zArrayA)).IntVal) != (0))
						}
						var __t_and_170 bool = false
						if __t_and_166 {
							var __t_and_169 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V7.P_nested.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V7.P_nested.P_a.StrVal()) {
								arrayEq_arg_167 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_167
								arrayEq_arg_168 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_168
								__t_and_169 = func() bool {
									arrayEq_leftValue := arrayEq_arg_167
									arrayEq_rightValue := arrayEq_arg_168
									arrayEq_left_169 := arrayEq_leftValue
									_ = arrayEq_left_169
									arrayEq_right_169 := arrayEq_rightValue
									_ = arrayEq_right_169
									return gopurs_runtime.EqualIntArray(arrayEq_left_169, arrayEq_right_169)
									return true
								}()
							}
							__t_and_170 = (((((__t_and_169) && ((gopurs_runtime.Apply2(eq12_8_145, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V7.P_nested.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V7.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_10_147, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V7.P_nested.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V7.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V7.P_nested.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V7.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_12_151.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_9_146.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V7.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V7.P_nested.P_zArrayA)).IntVal) != (0))
						}
						__t_and_171 = __t_and_170
					}
					__t172 = gopurs_runtime.Bool(__t_and_171)
					goto end_branch_172
				}
			}
			{
				__t172 = gopurs_runtime.Bool((x_13.Type == 9 && x_13.IntVal == 2066233029) && ((y_14.Type == 9 && y_14.IntVal == 2066233029) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_131790935_3790796878(eqArray2_11_148))})), "eq"), func() gopurs_runtime.Value {
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_13.UnsafePtr).V0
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
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_14.UnsafePtr).V0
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
		end_branch_172:
			return __t172
		})
		map22_13_173 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		map23_14_174 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		_ = map23_14_174
		map24_15_175 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(m_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V0, gopurs_runtime.Apply(map22_13_173, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_15.UnsafePtr).V1)}))}
		}))
		_ = map24_15_175
		map25_16_177 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), map22_13_173))
		_ = map25_16_177
		__local_var_16_176 := func(m_17 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t178 gopurs_runtime.Value
			if m_17.Type == 9 {
				switch m_17.IntVal {
				case 3852365315:
					__t178 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_13_173, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V1)))}))}
					goto end_branch_178
				case 769986722:
					__t178 = m_17
					goto end_branch_178
				case 2727978561:
					__t178 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(map23_14_174, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0)}))}
					goto end_branch_178
				case 1830062304:
					__t178 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_14_174, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_15_175, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_13_173, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0.P_zArrayA))
						return clone
					}())}))}
					goto end_branch_178
				case 3190619783:
					__t178 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_14_174, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_15_175, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_13_173, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_178
				case 108241190:
					__t178 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_13_173, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V3))), gopurs_runtime.Apply(map23_14_174, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V5, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V6
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V6.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_14_174, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V6.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_15_175, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_13_173, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V6.P_zArrayA))
						return clone
					}()), func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V7.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V7.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_14_174, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V7.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_15_175, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_13_173, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V7.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_178
				case 2066233029:
					__t178 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
						arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map25_16_177, func() gopurs_runtime.Value {
							arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0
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
					goto end_branch_178
				}
			}
			{
				__t178 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_178:
			return __t178
		}
		__local_var_12_149 := gopurs_runtime.Apply(__local_var_12_150, __local_var_16_176(Get_Main_m4L()))
		__local_var_8_144 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M4", 8), gopurs_runtime.Bool((gopurs_runtime.Apply(__local_var_12_149, Get_Main_m4R()).IntVal) != (0)))
		_dollar___unused_9_179 := gopurs_runtime.Apply(__local_var_8_144, gopurs_runtime.Value{})
		_ = _dollar___unused_9_179
		eq12_10_181 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = eq12_10_181
		var __local_var_11_182 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = __local_var_11_182
		eq13_12_183 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = eq13_12_183
		var eqArray2_13_184 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = eqArray2_13_184
		var __local_var_14_187 *Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]] = Rebox_Main_3790796878_1871481144(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(x_14 gopurs_runtime.Value, y_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_14.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_15.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(eqArray2_13_184.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_14.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_15.UnsafePtr).V1).IntVal) != (0)))
		})))))
		_ = __local_var_14_187
		__local_var_14_186 := gopurs_runtime.Func2(func(x_15 gopurs_runtime.Value, y_16 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t208 gopurs_runtime.Value
			if x_15.Type == 9 {
				switch x_15.IntVal {
				case 3852365315:
					__t208 = gopurs_runtime.Bool((y_16.Type == 9 && y_16.IntVal == 3852365315) && ((((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(__local_var_11_182.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_208
				case 769986722:
					__t208 = gopurs_runtime.Bool((y_16.Type == 9 && y_16.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0)))
					goto end_branch_208
				case 2727978561:
					__t208 = gopurs_runtime.Bool((y_16.Type == 9 && y_16.IntVal == 2727978561) && ((gopurs_runtime.Apply2(eq13_12_183, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0).IntVal) != (0)))
					goto end_branch_208
				case 1830062304:
					var __t_and_191 bool = false
					if y_16.Type == 9 && y_16.IntVal == 1830062304 {
						var __t_and_190 bool = false
						if ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_a.StrVal()) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_a.StrVal()) {
							arrayEq_arg_188 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_188
							arrayEq_arg_189 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_189
							__t_and_190 = func() bool {
								arrayEq_leftValue := arrayEq_arg_188
								arrayEq_rightValue := arrayEq_arg_189
								arrayEq_left_190 := arrayEq_leftValue
								_ = arrayEq_left_190
								arrayEq_right_190 := arrayEq_rightValue
								_ = arrayEq_right_190
								return gopurs_runtime.EqualIntArray(arrayEq_left_190, arrayEq_right_190)
								return true
							}()
						}
						__t_and_191 = (((((__t_and_190) && ((gopurs_runtime.Apply2(eq12_10_181, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_fIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_12_183, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_fa, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_fa).IntVal) != (0))) && (((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_ignore) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_14_187.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_11_182.V0, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_zArrayA)).IntVal) != (0))
					}
					__t208 = gopurs_runtime.Bool(__t_and_191)
					goto end_branch_208
				case 3190619783:
					var __t_and_195 bool = false
					if y_16.Type == 9 && y_16.IntVal == 3190619783 {
						var __t_and_194 bool = false
						if ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_nested.P_a.StrVal()) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_nested.P_a.StrVal()) {
							arrayEq_arg_192 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_192
							arrayEq_arg_193 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_193
							__t_and_194 = func() bool {
								arrayEq_leftValue := arrayEq_arg_192
								arrayEq_rightValue := arrayEq_arg_193
								arrayEq_left_194 := arrayEq_leftValue
								_ = arrayEq_left_194
								arrayEq_right_194 := arrayEq_rightValue
								_ = arrayEq_right_194
								return gopurs_runtime.EqualIntArray(arrayEq_left_194, arrayEq_right_194)
								return true
							}()
						}
						__t_and_195 = (((((__t_and_194) && ((gopurs_runtime.Apply2(eq12_10_181, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_nested.P_fIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_12_183, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_nested.P_fa, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_nested.P_ignore) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_14_187.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_11_182.V0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0.P_nested.P_zArrayA)).IntVal) != (0))
					}
					__t208 = gopurs_runtime.Bool(__t_and_195)
					goto end_branch_208
				case 108241190:
					var __t_and_207 bool = false
					if y_16.Type == 9 && y_16.IntVal == 108241190 {
						var __t_and_198 bool = false
						if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0)) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_196 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V2
							_ = arrayEq_arg_196
							arrayEq_arg_197 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V2
							_ = arrayEq_arg_197
							__t_and_198 = func() bool {
								arrayEq_leftValue := arrayEq_arg_196
								arrayEq_rightValue := arrayEq_arg_197
								arrayEq_left_198 := arrayEq_leftValue
								_ = arrayEq_left_198
								arrayEq_right_198 := arrayEq_rightValue
								_ = arrayEq_right_198
								return gopurs_runtime.EqualIntArray(arrayEq_left_198, arrayEq_right_198)
								return true
							}()
						}
						var __t_and_202 bool = false
						if (((__t_and_198) && ((gopurs_runtime.Apply2(__local_var_11_182.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_12_183, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq12_10_181, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V5).IntVal) != (0)) {
							var __t_and_201 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V6.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V6.P_a.StrVal()) {
								arrayEq_arg_199 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_199
								arrayEq_arg_200 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_200
								__t_and_201 = func() bool {
									arrayEq_leftValue := arrayEq_arg_199
									arrayEq_rightValue := arrayEq_arg_200
									arrayEq_left_201 := arrayEq_leftValue
									_ = arrayEq_left_201
									arrayEq_right_201 := arrayEq_rightValue
									_ = arrayEq_right_201
									return gopurs_runtime.EqualIntArray(arrayEq_left_201, arrayEq_right_201)
									return true
								}()
							}
							__t_and_202 = (((((__t_and_201) && ((gopurs_runtime.Apply2(eq12_10_181, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V6.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V6.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_12_183, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V6.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V6.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V6.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V6.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_14_187.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_11_182.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V6.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V6.P_zArrayA)).IntVal) != (0))
						}
						var __t_and_206 bool = false
						if __t_and_202 {
							var __t_and_205 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V7.P_nested.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V7.P_nested.P_a.StrVal()) {
								arrayEq_arg_203 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_203
								arrayEq_arg_204 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_204
								__t_and_205 = func() bool {
									arrayEq_leftValue := arrayEq_arg_203
									arrayEq_rightValue := arrayEq_arg_204
									arrayEq_left_205 := arrayEq_leftValue
									_ = arrayEq_left_205
									arrayEq_right_205 := arrayEq_rightValue
									_ = arrayEq_right_205
									return gopurs_runtime.EqualIntArray(arrayEq_left_205, arrayEq_right_205)
									return true
								}()
							}
							__t_and_206 = (((((__t_and_205) && ((gopurs_runtime.Apply2(eq12_10_181, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V7.P_nested.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V7.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_12_183, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V7.P_nested.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V7.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V7.P_nested.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V7.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_14_187.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_11_182.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V7.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V7.P_nested.P_zArrayA)).IntVal) != (0))
						}
						__t_and_207 = __t_and_206
					}
					__t208 = gopurs_runtime.Bool(__t_and_207)
					goto end_branch_208
				}
			}
			{
				__t208 = gopurs_runtime.Bool((x_15.Type == 9 && x_15.IntVal == 2066233029) && ((y_16.Type == 9 && y_16.IntVal == 2066233029) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_131790935_3790796878(eqArray2_13_184))})), "eq"), func() gopurs_runtime.Value {
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_15.UnsafePtr).V0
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
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_16.UnsafePtr).V0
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
		end_branch_208:
			return __t208
		})
		map22_15_209 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		map23_16_210 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		_ = map23_16_210
		map24_17_211 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(m_17 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V0, gopurs_runtime.Apply(map22_15_209, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_17.UnsafePtr).V1)}))}
		}))
		_ = map24_17_211
		map25_18_213 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), map22_15_209))
		_ = map25_18_213
		__local_var_18_212 := func(m_19 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t214 gopurs_runtime.Value
			if m_19.Type == 9 {
				switch m_19.IntVal {
				case 3852365315:
					__t214 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_15_209, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V1)))}))}
					goto end_branch_214
				case 769986722:
					__t214 = m_19
					goto end_branch_214
				case 2727978561:
					__t214 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(map23_16_210, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0)}))}
					goto end_branch_214
				case 1830062304:
					__t214 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_16_210, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_17_211, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_15_209, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0.P_zArrayA))
						return clone
					}())}))}
					goto end_branch_214
				case 3190619783:
					__t214 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_16_210, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_17_211, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_15_209, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_214
				case 108241190:
					__t214 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_15_209, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V3))), gopurs_runtime.Apply(map23_16_210, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V5, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V6
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V6.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_16_210, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V6.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_17_211, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_15_209, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V6.P_zArrayA))
						return clone
					}()), func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V7.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V7.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_16_210, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V7.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_17_211, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_15_209, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V7.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_214
				case 2066233029:
					__t214 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
						arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map25_18_213, func() gopurs_runtime.Value {
							arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0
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
					goto end_branch_214
				}
			}
			{
				__t214 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_214:
			return __t214
		}
		__local_var_14_185 := gopurs_runtime.Apply(__local_var_14_186, __local_var_18_212(Get_Main_m5L()))
		__local_var_10_180 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M5", 8), gopurs_runtime.Bool((gopurs_runtime.Apply(__local_var_14_185, Get_Main_m5R()).IntVal) != (0)))
		_dollar___unused_11_215 := gopurs_runtime.Apply(__local_var_10_180, gopurs_runtime.Value{})
		_ = _dollar___unused_11_215
		eq12_12_216 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = eq12_12_216
		var __local_var_13_217 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = __local_var_13_217
		eq13_14_218 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = eq13_14_218
		var eqArray2_15_219 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = eqArray2_15_219
		var __local_var_16_222 *Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]] = Rebox_Main_3790796878_1871481144(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(x_16 gopurs_runtime.Value, y_17 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_16.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_17.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(eqArray2_15_219.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_16.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_17.UnsafePtr).V1).IntVal) != (0)))
		})))))
		_ = __local_var_16_222
		__local_var_16_221 := gopurs_runtime.Func2(func(x_17 gopurs_runtime.Value, y_18 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t243 gopurs_runtime.Value
			if x_17.Type == 9 {
				switch x_17.IntVal {
				case 3852365315:
					__t243 = gopurs_runtime.Bool((y_18.Type == 9 && y_18.IntVal == 3852365315) && ((((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(__local_var_13_217.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_243
				case 769986722:
					__t243 = gopurs_runtime.Bool((y_18.Type == 9 && y_18.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0)))
					goto end_branch_243
				case 2727978561:
					__t243 = gopurs_runtime.Bool((y_18.Type == 9 && y_18.IntVal == 2727978561) && ((gopurs_runtime.Apply2(eq13_14_218, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0).IntVal) != (0)))
					goto end_branch_243
				case 1830062304:
					var __t_and_226 bool = false
					if y_18.Type == 9 && y_18.IntVal == 1830062304 {
						var __t_and_225 bool = false
						if ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_a.StrVal()) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_a.StrVal()) {
							arrayEq_arg_223 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_223
							arrayEq_arg_224 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_224
							__t_and_225 = func() bool {
								arrayEq_leftValue := arrayEq_arg_223
								arrayEq_rightValue := arrayEq_arg_224
								arrayEq_left_225 := arrayEq_leftValue
								_ = arrayEq_left_225
								arrayEq_right_225 := arrayEq_rightValue
								_ = arrayEq_right_225
								return gopurs_runtime.EqualIntArray(arrayEq_left_225, arrayEq_right_225)
								return true
							}()
						}
						__t_and_226 = (((((__t_and_225) && ((gopurs_runtime.Apply2(eq12_12_216, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_fIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_14_218, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_fa, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_fa).IntVal) != (0))) && (((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_ignore) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_16_222.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_13_217.V0, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_zArrayA)).IntVal) != (0))
					}
					__t243 = gopurs_runtime.Bool(__t_and_226)
					goto end_branch_243
				case 3190619783:
					var __t_and_230 bool = false
					if y_18.Type == 9 && y_18.IntVal == 3190619783 {
						var __t_and_229 bool = false
						if ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_nested.P_a.StrVal()) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_nested.P_a.StrVal()) {
							arrayEq_arg_227 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_227
							arrayEq_arg_228 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_228
							__t_and_229 = func() bool {
								arrayEq_leftValue := arrayEq_arg_227
								arrayEq_rightValue := arrayEq_arg_228
								arrayEq_left_229 := arrayEq_leftValue
								_ = arrayEq_left_229
								arrayEq_right_229 := arrayEq_rightValue
								_ = arrayEq_right_229
								return gopurs_runtime.EqualIntArray(arrayEq_left_229, arrayEq_right_229)
								return true
							}()
						}
						__t_and_230 = (((((__t_and_229) && ((gopurs_runtime.Apply2(eq12_12_216, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_nested.P_fIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_14_218, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_nested.P_fa, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_nested.P_ignore) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_16_222.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_13_217.V0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0.P_nested.P_zArrayA)).IntVal) != (0))
					}
					__t243 = gopurs_runtime.Bool(__t_and_230)
					goto end_branch_243
				case 108241190:
					var __t_and_242 bool = false
					if y_18.Type == 9 && y_18.IntVal == 108241190 {
						var __t_and_233 bool = false
						if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0)) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_231 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V2
							_ = arrayEq_arg_231
							arrayEq_arg_232 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V2
							_ = arrayEq_arg_232
							__t_and_233 = func() bool {
								arrayEq_leftValue := arrayEq_arg_231
								arrayEq_rightValue := arrayEq_arg_232
								arrayEq_left_233 := arrayEq_leftValue
								_ = arrayEq_left_233
								arrayEq_right_233 := arrayEq_rightValue
								_ = arrayEq_right_233
								return gopurs_runtime.EqualIntArray(arrayEq_left_233, arrayEq_right_233)
								return true
							}()
						}
						var __t_and_237 bool = false
						if (((__t_and_233) && ((gopurs_runtime.Apply2(__local_var_13_217.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_14_218, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq12_12_216, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V5).IntVal) != (0)) {
							var __t_and_236 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V6.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V6.P_a.StrVal()) {
								arrayEq_arg_234 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_234
								arrayEq_arg_235 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_235
								__t_and_236 = func() bool {
									arrayEq_leftValue := arrayEq_arg_234
									arrayEq_rightValue := arrayEq_arg_235
									arrayEq_left_236 := arrayEq_leftValue
									_ = arrayEq_left_236
									arrayEq_right_236 := arrayEq_rightValue
									_ = arrayEq_right_236
									return gopurs_runtime.EqualIntArray(arrayEq_left_236, arrayEq_right_236)
									return true
								}()
							}
							__t_and_237 = (((((__t_and_236) && ((gopurs_runtime.Apply2(eq12_12_216, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V6.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V6.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_14_218, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V6.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V6.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V6.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V6.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_16_222.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_13_217.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V6.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V6.P_zArrayA)).IntVal) != (0))
						}
						var __t_and_241 bool = false
						if __t_and_237 {
							var __t_and_240 bool = false
							if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V7.P_nested.P_a.StrVal()) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V7.P_nested.P_a.StrVal()) {
								arrayEq_arg_238 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_238
								arrayEq_arg_239 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_239
								__t_and_240 = func() bool {
									arrayEq_leftValue := arrayEq_arg_238
									arrayEq_rightValue := arrayEq_arg_239
									arrayEq_left_240 := arrayEq_leftValue
									_ = arrayEq_left_240
									arrayEq_right_240 := arrayEq_rightValue
									_ = arrayEq_right_240
									return gopurs_runtime.EqualIntArray(arrayEq_left_240, arrayEq_right_240)
									return true
								}()
							}
							__t_and_241 = (((((__t_and_240) && ((gopurs_runtime.Apply2(eq12_12_216, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V7.P_nested.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V7.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_14_218, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V7.P_nested.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V7.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V7.P_nested.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V7.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_16_222.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_13_217.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V7.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V7.P_nested.P_zArrayA)).IntVal) != (0))
						}
						__t_and_242 = __t_and_241
					}
					__t243 = gopurs_runtime.Bool(__t_and_242)
					goto end_branch_243
				}
			}
			{
				__t243 = gopurs_runtime.Bool((x_17.Type == 9 && x_17.IntVal == 2066233029) && ((y_18.Type == 9 && y_18.IntVal == 2066233029) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_131790935_3790796878(eqArray2_15_219))})), "eq"), func() gopurs_runtime.Value {
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_17.UnsafePtr).V0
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
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_18.UnsafePtr).V0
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
		end_branch_243:
			return __t243
		})
		map22_17_244 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		map23_18_245 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl())
		_ = map23_18_245
		map24_19_246 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(m_19 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V0, gopurs_runtime.Apply(map22_17_244, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_19.UnsafePtr).V1)}))}
		}))
		_ = map24_19_246
		map25_20_248 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), map22_17_244))
		_ = map25_20_248
		__local_var_20_247 := func(m_21 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t249 gopurs_runtime.Value
			if m_21.Type == 9 {
				switch m_21.IntVal {
				case 3852365315:
					__t249 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_17_244, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V1)))}))}
					goto end_branch_249
				case 769986722:
					__t249 = m_21
					goto end_branch_249
				case 2727978561:
					__t249 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(map23_18_245, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0)}))}
					goto end_branch_249
				case 1830062304:
					__t249 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_18_245, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_19_246, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_17_244, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0.P_zArrayA))
						return clone
					}())}))}
					goto end_branch_249
				case 3190619783:
					__t249 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_18_245, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_19_246, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_17_244, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_249
				case 108241190:
					__t249 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_17_244, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V3))), gopurs_runtime.Apply(map23_18_245, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V5, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
						return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_3981523281 {
						originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V6
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           string
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V6.P_a.IntVal)
						clone.P_fa = gopurs_runtime.Apply(map23_18_245, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V6.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_19_246, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_17_244, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V6.P_zArrayA))
						return clone
					}()), func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V7.P_nested
							clone.P_a = gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V7.P_nested.P_a.IntVal))
							clone.P_fa = gopurs_runtime.Apply(map23_18_245, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V7.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_19_246, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_17_244, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V7.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
					goto end_branch_249
				case 2066233029:
					__t249 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
						arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map25_20_248, func() gopurs_runtime.Value {
							arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_21.UnsafePtr).V0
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
					goto end_branch_249
				}
			}
			{
				__t249 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_249:
			return __t249
		}
		__local_var_16_220 := gopurs_runtime.Apply(__local_var_16_221, __local_var_20_247(Get_Main_m6L()))
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M6", 8), gopurs_runtime.Bool((gopurs_runtime.Apply(__local_var_16_220, Get_Main_m6R()).IntVal) != (0)), gopurs_runtime.Value{})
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
		cache_Main___cached_dict_2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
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
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_1 gopurs_runtime.Value) gopurs_runtime.Value {
		map23_2_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1)
		map24_3_1 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
		map25_4_2 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(m_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0, gopurs_runtime.Apply(map24_3_1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V1)}))}
		}))
		return gopurs_runtime.Func(func(m_5 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_6_3 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFunctor_0, "map"), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.RecordUpdate1(v1_6, "nested", gopurs_runtime.RecordSetDict(gopurs_runtime.RecordGet(v1_6, "nested"), []string{"a", "fa", "recursiveA", "zArrayA"}, []gopurs_runtime.Value{gopurs_runtime.Apply(f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_6, "nested"), "a")), gopurs_runtime.Apply(map23_2_0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_6, "nested"), "fa")), gopurs_runtime.Apply(map25_4_2, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_6, "nested"), "recursiveA")), gopurs_runtime.Apply(map24_3_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_6, "nested"), "zArrayA"))}))
			}), func(v1_6 GRec_Main_1615181700) gopurs_runtime.Value {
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
							clone := v1_6.P_nested
							clone.P_a = gopurs_runtime.Apply(f_1, v1_6.P_nested.P_a)
							clone.P_fa = gopurs_runtime.Apply(map23_2_0, v1_6.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map25_4_2, gopurs_runtime.BoxReboxedStructPtrSlice(v1_6.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map24_3_1, gopurs_runtime.Array(v1_6.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2333658174(orig.P_nested))
				}()
			}))))
			return gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(__local_var_6_3, gopurs_runtime.Apply(m_5, x_7))
			})
		})
	})}))}
}

func Call_Main_functorM(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_1 gopurs_runtime.Value) gopurs_runtime.Value {
		map22_2_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
		map23_3_1 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1)
		_ = map23_3_1
		map24_4_2 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(m_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0, gopurs_runtime.Apply(map22_2_0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V1)}))}
		}))
		_ = map24_4_2
		map25_5_3 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), map22_2_0))
		_ = map25_5_3
		return gopurs_runtime.Func(func(m_6 gopurs_runtime.Value) gopurs_runtime.Value {
			if m_6.Type == 9 {
				switch m_6.IntVal {
				case 3852365315:
					return gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(f_1, (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0), gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_2_0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V1)))}))}
				case 769986722:
					return m_6
				case 2727978561:
					return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(map23_3_1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0)}))}
				case 1830062304:
					return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_1511128110) GRec_Main_2333658174 {
						return GRec_Main_2333658174{record.P_a, record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_1511128110 {
						originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           gopurs_runtime.Value
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0.P_a)
						clone.P_fa = gopurs_runtime.Apply(map23_3_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_4_2, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_2_0, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0.P_zArrayA))
						return clone
					}())}))}
				case 3190619783:
					return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0.P_nested
							clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0.P_nested.P_a)
							clone.P_fa = gopurs_runtime.Apply(map23_3_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_4_2, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_2_0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
				case 108241190:
					return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0, gopurs_runtime.Apply(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V1), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_2_0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V3))), gopurs_runtime.Apply(map23_3_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V5, func(record GRec_Main_1511128110) GRec_Main_2333658174 {
						return GRec_Main_2333658174{record.P_a, record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_1511128110 {
						originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V6
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           gopurs_runtime.Value
							P_arrayIgnore []int64
							P_empty       struct {
							}
							P_fIgnore    gopurs_runtime.Value
							P_fa         gopurs_runtime.Value
							P_ignore     int64
							P_recursiveA gopurs_runtime.Value
							P_zArrayA    gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_empty = originalRecord.P_empty
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V6.P_a)
						clone.P_fa = gopurs_runtime.Apply(map23_3_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V6.P_fa)
						clone.P_recursiveA = gopurs_runtime.Apply(map24_4_2, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
						clone.P_zArrayA = gopurs_runtime.Apply(map22_2_0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V6.P_zArrayA))
						return clone
					}()), func() GRec_Main_1615181700 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2333658174 {
							clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V7.P_nested
							clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V7.P_nested.P_a)
							clone.P_fa = gopurs_runtime.Apply(map23_3_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V7.P_nested.P_fa)
							clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_4_2, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_2_0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V7.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
				case 2066233029:
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
						arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map25_5_3, func() gopurs_runtime.Value {
							arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_6.UnsafePtr).V0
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

func Call_Main_map20(f_0 func(int64) string) gopurs_runtime.Value {
	map22_1_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), func(nativeFn func(int64) string) gopurs_runtime.Value {
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(nativeFn(boxFnArg0.IntVal))
		}), nativeFn)
	}(f_0))
	map23_2_1 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), func(nativeFn func(int64) string) gopurs_runtime.Value {
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(nativeFn(boxFnArg0.IntVal))
		}), nativeFn)
	}(f_0))
	_ = map23_2_1
	map24_3_2 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(m_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0, gopurs_runtime.Apply(map22_1_0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1)}))}
	}))
	_ = map24_3_2
	map25_4_3 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), map22_1_0))
	_ = map25_4_3
	return gopurs_runtime.Func(func(m_5 gopurs_runtime.Value) gopurs_runtime.Value {
		if m_5.Type == 9 {
			switch m_5.IntVal {
			case 3852365315:
				return gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(f_0((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_1_0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V1)))}))}
			case 769986722:
				return m_5
			case 2727978561:
				return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(map23_2_1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0)}))}
			case 1830062304:
				return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
					return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_3981523281 {
					originalRecord := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA gopurs_runtime.Value
						P_zArrayA    gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_empty = originalRecord.P_empty
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = f_0((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_a.IntVal)
					clone.P_fa = gopurs_runtime.Apply(map23_2_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_fa)
					clone.P_recursiveA = gopurs_runtime.Apply(map24_3_2, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
					clone.P_zArrayA = gopurs_runtime.Apply(map22_1_0, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_zArrayA))
					return clone
				}())}))}
			case 3190619783:
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Str(f_0((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.Apply(map23_2_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_nested.P_fa)
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_3_2, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_1_0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_nested.P_zArrayA)))
						return clone
					}()
					return clone
				}()}))}
			case 108241190:
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0, gopurs_runtime.Str(f_0((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_1_0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V3))), gopurs_runtime.Apply(map23_2_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V5, func(record GRec_Main_3981523281) GRec_Main_2333658174 {
					return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(record.P_recursiveA, Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_3981523281 {
					originalRecord := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V6
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           string
						P_arrayIgnore []int64
						P_empty       struct {
						}
						P_fIgnore    gopurs_runtime.Value
						P_fa         gopurs_runtime.Value
						P_ignore     int64
						P_recursiveA gopurs_runtime.Value
						P_zArrayA    gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_empty = originalRecord.P_empty
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = f_0((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V6.P_a.IntVal)
					clone.P_fa = gopurs_runtime.Apply(map23_2_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V6.P_fa)
					clone.P_recursiveA = gopurs_runtime.Apply(map24_3_2, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832))
					clone.P_zArrayA = gopurs_runtime.Apply(map22_1_0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V6.P_zArrayA))
					return clone
				}()), func() GRec_Main_1615181700 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2333658174 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Str(f_0((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V7.P_nested.P_a.IntVal))
						clone.P_fa = gopurs_runtime.Apply(map23_2_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V7.P_nested.P_fa)
						clone.P_recursiveA = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Apply(map24_3_2, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)), Rebox_Main_138441832_749979413)
						clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map22_1_0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V7.P_nested.P_zArrayA)))
						return clone
					}()
					return clone
				}()}))}
			case 2066233029:
				return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map25_4_3, func() gopurs_runtime.Value {
						arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0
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
}

func Call_Main_eqM(dictEq1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	eq12_1_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	_ = eq12_1_0
	return gopurs_runtime.Func(func(dictEq_2 gopurs_runtime.Value) gopurs_runtime.Value {
		var __local_var_3_1 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(dictEq_2)))
		_ = __local_var_3_1
		eq13_4_2 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq_2)
		_ = eq13_4_2
		eqArray2_5_3 := Call_Data_Eq_eqArray(dictEq_2)
		_ = eqArray2_5_3
		var __local_var_6_4 *Constructor_Data_Eq_Eq[[]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]] = Rebox_Main_3790796878_1871481144(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(x_6 gopurs_runtime.Value, y_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(eqArray2_5_3, "eq"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_6.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_7.UnsafePtr).V1).IntVal) != (0)))
		})))))
		_ = __local_var_6_4
		return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_7 gopurs_runtime.Value, y_8 gopurs_runtime.Value) gopurs_runtime.Value {
			if x_7.Type == 9 {
				switch x_7.IntVal {
				case 3852365315:
					return gopurs_runtime.Bool((y_8.Type == 9 && y_8.IntVal == 3852365315) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_2, "eq"), (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0, (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply2(__local_var_3_1.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V1)).IntVal) != (0))))
				case 769986722:
					return gopurs_runtime.Bool((y_8.Type == 9 && y_8.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0)))
				case 2727978561:
					return gopurs_runtime.Bool((y_8.Type == 9 && y_8.IntVal == 2727978561) && ((gopurs_runtime.Apply2(eq13_4_2, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0).IntVal) != (0)))
				case 1830062304:
					var __t_and_8 bool = false
					if y_8.Type == 9 && y_8.IntVal == 1830062304 {
						var __t_and_7 bool = false
						if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_2, "eq"), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_a, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_a).IntVal) != (0) {
							arrayEq_arg_5 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_5
							arrayEq_arg_6 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_arrayIgnore
							_ = arrayEq_arg_6
							__t_and_7 = func() bool {
								arrayEq_leftValue := arrayEq_arg_5
								arrayEq_rightValue := arrayEq_arg_6
								arrayEq_left_7 := arrayEq_leftValue
								_ = arrayEq_left_7
								arrayEq_right_7 := arrayEq_rightValue
								_ = arrayEq_right_7
								return gopurs_runtime.EqualIntArray(arrayEq_left_7, arrayEq_right_7)
								return true
							}()
						}
						__t_and_8 = (((((__t_and_7) && ((gopurs_runtime.Apply2(eq12_1_0, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_fIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_4_2, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_fa, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_fa).IntVal) != (0))) && (((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_ignore) == ((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_6_4.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_3_1.V0, gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_zArrayA)).IntVal) != (0))
					}
					return gopurs_runtime.Bool(__t_and_8)
				case 3190619783:
					var __t_and_12 bool = false
					if y_8.Type == 9 && y_8.IntVal == 3190619783 {
						var __t_and_11 bool = false
						if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_2, "eq"), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_a, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_a).IntVal) != (0) {
							arrayEq_arg_9 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_9
							arrayEq_arg_10 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_arrayIgnore
							_ = arrayEq_arg_10
							__t_and_11 = func() bool {
								arrayEq_leftValue := arrayEq_arg_9
								arrayEq_rightValue := arrayEq_arg_10
								arrayEq_left_11 := arrayEq_leftValue
								_ = arrayEq_left_11
								arrayEq_right_11 := arrayEq_rightValue
								_ = arrayEq_right_11
								return gopurs_runtime.EqualIntArray(arrayEq_left_11, arrayEq_right_11)
								return true
							}()
						}
						__t_and_12 = (((((__t_and_11) && ((gopurs_runtime.Apply2(eq12_1_0, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_fIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_4_2, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_fa, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_ignore) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_6_4.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_3_1.V0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0.P_nested.P_zArrayA)).IntVal) != (0))
					}
					return gopurs_runtime.Bool(__t_and_12)
				case 108241190:
					var __t_and_24 bool = false
					if y_8.Type == 9 && y_8.IntVal == 108241190 {
						var __t_and_15 bool = false
						if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_2, "eq"), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V1).IntVal) != (0)) {
							arrayEq_arg_13 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V2
							_ = arrayEq_arg_13
							arrayEq_arg_14 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V2
							_ = arrayEq_arg_14
							__t_and_15 = func() bool {
								arrayEq_leftValue := arrayEq_arg_13
								arrayEq_rightValue := arrayEq_arg_14
								arrayEq_left_15 := arrayEq_leftValue
								_ = arrayEq_left_15
								arrayEq_right_15 := arrayEq_rightValue
								_ = arrayEq_right_15
								return gopurs_runtime.EqualIntArray(arrayEq_left_15, arrayEq_right_15)
								return true
							}()
						}
						var __t_and_19 bool = false
						if (((__t_and_15) && ((gopurs_runtime.Apply2(__local_var_3_1.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_4_2, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq12_1_0, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V5).IntVal) != (0)) {
							var __t_and_18 bool = false
							if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_2, "eq"), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_a, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_a).IntVal) != (0) {
								arrayEq_arg_16 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_16
								arrayEq_arg_17 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_arrayIgnore
								_ = arrayEq_arg_17
								__t_and_18 = func() bool {
									arrayEq_leftValue := arrayEq_arg_16
									arrayEq_rightValue := arrayEq_arg_17
									arrayEq_left_18 := arrayEq_leftValue
									_ = arrayEq_left_18
									arrayEq_right_18 := arrayEq_rightValue
									_ = arrayEq_right_18
									return gopurs_runtime.EqualIntArray(arrayEq_left_18, arrayEq_right_18)
									return true
								}()
							}
							__t_and_19 = (((((__t_and_18) && ((gopurs_runtime.Apply2(eq12_1_0, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_4_2, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_6_4.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_3_1.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V6.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V6.P_zArrayA)).IntVal) != (0))
						}
						var __t_and_23 bool = false
						if __t_and_19 {
							var __t_and_22 bool = false
							if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_2, "eq"), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_a, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_a).IntVal) != (0) {
								arrayEq_arg_20 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_20
								arrayEq_arg_21 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_arrayIgnore
								_ = arrayEq_arg_21
								__t_and_22 = func() bool {
									arrayEq_leftValue := arrayEq_arg_20
									arrayEq_rightValue := arrayEq_arg_21
									arrayEq_left_22 := arrayEq_leftValue
									_ = arrayEq_left_22
									arrayEq_right_22 := arrayEq_rightValue
									_ = arrayEq_right_22
									return gopurs_runtime.EqualIntArray(arrayEq_left_22, arrayEq_right_22)
									return true
								}()
							}
							__t_and_23 = (((((__t_and_22) && ((gopurs_runtime.Apply2(eq12_1_0, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq13_4_2, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_6_4.V0, gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0))) && ((gopurs_runtime.Apply2(__local_var_3_1.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V7.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V7.P_nested.P_zArrayA)).IntVal) != (0))
						}
						__t_and_24 = __t_and_23
					}
					return gopurs_runtime.Bool(__t_and_24)
				}
			}
			{
				return gopurs_runtime.Bool((x_7.Type == 9 && x_7.IntVal == 2066233029) && ((y_8.Type == 9 && y_8.IntVal == 2066233029) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(eqArray2_5_3)), "eq"), func() gopurs_runtime.Value {
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_7.UnsafePtr).V0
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
					arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_8.UnsafePtr).V0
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

func Rebox_Main_1200068938_138441832(in *Constructor_Data_Tuple_Tuple[int64, []string]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = gopurs_runtime.StringArray(in.V1)
	return out
}

func Rebox_Main_131790935_3790796878(in *Constructor_Data_Eq_Eq[[]string]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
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
