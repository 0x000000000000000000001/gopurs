package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1408298119 = struct {
	P_nested GRec_Main_2562909917
}

type GRec_Main_2023679871 = struct {
	P_a           []string
	P_arrayIgnore []int64
	P_fIgnore     []int64
	P_fa          [][]string
	P_ignore      int64
	P_zArrayA     [][]string
}

type GRec_Main_2562909917 = struct {
	P_a           gopurs_runtime.Value
	P_arrayIgnore []int64
	P_fIgnore     gopurs_runtime.Value
	P_fa          gopurs_runtime.Value
	P_ignore      int64
	P_zArrayA     []gopurs_runtime.Value
}

type GRec_Main_2827508889 = struct {
	P_a           string
	P_arrayIgnore []int64
	P_fIgnore     []int64
	P_fa          []string
	P_ignore      int64
	P_zArrayA     []string
}

type GRec_Main_383962043 = struct {
	P_a           gopurs_runtime.Value
	P_arrayIgnore []int64
	P_fIgnore     gopurs_runtime.Value
	P_fa          gopurs_runtime.Value
	P_ignore      int64
	P_zArrayA     gopurs_runtime.Value
}

type GRec_Main_3952222277 = struct {
	P_nested GRec_Main_2023679871
}

type GRec_Main_419578083 = struct {
	P_nested GRec_Main_2827508889
}

func Get_Main_go__map() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

func Get_Main_foldl() gopurs_runtime.Value {
	return Get_Data_Foldable_foldlArray()
}

func Get_Main_foldr() gopurs_runtime.Value {
	return Get_Data_Foldable_foldrArray()
}

var cache_Main_foldMap gopurs_runtime.Value
var once_Main_foldMap sync.Once

func Get_Main_foldMap() gopurs_runtime.Value {
	once_Main_foldMap.Do(func() {
		cache_Main_foldMap = gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()).V0
	})
	return cache_Main_foldMap
}

var cache_Main_traverse gopurs_runtime.Value
var once_Main_traverse sync.Once

func Get_Main_traverse() gopurs_runtime.Value {
	once_Main_traverse.Do(func() {
		cache_Main_traverse = gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3
	})
	return cache_Main_traverse
}

func Get_Main_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_identity)
}

func Get_Main_conj() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolConj()
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

var cache_Main_eq1 gopurs_runtime.Value
var once_Main_eq1 sync.Once

func Get_Main_eq1() gopurs_runtime.Value {
	once_Main_eq1.Do(func() {
		cache_Main_eq1 = gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
	})
	return cache_Main_eq1
}

var cache_Main_pure gopurs_runtime.Value
var once_Main_pure sync.Once

func Get_Main_pure() gopurs_runtime.Value {
	once_Main_pure.Do(func() {
		cache_Main_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()).V1
	})
	return cache_Main_pure
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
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
		cache_Main_eqArray2 = func() gopurs_runtime.Value {
			var __local_var_0_1 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_0_1
			var __local_var_1_2 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_1_2
			var __local_var_2_3 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
			_ = __local_var_2_3
			var __local_var_3_4 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
			_ = __local_var_3_4
			__local_var_0_0 := func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_4, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_5, "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_3_4.V0, gopurs_runtime.RecordGet(ra_4, "arrayIgnore"), gopurs_runtime.RecordGet(rb_5, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_2_3.V0, gopurs_runtime.RecordGet(ra_4, "fIgnore"), gopurs_runtime.RecordGet(rb_5, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_1_2.V0, gopurs_runtime.RecordGet(ra_4, "fa"), gopurs_runtime.RecordGet(rb_5, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_4, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_5, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_0_1.V0, gopurs_runtime.RecordGet(ra_4, "zArrayA"), gopurs_runtime.RecordGet(rb_5, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_0_0(gopurs_runtime.RecordGet(ra_1, "nested"), gopurs_runtime.RecordGet(rb_2, "nested"))
			})))
		}()
	})
	return cache_Main_eqArray2
}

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

func Get_Main_M1__2269889115() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M1__2269889115(gopurs_runtime.BorrowStringArray(__eta_norm_1_0_box), func() [][]string {
			arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
			unboxed := make([][]string, len(arr))
			for i, v := range arr {
				unboxed[i] = gopurs_runtime.BorrowStringArray(v)
			}
			return unboxed
		}())
	})
}

func Get_Main_M1__203000413() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M1__203000413(__eta_norm_1_0_box.StrVal(), gopurs_runtime.BorrowStringArray(__eta_norm_0_1_box))
	})
}

func Get_Main_M2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal}))}
	})
}

func Get_Main_M2__1740217219() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M2__1740217219(__eta_norm_0_0_box.IntVal)
	})
}

func Get_Main_M2__371339077() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M2__371339077(__eta_norm_0_0_box.IntVal)
	})
}

func Get_Main_M3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_M3__295734917() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M3__295734917(func() [][]string {
			arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
			unboxed := make([][]string, len(arr))
			for i, v := range arr {
				unboxed[i] = gopurs_runtime.BorrowStringArray(v)
			}
			return unboxed
		}())
	})
}

func Get_Main_M3__1636493957() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M3__1636493957(gopurs_runtime.BorrowStringArray(__eta_norm_0_0_box))
	})
}

func Get_Main_M4() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, UnboxRec_Main_2562909917(value0)}))}
	})
}

var cache_Main_recordValue gopurs_runtime.Value
var once_Main_recordValue sync.Once

func Get_Main_recordValue() gopurs_runtime.Value {
	once_Main_recordValue.Do(func() {
		cache_Main_recordValue = BoxRec_Main_2827508889(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})
	})
	return cache_Main_recordValue
}

func Get_Main_M4__2325076973() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M4__2325076973(UnboxRec_Main_2827508889(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_recordValue_prime_ gopurs_runtime.Value
var once_Main_recordValue_prime_ sync.Once

func Get_Main_recordValue_prime_() gopurs_runtime.Value {
	once_Main_recordValue_prime_.Do(func() {
		cache_Main_recordValue_prime_ = BoxRec_Main_2023679871(GRec_Main_2023679871{[]string{"a"}, []int64{int64(2), int64(3)}, []int64{int64(4)}, [][]string{[]string{"b"}}, int64(1), [][]string{[]string{"c"}}})
	})
	return cache_Main_recordValue_prime_
}

func Get_Main_M4__968788746() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M4__968788746(UnboxRec_Main_2023679871(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_M5() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() struct {
			P_nested struct {
				P_a           gopurs_runtime.Value
				P_arrayIgnore []int64
				P_fIgnore     gopurs_runtime.Value
				P_fa          gopurs_runtime.Value
				P_ignore      int64
				P_zArrayA     []gopurs_runtime.Value
			}
		} {
			orig := value0
			_ = orig
			clone := struct {
				P_nested struct {
					P_a           gopurs_runtime.Value
					P_arrayIgnore []int64
					P_fIgnore     gopurs_runtime.Value
					P_fa          gopurs_runtime.Value
					P_ignore      int64
					P_zArrayA     []gopurs_runtime.Value
				}
			}{}
			clone.P_nested = UnboxRec_Main_2562909917(gopurs_runtime.RecordGet(orig, "nested"))
			return clone
		}()}))}
	})
}

func Get_Main_M5__3760928254() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M5__3760928254(func() struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		} {
			orig := __eta_norm_0_0_box
			_ = orig
			clone := struct {
				P_nested struct {
					P_a           string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          []string
					P_ignore      int64
					P_zArrayA     []string
				}
			}{}
			clone.P_nested = UnboxRec_Main_2827508889(gopurs_runtime.RecordGet(orig, "nested"))
			return clone
		}())
	})
}

func Get_Main_M5__957958846() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M5__957958846(func() struct {
			P_nested struct {
				P_a           []string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          [][]string
				P_ignore      int64
				P_zArrayA     [][]string
			}
		} {
			orig := __eta_norm_0_0_box
			_ = orig
			clone := struct {
				P_nested struct {
					P_a           []string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          [][]string
					P_ignore      int64
					P_zArrayA     [][]string
				}
			}{}
			clone.P_nested = UnboxRec_Main_2023679871(gopurs_runtime.RecordGet(orig, "nested"))
			return clone
		}())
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
									return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1, gopurs_runtime.UnboxIntArray(value2), gopurs_runtime.ArrayValues(value3), value4, value5, UnboxRec_Main_2562909917(value6), func() struct {
										P_nested struct {
											P_a           gopurs_runtime.Value
											P_arrayIgnore []int64
											P_fIgnore     gopurs_runtime.Value
											P_fa          gopurs_runtime.Value
											P_ignore      int64
											P_zArrayA     []gopurs_runtime.Value
										}
									} {
										orig := value7
										_ = orig
										clone := struct {
											P_nested struct {
												P_a           gopurs_runtime.Value
												P_arrayIgnore []int64
												P_fIgnore     gopurs_runtime.Value
												P_fa          gopurs_runtime.Value
												P_ignore      int64
												P_zArrayA     []gopurs_runtime.Value
											}
										}{}
										clone.P_nested = UnboxRec_Main_2562909917(gopurs_runtime.RecordGet(orig, "nested"))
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

func Get_Main_M6__2320656932() gopurs_runtime.Value {
	return gopurs_runtime.Func8(func(__eta_norm_7_0_box gopurs_runtime.Value, __eta_norm_6_1_box gopurs_runtime.Value, __eta_norm_5_2_box gopurs_runtime.Value, __eta_norm_4_3_box gopurs_runtime.Value, __eta_norm_3_4_box gopurs_runtime.Value, __eta_norm_2_5_box gopurs_runtime.Value, __eta_norm_1_unused_6_box gopurs_runtime.Value, __eta_norm_0_7_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M6__2320656932(__eta_norm_7_0_box.IntVal, __eta_norm_6_1_box.StrVal(), gopurs_runtime.UnboxIntArray(__eta_norm_5_2_box), gopurs_runtime.BorrowStringArray(__eta_norm_4_3_box), gopurs_runtime.BorrowStringArray(__eta_norm_3_4_box), gopurs_runtime.UnboxIntArray(__eta_norm_2_5_box), UnboxRec_Main_2827508889(__eta_norm_1_unused_6_box), func() struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		} {
			orig := __eta_norm_0_7_box
			_ = orig
			clone := struct {
				P_nested struct {
					P_a           string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          []string
					P_ignore      int64
					P_zArrayA     []string
				}
			}{}
			clone.P_nested = UnboxRec_Main_2827508889(gopurs_runtime.RecordGet(orig, "nested"))
			return clone
		}())
	})
}

func Get_Main_M6__2944987971() gopurs_runtime.Value {
	return gopurs_runtime.Func8(func(__eta_norm_7_0_box gopurs_runtime.Value, __eta_norm_6_1_box gopurs_runtime.Value, __eta_norm_5_2_box gopurs_runtime.Value, __eta_norm_4_3_box gopurs_runtime.Value, __eta_norm_3_4_box gopurs_runtime.Value, __eta_norm_2_5_box gopurs_runtime.Value, __eta_norm_1_unused_6_box gopurs_runtime.Value, __eta_norm_0_7_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M6__2944987971(__eta_norm_7_0_box.IntVal, gopurs_runtime.BorrowStringArray(__eta_norm_6_1_box), gopurs_runtime.UnboxIntArray(__eta_norm_5_2_box), func() [][]string {
			arr := gopurs_runtime.ArrayValues(__eta_norm_4_3_box)
			unboxed := make([][]string, len(arr))
			for i, v := range arr {
				unboxed[i] = gopurs_runtime.BorrowStringArray(v)
			}
			return unboxed
		}(), func() [][]string {
			arr := gopurs_runtime.ArrayValues(__eta_norm_3_4_box)
			unboxed := make([][]string, len(arr))
			for i, v := range arr {
				unboxed[i] = gopurs_runtime.BorrowStringArray(v)
			}
			return unboxed
		}(), gopurs_runtime.UnboxIntArray(__eta_norm_2_5_box), UnboxRec_Main_2023679871(__eta_norm_1_unused_6_box), func() struct {
			P_nested struct {
				P_a           []string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          [][]string
				P_ignore      int64
				P_zArrayA     [][]string
			}
		} {
			orig := __eta_norm_0_7_box
			_ = orig
			clone := struct {
				P_nested struct {
					P_a           []string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          [][]string
					P_ignore      int64
					P_zArrayA     [][]string
				}
			}{}
			clone.P_nested = UnboxRec_Main_2023679871(gopurs_runtime.RecordGet(orig, "nested"))
			return clone
		}())
	})
}

func Get_Main_M7() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_M7__3823227326() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M7__3823227326(func() [][]struct {
			P_nested struct {
				P_a           []string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          [][]string
				P_ignore      int64
				P_zArrayA     [][]string
			}
		} {
			arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
			unboxed := make([][]struct {
				P_nested struct {
					P_a           []string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          [][]string
					P_ignore      int64
					P_zArrayA     [][]string
				}
			}, len(arr))
			for i, v := range arr {
				unboxed[i] = func() []struct {
					P_nested struct {
						P_a           []string
						P_arrayIgnore []int64
						P_fIgnore     []int64
						P_fa          [][]string
						P_ignore      int64
						P_zArrayA     [][]string
					}
				} {
					arr := gopurs_runtime.ArrayValues(v)
					unboxed := make([]struct {
						P_nested struct {
							P_a           []string
							P_arrayIgnore []int64
							P_fIgnore     []int64
							P_fa          [][]string
							P_ignore      int64
							P_zArrayA     [][]string
						}
					}, len(arr))
					for i, v := range arr {
						unboxed[i] = func() struct {
							P_nested struct {
								P_a           []string
								P_arrayIgnore []int64
								P_fIgnore     []int64
								P_fa          [][]string
								P_ignore      int64
								P_zArrayA     [][]string
							}
						} {
							orig := v
							_ = orig
							clone := struct {
								P_nested struct {
									P_a           []string
									P_arrayIgnore []int64
									P_fIgnore     []int64
									P_fa          [][]string
									P_ignore      int64
									P_zArrayA     [][]string
								}
							}{}
							clone.P_nested = UnboxRec_Main_2023679871(gopurs_runtime.RecordGet(orig, "nested"))
							return clone
						}()
					}
					return unboxed
				}()
			}
			return unboxed
		}())
	})
}

func Get_Main_M7__392969726() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M7__392969726(func() [][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		} {
			arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
			unboxed := make([][]struct {
				P_nested struct {
					P_a           string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          []string
					P_ignore      int64
					P_zArrayA     []string
				}
			}, len(arr))
			for i, v := range arr {
				unboxed[i] = func() []struct {
					P_nested struct {
						P_a           string
						P_arrayIgnore []int64
						P_fIgnore     []int64
						P_fa          []string
						P_ignore      int64
						P_zArrayA     []string
					}
				} {
					arr := gopurs_runtime.ArrayValues(v)
					unboxed := make([]struct {
						P_nested struct {
							P_a           string
							P_arrayIgnore []int64
							P_fIgnore     []int64
							P_fa          []string
							P_ignore      int64
							P_zArrayA     []string
						}
					}, len(arr))
					for i, v := range arr {
						unboxed[i] = func() struct {
							P_nested struct {
								P_a           string
								P_arrayIgnore []int64
								P_fIgnore     []int64
								P_fa          []string
								P_ignore      int64
								P_zArrayA     []string
							}
						} {
							orig := v
							_ = orig
							clone := struct {
								P_nested struct {
									P_a           string
									P_arrayIgnore []int64
									P_fIgnore     []int64
									P_fa          []string
									P_ignore      int64
									P_zArrayA     []string
								}
							}{}
							clone.P_nested = UnboxRec_Main_2827508889(gopurs_runtime.RecordGet(orig, "nested"))
							return clone
						}()
					}
					return unboxed
				}()
			}
			return unboxed
		}())
	})
}

func Get_Main_functorM() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_functorM)
}

func Get_Main_foldableM() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_foldableM)
}

func Get_Main_traversableM() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_traversableM)
}

var cache_Main_traversableM1 gopurs_runtime.Value
var once_Main_traversableM1 sync.Once

func Get_Main_traversableM1() gopurs_runtime.Value {
	once_Main_traversableM1.Do(func() {
		cache_Main_traversableM1 = Call_Main_traversableM(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main_traversableM1
}

func Get_Main_eqM() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_eqM)
}

var cache_Main_eq2 gopurs_runtime.Value
var once_Main_eq2 sync.Once

func Get_Main_eq2() gopurs_runtime.Value {
	once_Main_eq2.Do(func() {
		cache_Main_eq2 = gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_2(), Get_Main___cached_dict_3(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq")
	})
	return cache_Main_eq2
}

func Get_Main_traverseStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictTraversable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_traverseStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](dictTraversable_0_box))
	})
}

func Get_Main_traverseStr__1943754004() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__1943754004(__eta0_0_box))
	})
}

func Get_Main_traverseStr1() gopurs_runtime.Value {
	return Get_Main_traverseStr__1943754004()
}

func Get_Main_sequenceStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictTraversable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sequenceStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](dictTraversable_0_box))
	})
}

func Get_Main_sequenceStr__258014610() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__258014610(__eta0_0_box))
	})
}

func Get_Main_sequenceStr1() gopurs_runtime.Value {
	return Get_Main_sequenceStr__258014610()
}

var cache_Main_m7_prime_ gopurs_runtime.Value
var once_Main_m7_prime_ sync.Once

func Get_Main_m7_prime_() gopurs_runtime.Value {
	once_Main_m7_prime_.Do(func() {
		cache_Main_m7_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
			arr := [][]struct {
				P_nested struct {
					P_a           []string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          [][]string
					P_ignore      int64
					P_zArrayA     [][]string
				}
			}{[]struct {
				P_nested struct {
					P_a           []string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          [][]string
					P_ignore      int64
					P_zArrayA     [][]string
				}
			}{struct {
				P_nested struct {
					P_a           []string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          [][]string
					P_ignore      int64
					P_zArrayA     [][]string
				}
			}{UnboxRec_Main_2023679871(Get_Main_recordValue_prime_())}}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					arr := v
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						boxed[i] = func() gopurs_runtime.Value {
							orig := v
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2023679871(orig.P_nested))
						}()
					}
					return gopurs_runtime.Array(boxed)
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()}))}
	})
	return cache_Main_m7_prime_
}

var cache_Main_m7 gopurs_runtime.Value
var once_Main_m7 sync.Once

func Get_Main_m7() gopurs_runtime.Value {
	once_Main_m7.Do(func() {
		cache_Main_m7 = gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
			arr := [][]struct {
				P_nested struct {
					P_a           string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          []string
					P_ignore      int64
					P_zArrayA     []string
				}
			}{[]struct {
				P_nested struct {
					P_a           string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          []string
					P_ignore      int64
					P_zArrayA     []string
				}
			}{struct {
				P_nested struct {
					P_a           string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          []string
					P_ignore      int64
					P_zArrayA     []string
				}
			}{UnboxRec_Main_2827508889(Get_Main_recordValue())}}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					arr := v
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						boxed[i] = func() gopurs_runtime.Value {
							orig := v
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2827508889(orig.P_nested))
						}()
					}
					return gopurs_runtime.Array(boxed)
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()}))}
	})
	return cache_Main_m7
}

var cache_Main_m6_prime_ gopurs_runtime.Value
var once_Main_m6_prime_ sync.Once

func Get_Main_m6_prime_() gopurs_runtime.Value {
	once_Main_m6_prime_.Do(func() {
		cache_Main_m6_prime_ = Call_Main_M6__2944987971(int64(1), []string{"a"}, []int64{}, [][]string{[]string{"b"}}, [][]string{[]string{"c"}}, []int64{}, struct {
			P_a           []string
			P_arrayIgnore []int64
			P_fIgnore     []int64
			P_fa          [][]string
			P_ignore      int64
			P_zArrayA     [][]string
		}{}, GRec_Main_3952222277{UnboxRec_Main_2023679871(Get_Main_recordValue_prime_())})
	})
	return cache_Main_m6_prime_
}

var cache_Main_m6 gopurs_runtime.Value
var once_Main_m6 sync.Once

func Get_Main_m6() gopurs_runtime.Value {
	once_Main_m6.Do(func() {
		cache_Main_m6 = Call_Main_M6__2320656932(int64(1), "a", []int64{}, []string{"b"}, []string{"c"}, []int64{}, struct {
			P_a           string
			P_arrayIgnore []int64
			P_fIgnore     []int64
			P_fa          []string
			P_ignore      int64
			P_zArrayA     []string
		}{}, GRec_Main_419578083{UnboxRec_Main_2827508889(Get_Main_recordValue())})
	})
	return cache_Main_m6
}

var cache_Main_m5_prime_ gopurs_runtime.Value
var once_Main_m5_prime_ sync.Once

func Get_Main_m5_prime_() gopurs_runtime.Value {
	once_Main_m5_prime_.Do(func() {
		cache_Main_m5_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1408298119{func(record GRec_Main_2023679871) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.StringArray(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), func() gopurs_runtime.Value {
				arr := record.P_fa
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}(), record.P_ignore, gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
				arr := record.P_zArrayA
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}())}
		}(UnboxRec_Main_2023679871(Get_Main_recordValue_prime_()))}}))}
	})
	return cache_Main_m5_prime_
}

var cache_Main_m5 gopurs_runtime.Value
var once_Main_m5 sync.Once

func Get_Main_m5() gopurs_runtime.Value {
	once_Main_m5.Do(func() {
		cache_Main_m5 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1408298119{func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}}))}
	})
	return cache_Main_m5
}

var cache_Main_m4_prime_ gopurs_runtime.Value
var once_Main_m4_prime_ sync.Once

func Get_Main_m4_prime_() gopurs_runtime.Value {
	once_Main_m4_prime_.Do(func() {
		cache_Main_m4_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2023679871) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.StringArray(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), func() gopurs_runtime.Value {
				arr := record.P_fa
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}(), record.P_ignore, gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
				arr := record.P_zArrayA
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}())}
		}(UnboxRec_Main_2023679871(Get_Main_recordValue_prime_()))}))}
	})
	return cache_Main_m4_prime_
}

var cache_Main_m4 gopurs_runtime.Value
var once_Main_m4 sync.Once

func Get_Main_m4() gopurs_runtime.Value {
	once_Main_m4.Do(func() {
		cache_Main_m4 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}
	})
	return cache_Main_m4
}

var cache_Main_m3_prime_ gopurs_runtime.Value
var once_Main_m3_prime_ sync.Once

func Get_Main_m3_prime_() gopurs_runtime.Value {
	once_Main_m3_prime_.Do(func() {
		cache_Main_m3_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
			arr := [][]string{[]string{"a"}, []string{"b"}, []string{"c"}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.StringArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()}))}
	})
	return cache_Main_m3_prime_
}

var cache_Main_m3 gopurs_runtime.Value
var once_Main_m3 sync.Once

func Get_Main_m3() gopurs_runtime.Value {
	once_Main_m3.Do(func() {
		cache_Main_m3 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray([]string{"a", "b", "c"})}))}
	})
	return cache_Main_m3
}

var cache_Main_m2_prime_ gopurs_runtime.Value
var once_Main_m2_prime_ sync.Once

func Get_Main_m2_prime_() gopurs_runtime.Value {
	once_Main_m2_prime_.Do(func() {
		cache_Main_m2_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}
	})
	return cache_Main_m2_prime_
}

var cache_Main_m2 gopurs_runtime.Value
var once_Main_m2 sync.Once

func Get_Main_m2() gopurs_runtime.Value {
	once_Main_m2.Do(func() {
		cache_Main_m2 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}
	})
	return cache_Main_m2
}

var cache_Main_m1_prime_ gopurs_runtime.Value
var once_Main_m1_prime_ sync.Once

func Get_Main_m1_prime_() gopurs_runtime.Value {
	once_Main_m1_prime_.Do(func() {
		cache_Main_m1_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray([]string{"a"}), gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
			arr := [][]string{[]string{"b"}, []string{"c"}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.StringArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}())}))}
	})
	return cache_Main_m1_prime_
}

var cache_Main_m1 gopurs_runtime.Value
var once_Main_m1 sync.Once

func Get_Main_m1() gopurs_runtime.Value {
	once_Main_m1.Do(func() {
		cache_Main_m1 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("a", 1), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"b", "c"}))}))}
	})
	return cache_Main_m1
}

var cache_Main_m0_prime_ gopurs_runtime.Value
var once_Main_m0_prime_ sync.Once

func Get_Main_m0_prime_() gopurs_runtime.Value {
	once_Main_m0_prime_.Do(func() {
		cache_Main_m0_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_m0_prime_
}

var cache_Main_m0 gopurs_runtime.Value
var once_Main_m0 sync.Once

func Get_Main_m0() gopurs_runtime.Value {
	once_Main_m0.Do(func() {
		cache_Main_m0 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_m0
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m0", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_4(), Get_Main___cached_dict_5(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__1943754004(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})).IntVal) != (0)))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		__local_var_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m1", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_6(), Get_Main___cached_dict_7(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__1943754004(Get_Main_m1())), gopurs_runtime.Array1(Get_Main_m1())).IntVal) != (0)))
		_dollar___unused_3_3 := gopurs_runtime.Apply(__local_var_2_2, gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		__local_var_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m2", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_8(), Get_Main___cached_dict_9(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__1943754004(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))})), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))})).IntVal) != (0)))
		_dollar___unused_5_5 := gopurs_runtime.Apply(__local_var_4_4, gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		__local_var_6_6 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m3", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_10(), Get_Main___cached_dict_11(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__1943754004(Get_Main_m3())), gopurs_runtime.Array1(Get_Main_m3())).IntVal) != (0)))
		_dollar___unused_7_7 := gopurs_runtime.Apply(__local_var_6_6, gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		__local_var_8_8 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m4", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_12(), Get_Main___cached_dict_13(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__1943754004(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))})), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))})).IntVal) != (0)))
		_dollar___unused_9_9 := gopurs_runtime.Apply(__local_var_8_8, gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		__local_var_10_10 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m5", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_14(), Get_Main___cached_dict_15(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__1943754004(Get_Main_m5())), gopurs_runtime.Array1(Get_Main_m5())).IntVal) != (0)))
		_dollar___unused_11_11 := gopurs_runtime.Apply(__local_var_10_10, gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		__local_var_12_12 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m6", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_16(), Get_Main___cached_dict_17(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__1943754004(Get_Main_m6())), gopurs_runtime.Array1(Get_Main_m6())).IntVal) != (0)))
		_dollar___unused_13_13 := gopurs_runtime.Apply(__local_var_12_12, gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		__local_var_14_14 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m7", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_18(), Get_Main___cached_dict_19(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__1943754004(Get_Main_m7())), gopurs_runtime.Array1(Get_Main_m7())).IntVal) != (0)))
		_dollar___unused_15_15 := gopurs_runtime.Apply(__local_var_14_14, gopurs_runtime.Value{})
		_ = _dollar___unused_15_15
		__local_var_16_16 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m0", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_20(), Get_Main___cached_dict_21(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__258014610(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})).IntVal) != (0)))
		_dollar___unused_17_17 := gopurs_runtime.Apply(__local_var_16_16, gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		__local_var_18_18 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m1", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_22(), Get_Main___cached_dict_23(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__258014610(Get_Main_m1_prime_())), gopurs_runtime.Array1(Get_Main_m1())).IntVal) != (0)))
		_dollar___unused_19_19 := gopurs_runtime.Apply(__local_var_18_18, gopurs_runtime.Value{})
		_ = _dollar___unused_19_19
		__local_var_20_20 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m2", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_24(), Get_Main___cached_dict_25(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__258014610(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))})), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))})).IntVal) != (0)))
		_dollar___unused_21_21 := gopurs_runtime.Apply(__local_var_20_20, gopurs_runtime.Value{})
		_ = _dollar___unused_21_21
		__local_var_22_22 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m3", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_26(), Get_Main___cached_dict_27(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__258014610(Get_Main_m3_prime_())), gopurs_runtime.Array1(Get_Main_m3())).IntVal) != (0)))
		_dollar___unused_23_23 := gopurs_runtime.Apply(__local_var_22_22, gopurs_runtime.Value{})
		_ = _dollar___unused_23_23
		__local_var_24_24 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m4", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_28(), Get_Main___cached_dict_29(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__258014610(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2023679871) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.StringArray(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), func() gopurs_runtime.Value {
				arr := record.P_fa
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}(), record.P_ignore, gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
				arr := record.P_zArrayA
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}())}
		}(UnboxRec_Main_2023679871(Get_Main_recordValue_prime_()))}))})), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))})).IntVal) != (0)))
		_dollar___unused_25_25 := gopurs_runtime.Apply(__local_var_24_24, gopurs_runtime.Value{})
		_ = _dollar___unused_25_25
		__local_var_26_26 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m5", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_30(), Get_Main___cached_dict_31(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__258014610(Get_Main_m5_prime_())), gopurs_runtime.Array1(Get_Main_m5())).IntVal) != (0)))
		_dollar___unused_27_27 := gopurs_runtime.Apply(__local_var_26_26, gopurs_runtime.Value{})
		_ = _dollar___unused_27_27
		__local_var_28_28 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m6", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_32(), Get_Main___cached_dict_33(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__258014610(Get_Main_m6_prime_())), gopurs_runtime.Array1(Get_Main_m6())).IntVal) != (0)))
		_dollar___unused_29_29 := gopurs_runtime.Apply(__local_var_28_28, gopurs_runtime.Value{})
		_ = _dollar___unused_29_29
		__local_var_30_30 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m7", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Apply3(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}), Get_Main___cached_dict_34(), Get_Main___cached_dict_35(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__258014610(Get_Main_m7_prime_())), gopurs_runtime.Array1(Get_Main_m7())).IntVal) != (0)))
		_dollar___unused_31_31 := gopurs_runtime.Apply(__local_var_30_30, gopurs_runtime.Value{})
		_ = _dollar___unused_31_31
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = func() gopurs_runtime.Value {
			__local_var_0_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_1_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_2_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_3_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_0_0 := func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_4, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_5, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_4, "eq"), gopurs_runtime.RecordGet(ra_4, "arrayIgnore"), gopurs_runtime.RecordGet(rb_5, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_3, "eq"), gopurs_runtime.RecordGet(ra_4, "fIgnore"), gopurs_runtime.RecordGet(rb_5, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_2, "eq"), gopurs_runtime.RecordGet(ra_4, "fa"), gopurs_runtime.RecordGet(rb_5, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_4, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_5, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_0_1, "eq"), gopurs_runtime.RecordGet(ra_4, "zArrayA"), gopurs_runtime.RecordGet(rb_5, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_0_0(gopurs_runtime.RecordGet(ra_1, "nested"), gopurs_runtime.RecordGet(rb_2, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = func() gopurs_runtime.Value {
			__local_var_0_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_1_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_2_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_3_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_0_0 := func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_4, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_5, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_4, "eq"), gopurs_runtime.RecordGet(ra_4, "arrayIgnore"), gopurs_runtime.RecordGet(rb_5, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_3, "eq"), gopurs_runtime.RecordGet(ra_4, "fIgnore"), gopurs_runtime.RecordGet(rb_5, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_2, "eq"), gopurs_runtime.RecordGet(ra_4, "fa"), gopurs_runtime.RecordGet(rb_5, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_4, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_5, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_0_1, "eq"), gopurs_runtime.RecordGet(ra_4, "zArrayA"), gopurs_runtime.RecordGet(rb_5, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_0_0(gopurs_runtime.RecordGet(ra_1, "nested"), gopurs_runtime.RecordGet(rb_2, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = func() gopurs_runtime.Value {
			__local_var_0_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_1_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_2_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_3_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_0_0 := func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_4, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_5, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_4, "eq"), gopurs_runtime.RecordGet(ra_4, "arrayIgnore"), gopurs_runtime.RecordGet(rb_5, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_3, "eq"), gopurs_runtime.RecordGet(ra_4, "fIgnore"), gopurs_runtime.RecordGet(rb_5, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_2, "eq"), gopurs_runtime.RecordGet(ra_4, "fa"), gopurs_runtime.RecordGet(rb_5, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_4, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_5, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_0_1, "eq"), gopurs_runtime.RecordGet(ra_4, "zArrayA"), gopurs_runtime.RecordGet(rb_5, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_0_0(gopurs_runtime.RecordGet(ra_1, "nested"), gopurs_runtime.RecordGet(rb_2, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = func() gopurs_runtime.Value {
			__local_var_0_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_1_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_2_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_3_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_0_0 := func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_4, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_5, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_4, "eq"), gopurs_runtime.RecordGet(ra_4, "arrayIgnore"), gopurs_runtime.RecordGet(rb_5, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_3, "eq"), gopurs_runtime.RecordGet(ra_4, "fIgnore"), gopurs_runtime.RecordGet(rb_5, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_2, "eq"), gopurs_runtime.RecordGet(ra_4, "fa"), gopurs_runtime.RecordGet(rb_5, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_4, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_5, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_0_1, "eq"), gopurs_runtime.RecordGet(ra_4, "zArrayA"), gopurs_runtime.RecordGet(rb_5, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_0_0(gopurs_runtime.RecordGet(ra_1, "nested"), gopurs_runtime.RecordGet(rb_2, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = func() gopurs_runtime.Value {
			__local_var_2_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_3_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_4_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_5_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_2_0 := func(ra_6 gopurs_runtime.Value, rb_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_6, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_7, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_4, "eq"), gopurs_runtime.RecordGet(ra_6, "arrayIgnore"), gopurs_runtime.RecordGet(rb_7, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_4_3, "eq"), gopurs_runtime.RecordGet(ra_6, "fIgnore"), gopurs_runtime.RecordGet(rb_7, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_2, "eq"), gopurs_runtime.RecordGet(ra_6, "fa"), gopurs_runtime.RecordGet(rb_7, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_6, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_7, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_1, "eq"), gopurs_runtime.RecordGet(ra_6, "zArrayA"), gopurs_runtime.RecordGet(rb_7, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_3 gopurs_runtime.Value, rb_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_2_0(gopurs_runtime.RecordGet(ra_3, "nested"), gopurs_runtime.RecordGet(rb_4, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_6
}

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = func() gopurs_runtime.Value {
			__local_var_2_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_3_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_4_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_5_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_2_0 := func(ra_6 gopurs_runtime.Value, rb_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_6, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_7, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_4, "eq"), gopurs_runtime.RecordGet(ra_6, "arrayIgnore"), gopurs_runtime.RecordGet(rb_7, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_4_3, "eq"), gopurs_runtime.RecordGet(ra_6, "fIgnore"), gopurs_runtime.RecordGet(rb_7, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_2, "eq"), gopurs_runtime.RecordGet(ra_6, "fa"), gopurs_runtime.RecordGet(rb_7, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_6, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_7, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_1, "eq"), gopurs_runtime.RecordGet(ra_6, "zArrayA"), gopurs_runtime.RecordGet(rb_7, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_3 gopurs_runtime.Value, rb_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_2_0(gopurs_runtime.RecordGet(ra_3, "nested"), gopurs_runtime.RecordGet(rb_4, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_7
}

var cache_Main___cached_dict_8 gopurs_runtime.Value
var once_Main___cached_dict_8 sync.Once

func Get_Main___cached_dict_8() gopurs_runtime.Value {
	once_Main___cached_dict_8.Do(func() {
		cache_Main___cached_dict_8 = func() gopurs_runtime.Value {
			__local_var_4_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_5_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_6_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_7_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_4_0 := func(ra_8 gopurs_runtime.Value, rb_9 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_8, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_9, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_4, "eq"), gopurs_runtime.RecordGet(ra_8, "arrayIgnore"), gopurs_runtime.RecordGet(rb_9, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_3, "eq"), gopurs_runtime.RecordGet(ra_8, "fIgnore"), gopurs_runtime.RecordGet(rb_9, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_2, "eq"), gopurs_runtime.RecordGet(ra_8, "fa"), gopurs_runtime.RecordGet(rb_9, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_8, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_9, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_4_1, "eq"), gopurs_runtime.RecordGet(ra_8, "zArrayA"), gopurs_runtime.RecordGet(rb_9, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_5 gopurs_runtime.Value, rb_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_4_0(gopurs_runtime.RecordGet(ra_5, "nested"), gopurs_runtime.RecordGet(rb_6, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_8
}

var cache_Main___cached_dict_9 gopurs_runtime.Value
var once_Main___cached_dict_9 sync.Once

func Get_Main___cached_dict_9() gopurs_runtime.Value {
	once_Main___cached_dict_9.Do(func() {
		cache_Main___cached_dict_9 = func() gopurs_runtime.Value {
			__local_var_4_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_5_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_6_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_7_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_4_0 := func(ra_8 gopurs_runtime.Value, rb_9 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_8, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_9, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_4, "eq"), gopurs_runtime.RecordGet(ra_8, "arrayIgnore"), gopurs_runtime.RecordGet(rb_9, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_3, "eq"), gopurs_runtime.RecordGet(ra_8, "fIgnore"), gopurs_runtime.RecordGet(rb_9, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_2, "eq"), gopurs_runtime.RecordGet(ra_8, "fa"), gopurs_runtime.RecordGet(rb_9, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_8, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_9, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_4_1, "eq"), gopurs_runtime.RecordGet(ra_8, "zArrayA"), gopurs_runtime.RecordGet(rb_9, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_5 gopurs_runtime.Value, rb_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_4_0(gopurs_runtime.RecordGet(ra_5, "nested"), gopurs_runtime.RecordGet(rb_6, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_9
}

var cache_Main___cached_dict_10 gopurs_runtime.Value
var once_Main___cached_dict_10 sync.Once

func Get_Main___cached_dict_10() gopurs_runtime.Value {
	once_Main___cached_dict_10.Do(func() {
		cache_Main___cached_dict_10 = func() gopurs_runtime.Value {
			__local_var_6_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_7_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_8_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_9_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_6_0 := func(ra_10 gopurs_runtime.Value, rb_11 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_10, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_11, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_9_4, "eq"), gopurs_runtime.RecordGet(ra_10, "arrayIgnore"), gopurs_runtime.RecordGet(rb_11, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_8_3, "eq"), gopurs_runtime.RecordGet(ra_10, "fIgnore"), gopurs_runtime.RecordGet(rb_11, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_2, "eq"), gopurs_runtime.RecordGet(ra_10, "fa"), gopurs_runtime.RecordGet(rb_11, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_10, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_11, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_1, "eq"), gopurs_runtime.RecordGet(ra_10, "zArrayA"), gopurs_runtime.RecordGet(rb_11, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_7 gopurs_runtime.Value, rb_8 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_6_0(gopurs_runtime.RecordGet(ra_7, "nested"), gopurs_runtime.RecordGet(rb_8, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_10
}

var cache_Main___cached_dict_11 gopurs_runtime.Value
var once_Main___cached_dict_11 sync.Once

func Get_Main___cached_dict_11() gopurs_runtime.Value {
	once_Main___cached_dict_11.Do(func() {
		cache_Main___cached_dict_11 = func() gopurs_runtime.Value {
			__local_var_6_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_7_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_8_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_9_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_6_0 := func(ra_10 gopurs_runtime.Value, rb_11 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_10, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_11, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_9_4, "eq"), gopurs_runtime.RecordGet(ra_10, "arrayIgnore"), gopurs_runtime.RecordGet(rb_11, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_8_3, "eq"), gopurs_runtime.RecordGet(ra_10, "fIgnore"), gopurs_runtime.RecordGet(rb_11, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_2, "eq"), gopurs_runtime.RecordGet(ra_10, "fa"), gopurs_runtime.RecordGet(rb_11, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_10, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_11, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_1, "eq"), gopurs_runtime.RecordGet(ra_10, "zArrayA"), gopurs_runtime.RecordGet(rb_11, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_7 gopurs_runtime.Value, rb_8 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_6_0(gopurs_runtime.RecordGet(ra_7, "nested"), gopurs_runtime.RecordGet(rb_8, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_11
}

var cache_Main___cached_dict_12 gopurs_runtime.Value
var once_Main___cached_dict_12 sync.Once

func Get_Main___cached_dict_12() gopurs_runtime.Value {
	once_Main___cached_dict_12.Do(func() {
		cache_Main___cached_dict_12 = func() gopurs_runtime.Value {
			__local_var_8_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_9_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_10_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_11_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_8_0 := func(ra_12 gopurs_runtime.Value, rb_13 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_12, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_13, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_11_4, "eq"), gopurs_runtime.RecordGet(ra_12, "arrayIgnore"), gopurs_runtime.RecordGet(rb_13, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_10_3, "eq"), gopurs_runtime.RecordGet(ra_12, "fIgnore"), gopurs_runtime.RecordGet(rb_13, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_9_2, "eq"), gopurs_runtime.RecordGet(ra_12, "fa"), gopurs_runtime.RecordGet(rb_13, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_12, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_13, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_8_1, "eq"), gopurs_runtime.RecordGet(ra_12, "zArrayA"), gopurs_runtime.RecordGet(rb_13, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_9 gopurs_runtime.Value, rb_10 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_8_0(gopurs_runtime.RecordGet(ra_9, "nested"), gopurs_runtime.RecordGet(rb_10, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_12
}

var cache_Main___cached_dict_13 gopurs_runtime.Value
var once_Main___cached_dict_13 sync.Once

func Get_Main___cached_dict_13() gopurs_runtime.Value {
	once_Main___cached_dict_13.Do(func() {
		cache_Main___cached_dict_13 = func() gopurs_runtime.Value {
			__local_var_8_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_9_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_10_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_11_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_8_0 := func(ra_12 gopurs_runtime.Value, rb_13 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_12, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_13, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_11_4, "eq"), gopurs_runtime.RecordGet(ra_12, "arrayIgnore"), gopurs_runtime.RecordGet(rb_13, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_10_3, "eq"), gopurs_runtime.RecordGet(ra_12, "fIgnore"), gopurs_runtime.RecordGet(rb_13, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_9_2, "eq"), gopurs_runtime.RecordGet(ra_12, "fa"), gopurs_runtime.RecordGet(rb_13, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_12, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_13, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_8_1, "eq"), gopurs_runtime.RecordGet(ra_12, "zArrayA"), gopurs_runtime.RecordGet(rb_13, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_9 gopurs_runtime.Value, rb_10 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_8_0(gopurs_runtime.RecordGet(ra_9, "nested"), gopurs_runtime.RecordGet(rb_10, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_13
}

var cache_Main___cached_dict_14 gopurs_runtime.Value
var once_Main___cached_dict_14 sync.Once

func Get_Main___cached_dict_14() gopurs_runtime.Value {
	once_Main___cached_dict_14.Do(func() {
		cache_Main___cached_dict_14 = func() gopurs_runtime.Value {
			__local_var_10_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_11_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_12_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_13_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_10_0 := func(ra_14 gopurs_runtime.Value, rb_15 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_14, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_15, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_13_4, "eq"), gopurs_runtime.RecordGet(ra_14, "arrayIgnore"), gopurs_runtime.RecordGet(rb_15, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_12_3, "eq"), gopurs_runtime.RecordGet(ra_14, "fIgnore"), gopurs_runtime.RecordGet(rb_15, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_11_2, "eq"), gopurs_runtime.RecordGet(ra_14, "fa"), gopurs_runtime.RecordGet(rb_15, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_14, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_15, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_10_1, "eq"), gopurs_runtime.RecordGet(ra_14, "zArrayA"), gopurs_runtime.RecordGet(rb_15, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_11 gopurs_runtime.Value, rb_12 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_10_0(gopurs_runtime.RecordGet(ra_11, "nested"), gopurs_runtime.RecordGet(rb_12, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_14
}

var cache_Main___cached_dict_15 gopurs_runtime.Value
var once_Main___cached_dict_15 sync.Once

func Get_Main___cached_dict_15() gopurs_runtime.Value {
	once_Main___cached_dict_15.Do(func() {
		cache_Main___cached_dict_15 = func() gopurs_runtime.Value {
			__local_var_10_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_11_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_12_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_13_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_10_0 := func(ra_14 gopurs_runtime.Value, rb_15 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_14, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_15, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_13_4, "eq"), gopurs_runtime.RecordGet(ra_14, "arrayIgnore"), gopurs_runtime.RecordGet(rb_15, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_12_3, "eq"), gopurs_runtime.RecordGet(ra_14, "fIgnore"), gopurs_runtime.RecordGet(rb_15, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_11_2, "eq"), gopurs_runtime.RecordGet(ra_14, "fa"), gopurs_runtime.RecordGet(rb_15, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_14, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_15, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_10_1, "eq"), gopurs_runtime.RecordGet(ra_14, "zArrayA"), gopurs_runtime.RecordGet(rb_15, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_11 gopurs_runtime.Value, rb_12 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_10_0(gopurs_runtime.RecordGet(ra_11, "nested"), gopurs_runtime.RecordGet(rb_12, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_15
}

var cache_Main___cached_dict_16 gopurs_runtime.Value
var once_Main___cached_dict_16 sync.Once

func Get_Main___cached_dict_16() gopurs_runtime.Value {
	once_Main___cached_dict_16.Do(func() {
		cache_Main___cached_dict_16 = func() gopurs_runtime.Value {
			__local_var_12_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_13_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_14_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_15_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_12_0 := func(ra_16 gopurs_runtime.Value, rb_17 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_16, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_17, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_15_4, "eq"), gopurs_runtime.RecordGet(ra_16, "arrayIgnore"), gopurs_runtime.RecordGet(rb_17, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_14_3, "eq"), gopurs_runtime.RecordGet(ra_16, "fIgnore"), gopurs_runtime.RecordGet(rb_17, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_13_2, "eq"), gopurs_runtime.RecordGet(ra_16, "fa"), gopurs_runtime.RecordGet(rb_17, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_16, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_17, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_12_1, "eq"), gopurs_runtime.RecordGet(ra_16, "zArrayA"), gopurs_runtime.RecordGet(rb_17, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_13 gopurs_runtime.Value, rb_14 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_12_0(gopurs_runtime.RecordGet(ra_13, "nested"), gopurs_runtime.RecordGet(rb_14, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_16
}

var cache_Main___cached_dict_17 gopurs_runtime.Value
var once_Main___cached_dict_17 sync.Once

func Get_Main___cached_dict_17() gopurs_runtime.Value {
	once_Main___cached_dict_17.Do(func() {
		cache_Main___cached_dict_17 = func() gopurs_runtime.Value {
			__local_var_12_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_13_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_14_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_15_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_12_0 := func(ra_16 gopurs_runtime.Value, rb_17 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_16, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_17, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_15_4, "eq"), gopurs_runtime.RecordGet(ra_16, "arrayIgnore"), gopurs_runtime.RecordGet(rb_17, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_14_3, "eq"), gopurs_runtime.RecordGet(ra_16, "fIgnore"), gopurs_runtime.RecordGet(rb_17, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_13_2, "eq"), gopurs_runtime.RecordGet(ra_16, "fa"), gopurs_runtime.RecordGet(rb_17, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_16, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_17, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_12_1, "eq"), gopurs_runtime.RecordGet(ra_16, "zArrayA"), gopurs_runtime.RecordGet(rb_17, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_13 gopurs_runtime.Value, rb_14 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_12_0(gopurs_runtime.RecordGet(ra_13, "nested"), gopurs_runtime.RecordGet(rb_14, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_17
}

var cache_Main___cached_dict_18 gopurs_runtime.Value
var once_Main___cached_dict_18 sync.Once

func Get_Main___cached_dict_18() gopurs_runtime.Value {
	once_Main___cached_dict_18.Do(func() {
		cache_Main___cached_dict_18 = func() gopurs_runtime.Value {
			__local_var_14_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_15_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_16_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_17_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_14_0 := func(ra_18 gopurs_runtime.Value, rb_19 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_18, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_19, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_17_4, "eq"), gopurs_runtime.RecordGet(ra_18, "arrayIgnore"), gopurs_runtime.RecordGet(rb_19, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_16_3, "eq"), gopurs_runtime.RecordGet(ra_18, "fIgnore"), gopurs_runtime.RecordGet(rb_19, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_15_2, "eq"), gopurs_runtime.RecordGet(ra_18, "fa"), gopurs_runtime.RecordGet(rb_19, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_18, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_19, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_14_1, "eq"), gopurs_runtime.RecordGet(ra_18, "zArrayA"), gopurs_runtime.RecordGet(rb_19, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_15 gopurs_runtime.Value, rb_16 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_14_0(gopurs_runtime.RecordGet(ra_15, "nested"), gopurs_runtime.RecordGet(rb_16, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_18
}

var cache_Main___cached_dict_19 gopurs_runtime.Value
var once_Main___cached_dict_19 sync.Once

func Get_Main___cached_dict_19() gopurs_runtime.Value {
	once_Main___cached_dict_19.Do(func() {
		cache_Main___cached_dict_19 = func() gopurs_runtime.Value {
			__local_var_14_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_15_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_16_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_17_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_14_0 := func(ra_18 gopurs_runtime.Value, rb_19 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_18, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_19, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_17_4, "eq"), gopurs_runtime.RecordGet(ra_18, "arrayIgnore"), gopurs_runtime.RecordGet(rb_19, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_16_3, "eq"), gopurs_runtime.RecordGet(ra_18, "fIgnore"), gopurs_runtime.RecordGet(rb_19, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_15_2, "eq"), gopurs_runtime.RecordGet(ra_18, "fa"), gopurs_runtime.RecordGet(rb_19, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_18, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_19, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_14_1, "eq"), gopurs_runtime.RecordGet(ra_18, "zArrayA"), gopurs_runtime.RecordGet(rb_19, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_15 gopurs_runtime.Value, rb_16 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_14_0(gopurs_runtime.RecordGet(ra_15, "nested"), gopurs_runtime.RecordGet(rb_16, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_19
}

var cache_Main___cached_dict_20 gopurs_runtime.Value
var once_Main___cached_dict_20 sync.Once

func Get_Main___cached_dict_20() gopurs_runtime.Value {
	once_Main___cached_dict_20.Do(func() {
		cache_Main___cached_dict_20 = func() gopurs_runtime.Value {
			__local_var_16_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_17_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_18_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_19_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_16_0 := func(ra_20 gopurs_runtime.Value, rb_21 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_20, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_21, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_19_4, "eq"), gopurs_runtime.RecordGet(ra_20, "arrayIgnore"), gopurs_runtime.RecordGet(rb_21, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_18_3, "eq"), gopurs_runtime.RecordGet(ra_20, "fIgnore"), gopurs_runtime.RecordGet(rb_21, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_17_2, "eq"), gopurs_runtime.RecordGet(ra_20, "fa"), gopurs_runtime.RecordGet(rb_21, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_20, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_21, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_16_1, "eq"), gopurs_runtime.RecordGet(ra_20, "zArrayA"), gopurs_runtime.RecordGet(rb_21, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_17 gopurs_runtime.Value, rb_18 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_16_0(gopurs_runtime.RecordGet(ra_17, "nested"), gopurs_runtime.RecordGet(rb_18, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_20
}

var cache_Main___cached_dict_21 gopurs_runtime.Value
var once_Main___cached_dict_21 sync.Once

func Get_Main___cached_dict_21() gopurs_runtime.Value {
	once_Main___cached_dict_21.Do(func() {
		cache_Main___cached_dict_21 = func() gopurs_runtime.Value {
			__local_var_16_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_17_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_18_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_19_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_16_0 := func(ra_20 gopurs_runtime.Value, rb_21 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_20, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_21, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_19_4, "eq"), gopurs_runtime.RecordGet(ra_20, "arrayIgnore"), gopurs_runtime.RecordGet(rb_21, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_18_3, "eq"), gopurs_runtime.RecordGet(ra_20, "fIgnore"), gopurs_runtime.RecordGet(rb_21, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_17_2, "eq"), gopurs_runtime.RecordGet(ra_20, "fa"), gopurs_runtime.RecordGet(rb_21, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_20, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_21, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_16_1, "eq"), gopurs_runtime.RecordGet(ra_20, "zArrayA"), gopurs_runtime.RecordGet(rb_21, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_17 gopurs_runtime.Value, rb_18 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_16_0(gopurs_runtime.RecordGet(ra_17, "nested"), gopurs_runtime.RecordGet(rb_18, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_21
}

var cache_Main___cached_dict_22 gopurs_runtime.Value
var once_Main___cached_dict_22 sync.Once

func Get_Main___cached_dict_22() gopurs_runtime.Value {
	once_Main___cached_dict_22.Do(func() {
		cache_Main___cached_dict_22 = func() gopurs_runtime.Value {
			__local_var_18_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_19_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_20_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_21_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_18_0 := func(ra_22 gopurs_runtime.Value, rb_23 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_22, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_23, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_21_4, "eq"), gopurs_runtime.RecordGet(ra_22, "arrayIgnore"), gopurs_runtime.RecordGet(rb_23, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_20_3, "eq"), gopurs_runtime.RecordGet(ra_22, "fIgnore"), gopurs_runtime.RecordGet(rb_23, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_19_2, "eq"), gopurs_runtime.RecordGet(ra_22, "fa"), gopurs_runtime.RecordGet(rb_23, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_22, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_23, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_18_1, "eq"), gopurs_runtime.RecordGet(ra_22, "zArrayA"), gopurs_runtime.RecordGet(rb_23, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_19 gopurs_runtime.Value, rb_20 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_18_0(gopurs_runtime.RecordGet(ra_19, "nested"), gopurs_runtime.RecordGet(rb_20, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_22
}

var cache_Main___cached_dict_23 gopurs_runtime.Value
var once_Main___cached_dict_23 sync.Once

func Get_Main___cached_dict_23() gopurs_runtime.Value {
	once_Main___cached_dict_23.Do(func() {
		cache_Main___cached_dict_23 = func() gopurs_runtime.Value {
			__local_var_18_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_19_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_20_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_21_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_18_0 := func(ra_22 gopurs_runtime.Value, rb_23 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_22, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_23, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_21_4, "eq"), gopurs_runtime.RecordGet(ra_22, "arrayIgnore"), gopurs_runtime.RecordGet(rb_23, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_20_3, "eq"), gopurs_runtime.RecordGet(ra_22, "fIgnore"), gopurs_runtime.RecordGet(rb_23, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_19_2, "eq"), gopurs_runtime.RecordGet(ra_22, "fa"), gopurs_runtime.RecordGet(rb_23, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_22, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_23, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_18_1, "eq"), gopurs_runtime.RecordGet(ra_22, "zArrayA"), gopurs_runtime.RecordGet(rb_23, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_19 gopurs_runtime.Value, rb_20 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_18_0(gopurs_runtime.RecordGet(ra_19, "nested"), gopurs_runtime.RecordGet(rb_20, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_23
}

var cache_Main___cached_dict_24 gopurs_runtime.Value
var once_Main___cached_dict_24 sync.Once

func Get_Main___cached_dict_24() gopurs_runtime.Value {
	once_Main___cached_dict_24.Do(func() {
		cache_Main___cached_dict_24 = func() gopurs_runtime.Value {
			__local_var_20_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_21_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_22_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_23_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_20_0 := func(ra_24 gopurs_runtime.Value, rb_25 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_24, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_25, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_23_4, "eq"), gopurs_runtime.RecordGet(ra_24, "arrayIgnore"), gopurs_runtime.RecordGet(rb_25, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_22_3, "eq"), gopurs_runtime.RecordGet(ra_24, "fIgnore"), gopurs_runtime.RecordGet(rb_25, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_21_2, "eq"), gopurs_runtime.RecordGet(ra_24, "fa"), gopurs_runtime.RecordGet(rb_25, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_24, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_25, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_20_1, "eq"), gopurs_runtime.RecordGet(ra_24, "zArrayA"), gopurs_runtime.RecordGet(rb_25, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_21 gopurs_runtime.Value, rb_22 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_20_0(gopurs_runtime.RecordGet(ra_21, "nested"), gopurs_runtime.RecordGet(rb_22, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_24
}

var cache_Main___cached_dict_25 gopurs_runtime.Value
var once_Main___cached_dict_25 sync.Once

func Get_Main___cached_dict_25() gopurs_runtime.Value {
	once_Main___cached_dict_25.Do(func() {
		cache_Main___cached_dict_25 = func() gopurs_runtime.Value {
			__local_var_20_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_21_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_22_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_23_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_20_0 := func(ra_24 gopurs_runtime.Value, rb_25 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_24, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_25, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_23_4, "eq"), gopurs_runtime.RecordGet(ra_24, "arrayIgnore"), gopurs_runtime.RecordGet(rb_25, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_22_3, "eq"), gopurs_runtime.RecordGet(ra_24, "fIgnore"), gopurs_runtime.RecordGet(rb_25, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_21_2, "eq"), gopurs_runtime.RecordGet(ra_24, "fa"), gopurs_runtime.RecordGet(rb_25, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_24, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_25, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_20_1, "eq"), gopurs_runtime.RecordGet(ra_24, "zArrayA"), gopurs_runtime.RecordGet(rb_25, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_21 gopurs_runtime.Value, rb_22 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_20_0(gopurs_runtime.RecordGet(ra_21, "nested"), gopurs_runtime.RecordGet(rb_22, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_25
}

var cache_Main___cached_dict_26 gopurs_runtime.Value
var once_Main___cached_dict_26 sync.Once

func Get_Main___cached_dict_26() gopurs_runtime.Value {
	once_Main___cached_dict_26.Do(func() {
		cache_Main___cached_dict_26 = func() gopurs_runtime.Value {
			__local_var_22_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_23_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_24_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_25_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_22_0 := func(ra_26 gopurs_runtime.Value, rb_27 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_26, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_27, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_25_4, "eq"), gopurs_runtime.RecordGet(ra_26, "arrayIgnore"), gopurs_runtime.RecordGet(rb_27, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_24_3, "eq"), gopurs_runtime.RecordGet(ra_26, "fIgnore"), gopurs_runtime.RecordGet(rb_27, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_23_2, "eq"), gopurs_runtime.RecordGet(ra_26, "fa"), gopurs_runtime.RecordGet(rb_27, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_26, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_27, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_22_1, "eq"), gopurs_runtime.RecordGet(ra_26, "zArrayA"), gopurs_runtime.RecordGet(rb_27, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_23 gopurs_runtime.Value, rb_24 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_22_0(gopurs_runtime.RecordGet(ra_23, "nested"), gopurs_runtime.RecordGet(rb_24, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_26
}

var cache_Main___cached_dict_27 gopurs_runtime.Value
var once_Main___cached_dict_27 sync.Once

func Get_Main___cached_dict_27() gopurs_runtime.Value {
	once_Main___cached_dict_27.Do(func() {
		cache_Main___cached_dict_27 = func() gopurs_runtime.Value {
			__local_var_22_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_23_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_24_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_25_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_22_0 := func(ra_26 gopurs_runtime.Value, rb_27 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_26, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_27, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_25_4, "eq"), gopurs_runtime.RecordGet(ra_26, "arrayIgnore"), gopurs_runtime.RecordGet(rb_27, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_24_3, "eq"), gopurs_runtime.RecordGet(ra_26, "fIgnore"), gopurs_runtime.RecordGet(rb_27, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_23_2, "eq"), gopurs_runtime.RecordGet(ra_26, "fa"), gopurs_runtime.RecordGet(rb_27, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_26, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_27, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_22_1, "eq"), gopurs_runtime.RecordGet(ra_26, "zArrayA"), gopurs_runtime.RecordGet(rb_27, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_23 gopurs_runtime.Value, rb_24 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_22_0(gopurs_runtime.RecordGet(ra_23, "nested"), gopurs_runtime.RecordGet(rb_24, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_27
}

var cache_Main___cached_dict_28 gopurs_runtime.Value
var once_Main___cached_dict_28 sync.Once

func Get_Main___cached_dict_28() gopurs_runtime.Value {
	once_Main___cached_dict_28.Do(func() {
		cache_Main___cached_dict_28 = func() gopurs_runtime.Value {
			__local_var_24_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_25_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_26_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_27_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_24_0 := func(ra_28 gopurs_runtime.Value, rb_29 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_28, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_29, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_27_4, "eq"), gopurs_runtime.RecordGet(ra_28, "arrayIgnore"), gopurs_runtime.RecordGet(rb_29, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_26_3, "eq"), gopurs_runtime.RecordGet(ra_28, "fIgnore"), gopurs_runtime.RecordGet(rb_29, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_25_2, "eq"), gopurs_runtime.RecordGet(ra_28, "fa"), gopurs_runtime.RecordGet(rb_29, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_28, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_29, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_24_1, "eq"), gopurs_runtime.RecordGet(ra_28, "zArrayA"), gopurs_runtime.RecordGet(rb_29, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_25 gopurs_runtime.Value, rb_26 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_24_0(gopurs_runtime.RecordGet(ra_25, "nested"), gopurs_runtime.RecordGet(rb_26, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_28
}

var cache_Main___cached_dict_29 gopurs_runtime.Value
var once_Main___cached_dict_29 sync.Once

func Get_Main___cached_dict_29() gopurs_runtime.Value {
	once_Main___cached_dict_29.Do(func() {
		cache_Main___cached_dict_29 = func() gopurs_runtime.Value {
			__local_var_24_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_25_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_26_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_27_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_24_0 := func(ra_28 gopurs_runtime.Value, rb_29 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_28, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_29, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_27_4, "eq"), gopurs_runtime.RecordGet(ra_28, "arrayIgnore"), gopurs_runtime.RecordGet(rb_29, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_26_3, "eq"), gopurs_runtime.RecordGet(ra_28, "fIgnore"), gopurs_runtime.RecordGet(rb_29, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_25_2, "eq"), gopurs_runtime.RecordGet(ra_28, "fa"), gopurs_runtime.RecordGet(rb_29, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_28, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_29, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_24_1, "eq"), gopurs_runtime.RecordGet(ra_28, "zArrayA"), gopurs_runtime.RecordGet(rb_29, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_25 gopurs_runtime.Value, rb_26 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_24_0(gopurs_runtime.RecordGet(ra_25, "nested"), gopurs_runtime.RecordGet(rb_26, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_29
}

var cache_Main___cached_dict_30 gopurs_runtime.Value
var once_Main___cached_dict_30 sync.Once

func Get_Main___cached_dict_30() gopurs_runtime.Value {
	once_Main___cached_dict_30.Do(func() {
		cache_Main___cached_dict_30 = func() gopurs_runtime.Value {
			__local_var_26_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_27_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_28_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_29_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_26_0 := func(ra_30 gopurs_runtime.Value, rb_31 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_30, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_31, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_29_4, "eq"), gopurs_runtime.RecordGet(ra_30, "arrayIgnore"), gopurs_runtime.RecordGet(rb_31, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_28_3, "eq"), gopurs_runtime.RecordGet(ra_30, "fIgnore"), gopurs_runtime.RecordGet(rb_31, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_27_2, "eq"), gopurs_runtime.RecordGet(ra_30, "fa"), gopurs_runtime.RecordGet(rb_31, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_30, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_31, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_26_1, "eq"), gopurs_runtime.RecordGet(ra_30, "zArrayA"), gopurs_runtime.RecordGet(rb_31, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_27 gopurs_runtime.Value, rb_28 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_26_0(gopurs_runtime.RecordGet(ra_27, "nested"), gopurs_runtime.RecordGet(rb_28, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_30
}

var cache_Main___cached_dict_31 gopurs_runtime.Value
var once_Main___cached_dict_31 sync.Once

func Get_Main___cached_dict_31() gopurs_runtime.Value {
	once_Main___cached_dict_31.Do(func() {
		cache_Main___cached_dict_31 = func() gopurs_runtime.Value {
			__local_var_26_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_27_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_28_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_29_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_26_0 := func(ra_30 gopurs_runtime.Value, rb_31 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_30, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_31, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_29_4, "eq"), gopurs_runtime.RecordGet(ra_30, "arrayIgnore"), gopurs_runtime.RecordGet(rb_31, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_28_3, "eq"), gopurs_runtime.RecordGet(ra_30, "fIgnore"), gopurs_runtime.RecordGet(rb_31, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_27_2, "eq"), gopurs_runtime.RecordGet(ra_30, "fa"), gopurs_runtime.RecordGet(rb_31, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_30, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_31, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_26_1, "eq"), gopurs_runtime.RecordGet(ra_30, "zArrayA"), gopurs_runtime.RecordGet(rb_31, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_27 gopurs_runtime.Value, rb_28 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_26_0(gopurs_runtime.RecordGet(ra_27, "nested"), gopurs_runtime.RecordGet(rb_28, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_31
}

var cache_Main___cached_dict_32 gopurs_runtime.Value
var once_Main___cached_dict_32 sync.Once

func Get_Main___cached_dict_32() gopurs_runtime.Value {
	once_Main___cached_dict_32.Do(func() {
		cache_Main___cached_dict_32 = func() gopurs_runtime.Value {
			__local_var_28_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_29_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_30_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_31_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_28_0 := func(ra_32 gopurs_runtime.Value, rb_33 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_32, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_33, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_31_4, "eq"), gopurs_runtime.RecordGet(ra_32, "arrayIgnore"), gopurs_runtime.RecordGet(rb_33, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_30_3, "eq"), gopurs_runtime.RecordGet(ra_32, "fIgnore"), gopurs_runtime.RecordGet(rb_33, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_29_2, "eq"), gopurs_runtime.RecordGet(ra_32, "fa"), gopurs_runtime.RecordGet(rb_33, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_32, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_33, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_28_1, "eq"), gopurs_runtime.RecordGet(ra_32, "zArrayA"), gopurs_runtime.RecordGet(rb_33, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_29 gopurs_runtime.Value, rb_30 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_28_0(gopurs_runtime.RecordGet(ra_29, "nested"), gopurs_runtime.RecordGet(rb_30, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_32
}

var cache_Main___cached_dict_33 gopurs_runtime.Value
var once_Main___cached_dict_33 sync.Once

func Get_Main___cached_dict_33() gopurs_runtime.Value {
	once_Main___cached_dict_33.Do(func() {
		cache_Main___cached_dict_33 = func() gopurs_runtime.Value {
			__local_var_28_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_29_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_30_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_31_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_28_0 := func(ra_32 gopurs_runtime.Value, rb_33 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_32, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_33, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_31_4, "eq"), gopurs_runtime.RecordGet(ra_32, "arrayIgnore"), gopurs_runtime.RecordGet(rb_33, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_30_3, "eq"), gopurs_runtime.RecordGet(ra_32, "fIgnore"), gopurs_runtime.RecordGet(rb_33, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_29_2, "eq"), gopurs_runtime.RecordGet(ra_32, "fa"), gopurs_runtime.RecordGet(rb_33, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_32, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_33, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_28_1, "eq"), gopurs_runtime.RecordGet(ra_32, "zArrayA"), gopurs_runtime.RecordGet(rb_33, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_29 gopurs_runtime.Value, rb_30 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_28_0(gopurs_runtime.RecordGet(ra_29, "nested"), gopurs_runtime.RecordGet(rb_30, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_33
}

var cache_Main___cached_dict_34 gopurs_runtime.Value
var once_Main___cached_dict_34 sync.Once

func Get_Main___cached_dict_34() gopurs_runtime.Value {
	once_Main___cached_dict_34.Do(func() {
		cache_Main___cached_dict_34 = func() gopurs_runtime.Value {
			__local_var_30_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_31_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_32_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_33_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_30_0 := func(ra_34 gopurs_runtime.Value, rb_35 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_34, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_35, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_33_4, "eq"), gopurs_runtime.RecordGet(ra_34, "arrayIgnore"), gopurs_runtime.RecordGet(rb_35, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_32_3, "eq"), gopurs_runtime.RecordGet(ra_34, "fIgnore"), gopurs_runtime.RecordGet(rb_35, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_31_2, "eq"), gopurs_runtime.RecordGet(ra_34, "fa"), gopurs_runtime.RecordGet(rb_35, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_34, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_35, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_30_1, "eq"), gopurs_runtime.RecordGet(ra_34, "zArrayA"), gopurs_runtime.RecordGet(rb_35, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_31 gopurs_runtime.Value, rb_32 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_30_0(gopurs_runtime.RecordGet(ra_31, "nested"), gopurs_runtime.RecordGet(rb_32, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_34
}

var cache_Main___cached_dict_35 gopurs_runtime.Value
var once_Main___cached_dict_35 sync.Once

func Get_Main___cached_dict_35() gopurs_runtime.Value {
	once_Main___cached_dict_35.Do(func() {
		cache_Main___cached_dict_35 = func() gopurs_runtime.Value {
			__local_var_30_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_31_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_32_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_33_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_30_0 := func(ra_34 gopurs_runtime.Value, rb_35 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_34, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_35, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_33_4, "eq"), gopurs_runtime.RecordGet(ra_34, "arrayIgnore"), gopurs_runtime.RecordGet(rb_35, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_32_3, "eq"), gopurs_runtime.RecordGet(ra_34, "fIgnore"), gopurs_runtime.RecordGet(rb_35, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_31_2, "eq"), gopurs_runtime.RecordGet(ra_34, "fa"), gopurs_runtime.RecordGet(rb_35, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_34, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_35, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_30_1, "eq"), gopurs_runtime.RecordGet(ra_34, "zArrayA"), gopurs_runtime.RecordGet(rb_35, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_31 gopurs_runtime.Value, rb_32 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_30_0(gopurs_runtime.RecordGet(ra_31, "nested"), gopurs_runtime.RecordGet(rb_32, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_35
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
}

type Constructor_Main_M3[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_M4[T_f any, T_a any] struct {
	Rc uint32
	V0 struct {
		P_a           T_a
		P_arrayIgnore []int64
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_zArrayA     []gopurs_runtime.Value
	}
}

type Constructor_Main_M5[T_f any, T_a any] struct {
	Rc uint32
	V0 struct {
		P_nested struct {
			P_a           T_a
			P_arrayIgnore []int64
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_zArrayA     []gopurs_runtime.Value
		}
	}
}

type Constructor_Main_M6[T_f any, T_a any] struct {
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
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_zArrayA     []gopurs_runtime.Value
	}
	V7 struct {
		P_nested struct {
			P_a           T_a
			P_arrayIgnore []int64
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_zArrayA     []gopurs_runtime.Value
		}
	}
}

type Constructor_Main_M7[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

func Call_Main_identity(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_M1__2269889115(__eta_norm_1_0 []string, __eta_norm_0_1 [][]string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(__eta_norm_1_0), gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
		arr := __eta_norm_0_1
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.StringArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}())}))}
}

func Call_Main_M1__203000413(__eta_norm_1_0 string, __eta_norm_0_1 []string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(__eta_norm_1_0), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(__eta_norm_0_1))}))}
}

func Call_Main_M2__1740217219(__eta_norm_0_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_0_0}))}
}

func Call_Main_M2__371339077(__eta_norm_0_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_0_0}))}
}

func Call_Main_M3__295734917(__eta_norm_0_0 [][]string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
		arr := __eta_norm_0_0
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.StringArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}()}))}
}

func Call_Main_M3__1636493957(__eta_norm_0_0 []string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(__eta_norm_0_0)}))}
}

func Call_Main_M4__2325076973(__eta_norm_0_unused_0 GRec_Main_2827508889) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
		return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
	}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}
}

func Call_Main_M4__968788746(__eta_norm_0_unused_0 GRec_Main_2023679871) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2023679871) GRec_Main_2562909917 {
		return GRec_Main_2562909917{gopurs_runtime.StringArray(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), func() gopurs_runtime.Value {
			arr := record.P_fa
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.StringArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}(), record.P_ignore, gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
			arr := record.P_zArrayA
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.StringArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}())}
	}(UnboxRec_Main_2023679871(Get_Main_recordValue_prime_()))}))}
}

func Call_Main_M5__3760928254(__eta_norm_0_0 GRec_Main_419578083) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_419578083) GRec_Main_1408298119 {
		return GRec_Main_1408298119{func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(record.P_nested)}
	}(__eta_norm_0_0)}))}
}

func Call_Main_M5__957958846(__eta_norm_0_0 GRec_Main_3952222277) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_3952222277) GRec_Main_1408298119 {
		return GRec_Main_1408298119{func(record GRec_Main_2023679871) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.StringArray(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), func() gopurs_runtime.Value {
				arr := record.P_fa
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}(), record.P_ignore, gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
				arr := record.P_zArrayA
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}())}
		}(record.P_nested)}
	}(__eta_norm_0_0)}))}
}

func Call_Main_M6__2320656932(__eta_norm_7_0 int64, __eta_norm_6_1 string, __eta_norm_5_2 []int64, __eta_norm_4_3 []string, __eta_norm_3_4 []string, __eta_norm_2_5 []int64, __eta_norm_1_unused_6 GRec_Main_2827508889, __eta_norm_0_7 GRec_Main_419578083) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_7_0, gopurs_runtime.Str(__eta_norm_6_1), __eta_norm_5_2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(__eta_norm_4_3)), gopurs_runtime.StringArray(__eta_norm_3_4), gopurs_runtime.IntArray(__eta_norm_2_5), func(record GRec_Main_2827508889) GRec_Main_2562909917 {
		return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
	}(UnboxRec_Main_2827508889(Get_Main_recordValue())), func(record GRec_Main_419578083) GRec_Main_1408298119 {
		return GRec_Main_1408298119{func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(record.P_nested)}
	}(__eta_norm_0_7)}))}
}

func Call_Main_M6__2944987971(__eta_norm_7_0 int64, __eta_norm_6_1 []string, __eta_norm_5_2 []int64, __eta_norm_4_3 [][]string, __eta_norm_3_4 [][]string, __eta_norm_2_5 []int64, __eta_norm_1_unused_6 GRec_Main_2023679871, __eta_norm_0_7 GRec_Main_3952222277) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_7_0, gopurs_runtime.StringArray(__eta_norm_6_1), __eta_norm_5_2, gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
		arr := __eta_norm_4_3
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.StringArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}()), func() gopurs_runtime.Value {
		arr := __eta_norm_3_4
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.StringArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}(), gopurs_runtime.IntArray(__eta_norm_2_5), func(record GRec_Main_2023679871) GRec_Main_2562909917 {
		return GRec_Main_2562909917{gopurs_runtime.StringArray(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), func() gopurs_runtime.Value {
			arr := record.P_fa
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.StringArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}(), record.P_ignore, gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
			arr := record.P_zArrayA
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.StringArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}())}
	}(UnboxRec_Main_2023679871(Get_Main_recordValue_prime_())), func(record GRec_Main_3952222277) GRec_Main_1408298119 {
		return GRec_Main_1408298119{func(record GRec_Main_2023679871) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.StringArray(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), func() gopurs_runtime.Value {
				arr := record.P_fa
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}(), record.P_ignore, gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
				arr := record.P_zArrayA
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}())}
		}(record.P_nested)}
	}(__eta_norm_0_7)}))}
}

func Call_Main_M7__3823227326(__eta_norm_0_0 [][]GRec_Main_3952222277) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
		arr := __eta_norm_0_0
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				arr := v
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = func() gopurs_runtime.Value {
						orig := v
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2023679871(orig.P_nested))
					}()
				}
				return gopurs_runtime.Array(boxed)
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()}))}
}

func Call_Main_M7__392969726(__eta_norm_0_0 [][]GRec_Main_419578083) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
		arr := __eta_norm_0_0
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				arr := v
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = func() gopurs_runtime.Value {
						orig := v
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2827508889(orig.P_nested))
					}()
				}
				return gopurs_runtime.Array(boxed)
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()}))}
}

func Call_Main_functorM(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_1 gopurs_runtime.Value) gopurs_runtime.Value {
		map4_2_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_1)
		_ = map4_2_0
		map5_3_1 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1)
		_ = map5_3_1
		return gopurs_runtime.Func(func(m_4 gopurs_runtime.Value) gopurs_runtime.Value {
			if m_4.Type == 9 {
				switch m_4.IntVal {
				case 3852365315:
					return gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}
				case 769986722:
					return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(f_1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0), gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map4_2_0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V1)))}))}
				case 2727978561:
					return m_4
				case 1830062304:
					return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(map5_3_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0)}))}
				case 3190619783:
					return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           gopurs_runtime.Value
							P_arrayIgnore []int64
							P_fIgnore     gopurs_runtime.Value
							P_fa          gopurs_runtime.Value
							P_ignore      int64
							P_zArrayA     gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0.P_a)
						clone.P_fa = gopurs_runtime.Apply(map5_3_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0.P_fa)
						clone.P_zArrayA = gopurs_runtime.Apply(map4_2_0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0.P_zArrayA))
						return clone
					}())}))}
				case 108241190:
					return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0.P_nested
							clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0.P_nested.P_a)
							clone.P_fa = gopurs_runtime.Apply(map5_3_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0.P_nested.P_fa)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map4_2_0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
				case 2066233029:
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0, gopurs_runtime.Apply(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V1), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map4_2_0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V3))), gopurs_runtime.Apply(map5_3_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V4), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V5, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V6
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           gopurs_runtime.Value
							P_arrayIgnore []int64
							P_fIgnore     gopurs_runtime.Value
							P_fa          gopurs_runtime.Value
							P_ignore      int64
							P_zArrayA     gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V6.P_a)
						clone.P_fa = gopurs_runtime.Apply(map5_3_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V6.P_fa)
						clone.P_zArrayA = gopurs_runtime.Apply(map4_2_0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V6.P_zArrayA))
						return clone
					}()), func() GRec_Main_1408298119 {
						clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V7.P_nested
							clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V7.P_nested.P_a)
							clone.P_fa = gopurs_runtime.Apply(map5_3_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V7.P_nested.P_fa)
							clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map4_2_0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V7.P_nested.P_zArrayA)))
							return clone
						}()
						return clone
					}()}))}
				case 1168316772:
					return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFunctor_0, "map"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_5 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordUpdate1(v1_5, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_5, "nested"), "a", gopurs_runtime.Apply(f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_5, "nested"), "a")), "fa", gopurs_runtime.Apply(map5_3_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_5, "nested"), "fa")), "zArrayA", gopurs_runtime.Apply(map4_2_0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_5, "nested"), "zArrayA"))))
					}), func(v1_5 GRec_Main_1408298119) gopurs_runtime.Value {
						return func() gopurs_runtime.Value {
							orig := func() struct {
								P_nested struct {
									P_a           gopurs_runtime.Value
									P_arrayIgnore []int64
									P_fIgnore     gopurs_runtime.Value
									P_fa          gopurs_runtime.Value
									P_ignore      int64
									P_zArrayA     []gopurs_runtime.Value
								}
							} {
								clone := v1_5
								clone.P_nested = func() struct {
									P_a           gopurs_runtime.Value
									P_arrayIgnore []int64
									P_fIgnore     gopurs_runtime.Value
									P_fa          gopurs_runtime.Value
									P_ignore      int64
									P_zArrayA     []gopurs_runtime.Value
								} {
									clone := v1_5.P_nested
									clone.P_a = gopurs_runtime.Apply(f_1, v1_5.P_nested.P_a)
									clone.P_fa = gopurs_runtime.Apply(map5_3_1, v1_5.P_nested.P_fa)
									clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map4_2_0, gopurs_runtime.Array(v1_5.P_nested.P_zArrayA)))
									return clone
								}()
								return clone
							}()
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
						}()
					})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_4.UnsafePtr).V0)}))}
				}
			}
			{
				return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		})
	})}))}
}

func Call_Main_foldableM(dictFoldable_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictMonoid_1 gopurs_runtime.Value) gopurs_runtime.Value {
		mempty_2_0 := Call_Data_Monoid_mempty(dictMonoid_1)
		_ = mempty_2_0
		__local_var_3_1 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_1, "Semigroup0"), gopurs_runtime.Value{})
		_ = __local_var_3_1
		foldMap4_4_2 := Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_1))
		foldMap5_5_3 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1)
		foldMap6_6_4 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1)
		_ = foldMap6_6_4
		foldMap7_7_5 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1)
		_ = foldMap7_7_5
		return gopurs_runtime.Func(func(f_8 gopurs_runtime.Value) gopurs_runtime.Value {
			foldMap8_9_6 := gopurs_runtime.Apply(foldMap4_4_2, f_8)
			_ = foldMap8_9_6
			foldMap9_10_7 := gopurs_runtime.Apply(foldMap5_5_3, f_8)
			_ = foldMap9_10_7
			return gopurs_runtime.Func(func(m_11 gopurs_runtime.Value) gopurs_runtime.Value {
				if m_11.Type == 9 {
					switch m_11.IntVal {
					case 3852365315:
						return mempty_2_0
					case 769986722:
						return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(f_8, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0), gopurs_runtime.Apply(foldMap8_9_6, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V1)))
					case 2727978561:
						return mempty_2_0
					case 1830062304:
						return gopurs_runtime.Apply(foldMap9_10_7, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0)
					case 3190619783:
						return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(f_8, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_a), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(foldMap9_10_7, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_fa), gopurs_runtime.Apply(foldMap8_9_6, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_zArrayA))))
					case 108241190:
						return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(f_8, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_nested.P_a), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(foldMap9_10_7, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_nested.P_fa), gopurs_runtime.Apply(foldMap8_9_6, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0.P_nested.P_zArrayA))))
					case 2066233029:
						return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(f_8, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V1), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(foldMap8_9_6, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V3)), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(foldMap9_10_7, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V4), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(f_8, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V6.P_a), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(foldMap9_10_7, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V6.P_fa), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(foldMap8_9_6, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V6.P_zArrayA)), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(f_8, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V7.P_nested.P_a), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(foldMap9_10_7, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V7.P_nested.P_fa), gopurs_runtime.Apply(foldMap8_9_6, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V7.P_nested.P_zArrayA))))))))))
					case 1168316772:
						return gopurs_runtime.Apply2(foldMap6_6_4, gopurs_runtime.Apply(foldMap7_7_5, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_12 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(f_8, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_12, "nested"), "a")), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(foldMap9_10_7, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_12, "nested"), "fa")), gopurs_runtime.Apply(foldMap8_9_6, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_12, "nested"), "zArrayA"))))
						}), func(v1_12 GRec_Main_1408298119) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(f_8, v1_12.P_nested.P_a), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply(foldMap9_10_7, v1_12.P_nested.P_fa), gopurs_runtime.Apply(foldMap8_9_6, gopurs_runtime.Array(v1_12.P_nested.P_zArrayA))))
						})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_11.UnsafePtr).V0)
					}
				}
				{
					return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			})
		})
	}), gopurs_runtime.Func(func(f_1 gopurs_runtime.Value) gopurs_runtime.Value {
		foldl4_2_9 := gopurs_runtime.Apply(Get_Data_Foldable_foldlArray(), f_1)
		_ = foldl4_2_9
		foldl5_3_10 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1)
		return gopurs_runtime.Func(func(z_4 gopurs_runtime.Value) gopurs_runtime.Value {
			f1_5_11 := gopurs_runtime.Apply(f_1, z_4)
			_ = f1_5_11
			foldl6_6_12 := gopurs_runtime.Apply(foldl5_3_10, z_4)
			_ = foldl6_6_12
			return gopurs_runtime.Func(func(m_7 gopurs_runtime.Value) gopurs_runtime.Value {
				if m_7.Type == 9 {
					switch m_7.IntVal {
					case 3852365315:
						return z_4
					case 769986722:
						return gopurs_runtime.Apply2(foldl4_2_9, gopurs_runtime.Apply(f1_5_11, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V1))
					case 2727978561:
						return z_4
					case 1830062304:
						return gopurs_runtime.Apply(foldl6_6_12, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0)
					case 3190619783:
						return gopurs_runtime.Apply2(foldl4_2_9, gopurs_runtime.Apply2(foldl5_3_10, gopurs_runtime.Apply(f1_5_11, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0.P_a), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0.P_fa), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0.P_zArrayA))
					case 108241190:
						return gopurs_runtime.Apply2(foldl4_2_9, gopurs_runtime.Apply2(foldl5_3_10, gopurs_runtime.Apply(f1_5_11, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0.P_nested.P_a), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0.P_nested.P_fa), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0.P_nested.P_zArrayA))
					case 2066233029:
						return gopurs_runtime.Apply2(foldl4_2_9, gopurs_runtime.Apply2(foldl5_3_10, gopurs_runtime.Apply2(f_1, gopurs_runtime.Apply2(foldl4_2_9, gopurs_runtime.Apply2(foldl5_3_10, gopurs_runtime.Apply2(f_1, gopurs_runtime.Apply2(foldl5_3_10, gopurs_runtime.Apply2(foldl4_2_9, gopurs_runtime.Apply(f1_5_11, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V3)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V4), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V6.P_a), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V6.P_fa), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V6.P_zArrayA)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7.P_nested.P_a), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7.P_nested.P_fa), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7.P_nested.P_zArrayA))
					case 1168316772:
						return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), gopurs_runtime.Func(func(v1_8 gopurs_runtime.Value) gopurs_runtime.Value {
							f2_9_13 := gopurs_runtime.Apply(f_1, v1_8)
							return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v2_10 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply2(foldl4_2_9, gopurs_runtime.Apply2(foldl5_3_10, gopurs_runtime.Apply(f2_9_13, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v2_10, "nested"), "a")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v2_10, "nested"), "fa")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v2_10, "nested"), "zArrayA"))
							}), func(v2_10 GRec_Main_1408298119) gopurs_runtime.Value {
								return gopurs_runtime.Apply2(foldl4_2_9, gopurs_runtime.Apply2(foldl5_3_10, gopurs_runtime.Apply(f2_9_13, v2_10.P_nested.P_a), v2_10.P_nested.P_fa), gopurs_runtime.Array(v2_10.P_nested.P_zArrayA))
							})
						})), z_4, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0)
					}
				}
				{
					return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			})
		})
	}), gopurs_runtime.Func(func(f_1 gopurs_runtime.Value) gopurs_runtime.Value {
		foldr4_2_15 := gopurs_runtime.Apply(Get_Data_Foldable_foldrArray(), f_1)
		foldr5_3_16 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1)
		return gopurs_runtime.Func(func(z_4 gopurs_runtime.Value) gopurs_runtime.Value {
			foldr6_5_17 := gopurs_runtime.Apply(foldr4_2_15, z_4)
			_ = foldr6_5_17
			foldr7_6_18 := gopurs_runtime.Apply(foldr5_3_16, z_4)
			_ = foldr7_6_18
			return gopurs_runtime.Func(func(m_7 gopurs_runtime.Value) gopurs_runtime.Value {
				if m_7.Type == 9 {
					switch m_7.IntVal {
					case 3852365315:
						return z_4
					case 769986722:
						return gopurs_runtime.Apply2(f_1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, gopurs_runtime.Apply(foldr6_5_17, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V1)))
					case 2727978561:
						return z_4
					case 1830062304:
						return gopurs_runtime.Apply(foldr7_6_18, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0)
					case 3190619783:
						return gopurs_runtime.Apply2(f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0.P_a, gopurs_runtime.Apply2(foldr5_3_16, gopurs_runtime.Apply(foldr6_5_17, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0.P_zArrayA)), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0.P_fa))
					case 108241190:
						return gopurs_runtime.Apply2(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0.P_nested.P_a, gopurs_runtime.Apply2(foldr5_3_16, gopurs_runtime.Apply(foldr6_5_17, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0.P_nested.P_zArrayA)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0.P_nested.P_fa))
					case 2066233029:
						return gopurs_runtime.Apply2(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V1, gopurs_runtime.Apply2(foldr4_2_15, gopurs_runtime.Apply2(foldr5_3_16, gopurs_runtime.Apply2(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V6.P_a, gopurs_runtime.Apply2(foldr5_3_16, gopurs_runtime.Apply2(foldr4_2_15, gopurs_runtime.Apply2(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7.P_nested.P_a, gopurs_runtime.Apply2(foldr5_3_16, gopurs_runtime.Apply(foldr6_5_17, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7.P_nested.P_zArrayA)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V6.P_zArrayA)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V6.P_fa)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V4), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V3)))
					case 1168316772:
						__local_var_8_19 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_8 gopurs_runtime.Value) gopurs_runtime.Value {
							f1_9_20 := gopurs_runtime.Apply(f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_8, "nested"), "a"))
							return gopurs_runtime.Func(func(v2_10 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply(f1_9_20, gopurs_runtime.Apply2(foldr5_3_16, gopurs_runtime.Apply2(foldr4_2_15, v2_10, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_8, "nested"), "zArrayA")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_8, "nested"), "fa")))
							})
						}), func(v1_8 GRec_Main_1408298119) gopurs_runtime.Value {
							f1_9_21 := gopurs_runtime.Apply(f_1, v1_8.P_nested.P_a)
							__fcap_22 := v1_8.P_nested
							return gopurs_runtime.Func(func(v2_10 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply(f1_9_21, gopurs_runtime.Apply2(foldr5_3_16, gopurs_runtime.Apply2(foldr4_2_15, v2_10, gopurs_runtime.Array(__fcap_22.P_zArrayA)), __fcap_22.P_fa))
							})
						}))
						return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), gopurs_runtime.Func2(func(b_9 gopurs_runtime.Value, a_10 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(__local_var_8_19, a_10, b_9)
						}), z_4, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0)
					}
				}
				{
					return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			})
		})
	})}))}
}

func Call_Main_traversableM(dictTraversable_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var functorM1_1_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Call_Main_functorM(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "Functor0"), gopurs_runtime.Value{})))
	_ = functorM1_1_0
	var foldableM1_2_1 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_foldableM(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "Foldable1"), gopurs_runtime.Value{})))
	_ = foldableM1_2_1
	return gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer((&Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(foldableM1_2_1)}
	}), func(_dollar___unused_3 struct{}) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(foldableM1_2_1)}
	}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(functorM1_1_0)}
	}), func(_dollar___unused_3 struct{}) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(functorM1_1_0)}
	}), gopurs_runtime.Func2(func(dictApplicative_3 gopurs_runtime.Value, v_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(Call_Main_traversableM(dictTraversable_0), "traverse"), dictApplicative_3, gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_5
		}), v_4)
	}), gopurs_runtime.Func(func(dictApplicative_3 gopurs_runtime.Value) gopurs_runtime.Value {
		var Apply0_4_2 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_3, "Apply0"), gopurs_runtime.Value{}))
		_ = Apply0_4_2
		var Functor0_5_3 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_3, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}))
		_ = Functor0_5_3
		traverse4_6_4 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3)
		traverse5_7_5 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3)
		traverse6_8_6 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3)
		_ = traverse6_8_6
		traverse7_9_7 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3)
		_ = traverse7_9_7
		return gopurs_runtime.Func(func(f_10 gopurs_runtime.Value) gopurs_runtime.Value {
			traverse8_11_8 := gopurs_runtime.Apply(traverse4_6_4, f_10)
			_ = traverse8_11_8
			traverse9_12_9 := gopurs_runtime.Apply(traverse5_7_5, f_10)
			_ = traverse9_12_9
			return gopurs_runtime.Func(func(m_13 gopurs_runtime.Value) gopurs_runtime.Value {
				if m_13.Type == 9 {
					switch m_13.IntVal {
					case 3852365315:
						return gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_3, "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})
					case 769986722:
						return gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func(func(v2_14 gopurs_runtime.Value) gopurs_runtime.Value {
							__pctor_app_10_0 := v2_14
							return gopurs_runtime.Func(func(__pa_10_900010 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_10_0, gopurs_runtime.ArrayValues(__pa_10_900010)}))}
							})
						}), gopurs_runtime.Apply(f_10, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0)), gopurs_runtime.Apply(traverse8_11_8, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V1)))
					case 2727978561:
						return gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_3, "pure"), gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0}))})
					case 1830062304:
						return gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func(func(v1_14 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_14}))}
						}), gopurs_runtime.Apply(traverse9_12_9, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0))
					case 3190619783:
						__local_var_14_11 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0
						return gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func3(func(v1_15 gopurs_runtime.Value, v2_16 gopurs_runtime.Value, v3_17 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
								return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
							}(func() GRec_Main_383962043 {
								originalRecord := __local_var_14_11
								_ = originalRecord
								_ = originalRecord
								var clone struct {
									P_a           gopurs_runtime.Value
									P_arrayIgnore []int64
									P_fIgnore     gopurs_runtime.Value
									P_fa          gopurs_runtime.Value
									P_ignore      int64
									P_zArrayA     gopurs_runtime.Value
								}
								clone.P_arrayIgnore = originalRecord.P_arrayIgnore
								clone.P_fIgnore = originalRecord.P_fIgnore
								clone.P_ignore = originalRecord.P_ignore
								clone.P_a = v1_15
								clone.P_fa = v2_16
								clone.P_zArrayA = v3_17
								return clone
							}())}))}
						}), gopurs_runtime.Apply(f_10, __local_var_14_11.P_a)), gopurs_runtime.Apply(traverse9_12_9, __local_var_14_11.P_fa)), gopurs_runtime.Apply(traverse8_11_8, gopurs_runtime.Array(__local_var_14_11.P_zArrayA)))
					case 108241190:
						__local_var_14_12 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0
						return gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func3(func(v1_15 gopurs_runtime.Value, v2_16 gopurs_runtime.Value, v3_17 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
								clone := __local_var_14_12
								clone.P_nested = func() GRec_Main_2562909917 {
									clone := __local_var_14_12.P_nested
									clone.P_a = v1_15
									clone.P_fa = v2_16
									clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_17)
									return clone
								}()
								return clone
							}()}))}
						}), gopurs_runtime.Apply(f_10, __local_var_14_12.P_nested.P_a)), gopurs_runtime.Apply(traverse9_12_9, __local_var_14_12.P_nested.P_fa)), gopurs_runtime.Apply(traverse8_11_8, gopurs_runtime.Array(__local_var_14_12.P_nested.P_zArrayA)))
					case 2066233029:
						__local_var_14_13 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0
						__local_var_15_14 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V2
						__local_var_16_15 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V5
						__local_var_17_16 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V6
						__local_var_18_17 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V7
						return gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func5(func(v8_19 gopurs_runtime.Value, v9_20 gopurs_runtime.Value, v10_21 gopurs_runtime.Value, v11_22 gopurs_runtime.Value, v12_23 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Func4(func(v13_24 gopurs_runtime.Value, v14_25 gopurs_runtime.Value, v15_26 gopurs_runtime.Value, v16_27 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __local_var_14_13, v8_19, __local_var_15_14, gopurs_runtime.ArrayValues(v9_20), v10_21, __local_var_16_15, func(record GRec_Main_383962043) GRec_Main_2562909917 {
									return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
								}(func() GRec_Main_383962043 {
									originalRecord := __local_var_17_16
									_ = originalRecord
									_ = originalRecord
									var clone struct {
										P_a           gopurs_runtime.Value
										P_arrayIgnore []int64
										P_fIgnore     gopurs_runtime.Value
										P_fa          gopurs_runtime.Value
										P_ignore      int64
										P_zArrayA     gopurs_runtime.Value
									}
									clone.P_arrayIgnore = originalRecord.P_arrayIgnore
									clone.P_fIgnore = originalRecord.P_fIgnore
									clone.P_ignore = originalRecord.P_ignore
									clone.P_a = v11_22
									clone.P_fa = v12_23
									clone.P_zArrayA = v13_24
									return clone
								}()), func() GRec_Main_1408298119 {
									clone := __local_var_18_17
									clone.P_nested = func() GRec_Main_2562909917 {
										clone := __local_var_18_17.P_nested
										clone.P_a = v14_25
										clone.P_fa = v15_26
										clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_27)
										return clone
									}()
									return clone
								}()}))}
							})
						}), gopurs_runtime.Apply(f_10, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V1)), gopurs_runtime.Apply(traverse8_11_8, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V3))), gopurs_runtime.Apply(traverse9_12_9, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V4)), gopurs_runtime.Apply(f_10, __local_var_17_16.P_a)), gopurs_runtime.Apply(traverse9_12_9, __local_var_17_16.P_fa)), gopurs_runtime.Apply(traverse8_11_8, gopurs_runtime.Array(__local_var_17_16.P_zArrayA))), gopurs_runtime.Apply(f_10, __local_var_18_17.P_nested.P_a)), gopurs_runtime.Apply(traverse9_12_9, __local_var_18_17.P_nested.P_fa)), gopurs_runtime.Apply(traverse8_11_8, gopurs_runtime.Array(__local_var_18_17.P_nested.P_zArrayA)))
					case 1168316772:
						return gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func(func(v1_14 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_14}))}
						}), gopurs_runtime.Apply2(traverse6_8_6, gopurs_runtime.Apply(traverse7_9_7, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_14 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func3(func(v2_15 gopurs_runtime.Value, v3_16 gopurs_runtime.Value, v4_17 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.RecordUpdate1(v1_14, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_14, "nested"), "a", v2_15, "fa", v3_16, "zArrayA", v4_17))
							}), gopurs_runtime.Apply(f_10, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_14, "nested"), "a"))), gopurs_runtime.Apply(traverse9_12_9, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_14, "nested"), "fa"))), gopurs_runtime.Apply(traverse8_11_8, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_14, "nested"), "zArrayA")))
						}), func(v1_14 GRec_Main_1408298119) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func3(func(v2_15 gopurs_runtime.Value, v3_16 gopurs_runtime.Value, v4_17 gopurs_runtime.Value) gopurs_runtime.Value {
								return func() gopurs_runtime.Value {
									orig := func() struct {
										P_nested struct {
											P_a           gopurs_runtime.Value
											P_arrayIgnore []int64
											P_fIgnore     gopurs_runtime.Value
											P_fa          gopurs_runtime.Value
											P_ignore      int64
											P_zArrayA     []gopurs_runtime.Value
										}
									} {
										clone := v1_14
										clone.P_nested = func() struct {
											P_a           gopurs_runtime.Value
											P_arrayIgnore []int64
											P_fIgnore     gopurs_runtime.Value
											P_fa          gopurs_runtime.Value
											P_ignore      int64
											P_zArrayA     []gopurs_runtime.Value
										} {
											clone := v1_14.P_nested
											clone.P_a = v2_15
											clone.P_fa = v3_16
											clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_17)
											return clone
										}()
										return clone
									}()
									_ = orig
									return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
								}()
							}), gopurs_runtime.Apply(f_10, v1_14.P_nested.P_a)), gopurs_runtime.Apply(traverse9_12_9, v1_14.P_nested.P_fa)), gopurs_runtime.Apply(traverse8_11_8, gopurs_runtime.Array(v1_14.P_nested.P_zArrayA)))
						})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0))
					}
				}
				{
					return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			})
		})
	})}))}
}

func Call_Main_eqM(dictEq1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	eq12_1_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	_ = eq12_1_0
	return gopurs_runtime.Func2(func(dictEq_2 gopurs_runtime.Value, dictEq2_3 gopurs_runtime.Value) gopurs_runtime.Value {
		eq14_4_1 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq2_3)
		_ = eq14_4_1
		return gopurs_runtime.Func(func(dictEq3_5 gopurs_runtime.Value) gopurs_runtime.Value {
			var __local_var_6_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(dictEq3_5)))
			_ = __local_var_6_2
			eq15_7_3 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq3_5)
			_ = eq15_7_3
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_8 gopurs_runtime.Value, y_9 gopurs_runtime.Value) gopurs_runtime.Value {
				if x_8.Type == 9 {
					switch x_8.IntVal {
					case 3852365315:
						return gopurs_runtime.Bool((y_9.Type == 9 && y_9.IntVal == 3852365315))
					case 769986722:
						return gopurs_runtime.Bool((y_9.Type == 9 && y_9.IntVal == 769986722) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq3_5, "eq"), (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply2(__local_var_6_2.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V1)).IntVal) != (0))))
					case 2727978561:
						return gopurs_runtime.Bool((y_9.Type == 9 && y_9.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0)))
					case 1830062304:
						return gopurs_runtime.Bool((y_9.Type == 9 && y_9.IntVal == 1830062304) && ((gopurs_runtime.Apply2(eq15_7_3, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0).IntVal) != (0)))
					case 3190619783:
						var __t_and_7 bool = false
						if y_9.Type == 9 && y_9.IntVal == 3190619783 {
							var __t_and_6 bool = false
							if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq3_5, "eq"), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0.P_a, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0.P_a).IntVal) != (0) {
								arrayEq_arg_4 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0.P_arrayIgnore
								_ = arrayEq_arg_4
								arrayEq_arg_5 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0.P_arrayIgnore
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
							__t_and_7 = ((((__t_and_6) && ((gopurs_runtime.Apply2(eq12_1_0, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0.P_fIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq15_7_3, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0.P_fa, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0.P_fa).IntVal) != (0))) && (((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0.P_ignore) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_6_2.V0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0.P_zArrayA)).IntVal) != (0))
						}
						return gopurs_runtime.Bool(__t_and_7)
					case 108241190:
						var __t_and_11 bool = false
						if y_9.Type == 9 && y_9.IntVal == 108241190 {
							var __t_and_10 bool = false
							if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq3_5, "eq"), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0.P_nested.P_a, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0.P_nested.P_a).IntVal) != (0) {
								arrayEq_arg_8 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0.P_nested.P_arrayIgnore
								_ = arrayEq_arg_8
								arrayEq_arg_9 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0.P_nested.P_arrayIgnore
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
							__t_and_11 = ((((__t_and_10) && ((gopurs_runtime.Apply2(eq12_1_0, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0.P_nested.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq15_7_3, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0.P_nested.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0.P_nested.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_6_2.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0.P_nested.P_zArrayA)).IntVal) != (0))
						}
						return gopurs_runtime.Bool(__t_and_11)
					case 2066233029:
						var __t_and_23 bool = false
						if y_9.Type == 9 && y_9.IntVal == 2066233029 {
							var __t_and_14 bool = false
							if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq3_5, "eq"), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V1).IntVal) != (0)) {
								arrayEq_arg_12 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V2
								_ = arrayEq_arg_12
								arrayEq_arg_13 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V2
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
							if (((__t_and_14) && ((gopurs_runtime.Apply2(__local_var_6_2.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq15_7_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq12_1_0, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V5, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V5).IntVal) != (0)) {
								var __t_and_17 bool = false
								if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq3_5, "eq"), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V6.P_a, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V6.P_a).IntVal) != (0) {
									arrayEq_arg_15 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V6.P_arrayIgnore
									_ = arrayEq_arg_15
									arrayEq_arg_16 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V6.P_arrayIgnore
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
								__t_and_18 = ((((__t_and_17) && ((gopurs_runtime.Apply2(eq12_1_0, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V6.P_fIgnore, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V6.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq15_7_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V6.P_fa, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V6.P_fa).IntVal) != (0))) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V6.P_ignore) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V6.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_6_2.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V6.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V6.P_zArrayA)).IntVal) != (0))
							}
							var __t_and_22 bool = false
							if __t_and_18 {
								var __t_and_21 bool = false
								if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq3_5, "eq"), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V7.P_nested.P_a, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V7.P_nested.P_a).IntVal) != (0) {
									arrayEq_arg_19 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V7.P_nested.P_arrayIgnore
									_ = arrayEq_arg_19
									arrayEq_arg_20 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V7.P_nested.P_arrayIgnore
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
								__t_and_22 = ((((__t_and_21) && ((gopurs_runtime.Apply2(eq12_1_0, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V7.P_nested.P_fIgnore, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V7.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply2(eq15_7_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V7.P_nested.P_fa, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V7.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V7.P_nested.P_ignore) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V7.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(__local_var_6_2.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V7.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V7.P_nested.P_zArrayA)).IntVal) != (0))
							}
							__t_and_23 = __t_and_22
						}
						return gopurs_runtime.Bool(__t_and_23)
					}
				}
				{
					return gopurs_runtime.Bool((x_8.Type == 9 && x_8.IntVal == 1168316772) && ((y_9.Type == 9 && y_9.IntVal == 1168316772) && ((gopurs_runtime.Apply2(eq14_4_1, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(x_8.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(y_9.UnsafePtr).V0).IntVal) != (0))))
				}
			})}))}
		})
	})
}

func Call_Main_traverseStr(dictTraversable_0 *Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictTraversable_0.V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure())
}

func Call_Main_traverseStr__1943754004(__eta0_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	traverse6_1_0 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	_ = traverse6_1_0
	traverse7_2_1 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	_ = traverse7_2_1
	traverse8_3_2 := gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure())
	_ = traverse8_3_2
	traverse9_4_3 := gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure())
	_ = traverse9_4_3
	if __eta0_0.Type == 9 {
		switch __eta0_0.IntVal {
		case 3852365315:
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
		case 769986722:
			arrayIntrinsic_arg_5 := func(v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
				__pctor_app_4_0 := v2_5
				return gopurs_runtime.Func(func(__pa_4_900004 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_4_0, gopurs_runtime.ArrayValues(__pa_4_900004)}))}
				})
			}
			_ = arrayIntrinsic_arg_5
			arrayIntrinsic_arg_6 := []string{(*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0.StrVal()}
			_ = arrayIntrinsic_arg_6
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap6 := arrayIntrinsic_arg_6
				_ = arr_val_arrayMap6
				arr_go_arrayMap6 := arr_val_arrayMap6
				_ = arr_go_arrayMap6
				res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
				for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
					res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_5(gopurs_runtime.Str(v_arrayMap6))
				}
				return res_go_arrayMap6
			}()), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V1))))
		case 2727978561:
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0}))}))
		case 1830062304:
			arrayIntrinsic_arg_7 := func(v1_5 gopurs_runtime.Value) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_5})
			}
			_ = arrayIntrinsic_arg_7
			arrayIntrinsic_arg_8 := gopurs_runtime.Apply(traverse9_4_3, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0)
			_ = arrayIntrinsic_arg_8
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap5 := arrayIntrinsic_arg_8
				_ = arr_val_arrayMap5
				arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
				_ = arr_go_arrayMap5
				res_go_arrayMap5 := make([]*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap5))
				for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
					res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_7(v_arrayMap5)
				}
				return res_go_arrayMap5
			}(), 1830062304))
		case 3190619783:
			__local_var_5_9 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0
			arrayIntrinsic_arg_10 := gopurs_runtime.Func3(func(v1_6 gopurs_runtime.Value, v2_7 gopurs_runtime.Value, v3_8 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
					return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_383962043 {
					originalRecord := __local_var_5_9
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           gopurs_runtime.Value
						P_arrayIgnore []int64
						P_fIgnore     gopurs_runtime.Value
						P_fa          gopurs_runtime.Value
						P_ignore      int64
						P_zArrayA     gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = v1_6
					clone.P_fa = v2_7
					clone.P_zArrayA = v3_8
					return clone
				}())}))}
			})
			_ = arrayIntrinsic_arg_10
			arrayIntrinsic_arg_11 := []string{__local_var_5_9.P_a.StrVal()}
			_ = arrayIntrinsic_arg_11
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap8 := arrayIntrinsic_arg_11
				_ = arr_val_arrayMap8
				arrayIntrinsic_callback_12 := arrayIntrinsic_arg_10
				arr_go_arrayMap8 := arr_val_arrayMap8
				_ = arr_go_arrayMap8
				res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
				for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
					res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_12, gopurs_runtime.Str(v_arrayMap8))
				}
				return res_go_arrayMap8
			}()), gopurs_runtime.Apply(traverse9_4_3, __local_var_5_9.P_fa)), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array(__local_var_5_9.P_zArrayA))))
		case 108241190:
			__local_var_5_12 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0
			arrayIntrinsic_arg_13 := gopurs_runtime.Func3(func(v1_6 gopurs_runtime.Value, v2_7 gopurs_runtime.Value, v3_8 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
					clone := __local_var_5_12
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := __local_var_5_12.P_nested
						clone.P_a = v1_6
						clone.P_fa = v2_7
						clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_8)
						return clone
					}()
					return clone
				}()}))}
			})
			_ = arrayIntrinsic_arg_13
			arrayIntrinsic_arg_14 := []string{__local_var_5_12.P_nested.P_a.StrVal()}
			_ = arrayIntrinsic_arg_14
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap8 := arrayIntrinsic_arg_14
				_ = arr_val_arrayMap8
				arrayIntrinsic_callback_15 := arrayIntrinsic_arg_13
				arr_go_arrayMap8 := arr_val_arrayMap8
				_ = arr_go_arrayMap8
				res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
				for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
					res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_15, gopurs_runtime.Str(v_arrayMap8))
				}
				return res_go_arrayMap8
			}()), gopurs_runtime.Apply(traverse9_4_3, __local_var_5_12.P_nested.P_fa)), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array(__local_var_5_12.P_nested.P_zArrayA))))
		case 2066233029:
			__local_var_5_15 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0
			__local_var_6_16 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V2
			__local_var_7_17 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V5
			__local_var_8_18 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V6
			__local_var_9_19 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V7
			arrayIntrinsic_arg_20 := gopurs_runtime.Func5(func(v8_10 gopurs_runtime.Value, v9_11 gopurs_runtime.Value, v10_12 gopurs_runtime.Value, v11_13 gopurs_runtime.Value, v12_14 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func4(func(v13_15 gopurs_runtime.Value, v14_16 gopurs_runtime.Value, v15_17 gopurs_runtime.Value, v16_18 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __local_var_5_15, v8_10, __local_var_6_16, gopurs_runtime.ArrayValues(v9_11), v10_12, __local_var_7_17, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := __local_var_8_18
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           gopurs_runtime.Value
							P_arrayIgnore []int64
							P_fIgnore     gopurs_runtime.Value
							P_fa          gopurs_runtime.Value
							P_ignore      int64
							P_zArrayA     gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = v11_13
						clone.P_fa = v12_14
						clone.P_zArrayA = v13_15
						return clone
					}()), func() GRec_Main_1408298119 {
						clone := __local_var_9_19
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := __local_var_9_19.P_nested
							clone.P_a = v14_16
							clone.P_fa = v15_17
							clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_18)
							return clone
						}()
						return clone
					}()}))}
				})
			})
			_ = arrayIntrinsic_arg_20
			arrayIntrinsic_arg_21 := []string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V1.StrVal()}
			_ = arrayIntrinsic_arg_21
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap18 := arrayIntrinsic_arg_21
				_ = arr_val_arrayMap18
				arrayIntrinsic_callback_22 := arrayIntrinsic_arg_20
				arr_go_arrayMap18 := arr_val_arrayMap18
				_ = arr_go_arrayMap18
				res_go_arrayMap18 := make([]gopurs_runtime.Value, len(arr_go_arrayMap18))
				for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
					res_go_arrayMap18[i_arrayMap18] = gopurs_runtime.Apply(arrayIntrinsic_callback_22, gopurs_runtime.Str(v_arrayMap18))
				}
				return res_go_arrayMap18
			}()), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V3))), gopurs_runtime.Apply(traverse9_4_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V4)), gopurs_runtime.StringArray([]string{__local_var_8_18.P_a.StrVal()})), gopurs_runtime.Apply(traverse9_4_3, __local_var_8_18.P_fa)), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array(__local_var_8_18.P_zArrayA))), gopurs_runtime.StringArray([]string{__local_var_9_19.P_nested.P_a.StrVal()})), gopurs_runtime.Apply(traverse9_4_3, __local_var_9_19.P_nested.P_fa)), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array(__local_var_9_19.P_nested.P_zArrayA))))
		case 1168316772:
			arrayIntrinsic_arg_22 := func(v1_5 gopurs_runtime.Value) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_5})
			}
			_ = arrayIntrinsic_arg_22
			arrayIntrinsic_arg_27 := gopurs_runtime.Apply2(traverse6_1_0, gopurs_runtime.Apply(traverse7_2_1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_5 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_23 := gopurs_runtime.Func3(func(v2_6 gopurs_runtime.Value, v3_7 gopurs_runtime.Value, v4_8 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordUpdate1(v1_5, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_5, "nested"), "a", v2_6, "fa", v3_7, "zArrayA", v4_8))
				})
				_ = arrayIntrinsic_arg_23
				arrayIntrinsic_arg_24 := []string{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_5, "nested"), "a").StrVal()}
				_ = arrayIntrinsic_arg_24
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap11 := arrayIntrinsic_arg_24
					_ = arr_val_arrayMap11
					arrayIntrinsic_callback_25 := arrayIntrinsic_arg_23
					arr_go_arrayMap11 := arr_val_arrayMap11
					_ = arr_go_arrayMap11
					res_go_arrayMap11 := make([]gopurs_runtime.Value, len(arr_go_arrayMap11))
					for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
						res_go_arrayMap11[i_arrayMap11] = gopurs_runtime.Apply(arrayIntrinsic_callback_25, gopurs_runtime.Str(v_arrayMap11))
					}
					return res_go_arrayMap11
				}()), gopurs_runtime.Apply(traverse9_4_3, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_5, "nested"), "fa"))), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_5, "nested"), "zArrayA")))
			}), func(v1_5 GRec_Main_1408298119) gopurs_runtime.Value {
				arrayIntrinsic_arg_25 := gopurs_runtime.Func3(func(v2_6 gopurs_runtime.Value, v3_7 gopurs_runtime.Value, v4_8 gopurs_runtime.Value) gopurs_runtime.Value {
					return func() gopurs_runtime.Value {
						orig := func() struct {
							P_nested struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							}
						} {
							clone := v1_5
							clone.P_nested = func() struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							} {
								clone := v1_5.P_nested
								clone.P_a = v2_6
								clone.P_fa = v3_7
								clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_8)
								return clone
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_25
				arrayIntrinsic_arg_26 := []string{v1_5.P_nested.P_a.StrVal()}
				_ = arrayIntrinsic_arg_26
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap11 := arrayIntrinsic_arg_26
					_ = arr_val_arrayMap11
					arrayIntrinsic_callback_27 := arrayIntrinsic_arg_25
					arr_go_arrayMap11 := arr_val_arrayMap11
					_ = arr_go_arrayMap11
					res_go_arrayMap11 := make([]gopurs_runtime.Value, len(arr_go_arrayMap11))
					for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
						res_go_arrayMap11[i_arrayMap11] = gopurs_runtime.Apply(arrayIntrinsic_callback_27, gopurs_runtime.Str(v_arrayMap11))
					}
					return res_go_arrayMap11
				}()), gopurs_runtime.Apply(traverse9_4_3, v1_5.P_nested.P_fa)), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array(v1_5.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0)
			_ = arrayIntrinsic_arg_27
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap5 := arrayIntrinsic_arg_27
				_ = arr_val_arrayMap5
				arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
				_ = arr_go_arrayMap5
				res_go_arrayMap5 := make([]*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap5))
				for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
					res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_22(v_arrayMap5)
				}
				return res_go_arrayMap5
			}(), 1168316772))
		}
	}
	{
		return gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_sequenceStr(dictTraversable_0 *Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Call_Data_Traversable_sequence(dictTraversable_0), gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
}

func Call_Main_sequenceStr__258014610(__eta0_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	traverse6_1_0 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	_ = traverse6_1_0
	traverse7_2_1 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	_ = traverse7_2_1
	traverse8_3_2 := gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_3
	}))
	_ = traverse8_3_2
	traverse9_4_3 := gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_4
	}))
	_ = traverse9_4_3
	if __eta0_0.Type == 9 {
		switch __eta0_0.IntVal {
		case 3852365315:
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
		case 769986722:
			arrayIntrinsic_arg_5 := func(v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
				__pctor_app_4_0 := v2_5
				return gopurs_runtime.Func(func(__pa_4_900004 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_4_0, gopurs_runtime.ArrayValues(__pa_4_900004)}))}
				})
			}
			_ = arrayIntrinsic_arg_5
			arrayIntrinsic_arg_6 := (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0
			_ = arrayIntrinsic_arg_6
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap6 := arrayIntrinsic_arg_6
				_ = arr_val_arrayMap6
				arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
				_ = arr_go_arrayMap6
				res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
				for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
					res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_5(v_arrayMap6)
				}
				return res_go_arrayMap6
			}()), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V1))))
		case 2727978561:
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0}))}))
		case 1830062304:
			arrayIntrinsic_arg_7 := func(v1_5 gopurs_runtime.Value) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_5})
			}
			_ = arrayIntrinsic_arg_7
			arrayIntrinsic_arg_8 := gopurs_runtime.Apply(traverse9_4_3, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0)
			_ = arrayIntrinsic_arg_8
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap5 := arrayIntrinsic_arg_8
				_ = arr_val_arrayMap5
				arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
				_ = arr_go_arrayMap5
				res_go_arrayMap5 := make([]*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap5))
				for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
					res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_7(v_arrayMap5)
				}
				return res_go_arrayMap5
			}(), 1830062304))
		case 3190619783:
			__local_var_5_9 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0
			arrayIntrinsic_arg_10 := gopurs_runtime.Func3(func(v1_6 gopurs_runtime.Value, v2_7 gopurs_runtime.Value, v3_8 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
					return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_383962043 {
					originalRecord := __local_var_5_9
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_a           gopurs_runtime.Value
						P_arrayIgnore []int64
						P_fIgnore     gopurs_runtime.Value
						P_fa          gopurs_runtime.Value
						P_ignore      int64
						P_zArrayA     gopurs_runtime.Value
					}
					clone.P_arrayIgnore = originalRecord.P_arrayIgnore
					clone.P_fIgnore = originalRecord.P_fIgnore
					clone.P_ignore = originalRecord.P_ignore
					clone.P_a = v1_6
					clone.P_fa = v2_7
					clone.P_zArrayA = v3_8
					return clone
				}())}))}
			})
			_ = arrayIntrinsic_arg_10
			arrayIntrinsic_arg_11 := __local_var_5_9.P_a
			_ = arrayIntrinsic_arg_11
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap8 := arrayIntrinsic_arg_11
				_ = arr_val_arrayMap8
				arrayIntrinsic_callback_12 := arrayIntrinsic_arg_10
				arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
				_ = arr_go_arrayMap8
				res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
				for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
					res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_12, v_arrayMap8)
				}
				return res_go_arrayMap8
			}()), gopurs_runtime.Apply(traverse9_4_3, __local_var_5_9.P_fa)), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array(__local_var_5_9.P_zArrayA))))
		case 108241190:
			__local_var_5_12 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0
			arrayIntrinsic_arg_13 := gopurs_runtime.Func3(func(v1_6 gopurs_runtime.Value, v2_7 gopurs_runtime.Value, v3_8 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
					clone := __local_var_5_12
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := __local_var_5_12.P_nested
						clone.P_a = v1_6
						clone.P_fa = v2_7
						clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_8)
						return clone
					}()
					return clone
				}()}))}
			})
			_ = arrayIntrinsic_arg_13
			arrayIntrinsic_arg_14 := __local_var_5_12.P_nested.P_a
			_ = arrayIntrinsic_arg_14
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap8 := arrayIntrinsic_arg_14
				_ = arr_val_arrayMap8
				arrayIntrinsic_callback_15 := arrayIntrinsic_arg_13
				arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
				_ = arr_go_arrayMap8
				res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
				for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
					res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_15, v_arrayMap8)
				}
				return res_go_arrayMap8
			}()), gopurs_runtime.Apply(traverse9_4_3, __local_var_5_12.P_nested.P_fa)), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array(__local_var_5_12.P_nested.P_zArrayA))))
		case 2066233029:
			__local_var_5_15 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0
			__local_var_6_16 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V2
			__local_var_7_17 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V5
			__local_var_8_18 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V6
			__local_var_9_19 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V7
			arrayIntrinsic_arg_20 := gopurs_runtime.Func5(func(v8_10 gopurs_runtime.Value, v9_11 gopurs_runtime.Value, v10_12 gopurs_runtime.Value, v11_13 gopurs_runtime.Value, v12_14 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func4(func(v13_15 gopurs_runtime.Value, v14_16 gopurs_runtime.Value, v15_17 gopurs_runtime.Value, v16_18 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __local_var_5_15, v8_10, __local_var_6_16, gopurs_runtime.ArrayValues(v9_11), v10_12, __local_var_7_17, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := __local_var_8_18
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_a           gopurs_runtime.Value
							P_arrayIgnore []int64
							P_fIgnore     gopurs_runtime.Value
							P_fa          gopurs_runtime.Value
							P_ignore      int64
							P_zArrayA     gopurs_runtime.Value
						}
						clone.P_arrayIgnore = originalRecord.P_arrayIgnore
						clone.P_fIgnore = originalRecord.P_fIgnore
						clone.P_ignore = originalRecord.P_ignore
						clone.P_a = v11_13
						clone.P_fa = v12_14
						clone.P_zArrayA = v13_15
						return clone
					}()), func() GRec_Main_1408298119 {
						clone := __local_var_9_19
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := __local_var_9_19.P_nested
							clone.P_a = v14_16
							clone.P_fa = v15_17
							clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_18)
							return clone
						}()
						return clone
					}()}))}
				})
			})
			_ = arrayIntrinsic_arg_20
			arrayIntrinsic_arg_21 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V1
			_ = arrayIntrinsic_arg_21
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap18 := arrayIntrinsic_arg_21
				_ = arr_val_arrayMap18
				arrayIntrinsic_callback_22 := arrayIntrinsic_arg_20
				arr_go_arrayMap18 := gopurs_runtime.ArrayValues(arr_val_arrayMap18)
				_ = arr_go_arrayMap18
				res_go_arrayMap18 := make([]gopurs_runtime.Value, len(arr_go_arrayMap18))
				for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
					res_go_arrayMap18[i_arrayMap18] = gopurs_runtime.Apply(arrayIntrinsic_callback_22, v_arrayMap18)
				}
				return res_go_arrayMap18
			}()), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V3))), gopurs_runtime.Apply(traverse9_4_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V4)), __local_var_8_18.P_a), gopurs_runtime.Apply(traverse9_4_3, __local_var_8_18.P_fa)), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array(__local_var_8_18.P_zArrayA))), __local_var_9_19.P_nested.P_a), gopurs_runtime.Apply(traverse9_4_3, __local_var_9_19.P_nested.P_fa)), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array(__local_var_9_19.P_nested.P_zArrayA))))
		case 1168316772:
			arrayIntrinsic_arg_22 := func(v1_5 gopurs_runtime.Value) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_5})
			}
			_ = arrayIntrinsic_arg_22
			arrayIntrinsic_arg_27 := gopurs_runtime.Apply2(traverse6_1_0, gopurs_runtime.Apply(traverse7_2_1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_5 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_23 := gopurs_runtime.Func3(func(v2_6 gopurs_runtime.Value, v3_7 gopurs_runtime.Value, v4_8 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordUpdate1(v1_5, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_5, "nested"), "a", v2_6, "fa", v3_7, "zArrayA", v4_8))
				})
				_ = arrayIntrinsic_arg_23
				arrayIntrinsic_arg_24 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_5, "nested"), "a")
				_ = arrayIntrinsic_arg_24
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap11 := arrayIntrinsic_arg_24
					_ = arr_val_arrayMap11
					arrayIntrinsic_callback_25 := arrayIntrinsic_arg_23
					arr_go_arrayMap11 := gopurs_runtime.ArrayValues(arr_val_arrayMap11)
					_ = arr_go_arrayMap11
					res_go_arrayMap11 := make([]gopurs_runtime.Value, len(arr_go_arrayMap11))
					for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
						res_go_arrayMap11[i_arrayMap11] = gopurs_runtime.Apply(arrayIntrinsic_callback_25, v_arrayMap11)
					}
					return res_go_arrayMap11
				}()), gopurs_runtime.Apply(traverse9_4_3, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_5, "nested"), "fa"))), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_5, "nested"), "zArrayA")))
			}), func(v1_5 GRec_Main_1408298119) gopurs_runtime.Value {
				arrayIntrinsic_arg_25 := gopurs_runtime.Func3(func(v2_6 gopurs_runtime.Value, v3_7 gopurs_runtime.Value, v4_8 gopurs_runtime.Value) gopurs_runtime.Value {
					return func() gopurs_runtime.Value {
						orig := func() struct {
							P_nested struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							}
						} {
							clone := v1_5
							clone.P_nested = func() struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							} {
								clone := v1_5.P_nested
								clone.P_a = v2_6
								clone.P_fa = v3_7
								clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_8)
								return clone
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_25
				arrayIntrinsic_arg_26 := v1_5.P_nested.P_a
				_ = arrayIntrinsic_arg_26
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap11 := arrayIntrinsic_arg_26
					_ = arr_val_arrayMap11
					arrayIntrinsic_callback_27 := arrayIntrinsic_arg_25
					arr_go_arrayMap11 := gopurs_runtime.ArrayValues(arr_val_arrayMap11)
					_ = arr_go_arrayMap11
					res_go_arrayMap11 := make([]gopurs_runtime.Value, len(arr_go_arrayMap11))
					for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
						res_go_arrayMap11[i_arrayMap11] = gopurs_runtime.Apply(arrayIntrinsic_callback_27, v_arrayMap11)
					}
					return res_go_arrayMap11
				}()), gopurs_runtime.Apply(traverse9_4_3, v1_5.P_nested.P_fa)), gopurs_runtime.Apply(traverse8_3_2, gopurs_runtime.Array(v1_5.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(__eta0_0.UnsafePtr).V0)
			_ = arrayIntrinsic_arg_27
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap5 := arrayIntrinsic_arg_27
				_ = arr_val_arrayMap5
				arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
				_ = arr_go_arrayMap5
				res_go_arrayMap5 := make([]*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap5))
				for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
					res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_22(v_arrayMap5)
				}
				return res_go_arrayMap5
			}(), 1168316772))
		}
	}
	{
		return gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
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

func UnboxRec_Main_2023679871(orig gopurs_runtime.Value) GRec_Main_2023679871 {
	_ = orig
	clone := struct {
		P_a           []string
		P_arrayIgnore []int64
		P_fIgnore     []int64
		P_fa          [][]string
		P_ignore      int64
		P_zArrayA     [][]string
	}{}
	clone.P_a = gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(orig, "a"))
	clone.P_arrayIgnore = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "arrayIgnore"))
	clone.P_fIgnore = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "fIgnore"))
	clone.P_fa = func() [][]string {
		arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "fa"))
		unboxed := make([][]string, len(arr))
		for i, v := range arr {
			unboxed[i] = gopurs_runtime.BorrowStringArray(v)
		}
		return unboxed
	}()
	clone.P_ignore = gopurs_runtime.RecordGet(orig, "ignore").IntVal
	clone.P_zArrayA = func() [][]string {
		arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "zArrayA"))
		unboxed := make([][]string, len(arr))
		for i, v := range arr {
			unboxed[i] = gopurs_runtime.BorrowStringArray(v)
		}
		return unboxed
	}()
	return clone
}

func UnboxRec_Main_2562909917(orig gopurs_runtime.Value) GRec_Main_2562909917 {
	_ = orig
	clone := struct {
		P_a           gopurs_runtime.Value
		P_arrayIgnore []int64
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_zArrayA     []gopurs_runtime.Value
	}{}
	clone.P_a = gopurs_runtime.RecordGet(orig, "a")
	clone.P_arrayIgnore = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "arrayIgnore"))
	clone.P_fIgnore = gopurs_runtime.RecordGet(orig, "fIgnore")
	clone.P_fa = gopurs_runtime.RecordGet(orig, "fa")
	clone.P_ignore = gopurs_runtime.RecordGet(orig, "ignore").IntVal
	clone.P_zArrayA = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "zArrayA"))
	return clone
}

func UnboxRec_Main_2827508889(orig gopurs_runtime.Value) GRec_Main_2827508889 {
	_ = orig
	clone := struct {
		P_a           string
		P_arrayIgnore []int64
		P_fIgnore     []int64
		P_fa          []string
		P_ignore      int64
		P_zArrayA     []string
	}{}
	clone.P_a = gopurs_runtime.RecordGet(orig, "a").StrVal()
	clone.P_arrayIgnore = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "arrayIgnore"))
	clone.P_fIgnore = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "fIgnore"))
	clone.P_fa = gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(orig, "fa"))
	clone.P_ignore = gopurs_runtime.RecordGet(orig, "ignore").IntVal
	clone.P_zArrayA = gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(orig, "zArrayA"))
	return clone
}

func BoxRec_Main_2023679871(orig GRec_Main_2023679871) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.StringArray(orig.P_a), gopurs_runtime.IntArray(orig.P_arrayIgnore), gopurs_runtime.IntArray(orig.P_fIgnore), func() gopurs_runtime.Value {
		arr := orig.P_fa
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.StringArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}(), gopurs_runtime.Int(orig.P_ignore), func() gopurs_runtime.Value {
		arr := orig.P_zArrayA
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.StringArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}()})
}

func BoxRec_Main_2562909917(orig GRec_Main_2562909917) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{orig.P_a, gopurs_runtime.IntArray(orig.P_arrayIgnore), orig.P_fIgnore, orig.P_fa, gopurs_runtime.Int(orig.P_ignore), gopurs_runtime.Array(orig.P_zArrayA)})
}

func BoxRec_Main_2827508889(orig GRec_Main_2827508889) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(orig.P_a), gopurs_runtime.IntArray(orig.P_arrayIgnore), gopurs_runtime.IntArray(orig.P_fIgnore), gopurs_runtime.StringArray(orig.P_fa), gopurs_runtime.Int(orig.P_ignore), gopurs_runtime.StringArray(orig.P_zArrayA)})
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("eq")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("nested")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("a", "arrayIgnore", "fIgnore", "fa", "ignore", "zArrayA")
