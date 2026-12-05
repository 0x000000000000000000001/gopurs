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

type GRec_Main_2153099396 = struct {
	P_a           []string
	P_arrayIgnore []int64
	P_fIgnore     gopurs_runtime.Value
	P_fa          gopurs_runtime.Value
	P_ignore      int64
	P_zArrayA     []gopurs_runtime.Value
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

type GRec_Main_3399048802 = struct {
	P_a           string
	P_arrayIgnore []int64
	P_fIgnore     gopurs_runtime.Value
	P_fa          gopurs_runtime.Value
	P_ignore      int64
	P_zArrayA     []gopurs_runtime.Value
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

type GRec_Main_878338854 = struct {
	P_a           gopurs_runtime.Value
	P_arrayIgnore []int64
	P_fIgnore     []int64
	P_fa          gopurs_runtime.Value
	P_ignore      int64
	P_zArrayA     gopurs_runtime.Value
}

func Get_Main_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_identity)
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray
}

var cache_Main_pure gopurs_runtime.Value
var once_Main_pure sync.Once

func Get_Main_pure() gopurs_runtime.Value {
	once_Main_pure.Do(func() {
		cache_Main_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()).V1
	})
	return cache_Main_pure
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

var cache_Main_eqArray1 gopurs_runtime.Value
var once_Main_eqArray1 sync.Once

func Get_Main_eqArray1() gopurs_runtime.Value {
	once_Main_eqArray1.Do(func() {
		cache_Main_eqArray1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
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

var cache_Main_eqArray3 gopurs_runtime.Value
var once_Main_eqArray3 sync.Once

func Get_Main_eqArray3() gopurs_runtime.Value {
	once_Main_eqArray3.Do(func() {
		cache_Main_eqArray3 = func() gopurs_runtime.Value {
			var __local_var_0_1 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_0_1
			var __local_var_1_2 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_1_2
			__local_var_2_3 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			__local_var_3_4 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			__local_var_0_0 := func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_4, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_5, "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_3_4.V0, gopurs_runtime.RecordGet(ra_4, "arrayIgnore"), gopurs_runtime.RecordGet(rb_5, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_2_3.V0, gopurs_runtime.RecordGet(ra_4, "fIgnore"), gopurs_runtime.RecordGet(rb_5, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_1_2.V0, gopurs_runtime.RecordGet(ra_4, "fa"), gopurs_runtime.RecordGet(rb_5, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_4, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_5, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_0_1.V0, gopurs_runtime.RecordGet(ra_4, "zArrayA"), gopurs_runtime.RecordGet(rb_5, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_0_0(gopurs_runtime.RecordGet(ra_1, "nested"), gopurs_runtime.RecordGet(rb_2, "nested"))
			})))
		}()
	})
	return cache_Main_eqArray3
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
	return gopurs_runtime.Func4(Call_Main_eqM)
}

var cache_Main_eqArray4 gopurs_runtime.Value
var once_Main_eqArray4 sync.Once

func Get_Main_eqArray4() gopurs_runtime.Value {
	once_Main_eqArray4.Do(func() {
		cache_Main_eqArray4 = Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_2(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}))
	})
	return cache_Main_eqArray4
}

func Get_Main_traverseStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictTraversable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_traverseStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](dictTraversable_0_box))
	})
}

var cache_Main_m0 gopurs_runtime.Value
var once_Main_m0 sync.Once

func Get_Main_m0() gopurs_runtime.Value {
	once_Main_m0.Do(func() {
		cache_Main_m0 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(Rebox_Main_3741832558_67812977(nil))}
	})
	return cache_Main_m0
}

func Get_Main_traverseStr__380323039() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__380323039(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m1 gopurs_runtime.Value
var once_Main_m1 sync.Once

func Get_Main_m1() gopurs_runtime.Value {
	once_Main_m1.Do(func() {
		cache_Main_m1 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer(Rebox_Main_4004653231_3660606000((&Constructor_Main_M1[gopurs_runtime.Value, string]{1, "a", gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"b", "c"}))})))}
	})
	return cache_Main_m1
}

func Get_Main_traverseStr__2707862366() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__2707862366(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m2 gopurs_runtime.Value
var once_Main_m2 sync.Once

func Get_Main_m2() gopurs_runtime.Value {
	once_Main_m2.Do(func() {
		cache_Main_m2 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer(Rebox_Main_4256935660_1521903347((&Constructor_Main_M2[gopurs_runtime.Value, string]{1, int64(0)})))}
	})
	return cache_Main_m2
}

func Get_Main_traverseStr__658691805() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__658691805(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m3 gopurs_runtime.Value
var once_Main_m3 sync.Once

func Get_Main_m3() gopurs_runtime.Value {
	once_Main_m3.Do(func() {
		cache_Main_m3 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer(Rebox_Main_2785108781_2554376626((&Constructor_Main_M3[gopurs_runtime.Value, string]{1, gopurs_runtime.StringArray([]string{"a", "b", "c"})})))}
	})
	return cache_Main_m3
}

func Get_Main_traverseStr__712618076() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__712618076(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m4 gopurs_runtime.Value
var once_Main_m4 sync.Once

func Get_Main_m4() gopurs_runtime.Value {
	once_Main_m4.Do(func() {
		cache_Main_m4 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer(Rebox_Main_1039524714_2770120821((&Constructor_Main_M4[gopurs_runtime.Value, string]{1, func(record GRec_Main_2827508889) GRec_Main_3399048802 {
			return GRec_Main_3399048802{record.P_a, record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))})))}
	})
	return cache_Main_m4
}

func Get_Main_traverseStr__4163640027() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__4163640027(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m5 gopurs_runtime.Value
var once_Main_m5 sync.Once

func Get_Main_m5() gopurs_runtime.Value {
	once_Main_m5.Do(func() {
		cache_Main_m5 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer(Rebox_Main_1302345387_2067946548((&Constructor_Main_M5[gopurs_runtime.Value, string]{1, struct {
			P_nested GRec_Main_3399048802
		}{func(record GRec_Main_2827508889) GRec_Main_3399048802 {
			return GRec_Main_3399048802{record.P_a, record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}})))}
	})
	return cache_Main_m5
}

func Get_Main_traverseStr__2196212058() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__2196212058(__eta_norm_0_unused_0_box))
	})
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

func Get_Main_traverseStr__147041497() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__147041497(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m7 gopurs_runtime.Value
var once_Main_m7 sync.Once

func Get_Main_m7() gopurs_runtime.Value {
	once_Main_m7.Do(func() {
		cache_Main_m7 = gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer(Rebox_Main_82800937_961717174((&Constructor_Main_M7[gopurs_runtime.Value, string]{1, func() gopurs_runtime.Value {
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
		}()})))}
	})
	return cache_Main_m7
}

func Get_Main_traverseStr__200967768() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__200967768(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_sequenceStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictTraversable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sequenceStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](dictTraversable_0_box))
	})
}

var cache_Main_m0_prime_ gopurs_runtime.Value
var once_Main_m0_prime_ sync.Once

func Get_Main_m0_prime_() gopurs_runtime.Value {
	once_Main_m0_prime_.Do(func() {
		cache_Main_m0_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(Rebox_Main_3974551048_67812977(nil))}
	})
	return cache_Main_m0_prime_
}

func Get_Main_sequenceStr__1310010878() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__1310010878(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m1_prime_ gopurs_runtime.Value
var once_Main_m1_prime_ sync.Once

func Get_Main_m1_prime_() gopurs_runtime.Value {
	once_Main_m1_prime_.Do(func() {
		cache_Main_m1_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer(Rebox_Main_1951009097_3660606000((&Constructor_Main_M1[gopurs_runtime.Value, []string]{1, []string{"a"}, gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
			arr := [][]string{[]string{"b"}, []string{"c"}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.StringArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}())})))}
	})
	return cache_Main_m1_prime_
}

func Get_Main_sequenceStr__3939787455() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__3939787455(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m2_prime_ gopurs_runtime.Value
var once_Main_m2_prime_ sync.Once

func Get_Main_m2_prime_() gopurs_runtime.Value {
	once_Main_m2_prime_.Do(func() {
		cache_Main_m2_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer(Rebox_Main_2857385098_1521903347((&Constructor_Main_M2[gopurs_runtime.Value, []string]{1, int64(0)})))}
	})
	return cache_Main_m2_prime_
}

func Get_Main_sequenceStr__604862972() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__604862972(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m3_prime_ gopurs_runtime.Value
var once_Main_m3_prime_ sync.Once

func Get_Main_m3_prime_() gopurs_runtime.Value {
	once_Main_m3_prime_.Do(func() {
		cache_Main_m3_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer(Rebox_Main_1019686859_2554376626((&Constructor_Main_M3[gopurs_runtime.Value, []string]{1, func() gopurs_runtime.Value {
			arr := [][]string{[]string{"a"}, []string{"b"}, []string{"c"}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.StringArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()})))}
	})
	return cache_Main_m3_prime_
}

func Get_Main_sequenceStr__3339932093() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__3339932093(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m4_prime_ gopurs_runtime.Value
var once_Main_m4_prime_ sync.Once

func Get_Main_m4_prime_() gopurs_runtime.Value {
	once_Main_m4_prime_.Do(func() {
		cache_Main_m4_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer(Rebox_Main_2381891596_2770120821((&Constructor_Main_M4[gopurs_runtime.Value, []string]{1, func(record GRec_Main_2023679871) GRec_Main_2153099396 {
			return GRec_Main_2153099396{record.P_a, record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), func() gopurs_runtime.Value {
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
		}(UnboxRec_Main_2023679871(Get_Main_recordValue_prime_()))})))}
	})
	return cache_Main_m4_prime_
}

func Get_Main_sequenceStr__1887960570() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__1887960570(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m5_prime_ gopurs_runtime.Value
var once_Main_m5_prime_ sync.Once

func Get_Main_m5_prime_() gopurs_runtime.Value {
	once_Main_m5_prime_.Do(func() {
		cache_Main_m5_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer(Rebox_Main_358349645_2067946548((&Constructor_Main_M5[gopurs_runtime.Value, []string]{1, struct {
			P_nested GRec_Main_2153099396
		}{func(record GRec_Main_2023679871) GRec_Main_2153099396 {
			return GRec_Main_2153099396{record.P_a, record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), func() gopurs_runtime.Value {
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
		}(UnboxRec_Main_2023679871(Get_Main_recordValue_prime_()))}})))}
	})
	return cache_Main_m5_prime_
}

func Get_Main_sequenceStr__222769851() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__222769851(__eta_norm_0_unused_0_box))
	})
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

func Get_Main_sequenceStr__1182812664() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__1182812664(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m7_prime_ gopurs_runtime.Value
var once_Main_m7_prime_ sync.Once

func Get_Main_m7_prime_() gopurs_runtime.Value {
	once_Main_m7_prime_.Do(func() {
		cache_Main_m7_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer(Rebox_Main_3721994703_961717174((&Constructor_Main_M7[gopurs_runtime.Value, []string]{1, func() gopurs_runtime.Value {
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
		}()})))}
	})
	return cache_Main_m7_prime_
}

func Get_Main_sequenceStr__3917881785() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__3917881785(__eta_norm_0_unused_0_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m0", 13))
		__local_var_1_1 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_4(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(Rebox_Main_3741832558_67812977(nil))})).IntVal) != (0)
		__local_var_2_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Bool(__local_var_1_1))
		__local_var_3_3 := gopurs_runtime.Apply(__local_var_2_2, gopurs_runtime.Value{})
		_ = __local_var_3_3
		__local_var_4_4 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m1", 13))
		__local_var_5_5 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_6(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__2707862366(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m1())).IntVal) != (0)
		__local_var_6_6 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_6_7 := gopurs_runtime.Apply(__local_var_4_4, gopurs_runtime.Bool(__local_var_5_5))
			__local_var_7_8 := gopurs_runtime.Apply(__local_var_6_7, gopurs_runtime.Value{})
			_ = __local_var_7_8
			__local_var_8_9 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m2", 13))
			__local_var_9_10 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_8(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer(Rebox_Main_4256935660_1521903347((&Constructor_Main_M2[gopurs_runtime.Value, string]{1, int64(0)})))})).IntVal) != (0)
			__local_var_10_11 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_10_12 := gopurs_runtime.Apply(__local_var_8_9, gopurs_runtime.Bool(__local_var_9_10))
				__local_var_11_13 := gopurs_runtime.Apply(__local_var_10_12, gopurs_runtime.Value{})
				_ = __local_var_11_13
				__local_var_12_14 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m3", 13))
				__local_var_13_15 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_10(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__712618076(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m3())).IntVal) != (0)
				__local_var_14_16 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					__local_var_14_17 := gopurs_runtime.Apply(__local_var_12_14, gopurs_runtime.Bool(__local_var_13_15))
					__local_var_15_18 := gopurs_runtime.Apply(__local_var_14_17, gopurs_runtime.Value{})
					_ = __local_var_15_18
					__local_var_16_19 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m4", 13))
					__local_var_17_20 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_12(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__4163640027(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
						return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
					}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))})), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer(Rebox_Main_1039524714_2770120821((&Constructor_Main_M4[gopurs_runtime.Value, string]{1, func(record GRec_Main_2827508889) GRec_Main_3399048802 {
						return GRec_Main_3399048802{record.P_a, record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
					}(UnboxRec_Main_2827508889(Get_Main_recordValue()))})))})).IntVal) != (0)
					__local_var_18_21 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						__local_var_18_22 := gopurs_runtime.Apply(__local_var_16_19, gopurs_runtime.Bool(__local_var_17_20))
						__local_var_19_23 := gopurs_runtime.Apply(__local_var_18_22, gopurs_runtime.Value{})
						_ = __local_var_19_23
						__local_var_20_24 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m5", 13))
						__local_var_21_25 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_14(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__2196212058(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m5())).IntVal) != (0)
						__local_var_22_26 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							__local_var_22_27 := gopurs_runtime.Apply(__local_var_20_24, gopurs_runtime.Bool(__local_var_21_25))
							__local_var_23_28 := gopurs_runtime.Apply(__local_var_22_27, gopurs_runtime.Value{})
							_ = __local_var_23_28
							__local_var_24_29 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m6", 13))
							__local_var_25_30 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_16(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__147041497(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m6())).IntVal) != (0)
							__local_var_26_31 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								__local_var_26_32 := gopurs_runtime.Apply(__local_var_24_29, gopurs_runtime.Bool(__local_var_25_30))
								__local_var_27_33 := gopurs_runtime.Apply(__local_var_26_32, gopurs_runtime.Value{})
								_ = __local_var_27_33
								__local_var_28_34 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m7", 13))
								__local_var_29_35 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_18(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__200967768(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m7())).IntVal) != (0)
								__local_var_30_36 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									__local_var_30_37 := gopurs_runtime.Apply(__local_var_28_34, gopurs_runtime.Bool(__local_var_29_35))
									__local_var_31_38 := gopurs_runtime.Apply(__local_var_30_37, gopurs_runtime.Value{})
									_ = __local_var_31_38
									__local_var_32_39 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m0", 13))
									__local_var_33_40 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_20(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(Rebox_Main_3741832558_67812977(nil))})).IntVal) != (0)
									__local_var_34_41 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
										__local_var_34_42 := gopurs_runtime.Apply(__local_var_32_39, gopurs_runtime.Bool(__local_var_33_40))
										__local_var_35_43 := gopurs_runtime.Apply(__local_var_34_42, gopurs_runtime.Value{})
										_ = __local_var_35_43
										__local_var_36_44 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m1", 13))
										__local_var_37_45 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_22(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__3939787455(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m1())).IntVal) != (0)
										__local_var_38_46 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
											__local_var_38_47 := gopurs_runtime.Apply(__local_var_36_44, gopurs_runtime.Bool(__local_var_37_45))
											__local_var_39_48 := gopurs_runtime.Apply(__local_var_38_47, gopurs_runtime.Value{})
											_ = __local_var_39_48
											__local_var_40_49 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m2", 13))
											__local_var_41_50 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_24(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer(Rebox_Main_4256935660_1521903347((&Constructor_Main_M2[gopurs_runtime.Value, string]{1, int64(0)})))})).IntVal) != (0)
											__local_var_42_51 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												__local_var_42_52 := gopurs_runtime.Apply(__local_var_40_49, gopurs_runtime.Bool(__local_var_41_50))
												__local_var_43_53 := gopurs_runtime.Apply(__local_var_42_52, gopurs_runtime.Value{})
												_ = __local_var_43_53
												__local_var_44_54 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m3", 13))
												__local_var_45_55 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_26(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__3339932093(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m3())).IntVal) != (0)
												__local_var_46_56 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
													__local_var_46_57 := gopurs_runtime.Apply(__local_var_44_54, gopurs_runtime.Bool(__local_var_45_55))
													__local_var_47_58 := gopurs_runtime.Apply(__local_var_46_57, gopurs_runtime.Value{})
													_ = __local_var_47_58
													__local_var_48_59 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m4", 13))
													__local_var_49_60 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_28(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__1887960570(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2023679871) GRec_Main_2562909917 {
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
													}(UnboxRec_Main_2023679871(Get_Main_recordValue_prime_()))}))})), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer(Rebox_Main_1039524714_2770120821((&Constructor_Main_M4[gopurs_runtime.Value, string]{1, func(record GRec_Main_2827508889) GRec_Main_3399048802 {
														return GRec_Main_3399048802{record.P_a, record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
													}(UnboxRec_Main_2827508889(Get_Main_recordValue()))})))})).IntVal) != (0)
													__local_var_50_61 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														__local_var_50_62 := gopurs_runtime.Apply(__local_var_48_59, gopurs_runtime.Bool(__local_var_49_60))
														__local_var_51_63 := gopurs_runtime.Apply(__local_var_50_62, gopurs_runtime.Value{})
														_ = __local_var_51_63
														__local_var_52_64 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m5", 13))
														__local_var_53_65 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_30(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__222769851(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m5())).IntVal) != (0)
														__local_var_54_66 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
															__local_var_54_67 := gopurs_runtime.Apply(__local_var_52_64, gopurs_runtime.Bool(__local_var_53_65))
															__local_var_55_68 := gopurs_runtime.Apply(__local_var_54_67, gopurs_runtime.Value{})
															_ = __local_var_55_68
															__local_var_56_69 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m6", 13))
															__local_var_57_70 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_32(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__1182812664(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m6())).IntVal) != (0)
															__local_var_58_71 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																__local_var_58_72 := gopurs_runtime.Apply(__local_var_56_69, gopurs_runtime.Bool(__local_var_57_70))
																__local_var_59_73 := gopurs_runtime.Apply(__local_var_58_72, gopurs_runtime.Value{})
																_ = __local_var_59_73
																__local_var_60_74 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m7", 13))
																__local_var_61_75 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{}, Get_Main___cached_dict_34(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__3917881785(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m7())).IntVal) != (0)
																__local_var_62_76 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	__local_var_62_77 := gopurs_runtime.Apply(__local_var_60_74, gopurs_runtime.Bool(__local_var_61_75))
																	__local_var_63_78 := gopurs_runtime.Apply(__local_var_62_77, gopurs_runtime.Value{})
																	_ = __local_var_63_78
																	return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
																})
																return gopurs_runtime.Apply(__local_var_62_76, gopurs_runtime.Value{})
															})
															return gopurs_runtime.Apply(__local_var_58_71, gopurs_runtime.Value{})
														})
														return gopurs_runtime.Apply(__local_var_54_66, gopurs_runtime.Value{})
													})
													return gopurs_runtime.Apply(__local_var_50_61, gopurs_runtime.Value{})
												})
												return gopurs_runtime.Apply(__local_var_46_56, gopurs_runtime.Value{})
											})
											return gopurs_runtime.Apply(__local_var_42_51, gopurs_runtime.Value{})
										})
										return gopurs_runtime.Apply(__local_var_38_46, gopurs_runtime.Value{})
									})
									return gopurs_runtime.Apply(__local_var_34_41, gopurs_runtime.Value{})
								})
								return gopurs_runtime.Apply(__local_var_30_36, gopurs_runtime.Value{})
							})
							return gopurs_runtime.Apply(__local_var_26_31, gopurs_runtime.Value{})
						})
						return gopurs_runtime.Apply(__local_var_22_26, gopurs_runtime.Value{})
					}
					return __local_var_18_21(gopurs_runtime.Value{})
				}
				return __local_var_14_16(gopurs_runtime.Value{})
			}
			return __local_var_10_11(gopurs_runtime.Value{})
		}
		return __local_var_6_6(gopurs_runtime.Value{})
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
		cache_Main___cached_dict_1 = func() gopurs_runtime.Value {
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
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_0_0(gopurs_runtime.RecordGet(ra_1, "nested"), gopurs_runtime.RecordGet(rb_2, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = func() gopurs_runtime.Value {
			__local_var_1_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_2_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_3_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_4_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_1_0 := func(ra_5 gopurs_runtime.Value, rb_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_5, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_6, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_4_4, "eq"), gopurs_runtime.RecordGet(ra_5, "arrayIgnore"), gopurs_runtime.RecordGet(rb_6, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_3, "eq"), gopurs_runtime.RecordGet(ra_5, "fIgnore"), gopurs_runtime.RecordGet(rb_6, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_2, "eq"), gopurs_runtime.RecordGet(ra_5, "fa"), gopurs_runtime.RecordGet(rb_6, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_5, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_6, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_1, "eq"), gopurs_runtime.RecordGet(ra_5, "zArrayA"), gopurs_runtime.RecordGet(rb_6, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_2 gopurs_runtime.Value, rb_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_1_0(gopurs_runtime.RecordGet(ra_2, "nested"), gopurs_runtime.RecordGet(rb_3, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = func() gopurs_runtime.Value {
			__local_var_1_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_2_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_3_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_4_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_1_0 := func(ra_5 gopurs_runtime.Value, rb_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_5, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_6, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_4_4, "eq"), gopurs_runtime.RecordGet(ra_5, "arrayIgnore"), gopurs_runtime.RecordGet(rb_6, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_3, "eq"), gopurs_runtime.RecordGet(ra_5, "fIgnore"), gopurs_runtime.RecordGet(rb_6, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_2, "eq"), gopurs_runtime.RecordGet(ra_5, "fa"), gopurs_runtime.RecordGet(rb_6, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_5, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_6, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_1, "eq"), gopurs_runtime.RecordGet(ra_5, "zArrayA"), gopurs_runtime.RecordGet(rb_6, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_2 gopurs_runtime.Value, rb_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_1_0(gopurs_runtime.RecordGet(ra_2, "nested"), gopurs_runtime.RecordGet(rb_3, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = func() gopurs_runtime.Value {
			__local_var_5_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_6_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_7_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_8_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_5_0 := func(ra_9 gopurs_runtime.Value, rb_10 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_9, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_10, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_8_4, "eq"), gopurs_runtime.RecordGet(ra_9, "arrayIgnore"), gopurs_runtime.RecordGet(rb_10, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_3, "eq"), gopurs_runtime.RecordGet(ra_9, "fIgnore"), gopurs_runtime.RecordGet(rb_10, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_2, "eq"), gopurs_runtime.RecordGet(ra_9, "fa"), gopurs_runtime.RecordGet(rb_10, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_9, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_10, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_1, "eq"), gopurs_runtime.RecordGet(ra_9, "zArrayA"), gopurs_runtime.RecordGet(rb_10, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_6 gopurs_runtime.Value, rb_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_5_0(gopurs_runtime.RecordGet(ra_6, "nested"), gopurs_runtime.RecordGet(rb_7, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = func() gopurs_runtime.Value {
			__local_var_5_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_6_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_7_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_8_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_5_0 := func(ra_9 gopurs_runtime.Value, rb_10 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_9, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_10, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_8_4, "eq"), gopurs_runtime.RecordGet(ra_9, "arrayIgnore"), gopurs_runtime.RecordGet(rb_10, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_3, "eq"), gopurs_runtime.RecordGet(ra_9, "fIgnore"), gopurs_runtime.RecordGet(rb_10, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_2, "eq"), gopurs_runtime.RecordGet(ra_9, "fa"), gopurs_runtime.RecordGet(rb_10, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_9, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_10, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_1, "eq"), gopurs_runtime.RecordGet(ra_9, "zArrayA"), gopurs_runtime.RecordGet(rb_10, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_6 gopurs_runtime.Value, rb_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_5_0(gopurs_runtime.RecordGet(ra_6, "nested"), gopurs_runtime.RecordGet(rb_7, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_6
}

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = func() gopurs_runtime.Value {
			__local_var_9_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_10_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_11_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_12_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_9_0 := func(ra_13 gopurs_runtime.Value, rb_14 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_13, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_14, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_12_4, "eq"), gopurs_runtime.RecordGet(ra_13, "arrayIgnore"), gopurs_runtime.RecordGet(rb_14, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_11_3, "eq"), gopurs_runtime.RecordGet(ra_13, "fIgnore"), gopurs_runtime.RecordGet(rb_14, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_10_2, "eq"), gopurs_runtime.RecordGet(ra_13, "fa"), gopurs_runtime.RecordGet(rb_14, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_13, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_14, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_9_1, "eq"), gopurs_runtime.RecordGet(ra_13, "zArrayA"), gopurs_runtime.RecordGet(rb_14, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_10 gopurs_runtime.Value, rb_11 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_9_0(gopurs_runtime.RecordGet(ra_10, "nested"), gopurs_runtime.RecordGet(rb_11, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_7
}

var cache_Main___cached_dict_8 gopurs_runtime.Value
var once_Main___cached_dict_8 sync.Once

func Get_Main___cached_dict_8() gopurs_runtime.Value {
	once_Main___cached_dict_8.Do(func() {
		cache_Main___cached_dict_8 = func() gopurs_runtime.Value {
			__local_var_9_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_10_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_11_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_12_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_9_0 := func(ra_13 gopurs_runtime.Value, rb_14 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_13, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_14, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_12_4, "eq"), gopurs_runtime.RecordGet(ra_13, "arrayIgnore"), gopurs_runtime.RecordGet(rb_14, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_11_3, "eq"), gopurs_runtime.RecordGet(ra_13, "fIgnore"), gopurs_runtime.RecordGet(rb_14, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_10_2, "eq"), gopurs_runtime.RecordGet(ra_13, "fa"), gopurs_runtime.RecordGet(rb_14, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_13, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_14, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_9_1, "eq"), gopurs_runtime.RecordGet(ra_13, "zArrayA"), gopurs_runtime.RecordGet(rb_14, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_10 gopurs_runtime.Value, rb_11 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_9_0(gopurs_runtime.RecordGet(ra_10, "nested"), gopurs_runtime.RecordGet(rb_11, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_8
}

var cache_Main___cached_dict_9 gopurs_runtime.Value
var once_Main___cached_dict_9 sync.Once

func Get_Main___cached_dict_9() gopurs_runtime.Value {
	once_Main___cached_dict_9.Do(func() {
		cache_Main___cached_dict_9 = func() gopurs_runtime.Value {
			__local_var_13_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_14_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_15_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_16_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_13_0 := func(ra_17 gopurs_runtime.Value, rb_18 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_17, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_18, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_16_4, "eq"), gopurs_runtime.RecordGet(ra_17, "arrayIgnore"), gopurs_runtime.RecordGet(rb_18, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_15_3, "eq"), gopurs_runtime.RecordGet(ra_17, "fIgnore"), gopurs_runtime.RecordGet(rb_18, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_14_2, "eq"), gopurs_runtime.RecordGet(ra_17, "fa"), gopurs_runtime.RecordGet(rb_18, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_17, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_18, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_13_1, "eq"), gopurs_runtime.RecordGet(ra_17, "zArrayA"), gopurs_runtime.RecordGet(rb_18, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_14 gopurs_runtime.Value, rb_15 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_13_0(gopurs_runtime.RecordGet(ra_14, "nested"), gopurs_runtime.RecordGet(rb_15, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_9
}

var cache_Main___cached_dict_10 gopurs_runtime.Value
var once_Main___cached_dict_10 sync.Once

func Get_Main___cached_dict_10() gopurs_runtime.Value {
	once_Main___cached_dict_10.Do(func() {
		cache_Main___cached_dict_10 = func() gopurs_runtime.Value {
			__local_var_13_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_14_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_15_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_16_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_13_0 := func(ra_17 gopurs_runtime.Value, rb_18 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_17, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_18, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_16_4, "eq"), gopurs_runtime.RecordGet(ra_17, "arrayIgnore"), gopurs_runtime.RecordGet(rb_18, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_15_3, "eq"), gopurs_runtime.RecordGet(ra_17, "fIgnore"), gopurs_runtime.RecordGet(rb_18, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_14_2, "eq"), gopurs_runtime.RecordGet(ra_17, "fa"), gopurs_runtime.RecordGet(rb_18, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_17, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_18, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_13_1, "eq"), gopurs_runtime.RecordGet(ra_17, "zArrayA"), gopurs_runtime.RecordGet(rb_18, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_14 gopurs_runtime.Value, rb_15 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_13_0(gopurs_runtime.RecordGet(ra_14, "nested"), gopurs_runtime.RecordGet(rb_15, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_10
}

var cache_Main___cached_dict_11 gopurs_runtime.Value
var once_Main___cached_dict_11 sync.Once

func Get_Main___cached_dict_11() gopurs_runtime.Value {
	once_Main___cached_dict_11.Do(func() {
		cache_Main___cached_dict_11 = func() gopurs_runtime.Value {
			__local_var_17_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_18_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_19_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_20_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_17_0 := func(ra_21 gopurs_runtime.Value, rb_22 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_21, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_22, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_20_4, "eq"), gopurs_runtime.RecordGet(ra_21, "arrayIgnore"), gopurs_runtime.RecordGet(rb_22, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_19_3, "eq"), gopurs_runtime.RecordGet(ra_21, "fIgnore"), gopurs_runtime.RecordGet(rb_22, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_18_2, "eq"), gopurs_runtime.RecordGet(ra_21, "fa"), gopurs_runtime.RecordGet(rb_22, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_21, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_22, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_17_1, "eq"), gopurs_runtime.RecordGet(ra_21, "zArrayA"), gopurs_runtime.RecordGet(rb_22, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_18 gopurs_runtime.Value, rb_19 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_17_0(gopurs_runtime.RecordGet(ra_18, "nested"), gopurs_runtime.RecordGet(rb_19, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_11
}

var cache_Main___cached_dict_12 gopurs_runtime.Value
var once_Main___cached_dict_12 sync.Once

func Get_Main___cached_dict_12() gopurs_runtime.Value {
	once_Main___cached_dict_12.Do(func() {
		cache_Main___cached_dict_12 = func() gopurs_runtime.Value {
			__local_var_17_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_18_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_19_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_20_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_17_0 := func(ra_21 gopurs_runtime.Value, rb_22 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_21, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_22, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_20_4, "eq"), gopurs_runtime.RecordGet(ra_21, "arrayIgnore"), gopurs_runtime.RecordGet(rb_22, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_19_3, "eq"), gopurs_runtime.RecordGet(ra_21, "fIgnore"), gopurs_runtime.RecordGet(rb_22, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_18_2, "eq"), gopurs_runtime.RecordGet(ra_21, "fa"), gopurs_runtime.RecordGet(rb_22, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_21, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_22, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_17_1, "eq"), gopurs_runtime.RecordGet(ra_21, "zArrayA"), gopurs_runtime.RecordGet(rb_22, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_18 gopurs_runtime.Value, rb_19 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_17_0(gopurs_runtime.RecordGet(ra_18, "nested"), gopurs_runtime.RecordGet(rb_19, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_12
}

var cache_Main___cached_dict_13 gopurs_runtime.Value
var once_Main___cached_dict_13 sync.Once

func Get_Main___cached_dict_13() gopurs_runtime.Value {
	once_Main___cached_dict_13.Do(func() {
		cache_Main___cached_dict_13 = func() gopurs_runtime.Value {
			__local_var_21_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_22_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_23_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_24_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_21_0 := func(ra_25 gopurs_runtime.Value, rb_26 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_25, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_26, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_24_4, "eq"), gopurs_runtime.RecordGet(ra_25, "arrayIgnore"), gopurs_runtime.RecordGet(rb_26, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_23_3, "eq"), gopurs_runtime.RecordGet(ra_25, "fIgnore"), gopurs_runtime.RecordGet(rb_26, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_22_2, "eq"), gopurs_runtime.RecordGet(ra_25, "fa"), gopurs_runtime.RecordGet(rb_26, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_25, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_26, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_21_1, "eq"), gopurs_runtime.RecordGet(ra_25, "zArrayA"), gopurs_runtime.RecordGet(rb_26, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_22 gopurs_runtime.Value, rb_23 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_21_0(gopurs_runtime.RecordGet(ra_22, "nested"), gopurs_runtime.RecordGet(rb_23, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_13
}

var cache_Main___cached_dict_14 gopurs_runtime.Value
var once_Main___cached_dict_14 sync.Once

func Get_Main___cached_dict_14() gopurs_runtime.Value {
	once_Main___cached_dict_14.Do(func() {
		cache_Main___cached_dict_14 = func() gopurs_runtime.Value {
			__local_var_21_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_22_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_23_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_24_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_21_0 := func(ra_25 gopurs_runtime.Value, rb_26 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_25, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_26, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_24_4, "eq"), gopurs_runtime.RecordGet(ra_25, "arrayIgnore"), gopurs_runtime.RecordGet(rb_26, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_23_3, "eq"), gopurs_runtime.RecordGet(ra_25, "fIgnore"), gopurs_runtime.RecordGet(rb_26, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_22_2, "eq"), gopurs_runtime.RecordGet(ra_25, "fa"), gopurs_runtime.RecordGet(rb_26, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_25, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_26, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_21_1, "eq"), gopurs_runtime.RecordGet(ra_25, "zArrayA"), gopurs_runtime.RecordGet(rb_26, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_22 gopurs_runtime.Value, rb_23 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_21_0(gopurs_runtime.RecordGet(ra_22, "nested"), gopurs_runtime.RecordGet(rb_23, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_14
}

var cache_Main___cached_dict_15 gopurs_runtime.Value
var once_Main___cached_dict_15 sync.Once

func Get_Main___cached_dict_15() gopurs_runtime.Value {
	once_Main___cached_dict_15.Do(func() {
		cache_Main___cached_dict_15 = func() gopurs_runtime.Value {
			__local_var_25_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_26_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_27_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_28_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_25_0 := func(ra_29 gopurs_runtime.Value, rb_30 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_29, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_30, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_28_4, "eq"), gopurs_runtime.RecordGet(ra_29, "arrayIgnore"), gopurs_runtime.RecordGet(rb_30, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_27_3, "eq"), gopurs_runtime.RecordGet(ra_29, "fIgnore"), gopurs_runtime.RecordGet(rb_30, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_26_2, "eq"), gopurs_runtime.RecordGet(ra_29, "fa"), gopurs_runtime.RecordGet(rb_30, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_29, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_30, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_25_1, "eq"), gopurs_runtime.RecordGet(ra_29, "zArrayA"), gopurs_runtime.RecordGet(rb_30, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_26 gopurs_runtime.Value, rb_27 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_25_0(gopurs_runtime.RecordGet(ra_26, "nested"), gopurs_runtime.RecordGet(rb_27, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_15
}

var cache_Main___cached_dict_16 gopurs_runtime.Value
var once_Main___cached_dict_16 sync.Once

func Get_Main___cached_dict_16() gopurs_runtime.Value {
	once_Main___cached_dict_16.Do(func() {
		cache_Main___cached_dict_16 = func() gopurs_runtime.Value {
			__local_var_25_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_26_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_27_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_28_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_25_0 := func(ra_29 gopurs_runtime.Value, rb_30 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_29, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_30, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_28_4, "eq"), gopurs_runtime.RecordGet(ra_29, "arrayIgnore"), gopurs_runtime.RecordGet(rb_30, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_27_3, "eq"), gopurs_runtime.RecordGet(ra_29, "fIgnore"), gopurs_runtime.RecordGet(rb_30, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_26_2, "eq"), gopurs_runtime.RecordGet(ra_29, "fa"), gopurs_runtime.RecordGet(rb_30, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_29, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_30, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_25_1, "eq"), gopurs_runtime.RecordGet(ra_29, "zArrayA"), gopurs_runtime.RecordGet(rb_30, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_26 gopurs_runtime.Value, rb_27 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_25_0(gopurs_runtime.RecordGet(ra_26, "nested"), gopurs_runtime.RecordGet(rb_27, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_16
}

var cache_Main___cached_dict_17 gopurs_runtime.Value
var once_Main___cached_dict_17 sync.Once

func Get_Main___cached_dict_17() gopurs_runtime.Value {
	once_Main___cached_dict_17.Do(func() {
		cache_Main___cached_dict_17 = func() gopurs_runtime.Value {
			__local_var_29_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_30_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_31_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_32_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_29_0 := func(ra_33 gopurs_runtime.Value, rb_34 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_33, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_34, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_32_4, "eq"), gopurs_runtime.RecordGet(ra_33, "arrayIgnore"), gopurs_runtime.RecordGet(rb_34, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_31_3, "eq"), gopurs_runtime.RecordGet(ra_33, "fIgnore"), gopurs_runtime.RecordGet(rb_34, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_30_2, "eq"), gopurs_runtime.RecordGet(ra_33, "fa"), gopurs_runtime.RecordGet(rb_34, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_33, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_34, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_29_1, "eq"), gopurs_runtime.RecordGet(ra_33, "zArrayA"), gopurs_runtime.RecordGet(rb_34, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_30 gopurs_runtime.Value, rb_31 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_29_0(gopurs_runtime.RecordGet(ra_30, "nested"), gopurs_runtime.RecordGet(rb_31, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_17
}

var cache_Main___cached_dict_18 gopurs_runtime.Value
var once_Main___cached_dict_18 sync.Once

func Get_Main___cached_dict_18() gopurs_runtime.Value {
	once_Main___cached_dict_18.Do(func() {
		cache_Main___cached_dict_18 = func() gopurs_runtime.Value {
			__local_var_29_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_30_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_31_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_32_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_29_0 := func(ra_33 gopurs_runtime.Value, rb_34 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_33, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_34, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_32_4, "eq"), gopurs_runtime.RecordGet(ra_33, "arrayIgnore"), gopurs_runtime.RecordGet(rb_34, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_31_3, "eq"), gopurs_runtime.RecordGet(ra_33, "fIgnore"), gopurs_runtime.RecordGet(rb_34, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_30_2, "eq"), gopurs_runtime.RecordGet(ra_33, "fa"), gopurs_runtime.RecordGet(rb_34, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_33, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_34, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_29_1, "eq"), gopurs_runtime.RecordGet(ra_33, "zArrayA"), gopurs_runtime.RecordGet(rb_34, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_30 gopurs_runtime.Value, rb_31 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_29_0(gopurs_runtime.RecordGet(ra_30, "nested"), gopurs_runtime.RecordGet(rb_31, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_18
}

var cache_Main___cached_dict_19 gopurs_runtime.Value
var once_Main___cached_dict_19 sync.Once

func Get_Main___cached_dict_19() gopurs_runtime.Value {
	once_Main___cached_dict_19.Do(func() {
		cache_Main___cached_dict_19 = func() gopurs_runtime.Value {
			__local_var_33_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_34_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_35_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_36_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_33_0 := func(ra_37 gopurs_runtime.Value, rb_38 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_37, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_38, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_36_4, "eq"), gopurs_runtime.RecordGet(ra_37, "arrayIgnore"), gopurs_runtime.RecordGet(rb_38, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_35_3, "eq"), gopurs_runtime.RecordGet(ra_37, "fIgnore"), gopurs_runtime.RecordGet(rb_38, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_34_2, "eq"), gopurs_runtime.RecordGet(ra_37, "fa"), gopurs_runtime.RecordGet(rb_38, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_37, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_38, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_33_1, "eq"), gopurs_runtime.RecordGet(ra_37, "zArrayA"), gopurs_runtime.RecordGet(rb_38, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_34 gopurs_runtime.Value, rb_35 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_33_0(gopurs_runtime.RecordGet(ra_34, "nested"), gopurs_runtime.RecordGet(rb_35, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_19
}

var cache_Main___cached_dict_20 gopurs_runtime.Value
var once_Main___cached_dict_20 sync.Once

func Get_Main___cached_dict_20() gopurs_runtime.Value {
	once_Main___cached_dict_20.Do(func() {
		cache_Main___cached_dict_20 = func() gopurs_runtime.Value {
			__local_var_33_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_34_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_35_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_36_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_33_0 := func(ra_37 gopurs_runtime.Value, rb_38 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_37, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_38, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_36_4, "eq"), gopurs_runtime.RecordGet(ra_37, "arrayIgnore"), gopurs_runtime.RecordGet(rb_38, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_35_3, "eq"), gopurs_runtime.RecordGet(ra_37, "fIgnore"), gopurs_runtime.RecordGet(rb_38, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_34_2, "eq"), gopurs_runtime.RecordGet(ra_37, "fa"), gopurs_runtime.RecordGet(rb_38, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_37, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_38, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_33_1, "eq"), gopurs_runtime.RecordGet(ra_37, "zArrayA"), gopurs_runtime.RecordGet(rb_38, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_34 gopurs_runtime.Value, rb_35 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_33_0(gopurs_runtime.RecordGet(ra_34, "nested"), gopurs_runtime.RecordGet(rb_35, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_20
}

var cache_Main___cached_dict_21 gopurs_runtime.Value
var once_Main___cached_dict_21 sync.Once

func Get_Main___cached_dict_21() gopurs_runtime.Value {
	once_Main___cached_dict_21.Do(func() {
		cache_Main___cached_dict_21 = func() gopurs_runtime.Value {
			__local_var_37_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_38_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_39_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_40_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_37_0 := func(ra_41 gopurs_runtime.Value, rb_42 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_41, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_42, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_40_4, "eq"), gopurs_runtime.RecordGet(ra_41, "arrayIgnore"), gopurs_runtime.RecordGet(rb_42, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_39_3, "eq"), gopurs_runtime.RecordGet(ra_41, "fIgnore"), gopurs_runtime.RecordGet(rb_42, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_38_2, "eq"), gopurs_runtime.RecordGet(ra_41, "fa"), gopurs_runtime.RecordGet(rb_42, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_41, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_42, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_37_1, "eq"), gopurs_runtime.RecordGet(ra_41, "zArrayA"), gopurs_runtime.RecordGet(rb_42, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_38 gopurs_runtime.Value, rb_39 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_37_0(gopurs_runtime.RecordGet(ra_38, "nested"), gopurs_runtime.RecordGet(rb_39, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_21
}

var cache_Main___cached_dict_22 gopurs_runtime.Value
var once_Main___cached_dict_22 sync.Once

func Get_Main___cached_dict_22() gopurs_runtime.Value {
	once_Main___cached_dict_22.Do(func() {
		cache_Main___cached_dict_22 = func() gopurs_runtime.Value {
			__local_var_37_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_38_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_39_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_40_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_37_0 := func(ra_41 gopurs_runtime.Value, rb_42 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_41, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_42, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_40_4, "eq"), gopurs_runtime.RecordGet(ra_41, "arrayIgnore"), gopurs_runtime.RecordGet(rb_42, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_39_3, "eq"), gopurs_runtime.RecordGet(ra_41, "fIgnore"), gopurs_runtime.RecordGet(rb_42, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_38_2, "eq"), gopurs_runtime.RecordGet(ra_41, "fa"), gopurs_runtime.RecordGet(rb_42, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_41, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_42, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_37_1, "eq"), gopurs_runtime.RecordGet(ra_41, "zArrayA"), gopurs_runtime.RecordGet(rb_42, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_38 gopurs_runtime.Value, rb_39 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_37_0(gopurs_runtime.RecordGet(ra_38, "nested"), gopurs_runtime.RecordGet(rb_39, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_22
}

var cache_Main___cached_dict_23 gopurs_runtime.Value
var once_Main___cached_dict_23 sync.Once

func Get_Main___cached_dict_23() gopurs_runtime.Value {
	once_Main___cached_dict_23.Do(func() {
		cache_Main___cached_dict_23 = func() gopurs_runtime.Value {
			__local_var_41_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_42_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_43_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_44_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_41_0 := func(ra_45 gopurs_runtime.Value, rb_46 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_45, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_46, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_44_4, "eq"), gopurs_runtime.RecordGet(ra_45, "arrayIgnore"), gopurs_runtime.RecordGet(rb_46, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_43_3, "eq"), gopurs_runtime.RecordGet(ra_45, "fIgnore"), gopurs_runtime.RecordGet(rb_46, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_42_2, "eq"), gopurs_runtime.RecordGet(ra_45, "fa"), gopurs_runtime.RecordGet(rb_46, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_45, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_46, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_41_1, "eq"), gopurs_runtime.RecordGet(ra_45, "zArrayA"), gopurs_runtime.RecordGet(rb_46, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_42 gopurs_runtime.Value, rb_43 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_41_0(gopurs_runtime.RecordGet(ra_42, "nested"), gopurs_runtime.RecordGet(rb_43, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_23
}

var cache_Main___cached_dict_24 gopurs_runtime.Value
var once_Main___cached_dict_24 sync.Once

func Get_Main___cached_dict_24() gopurs_runtime.Value {
	once_Main___cached_dict_24.Do(func() {
		cache_Main___cached_dict_24 = func() gopurs_runtime.Value {
			__local_var_41_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_42_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_43_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_44_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_41_0 := func(ra_45 gopurs_runtime.Value, rb_46 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_45, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_46, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_44_4, "eq"), gopurs_runtime.RecordGet(ra_45, "arrayIgnore"), gopurs_runtime.RecordGet(rb_46, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_43_3, "eq"), gopurs_runtime.RecordGet(ra_45, "fIgnore"), gopurs_runtime.RecordGet(rb_46, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_42_2, "eq"), gopurs_runtime.RecordGet(ra_45, "fa"), gopurs_runtime.RecordGet(rb_46, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_45, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_46, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_41_1, "eq"), gopurs_runtime.RecordGet(ra_45, "zArrayA"), gopurs_runtime.RecordGet(rb_46, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_42 gopurs_runtime.Value, rb_43 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_41_0(gopurs_runtime.RecordGet(ra_42, "nested"), gopurs_runtime.RecordGet(rb_43, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_24
}

var cache_Main___cached_dict_25 gopurs_runtime.Value
var once_Main___cached_dict_25 sync.Once

func Get_Main___cached_dict_25() gopurs_runtime.Value {
	once_Main___cached_dict_25.Do(func() {
		cache_Main___cached_dict_25 = func() gopurs_runtime.Value {
			__local_var_45_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_46_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_47_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_48_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_45_0 := func(ra_49 gopurs_runtime.Value, rb_50 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_49, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_50, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_48_4, "eq"), gopurs_runtime.RecordGet(ra_49, "arrayIgnore"), gopurs_runtime.RecordGet(rb_50, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_47_3, "eq"), gopurs_runtime.RecordGet(ra_49, "fIgnore"), gopurs_runtime.RecordGet(rb_50, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_46_2, "eq"), gopurs_runtime.RecordGet(ra_49, "fa"), gopurs_runtime.RecordGet(rb_50, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_49, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_50, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_45_1, "eq"), gopurs_runtime.RecordGet(ra_49, "zArrayA"), gopurs_runtime.RecordGet(rb_50, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_46 gopurs_runtime.Value, rb_47 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_45_0(gopurs_runtime.RecordGet(ra_46, "nested"), gopurs_runtime.RecordGet(rb_47, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_25
}

var cache_Main___cached_dict_26 gopurs_runtime.Value
var once_Main___cached_dict_26 sync.Once

func Get_Main___cached_dict_26() gopurs_runtime.Value {
	once_Main___cached_dict_26.Do(func() {
		cache_Main___cached_dict_26 = func() gopurs_runtime.Value {
			__local_var_45_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_46_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_47_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_48_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_45_0 := func(ra_49 gopurs_runtime.Value, rb_50 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_49, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_50, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_48_4, "eq"), gopurs_runtime.RecordGet(ra_49, "arrayIgnore"), gopurs_runtime.RecordGet(rb_50, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_47_3, "eq"), gopurs_runtime.RecordGet(ra_49, "fIgnore"), gopurs_runtime.RecordGet(rb_50, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_46_2, "eq"), gopurs_runtime.RecordGet(ra_49, "fa"), gopurs_runtime.RecordGet(rb_50, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_49, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_50, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_45_1, "eq"), gopurs_runtime.RecordGet(ra_49, "zArrayA"), gopurs_runtime.RecordGet(rb_50, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_46 gopurs_runtime.Value, rb_47 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_45_0(gopurs_runtime.RecordGet(ra_46, "nested"), gopurs_runtime.RecordGet(rb_47, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_26
}

var cache_Main___cached_dict_27 gopurs_runtime.Value
var once_Main___cached_dict_27 sync.Once

func Get_Main___cached_dict_27() gopurs_runtime.Value {
	once_Main___cached_dict_27.Do(func() {
		cache_Main___cached_dict_27 = func() gopurs_runtime.Value {
			__local_var_49_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_50_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_51_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_52_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_49_0 := func(ra_53 gopurs_runtime.Value, rb_54 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_53, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_54, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_52_4, "eq"), gopurs_runtime.RecordGet(ra_53, "arrayIgnore"), gopurs_runtime.RecordGet(rb_54, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_51_3, "eq"), gopurs_runtime.RecordGet(ra_53, "fIgnore"), gopurs_runtime.RecordGet(rb_54, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_50_2, "eq"), gopurs_runtime.RecordGet(ra_53, "fa"), gopurs_runtime.RecordGet(rb_54, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_53, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_54, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_49_1, "eq"), gopurs_runtime.RecordGet(ra_53, "zArrayA"), gopurs_runtime.RecordGet(rb_54, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_50 gopurs_runtime.Value, rb_51 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_49_0(gopurs_runtime.RecordGet(ra_50, "nested"), gopurs_runtime.RecordGet(rb_51, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_27
}

var cache_Main___cached_dict_28 gopurs_runtime.Value
var once_Main___cached_dict_28 sync.Once

func Get_Main___cached_dict_28() gopurs_runtime.Value {
	once_Main___cached_dict_28.Do(func() {
		cache_Main___cached_dict_28 = func() gopurs_runtime.Value {
			__local_var_49_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_50_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_51_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_52_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_49_0 := func(ra_53 gopurs_runtime.Value, rb_54 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_53, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_54, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_52_4, "eq"), gopurs_runtime.RecordGet(ra_53, "arrayIgnore"), gopurs_runtime.RecordGet(rb_54, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_51_3, "eq"), gopurs_runtime.RecordGet(ra_53, "fIgnore"), gopurs_runtime.RecordGet(rb_54, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_50_2, "eq"), gopurs_runtime.RecordGet(ra_53, "fa"), gopurs_runtime.RecordGet(rb_54, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_53, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_54, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_49_1, "eq"), gopurs_runtime.RecordGet(ra_53, "zArrayA"), gopurs_runtime.RecordGet(rb_54, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_50 gopurs_runtime.Value, rb_51 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_49_0(gopurs_runtime.RecordGet(ra_50, "nested"), gopurs_runtime.RecordGet(rb_51, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_28
}

var cache_Main___cached_dict_29 gopurs_runtime.Value
var once_Main___cached_dict_29 sync.Once

func Get_Main___cached_dict_29() gopurs_runtime.Value {
	once_Main___cached_dict_29.Do(func() {
		cache_Main___cached_dict_29 = func() gopurs_runtime.Value {
			__local_var_53_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_54_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_55_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_56_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_53_0 := func(ra_57 gopurs_runtime.Value, rb_58 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_57, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_58, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_56_4, "eq"), gopurs_runtime.RecordGet(ra_57, "arrayIgnore"), gopurs_runtime.RecordGet(rb_58, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_55_3, "eq"), gopurs_runtime.RecordGet(ra_57, "fIgnore"), gopurs_runtime.RecordGet(rb_58, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_54_2, "eq"), gopurs_runtime.RecordGet(ra_57, "fa"), gopurs_runtime.RecordGet(rb_58, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_57, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_58, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_53_1, "eq"), gopurs_runtime.RecordGet(ra_57, "zArrayA"), gopurs_runtime.RecordGet(rb_58, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_54 gopurs_runtime.Value, rb_55 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_53_0(gopurs_runtime.RecordGet(ra_54, "nested"), gopurs_runtime.RecordGet(rb_55, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_29
}

var cache_Main___cached_dict_30 gopurs_runtime.Value
var once_Main___cached_dict_30 sync.Once

func Get_Main___cached_dict_30() gopurs_runtime.Value {
	once_Main___cached_dict_30.Do(func() {
		cache_Main___cached_dict_30 = func() gopurs_runtime.Value {
			__local_var_53_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_54_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_55_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_56_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_53_0 := func(ra_57 gopurs_runtime.Value, rb_58 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_57, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_58, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_56_4, "eq"), gopurs_runtime.RecordGet(ra_57, "arrayIgnore"), gopurs_runtime.RecordGet(rb_58, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_55_3, "eq"), gopurs_runtime.RecordGet(ra_57, "fIgnore"), gopurs_runtime.RecordGet(rb_58, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_54_2, "eq"), gopurs_runtime.RecordGet(ra_57, "fa"), gopurs_runtime.RecordGet(rb_58, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_57, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_58, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_53_1, "eq"), gopurs_runtime.RecordGet(ra_57, "zArrayA"), gopurs_runtime.RecordGet(rb_58, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_54 gopurs_runtime.Value, rb_55 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_53_0(gopurs_runtime.RecordGet(ra_54, "nested"), gopurs_runtime.RecordGet(rb_55, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_30
}

var cache_Main___cached_dict_31 gopurs_runtime.Value
var once_Main___cached_dict_31 sync.Once

func Get_Main___cached_dict_31() gopurs_runtime.Value {
	once_Main___cached_dict_31.Do(func() {
		cache_Main___cached_dict_31 = func() gopurs_runtime.Value {
			__local_var_57_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_58_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_59_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_60_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_57_0 := func(ra_61 gopurs_runtime.Value, rb_62 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_61, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_62, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_60_4, "eq"), gopurs_runtime.RecordGet(ra_61, "arrayIgnore"), gopurs_runtime.RecordGet(rb_62, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_59_3, "eq"), gopurs_runtime.RecordGet(ra_61, "fIgnore"), gopurs_runtime.RecordGet(rb_62, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_58_2, "eq"), gopurs_runtime.RecordGet(ra_61, "fa"), gopurs_runtime.RecordGet(rb_62, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_61, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_62, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_57_1, "eq"), gopurs_runtime.RecordGet(ra_61, "zArrayA"), gopurs_runtime.RecordGet(rb_62, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_58 gopurs_runtime.Value, rb_59 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_57_0(gopurs_runtime.RecordGet(ra_58, "nested"), gopurs_runtime.RecordGet(rb_59, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_31
}

var cache_Main___cached_dict_32 gopurs_runtime.Value
var once_Main___cached_dict_32 sync.Once

func Get_Main___cached_dict_32() gopurs_runtime.Value {
	once_Main___cached_dict_32.Do(func() {
		cache_Main___cached_dict_32 = func() gopurs_runtime.Value {
			__local_var_57_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_58_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_59_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_60_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_57_0 := func(ra_61 gopurs_runtime.Value, rb_62 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_61, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_62, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_60_4, "eq"), gopurs_runtime.RecordGet(ra_61, "arrayIgnore"), gopurs_runtime.RecordGet(rb_62, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_59_3, "eq"), gopurs_runtime.RecordGet(ra_61, "fIgnore"), gopurs_runtime.RecordGet(rb_62, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_58_2, "eq"), gopurs_runtime.RecordGet(ra_61, "fa"), gopurs_runtime.RecordGet(rb_62, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_61, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_62, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_57_1, "eq"), gopurs_runtime.RecordGet(ra_61, "zArrayA"), gopurs_runtime.RecordGet(rb_62, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_58 gopurs_runtime.Value, rb_59 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_57_0(gopurs_runtime.RecordGet(ra_58, "nested"), gopurs_runtime.RecordGet(rb_59, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_32
}

var cache_Main___cached_dict_33 gopurs_runtime.Value
var once_Main___cached_dict_33 sync.Once

func Get_Main___cached_dict_33() gopurs_runtime.Value {
	once_Main___cached_dict_33.Do(func() {
		cache_Main___cached_dict_33 = func() gopurs_runtime.Value {
			__local_var_61_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_62_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_63_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_64_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_61_0 := func(ra_65 gopurs_runtime.Value, rb_66 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_65, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_66, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_64_4, "eq"), gopurs_runtime.RecordGet(ra_65, "arrayIgnore"), gopurs_runtime.RecordGet(rb_66, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_63_3, "eq"), gopurs_runtime.RecordGet(ra_65, "fIgnore"), gopurs_runtime.RecordGet(rb_66, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_62_2, "eq"), gopurs_runtime.RecordGet(ra_65, "fa"), gopurs_runtime.RecordGet(rb_66, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_65, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_66, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_61_1, "eq"), gopurs_runtime.RecordGet(ra_65, "zArrayA"), gopurs_runtime.RecordGet(rb_66, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_62 gopurs_runtime.Value, rb_63 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_61_0(gopurs_runtime.RecordGet(ra_62, "nested"), gopurs_runtime.RecordGet(rb_63, "nested"))
			}))))
		}()
	})
	return cache_Main___cached_dict_33
}

var cache_Main___cached_dict_34 gopurs_runtime.Value
var once_Main___cached_dict_34 sync.Once

func Get_Main___cached_dict_34() gopurs_runtime.Value {
	once_Main___cached_dict_34.Do(func() {
		cache_Main___cached_dict_34 = func() gopurs_runtime.Value {
			__local_var_61_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_62_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_63_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_64_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_61_0 := func(ra_65 gopurs_runtime.Value, rb_66 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_65, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_66, "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_64_4, "eq"), gopurs_runtime.RecordGet(ra_65, "arrayIgnore"), gopurs_runtime.RecordGet(rb_66, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_63_3, "eq"), gopurs_runtime.RecordGet(ra_65, "fIgnore"), gopurs_runtime.RecordGet(rb_66, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_62_2, "eq"), gopurs_runtime.RecordGet(ra_65, "fa"), gopurs_runtime.RecordGet(rb_66, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_65, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_66, "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_61_1, "eq"), gopurs_runtime.RecordGet(ra_65, "zArrayA"), gopurs_runtime.RecordGet(rb_66, "zArrayA")).IntVal) != (0)))))))
			}
			return Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_62 gopurs_runtime.Value, rb_63 gopurs_runtime.Value) gopurs_runtime.Value {
				return __local_var_61_0(gopurs_runtime.RecordGet(ra_62, "nested"), gopurs_runtime.RecordGet(rb_63, "nested"))
			})))
		}()
	})
	return cache_Main___cached_dict_34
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

func Call_Main_M4__2325076973(__eta_norm_0_unused_0 GRec_Main_2827508889) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
		return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
	}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}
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

func Call_Main_M5__3760928254(__eta_norm_0_0 GRec_Main_419578083) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_419578083) GRec_Main_1408298119 {
		return GRec_Main_1408298119{func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(record.P_nested)}
	}(__eta_norm_0_0)}))}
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

func Call_Main_M6__2320656932(__eta_norm_7_0 int64, __eta_norm_6_1 string, __eta_norm_5_2 []int64, __eta_norm_4_3 []string, __eta_norm_3_4 []string, __eta_norm_2_5 []int64, __eta_norm_1_unused_6 GRec_Main_2827508889, __eta_norm_0_7 GRec_Main_419578083) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_7_0, gopurs_runtime.Str(__eta_norm_6_1), __eta_norm_5_2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(__eta_norm_4_3)), gopurs_runtime.StringArray(__eta_norm_3_4), gopurs_runtime.IntArray(__eta_norm_2_5), func(record GRec_Main_2827508889) GRec_Main_2562909917 {
		return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
	}(UnboxRec_Main_2827508889(Get_Main_recordValue())), func(record GRec_Main_419578083) GRec_Main_1408298119 {
		return GRec_Main_1408298119{func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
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
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		var __t16 gopurs_runtime.Value
		if m_2.Type == 9 {
			switch m_2.IntVal {
			case 3852365315:
				__t16 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}
				goto end_branch_16
			case 769986722:
				arrayIntrinsic_arg_0 := f_1
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1
				_ = arrayIntrinsic_arg_1
				__t16 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(f_1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0), func() []gopurs_runtime.Value {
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
				goto end_branch_16
			case 2727978561:
				__t16 = m_2
				goto end_branch_16
			case 1830062304:
				__t16 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0)}))}
				goto end_branch_16
			case 3190619783:
				arrayIntrinsic_arg_2 := f_1
				_ = arrayIntrinsic_arg_2
				arrayIntrinsic_arg_3 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_3
				__t16 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_2562909917 {
					clone := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0
					clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_a)
					clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_fa)
					clone.P_zArrayA = func() []gopurs_runtime.Value {
						arr_val_arrayMap5 := arrayIntrinsic_arg_3
						_ = arr_val_arrayMap5
						arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap5)
						}
						return res_go_arrayMap5
					}()
					return clone
				}()}))}
				goto end_branch_16
			case 108241190:
				arrayIntrinsic_arg_4 := f_1
				_ = arrayIntrinsic_arg_4
				arrayIntrinsic_arg_5 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_5
				__t16 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested
						clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_a)
						clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_fa)
						clone.P_zArrayA = func() []gopurs_runtime.Value {
							arr_val_arrayMap6 := arrayIntrinsic_arg_5
							_ = arr_val_arrayMap6
							arrayIntrinsic_callback_6 := arrayIntrinsic_arg_4
							arr_go_arrayMap6 := arr_val_arrayMap6
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_6, v_arrayMap6)
							}
							return res_go_arrayMap6
						}()
						return clone
					}()
					return clone
				}()}))}
				goto end_branch_16
			case 2066233029:
				arrayIntrinsic_arg_6 := f_1
				_ = arrayIntrinsic_arg_6
				arrayIntrinsic_arg_7 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V3
				_ = arrayIntrinsic_arg_7
				arrayIntrinsic_arg_8 := f_1
				_ = arrayIntrinsic_arg_8
				arrayIntrinsic_arg_9 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_9
				arrayIntrinsic_arg_10 := f_1
				_ = arrayIntrinsic_arg_10
				arrayIntrinsic_arg_11 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_11
				__t16 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V2, func() []gopurs_runtime.Value {
					arr_val_arrayMap4 := arrayIntrinsic_arg_7
					_ = arr_val_arrayMap4
					arrayIntrinsic_callback_8 := arrayIntrinsic_arg_6
					arr_go_arrayMap4 := arr_val_arrayMap4
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_8, v_arrayMap4)
					}
					return res_go_arrayMap4
				}(), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V4), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V5, func() GRec_Main_2562909917 {
					clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6
					clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_a)
					clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V6.P_fa)
					clone.P_zArrayA = func() []gopurs_runtime.Value {
						arr_val_arrayMap5 := arrayIntrinsic_arg_9
						_ = arr_val_arrayMap5
						arrayIntrinsic_callback_10 := arrayIntrinsic_arg_8
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_10, v_arrayMap5)
						}
						return res_go_arrayMap5
					}()
					return clone
				}(), func() GRec_Main_1408298119 {
					clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested
						clone.P_a = gopurs_runtime.Apply(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_a)
						clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V7.P_nested.P_fa)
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
				goto end_branch_16
			case 1168316772:
				__t16 = gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFunctor_0, "map"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
					arrayIntrinsic_arg_12 := f_1
					_ = arrayIntrinsic_arg_12
					arrayIntrinsic_arg_13 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "zArrayA")
					_ = arrayIntrinsic_arg_13
					return gopurs_runtime.RecordUpdate1(v1_3, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_3, "nested"), "a", gopurs_runtime.Apply(f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "a")), "fa", gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_3, "nested"), "fa")), "zArrayA", gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap9 := arrayIntrinsic_arg_13
						_ = arr_val_arrayMap9
						arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
						arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap9)
						}
						return res_go_arrayMap9
					}())))
				}), func(v1_3 GRec_Main_1408298119) gopurs_runtime.Value {
					arrayIntrinsic_arg_14 := f_1
					_ = arrayIntrinsic_arg_14
					arrayIntrinsic_arg_15 := v1_3.P_nested.P_zArrayA
					_ = arrayIntrinsic_arg_15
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
							clone := v1_3
							clone.P_nested = func() struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							} {
								clone := v1_3.P_nested
								clone.P_a = gopurs_runtime.Apply(f_1, v1_3.P_nested.P_a)
								clone.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, v1_3.P_nested.P_fa)
								clone.P_zArrayA = func() []gopurs_runtime.Value {
									arr_val_arrayMap9 := arrayIntrinsic_arg_15
									_ = arr_val_arrayMap9
									arrayIntrinsic_callback_16 := arrayIntrinsic_arg_14
									arr_go_arrayMap9 := arr_val_arrayMap9
									_ = arr_go_arrayMap9
									res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
									for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
										res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_16, v_arrayMap9)
									}
									return res_go_arrayMap9
								}()
								return clone
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0)}))}
				goto end_branch_16
			}
		}
		{
			__t16 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_16:
		return __t16
	})}))}
}

func Call_Main_foldableM(dictFoldable_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictMonoid_1 gopurs_runtime.Value) gopurs_runtime.Value {
		mempty_2_0 := Call_Data_Monoid_mempty(dictMonoid_1)
		_ = mempty_2_0
		var Semigroup0_3_1 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_1, "Semigroup0"), gopurs_runtime.Value{}))
		_ = Semigroup0_3_1
		return gopurs_runtime.Func2(func(f_4 gopurs_runtime.Value, m_5 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t2 gopurs_runtime.Value
			if m_5.Type == 9 {
				switch m_5.IntVal {
				case 3852365315:
					__t2 = mempty_2_0
					goto end_branch_2
				case 769986722:
					__t2 = gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0), gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_1)), f_4, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V1)))
					goto end_branch_2
				case 2727978561:
					__t2 = mempty_2_0
					goto end_branch_2
				case 1830062304:
					__t2 = gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0)
					goto end_branch_2
				case 3190619783:
					__t2 = gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_a), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_fa), gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_1)), f_4, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_zArrayA))))
					goto end_branch_2
				case 108241190:
					__t2 = gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_nested.P_a), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_nested.P_fa), gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_1)), f_4, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_nested.P_zArrayA))))
					goto end_branch_2
				case 2066233029:
					__t2 = gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V1), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_1)), f_4, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V3)), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V4), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V6.P_a), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V6.P_fa), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_1)), f_4, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V6.P_zArrayA)), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V7.P_nested.P_a), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V7.P_nested.P_fa), gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_1)), f_4, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V7.P_nested.P_zArrayA))))))))))
					goto end_branch_2
				case 1168316772:
					__t2 = gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_6 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_6, "nested"), "a")), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_6, "nested"), "fa")), gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_1)), f_4, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_6, "nested"), "zArrayA"))))
					}), func(v1_6 GRec_Main_1408298119) gopurs_runtime.Value {
						return gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, v1_6.P_nested.P_a), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, v1_6.P_nested.P_fa), gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_1)), f_4, gopurs_runtime.Array(v1_6.P_nested.P_zArrayA))))
					})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0)
					goto end_branch_2
				}
			}
			{
				__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_2:
			return __t2
		})
	}), gopurs_runtime.Func3(func(f_1 gopurs_runtime.Value, z_2 gopurs_runtime.Value, m_3 gopurs_runtime.Value) gopurs_runtime.Value {
		var __t27 gopurs_runtime.Value
		if m_3.Type == 9 {
			switch m_3.IntVal {
			case 3852365315:
				__t27 = z_2
				goto end_branch_27
			case 769986722:
				arrayIntrinsic_arg_3 := f_1
				arrayIntrinsic_arg_4 := gopurs_runtime.Apply2(f_1, z_2, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
				arrayIntrinsic_arg_5 := gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1)
				__t27 = func() gopurs_runtime.Value {
					arr_val_foldlArray3 := arrayIntrinsic_arg_5
					res_go_foldlArray3 := arrayIntrinsic_arg_4
					arr_go_foldlArray3 := gopurs_runtime.ArrayValues(arr_val_foldlArray3)
					_ = arr_go_foldlArray3
					for _, v_foldlArray3 := range arr_go_foldlArray3 {
						res_go_foldlArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_3, res_go_foldlArray3, v_foldlArray3)
					}
					return res_go_foldlArray3
				}()
				goto end_branch_27
			case 2727978561:
				__t27 = z_2
				goto end_branch_27
			case 1830062304:
				__t27 = gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, z_2, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
				goto end_branch_27
			case 3190619783:
				arrayIntrinsic_arg_6 := f_1
				arrayIntrinsic_arg_7 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, z_2, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_a), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_fa)
				arrayIntrinsic_arg_8 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_zArrayA)
				__t27 = func() gopurs_runtime.Value {
					arr_val_foldlArray3 := arrayIntrinsic_arg_8
					res_go_foldlArray3 := arrayIntrinsic_arg_7
					arr_go_foldlArray3 := gopurs_runtime.ArrayValues(arr_val_foldlArray3)
					_ = arr_go_foldlArray3
					for _, v_foldlArray3 := range arr_go_foldlArray3 {
						res_go_foldlArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_6, res_go_foldlArray3, v_foldlArray3)
					}
					return res_go_foldlArray3
				}()
				goto end_branch_27
			case 108241190:
				arrayIntrinsic_arg_9 := f_1
				arrayIntrinsic_arg_10 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, z_2, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_a), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_fa)
				arrayIntrinsic_arg_11 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_zArrayA)
				__t27 = func() gopurs_runtime.Value {
					arr_val_foldlArray3 := arrayIntrinsic_arg_11
					res_go_foldlArray3 := arrayIntrinsic_arg_10
					arr_go_foldlArray3 := gopurs_runtime.ArrayValues(arr_val_foldlArray3)
					_ = arr_go_foldlArray3
					for _, v_foldlArray3 := range arr_go_foldlArray3 {
						res_go_foldlArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_9, res_go_foldlArray3, v_foldlArray3)
					}
					return res_go_foldlArray3
				}()
				goto end_branch_27
			case 2066233029:
				arrayIntrinsic_arg_12 := f_1
				arrayIntrinsic_arg_13 := f_1
				arrayIntrinsic_arg_14 := f_1
				arrayIntrinsic_arg_15 := gopurs_runtime.Apply2(f_1, z_2, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1)
				arrayIntrinsic_arg_16 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V3)
				arrayIntrinsic_arg_17 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, func() gopurs_runtime.Value {
					arr_val_foldlArray10 := arrayIntrinsic_arg_16
					res_go_foldlArray10 := arrayIntrinsic_arg_15
					arr_go_foldlArray10 := gopurs_runtime.ArrayValues(arr_val_foldlArray10)
					_ = arr_go_foldlArray10
					for _, v_foldlArray10 := range arr_go_foldlArray10 {
						res_go_foldlArray10 = gopurs_runtime.Apply2(arrayIntrinsic_arg_14, res_go_foldlArray10, v_foldlArray10)
					}
					return res_go_foldlArray10
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V4), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_a), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_fa)
				arrayIntrinsic_arg_18 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_zArrayA)
				arrayIntrinsic_arg_19 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, func() gopurs_runtime.Value {
					arr_val_foldlArray6 := arrayIntrinsic_arg_18
					res_go_foldlArray6 := arrayIntrinsic_arg_17
					arr_go_foldlArray6 := gopurs_runtime.ArrayValues(arr_val_foldlArray6)
					_ = arr_go_foldlArray6
					for _, v_foldlArray6 := range arr_go_foldlArray6 {
						res_go_foldlArray6 = gopurs_runtime.Apply2(arrayIntrinsic_arg_13, res_go_foldlArray6, v_foldlArray6)
					}
					return res_go_foldlArray6
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_a), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_fa)
				arrayIntrinsic_arg_20 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_zArrayA)
				__t27 = func() gopurs_runtime.Value {
					arr_val_foldlArray3 := arrayIntrinsic_arg_20
					res_go_foldlArray3 := arrayIntrinsic_arg_19
					arr_go_foldlArray3 := gopurs_runtime.ArrayValues(arr_val_foldlArray3)
					_ = arr_go_foldlArray3
					for _, v_foldlArray3 := range arr_go_foldlArray3 {
						res_go_foldlArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_12, res_go_foldlArray3, v_foldlArray3)
					}
					return res_go_foldlArray3
				}()
				goto end_branch_27
			case 1168316772:
				__t27 = gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(v1_4 gopurs_runtime.Value, v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
					arrayIntrinsic_arg_21 := f_1
					arrayIntrinsic_arg_22 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, v1_4, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v2_5, "nested"), "a")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v2_5, "nested"), "fa"))
					arrayIntrinsic_arg_23 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v2_5, "nested"), "zArrayA")
					return func() gopurs_runtime.Value {
						arr_val_foldlArray6 := arrayIntrinsic_arg_23
						res_go_foldlArray6 := arrayIntrinsic_arg_22
						arr_go_foldlArray6 := gopurs_runtime.ArrayValues(arr_val_foldlArray6)
						_ = arr_go_foldlArray6
						for _, v_foldlArray6 := range arr_go_foldlArray6 {
							res_go_foldlArray6 = gopurs_runtime.Apply2(arrayIntrinsic_arg_21, res_go_foldlArray6, v_foldlArray6)
						}
						return res_go_foldlArray6
					}()
				}), func(v1_4 gopurs_runtime.Value, v2_5 GRec_Main_1408298119) gopurs_runtime.Value {
					arrayIntrinsic_arg_24 := f_1
					arrayIntrinsic_arg_25 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, v1_4, v2_5.P_nested.P_a), v2_5.P_nested.P_fa)
					arrayIntrinsic_arg_26 := gopurs_runtime.Array(v2_5.P_nested.P_zArrayA)
					return func() gopurs_runtime.Value {
						arr_val_foldlArray6 := arrayIntrinsic_arg_26
						res_go_foldlArray6 := arrayIntrinsic_arg_25
						arr_go_foldlArray6 := gopurs_runtime.ArrayValues(arr_val_foldlArray6)
						_ = arr_go_foldlArray6
						for _, v_foldlArray6 := range arr_go_foldlArray6 {
							res_go_foldlArray6 = gopurs_runtime.Apply2(arrayIntrinsic_arg_24, res_go_foldlArray6, v_foldlArray6)
						}
						return res_go_foldlArray6
					}()
				})), z_2, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
				goto end_branch_27
			}
		}
		{
			__t27 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_27:
		return __t27
	}), gopurs_runtime.Func3(func(f_1 gopurs_runtime.Value, z_2 gopurs_runtime.Value, m_3 gopurs_runtime.Value) gopurs_runtime.Value {
		var __t53 gopurs_runtime.Value
		if m_3.Type == 9 {
			switch m_3.IntVal {
			case 3852365315:
				__t53 = z_2
				goto end_branch_53
			case 769986722:
				arrayIntrinsic_arg_28 := f_1
				arrayIntrinsic_arg_29 := z_2
				arrayIntrinsic_arg_30 := gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1)
				__t53 = gopurs_runtime.Apply2(f_1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0, func() gopurs_runtime.Value {
					arr_val_foldrArray4 := arrayIntrinsic_arg_30
					res_go_foldrArray4 := arrayIntrinsic_arg_29
					arr_go_foldrArray4 := gopurs_runtime.ArrayValues(arr_val_foldrArray4)
					_ = arr_go_foldrArray4
					for i_foldrArray4 := len(arr_go_foldrArray4) - 1; i_foldrArray4 >= 0; i_foldrArray4-- {
						res_go_foldrArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_28, arr_go_foldrArray4[i_foldrArray4], res_go_foldrArray4)
					}
					return res_go_foldrArray4
				}())
				goto end_branch_53
			case 2727978561:
				__t53 = z_2
				goto end_branch_53
			case 1830062304:
				__t53 = gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, z_2, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
				goto end_branch_53
			case 3190619783:
				arrayIntrinsic_arg_31 := f_1
				arrayIntrinsic_arg_32 := z_2
				arrayIntrinsic_arg_33 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_zArrayA)
				__t53 = gopurs_runtime.Apply2(f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray5 := arrayIntrinsic_arg_33
					res_go_foldrArray5 := arrayIntrinsic_arg_32
					arr_go_foldrArray5 := gopurs_runtime.ArrayValues(arr_val_foldrArray5)
					_ = arr_go_foldrArray5
					for i_foldrArray5 := len(arr_go_foldrArray5) - 1; i_foldrArray5 >= 0; i_foldrArray5-- {
						res_go_foldrArray5 = gopurs_runtime.Apply2(arrayIntrinsic_arg_31, arr_go_foldrArray5[i_foldrArray5], res_go_foldrArray5)
					}
					return res_go_foldrArray5
				}(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_fa))
				goto end_branch_53
			case 108241190:
				arrayIntrinsic_arg_34 := f_1
				arrayIntrinsic_arg_35 := z_2
				arrayIntrinsic_arg_36 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_zArrayA)
				__t53 = gopurs_runtime.Apply2(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray5 := arrayIntrinsic_arg_36
					res_go_foldrArray5 := arrayIntrinsic_arg_35
					arr_go_foldrArray5 := gopurs_runtime.ArrayValues(arr_val_foldrArray5)
					_ = arr_go_foldrArray5
					for i_foldrArray5 := len(arr_go_foldrArray5) - 1; i_foldrArray5 >= 0; i_foldrArray5-- {
						res_go_foldrArray5 = gopurs_runtime.Apply2(arrayIntrinsic_arg_34, arr_go_foldrArray5[i_foldrArray5], res_go_foldrArray5)
					}
					return res_go_foldrArray5
				}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_fa))
				goto end_branch_53
			case 2066233029:
				arrayIntrinsic_arg_37 := f_1
				arrayIntrinsic_arg_38 := f_1
				arrayIntrinsic_arg_39 := f_1
				arrayIntrinsic_arg_40 := z_2
				arrayIntrinsic_arg_41 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_zArrayA)
				arrayIntrinsic_arg_42 := gopurs_runtime.Apply2(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray11 := arrayIntrinsic_arg_41
					res_go_foldrArray11 := arrayIntrinsic_arg_40
					arr_go_foldrArray11 := gopurs_runtime.ArrayValues(arr_val_foldrArray11)
					_ = arr_go_foldrArray11
					for i_foldrArray11 := len(arr_go_foldrArray11) - 1; i_foldrArray11 >= 0; i_foldrArray11-- {
						res_go_foldrArray11 = gopurs_runtime.Apply2(arrayIntrinsic_arg_39, arr_go_foldrArray11[i_foldrArray11], res_go_foldrArray11)
					}
					return res_go_foldrArray11
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_fa))
				arrayIntrinsic_arg_43 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_zArrayA)
				arrayIntrinsic_arg_44 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, gopurs_runtime.Apply2(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray8 := arrayIntrinsic_arg_43
					res_go_foldrArray8 := arrayIntrinsic_arg_42
					arr_go_foldrArray8 := gopurs_runtime.ArrayValues(arr_val_foldrArray8)
					_ = arr_go_foldrArray8
					for i_foldrArray8 := len(arr_go_foldrArray8) - 1; i_foldrArray8 >= 0; i_foldrArray8-- {
						res_go_foldrArray8 = gopurs_runtime.Apply2(arrayIntrinsic_arg_38, arr_go_foldrArray8[i_foldrArray8], res_go_foldrArray8)
					}
					return res_go_foldrArray8
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_fa)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V4)
				arrayIntrinsic_arg_45 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V3)
				__t53 = gopurs_runtime.Apply2(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1, func() gopurs_runtime.Value {
					arr_val_foldrArray4 := arrayIntrinsic_arg_45
					res_go_foldrArray4 := arrayIntrinsic_arg_44
					arr_go_foldrArray4 := gopurs_runtime.ArrayValues(arr_val_foldrArray4)
					_ = arr_go_foldrArray4
					for i_foldrArray4 := len(arr_go_foldrArray4) - 1; i_foldrArray4 >= 0; i_foldrArray4-- {
						res_go_foldrArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_37, arr_go_foldrArray4[i_foldrArray4], res_go_foldrArray4)
					}
					return res_go_foldrArray4
				}())
				goto end_branch_53
			case 1168316772:
				__local_var_4_46 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(v1_4 gopurs_runtime.Value, v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
					arrayIntrinsic_arg_47 := f_1
					arrayIntrinsic_arg_48 := v2_5
					arrayIntrinsic_arg_49 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_4, "nested"), "zArrayA")
					return gopurs_runtime.Apply2(f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_4, "nested"), "a"), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
						arr_val_foldrArray9 := arrayIntrinsic_arg_49
						res_go_foldrArray9 := arrayIntrinsic_arg_48
						arr_go_foldrArray9 := gopurs_runtime.ArrayValues(arr_val_foldrArray9)
						_ = arr_go_foldrArray9
						for i_foldrArray9 := len(arr_go_foldrArray9) - 1; i_foldrArray9 >= 0; i_foldrArray9-- {
							res_go_foldrArray9 = gopurs_runtime.Apply2(arrayIntrinsic_arg_47, arr_go_foldrArray9[i_foldrArray9], res_go_foldrArray9)
						}
						return res_go_foldrArray9
					}(), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_4, "nested"), "fa")))
				}), func(v1_4 GRec_Main_1408298119, v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
					arrayIntrinsic_arg_50 := f_1
					arrayIntrinsic_arg_51 := v2_5
					arrayIntrinsic_arg_52 := gopurs_runtime.Array(v1_4.P_nested.P_zArrayA)
					return gopurs_runtime.Apply2(f_1, v1_4.P_nested.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
						arr_val_foldrArray9 := arrayIntrinsic_arg_52
						res_go_foldrArray9 := arrayIntrinsic_arg_51
						arr_go_foldrArray9 := gopurs_runtime.ArrayValues(arr_val_foldrArray9)
						_ = arr_go_foldrArray9
						for i_foldrArray9 := len(arr_go_foldrArray9) - 1; i_foldrArray9 >= 0; i_foldrArray9-- {
							res_go_foldrArray9 = gopurs_runtime.Apply2(arrayIntrinsic_arg_50, arr_go_foldrArray9[i_foldrArray9], res_go_foldrArray9)
						}
						return res_go_foldrArray9
					}(), v1_4.P_nested.P_fa))
				}))
				__t53 = gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), gopurs_runtime.Func2(func(b_5 gopurs_runtime.Value, a_6 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply2(__local_var_4_46, a_6, b_5)
				}), z_2, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
				goto end_branch_53
			}
		}
		{
			__t53 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_53:
		return __t53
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
		return gopurs_runtime.Func2(func(f_6 gopurs_runtime.Value, m_7 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t11 gopurs_runtime.Value
			if m_7.Type == 9 {
				switch m_7.IntVal {
				case 3852365315:
					__t11 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_3, "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})
					goto end_branch_11
				case 769986722:
					__t11 = gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func2(func(v2_8 gopurs_runtime.Value, v3_9 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, v2_8, gopurs_runtime.ArrayValues(v3_9)}))}
					}), gopurs_runtime.Apply(f_6, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V1)))
					goto end_branch_11
				case 2727978561:
					__t11 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_3, "pure"), gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0}))})
					goto end_branch_11
				case 1830062304:
					__t11 = gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func(func(v1_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_8}))}
					}), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0))
					goto end_branch_11
				case 3190619783:
					__local_var_8_4 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0
					__t11 = gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func3(func(v1_9 gopurs_runtime.Value, v2_10 gopurs_runtime.Value, v3_11 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
							return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
						}(func() GRec_Main_383962043 {
							originalRecord := __local_var_8_4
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
							clone.P_a = v1_9
							clone.P_fa = v2_10
							clone.P_zArrayA = v3_11
							return clone
						}())}))}
					}), gopurs_runtime.Apply(f_6, __local_var_8_4.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, __local_var_8_4.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.Array(__local_var_8_4.P_zArrayA)))
					goto end_branch_11
				case 108241190:
					__local_var_8_5 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0
					__t11 = gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func3(func(v1_9 gopurs_runtime.Value, v2_10 gopurs_runtime.Value, v3_11 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
							clone := __local_var_8_5
							clone.P_nested = func() GRec_Main_2562909917 {
								clone := __local_var_8_5.P_nested
								clone.P_a = v1_9
								clone.P_fa = v2_10
								clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_11)
								return clone
							}()
							return clone
						}()}))}
					}), gopurs_runtime.Apply(f_6, __local_var_8_5.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, __local_var_8_5.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.Array(__local_var_8_5.P_nested.P_zArrayA)))
					goto end_branch_11
				case 2066233029:
					__local_var_8_6 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0
					__local_var_9_7 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V2
					__local_var_10_8 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V5
					__local_var_11_9 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V6
					__local_var_12_10 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7
					__t11 = gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func5(func(v8_13 gopurs_runtime.Value, v9_14 gopurs_runtime.Value, v10_15 gopurs_runtime.Value, v11_16 gopurs_runtime.Value, v12_17 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Func4(func(v13_18 gopurs_runtime.Value, v14_19 gopurs_runtime.Value, v15_20 gopurs_runtime.Value, v16_21 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __local_var_8_6, v8_13, __local_var_9_7, gopurs_runtime.ArrayValues(v9_14), v10_15, __local_var_10_8, func(record GRec_Main_383962043) GRec_Main_2562909917 {
								return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
							}(func() GRec_Main_383962043 {
								originalRecord := __local_var_11_9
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
								clone.P_a = v11_16
								clone.P_fa = v12_17
								clone.P_zArrayA = v13_18
								return clone
							}()), func() GRec_Main_1408298119 {
								clone := __local_var_12_10
								clone.P_nested = func() GRec_Main_2562909917 {
									clone := __local_var_12_10.P_nested
									clone.P_a = v14_19
									clone.P_fa = v15_20
									clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_21)
									return clone
								}()
								return clone
							}()}))}
						})
					}), gopurs_runtime.Apply(f_6, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V1)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V4)), gopurs_runtime.Apply(f_6, __local_var_11_9.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, __local_var_11_9.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.Array(__local_var_11_9.P_zArrayA))), gopurs_runtime.Apply(f_6, __local_var_12_10.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, __local_var_12_10.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.Array(__local_var_12_10.P_nested.P_zArrayA)))
					goto end_branch_11
				case 1168316772:
					__t11 = gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func(func(v1_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_8}))}
					}), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func3(func(v2_9 gopurs_runtime.Value, v3_10 gopurs_runtime.Value, v4_11 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordUpdate1(v1_8, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_8, "nested"), "a", v2_9, "fa", v3_10, "zArrayA", v4_11))
						}), gopurs_runtime.Apply(f_6, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_8, "nested"), "a"))), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_8, "nested"), "fa"))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_8, "nested"), "zArrayA")))
					}), func(v1_8 GRec_Main_1408298119) gopurs_runtime.Value {
						return gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func3(func(v2_9 gopurs_runtime.Value, v3_10 gopurs_runtime.Value, v4_11 gopurs_runtime.Value) gopurs_runtime.Value {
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
									clone := v1_8
									clone.P_nested = func() struct {
										P_a           gopurs_runtime.Value
										P_arrayIgnore []int64
										P_fIgnore     gopurs_runtime.Value
										P_fa          gopurs_runtime.Value
										P_ignore      int64
										P_zArrayA     []gopurs_runtime.Value
									} {
										clone := v1_8.P_nested
										clone.P_a = v2_9
										clone.P_fa = v3_10
										clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_11)
										return clone
									}()
									return clone
								}()
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
							}()
						}), gopurs_runtime.Apply(f_6, v1_8.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, v1_8.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.Array(v1_8.P_nested.P_zArrayA)))
					})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0))
					goto end_branch_11
				}
			}
			{
				__t11 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_11:
			return __t11
		})
	})}))}
}

func Call_Main_eqM(dictEq1_0 gopurs_runtime.Value, dictEq_1 gopurs_runtime.Value, dictEq2_2 gopurs_runtime.Value, dictEq3_3 gopurs_runtime.Value) gopurs_runtime.Value {
	var eqArray5_4_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(dictEq3_3)))
	_ = eqArray5_4_0
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_5 gopurs_runtime.Value, y_6 gopurs_runtime.Value) gopurs_runtime.Value {
		var __t21 gopurs_runtime.Value
		if x_5.Type == 9 {
			switch x_5.IntVal {
			case 3852365315:
				__t21 = gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 3852365315))
				goto end_branch_21
			case 769986722:
				__t21 = gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 769986722) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq3_3, "eq"), (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply2(eqArray5_4_0.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V1)).IntVal) != (0))))
				goto end_branch_21
			case 2727978561:
				__t21 = gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0)))
				goto end_branch_21
			case 1830062304:
				__t21 = gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 1830062304) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq3_3, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0).IntVal) != (0)))
				goto end_branch_21
			case 3190619783:
				var __t_and_4 bool = false
				if y_6.Type == 9 && y_6.IntVal == 3190619783 {
					var __t_and_3 bool = false
					if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq3_3, "eq"), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_a, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_a).IntVal) != (0) {
						arrayEq_arg_1 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_arrayIgnore
						_ = arrayEq_arg_1
						arrayEq_arg_2 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_arrayIgnore
						_ = arrayEq_arg_2
						__t_and_3 = func() bool {
							arrayEq_leftValue := arrayEq_arg_1
							arrayEq_rightValue := arrayEq_arg_2
							arrayEq_left_3 := arrayEq_leftValue
							_ = arrayEq_left_3
							arrayEq_right_3 := arrayEq_rightValue
							_ = arrayEq_right_3
							return gopurs_runtime.EqualIntArray(arrayEq_left_3, arrayEq_right_3)
							return true
						}()
					}
					__t_and_4 = ((((__t_and_3) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_fIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq3_3, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_fa, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_fa).IntVal) != (0))) && (((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_ignore) == ((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_ignore))) && ((gopurs_runtime.Apply2(eqArray5_4_0.V0, gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_zArrayA)).IntVal) != (0))
				}
				__t21 = gopurs_runtime.Bool(__t_and_4)
				goto end_branch_21
			case 108241190:
				var __t_and_8 bool = false
				if y_6.Type == 9 && y_6.IntVal == 108241190 {
					var __t_and_7 bool = false
					if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq3_3, "eq"), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_a, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_a).IntVal) != (0) {
						arrayEq_arg_5 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_arrayIgnore
						_ = arrayEq_arg_5
						arrayEq_arg_6 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_arrayIgnore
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
					__t_and_8 = ((((__t_and_7) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_fIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq3_3, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_fa, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_ignore) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(eqArray5_4_0.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0.P_nested.P_zArrayA)).IntVal) != (0))
				}
				__t21 = gopurs_runtime.Bool(__t_and_8)
				goto end_branch_21
			case 2066233029:
				var __t_and_20 bool = false
				if y_6.Type == 9 && y_6.IntVal == 2066233029 {
					var __t_and_11 bool = false
					if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq3_3, "eq"), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V1).IntVal) != (0)) {
						arrayEq_arg_9 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V2
						_ = arrayEq_arg_9
						arrayEq_arg_10 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V2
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
					var __t_and_15 bool = false
					if (((__t_and_11) && ((gopurs_runtime.Apply2(eqArray5_4_0.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq3_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V5, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V5).IntVal) != (0)) {
						var __t_and_14 bool = false
						if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq3_3, "eq"), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_a, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_a).IntVal) != (0) {
							arrayEq_arg_12 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_arrayIgnore
							_ = arrayEq_arg_12
							arrayEq_arg_13 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_arrayIgnore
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
						__t_and_15 = ((((__t_and_14) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_fIgnore, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq3_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_fa, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_fa).IntVal) != (0))) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_ignore) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_ignore))) && ((gopurs_runtime.Apply2(eqArray5_4_0.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V6.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V6.P_zArrayA)).IntVal) != (0))
					}
					var __t_and_19 bool = false
					if __t_and_15 {
						var __t_and_18 bool = false
						if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq3_3, "eq"), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_a, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_a).IntVal) != (0) {
							arrayEq_arg_16 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_arrayIgnore
							_ = arrayEq_arg_16
							arrayEq_arg_17 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_arrayIgnore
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
						__t_and_19 = ((((__t_and_18) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_fIgnore, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_fIgnore).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq3_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_fa, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_fa).IntVal) != (0))) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_ignore) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_ignore))) && ((gopurs_runtime.Apply2(eqArray5_4_0.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V7.P_nested.P_zArrayA), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V7.P_nested.P_zArrayA)).IntVal) != (0))
					}
					__t_and_20 = __t_and_19
				}
				__t21 = gopurs_runtime.Bool(__t_and_20)
				goto end_branch_21
			}
		}
		{
			__t21 = gopurs_runtime.Bool((x_5.Type == 9 && x_5.IntVal == 1168316772) && ((y_6.Type == 9 && y_6.IntVal == 1168316772) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq2_2, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0).IntVal) != (0))))
		}
	end_branch_21:
		return __t21
	})}))}
}

func Call_Main_traverseStr(dictTraversable_0 *Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictTraversable_0.V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure())
}

func Call_Main_traverseStr__380323039(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
}

func Call_Main_traverseStr__2707862366(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	var __t24 []gopurs_runtime.Value
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m1()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_1 gopurs_runtime.Value = Get_Main_m1()
		_ = __t_tag_1
		if __t_tag_1.Type == 9 && __t_tag_1.IntVal == 769986722 {
			arrayIntrinsic_arg_2 := gopurs_runtime.Func2(func(v2_1 gopurs_runtime.Value, v3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, v2_1, gopurs_runtime.ArrayValues(v3_2)}))}
			})
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := gopurs_runtime.Array1((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_3
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := gopurs_runtime.ArrayValues(arr_val_arrayMap2)
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap2)
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V1))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m1()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0}))}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_5 gopurs_runtime.Value = Get_Main_m1()
		_ = __t_tag_5
		if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 1830062304 {
			arrayIntrinsic_arg_6 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_6
			arrayIntrinsic_arg_7 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_7
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_7
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_6(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1830062304))
			goto end_branch_24
		}
	}
	{
		var __t_tag_8 gopurs_runtime.Value = Get_Main_m1()
		_ = __t_tag_8
		if __t_tag_8.Type == 9 && __t_tag_8.IntVal == 3190619783 {
			arrayIntrinsic_arg_9 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
					return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_383962043 {
					originalRecord := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0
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
					clone.P_a = v1_1
					clone.P_fa = v2_2
					clone.P_zArrayA = v3_3
					return clone
				}())}))}
			})
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := gopurs_runtime.Array1((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.P_a)
			_ = arrayIntrinsic_arg_10
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_11 gopurs_runtime.Value = Get_Main_m1()
		_ = __t_tag_11
		if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 108241190 {
			arrayIntrinsic_arg_12 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.P_nested
						clone.P_a = v1_1
						clone.P_fa = v2_2
						clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_3)
						return clone
					}()
					return clone
				}()}))}
			})
			_ = arrayIntrinsic_arg_12
			arrayIntrinsic_arg_13 := gopurs_runtime.Array1((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.P_nested.P_a)
			_ = arrayIntrinsic_arg_13
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_14 gopurs_runtime.Value = Get_Main_m1()
		_ = __t_tag_14
		if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2066233029 {
			arrayIntrinsic_arg_15 := gopurs_runtime.Func5(func(v8_1 gopurs_runtime.Value, v9_2 gopurs_runtime.Value, v10_3 gopurs_runtime.Value, v11_4 gopurs_runtime.Value, v12_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func4(func(v13_6 gopurs_runtime.Value, v14_7 gopurs_runtime.Value, v15_8 gopurs_runtime.Value, v16_9 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0, v8_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V2, gopurs_runtime.ArrayValues(v9_2), v10_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V5, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V6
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
						clone.P_a = v11_4
						clone.P_fa = v12_5
						clone.P_zArrayA = v13_6
						return clone
					}()), func() GRec_Main_1408298119 {
						clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V7.P_nested
							clone.P_a = v14_7
							clone.P_fa = v15_8
							clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_9)
							return clone
						}()
						return clone
					}()}))}
				})
			})
			_ = arrayIntrinsic_arg_15
			arrayIntrinsic_arg_16 := gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V1)
			_ = arrayIntrinsic_arg_16
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, v_arrayMap9)
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V4)), gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V6.P_a)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V6.P_zArrayA))), gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V7.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V7.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_17 gopurs_runtime.Value = Get_Main_m1()
		_ = __t_tag_17
		if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 1168316772 {
			arrayIntrinsic_arg_18 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_18
			arrayIntrinsic_arg_23 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_19 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordUpdate1(v1_1, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_1, "nested"), "a", v2_2, "fa", v3_3, "zArrayA", v4_4))
				})
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_20 := gopurs_runtime.Array1(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a"))
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "fa"))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "zArrayA")))
			}), func(v1_1 GRec_Main_1408298119) gopurs_runtime.Value {
				arrayIntrinsic_arg_21 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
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
							clone := v1_1
							clone.P_nested = func() struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							} {
								clone := v1_1.P_nested
								clone.P_a = v2_2
								clone.P_fa = v3_3
								clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
								return clone
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := gopurs_runtime.Array1(v1_1.P_nested.P_a)
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_23
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_18(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1168316772))
			goto end_branch_24
		}
	}
	{
		__t24 = gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_24:
	return __t24
}

func Call_Main_traverseStr__658691805(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}))
}

func Call_Main_traverseStr__712618076(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	var __t24 []gopurs_runtime.Value
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m3()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_1 gopurs_runtime.Value = Get_Main_m3()
		_ = __t_tag_1
		if __t_tag_1.Type == 9 && __t_tag_1.IntVal == 769986722 {
			arrayIntrinsic_arg_2 := gopurs_runtime.Func2(func(v2_1 gopurs_runtime.Value, v3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, v2_1, gopurs_runtime.ArrayValues(v3_2)}))}
			})
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := gopurs_runtime.Array1((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_3
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := gopurs_runtime.ArrayValues(arr_val_arrayMap2)
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap2)
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V1))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m3()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0}))}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_5 gopurs_runtime.Value = Get_Main_m3()
		_ = __t_tag_5
		if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 1830062304 {
			arrayIntrinsic_arg_6 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_6
			arrayIntrinsic_arg_7 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_7
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_7
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_6(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1830062304))
			goto end_branch_24
		}
	}
	{
		var __t_tag_8 gopurs_runtime.Value = Get_Main_m3()
		_ = __t_tag_8
		if __t_tag_8.Type == 9 && __t_tag_8.IntVal == 3190619783 {
			arrayIntrinsic_arg_9 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
					return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_383962043 {
					originalRecord := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0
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
					clone.P_a = v1_1
					clone.P_fa = v2_2
					clone.P_zArrayA = v3_3
					return clone
				}())}))}
			})
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := gopurs_runtime.Array1((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.P_a)
			_ = arrayIntrinsic_arg_10
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_11 gopurs_runtime.Value = Get_Main_m3()
		_ = __t_tag_11
		if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 108241190 {
			arrayIntrinsic_arg_12 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.P_nested
						clone.P_a = v1_1
						clone.P_fa = v2_2
						clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_3)
						return clone
					}()
					return clone
				}()}))}
			})
			_ = arrayIntrinsic_arg_12
			arrayIntrinsic_arg_13 := gopurs_runtime.Array1((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.P_nested.P_a)
			_ = arrayIntrinsic_arg_13
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_14 gopurs_runtime.Value = Get_Main_m3()
		_ = __t_tag_14
		if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2066233029 {
			arrayIntrinsic_arg_15 := gopurs_runtime.Func5(func(v8_1 gopurs_runtime.Value, v9_2 gopurs_runtime.Value, v10_3 gopurs_runtime.Value, v11_4 gopurs_runtime.Value, v12_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func4(func(v13_6 gopurs_runtime.Value, v14_7 gopurs_runtime.Value, v15_8 gopurs_runtime.Value, v16_9 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0, v8_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V2, gopurs_runtime.ArrayValues(v9_2), v10_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V5, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V6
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
						clone.P_a = v11_4
						clone.P_fa = v12_5
						clone.P_zArrayA = v13_6
						return clone
					}()), func() GRec_Main_1408298119 {
						clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V7.P_nested
							clone.P_a = v14_7
							clone.P_fa = v15_8
							clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_9)
							return clone
						}()
						return clone
					}()}))}
				})
			})
			_ = arrayIntrinsic_arg_15
			arrayIntrinsic_arg_16 := gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V1)
			_ = arrayIntrinsic_arg_16
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, v_arrayMap9)
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V4)), gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V6.P_a)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V6.P_zArrayA))), gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V7.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V7.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_17 gopurs_runtime.Value = Get_Main_m3()
		_ = __t_tag_17
		if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 1168316772 {
			arrayIntrinsic_arg_18 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_18
			arrayIntrinsic_arg_23 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_19 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordUpdate1(v1_1, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_1, "nested"), "a", v2_2, "fa", v3_3, "zArrayA", v4_4))
				})
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_20 := gopurs_runtime.Array1(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a"))
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "fa"))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "zArrayA")))
			}), func(v1_1 GRec_Main_1408298119) gopurs_runtime.Value {
				arrayIntrinsic_arg_21 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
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
							clone := v1_1
							clone.P_nested = func() struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							} {
								clone := v1_1.P_nested
								clone.P_a = v2_2
								clone.P_fa = v3_3
								clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
								return clone
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := gopurs_runtime.Array1(v1_1.P_nested.P_a)
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_23
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_18(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1168316772))
			goto end_branch_24
		}
	}
	{
		__t24 = gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_24:
	return __t24
}

func Call_Main_traverseStr__4163640027(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	arrayIntrinsic_arg_0 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_878338854) GRec_Main_2562909917 {
			return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
		}(func() GRec_Main_878338854 {
			originalRecord := UnboxRec_Main_2827508889(Get_Main_recordValue())
			_ = originalRecord
			_ = originalRecord
			var clone struct {
				P_a           gopurs_runtime.Value
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          gopurs_runtime.Value
				P_ignore      int64
				P_zArrayA     gopurs_runtime.Value
			}
			clone.P_arrayIgnore = originalRecord.P_arrayIgnore
			clone.P_fIgnore = originalRecord.P_fIgnore
			clone.P_ignore = originalRecord.P_ignore
			clone.P_a = v1_1
			clone.P_fa = v2_2
			clone.P_zArrayA = v3_3
			return clone
		}())}))}
	})
	_ = arrayIntrinsic_arg_0
	arrayIntrinsic_arg_1 := gopurs_runtime.Array1(gopurs_runtime.StrWithCodeUnits("a", 1))
	_ = arrayIntrinsic_arg_1
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
		arr_val_arrayMap2 := arrayIntrinsic_arg_1
		_ = arr_val_arrayMap2
		arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
		arr_go_arrayMap2 := gopurs_runtime.ArrayValues(arr_val_arrayMap2)
		_ = arr_go_arrayMap2
		res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
		for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
			res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, v_arrayMap2)
		}
		return res_go_arrayMap2
	}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.StringArray(UnboxRec_Main_2827508889(Get_Main_recordValue()).P_fa))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.StringArray(UnboxRec_Main_2827508889(Get_Main_recordValue()).P_zArrayA))))
}

func Call_Main_traverseStr__2196212058(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	var __t24 []gopurs_runtime.Value
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m5()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_1 gopurs_runtime.Value = Get_Main_m5()
		_ = __t_tag_1
		if __t_tag_1.Type == 9 && __t_tag_1.IntVal == 769986722 {
			arrayIntrinsic_arg_2 := gopurs_runtime.Func2(func(v2_1 gopurs_runtime.Value, v3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, v2_1, gopurs_runtime.ArrayValues(v3_2)}))}
			})
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := gopurs_runtime.Array1((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_3
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := gopurs_runtime.ArrayValues(arr_val_arrayMap2)
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap2)
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V1))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m5()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0}))}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_5 gopurs_runtime.Value = Get_Main_m5()
		_ = __t_tag_5
		if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 1830062304 {
			arrayIntrinsic_arg_6 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_6
			arrayIntrinsic_arg_7 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_7
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_7
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_6(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1830062304))
			goto end_branch_24
		}
	}
	{
		var __t_tag_8 gopurs_runtime.Value = Get_Main_m5()
		_ = __t_tag_8
		if __t_tag_8.Type == 9 && __t_tag_8.IntVal == 3190619783 {
			arrayIntrinsic_arg_9 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
					return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_383962043 {
					originalRecord := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0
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
					clone.P_a = v1_1
					clone.P_fa = v2_2
					clone.P_zArrayA = v3_3
					return clone
				}())}))}
			})
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := gopurs_runtime.Array1((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.P_a)
			_ = arrayIntrinsic_arg_10
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_11 gopurs_runtime.Value = Get_Main_m5()
		_ = __t_tag_11
		if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 108241190 {
			arrayIntrinsic_arg_12 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.P_nested
						clone.P_a = v1_1
						clone.P_fa = v2_2
						clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_3)
						return clone
					}()
					return clone
				}()}))}
			})
			_ = arrayIntrinsic_arg_12
			arrayIntrinsic_arg_13 := gopurs_runtime.Array1((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.P_nested.P_a)
			_ = arrayIntrinsic_arg_13
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_14 gopurs_runtime.Value = Get_Main_m5()
		_ = __t_tag_14
		if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2066233029 {
			arrayIntrinsic_arg_15 := gopurs_runtime.Func5(func(v8_1 gopurs_runtime.Value, v9_2 gopurs_runtime.Value, v10_3 gopurs_runtime.Value, v11_4 gopurs_runtime.Value, v12_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func4(func(v13_6 gopurs_runtime.Value, v14_7 gopurs_runtime.Value, v15_8 gopurs_runtime.Value, v16_9 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0, v8_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V2, gopurs_runtime.ArrayValues(v9_2), v10_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V5, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V6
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
						clone.P_a = v11_4
						clone.P_fa = v12_5
						clone.P_zArrayA = v13_6
						return clone
					}()), func() GRec_Main_1408298119 {
						clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V7.P_nested
							clone.P_a = v14_7
							clone.P_fa = v15_8
							clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_9)
							return clone
						}()
						return clone
					}()}))}
				})
			})
			_ = arrayIntrinsic_arg_15
			arrayIntrinsic_arg_16 := gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V1)
			_ = arrayIntrinsic_arg_16
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, v_arrayMap9)
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V4)), gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V6.P_a)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V6.P_zArrayA))), gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V7.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V7.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_17 gopurs_runtime.Value = Get_Main_m5()
		_ = __t_tag_17
		if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 1168316772 {
			arrayIntrinsic_arg_18 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_18
			arrayIntrinsic_arg_23 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_19 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordUpdate1(v1_1, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_1, "nested"), "a", v2_2, "fa", v3_3, "zArrayA", v4_4))
				})
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_20 := gopurs_runtime.Array1(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a"))
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "fa"))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "zArrayA")))
			}), func(v1_1 GRec_Main_1408298119) gopurs_runtime.Value {
				arrayIntrinsic_arg_21 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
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
							clone := v1_1
							clone.P_nested = func() struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							} {
								clone := v1_1.P_nested
								clone.P_a = v2_2
								clone.P_fa = v3_3
								clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
								return clone
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := gopurs_runtime.Array1(v1_1.P_nested.P_a)
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_23
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_18(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1168316772))
			goto end_branch_24
		}
	}
	{
		__t24 = gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_24:
	return __t24
}

func Call_Main_traverseStr__147041497(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	var __t24 []gopurs_runtime.Value
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m6()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_1 gopurs_runtime.Value = Get_Main_m6()
		_ = __t_tag_1
		if __t_tag_1.Type == 9 && __t_tag_1.IntVal == 769986722 {
			arrayIntrinsic_arg_2 := gopurs_runtime.Func2(func(v2_1 gopurs_runtime.Value, v3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, v2_1, gopurs_runtime.ArrayValues(v3_2)}))}
			})
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := gopurs_runtime.Array1((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_3
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := gopurs_runtime.ArrayValues(arr_val_arrayMap2)
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap2)
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V1))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m6()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0}))}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_5 gopurs_runtime.Value = Get_Main_m6()
		_ = __t_tag_5
		if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 1830062304 {
			arrayIntrinsic_arg_6 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_6
			arrayIntrinsic_arg_7 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_7
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_7
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_6(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1830062304))
			goto end_branch_24
		}
	}
	{
		var __t_tag_8 gopurs_runtime.Value = Get_Main_m6()
		_ = __t_tag_8
		if __t_tag_8.Type == 9 && __t_tag_8.IntVal == 3190619783 {
			arrayIntrinsic_arg_9 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
					return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_383962043 {
					originalRecord := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0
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
					clone.P_a = v1_1
					clone.P_fa = v2_2
					clone.P_zArrayA = v3_3
					return clone
				}())}))}
			})
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := gopurs_runtime.Array1((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.P_a)
			_ = arrayIntrinsic_arg_10
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_11 gopurs_runtime.Value = Get_Main_m6()
		_ = __t_tag_11
		if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 108241190 {
			arrayIntrinsic_arg_12 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.P_nested
						clone.P_a = v1_1
						clone.P_fa = v2_2
						clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_3)
						return clone
					}()
					return clone
				}()}))}
			})
			_ = arrayIntrinsic_arg_12
			arrayIntrinsic_arg_13 := gopurs_runtime.Array1((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.P_nested.P_a)
			_ = arrayIntrinsic_arg_13
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_14 gopurs_runtime.Value = Get_Main_m6()
		_ = __t_tag_14
		if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2066233029 {
			arrayIntrinsic_arg_15 := gopurs_runtime.Func5(func(v8_1 gopurs_runtime.Value, v9_2 gopurs_runtime.Value, v10_3 gopurs_runtime.Value, v11_4 gopurs_runtime.Value, v12_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func4(func(v13_6 gopurs_runtime.Value, v14_7 gopurs_runtime.Value, v15_8 gopurs_runtime.Value, v16_9 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0, v8_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V2, gopurs_runtime.ArrayValues(v9_2), v10_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V5, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V6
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
						clone.P_a = v11_4
						clone.P_fa = v12_5
						clone.P_zArrayA = v13_6
						return clone
					}()), func() GRec_Main_1408298119 {
						clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V7.P_nested
							clone.P_a = v14_7
							clone.P_fa = v15_8
							clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_9)
							return clone
						}()
						return clone
					}()}))}
				})
			})
			_ = arrayIntrinsic_arg_15
			arrayIntrinsic_arg_16 := gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V1)
			_ = arrayIntrinsic_arg_16
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, v_arrayMap9)
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V4)), gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V6.P_a)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V6.P_zArrayA))), gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V7.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V7.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_17 gopurs_runtime.Value = Get_Main_m6()
		_ = __t_tag_17
		if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 1168316772 {
			arrayIntrinsic_arg_18 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_18
			arrayIntrinsic_arg_23 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_19 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordUpdate1(v1_1, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_1, "nested"), "a", v2_2, "fa", v3_3, "zArrayA", v4_4))
				})
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_20 := gopurs_runtime.Array1(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a"))
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "fa"))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "zArrayA")))
			}), func(v1_1 GRec_Main_1408298119) gopurs_runtime.Value {
				arrayIntrinsic_arg_21 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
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
							clone := v1_1
							clone.P_nested = func() struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							} {
								clone := v1_1.P_nested
								clone.P_a = v2_2
								clone.P_fa = v3_3
								clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
								return clone
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := gopurs_runtime.Array1(v1_1.P_nested.P_a)
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_23
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_18(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1168316772))
			goto end_branch_24
		}
	}
	{
		__t24 = gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_24:
	return __t24
}

func Call_Main_traverseStr__200967768(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	var __t24 []gopurs_runtime.Value
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m7()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_1 gopurs_runtime.Value = Get_Main_m7()
		_ = __t_tag_1
		if __t_tag_1.Type == 9 && __t_tag_1.IntVal == 769986722 {
			arrayIntrinsic_arg_2 := gopurs_runtime.Func2(func(v2_1 gopurs_runtime.Value, v3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, v2_1, gopurs_runtime.ArrayValues(v3_2)}))}
			})
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := gopurs_runtime.Array1((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_3
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := gopurs_runtime.ArrayValues(arr_val_arrayMap2)
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap2)
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V1))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m7()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0}))}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_5 gopurs_runtime.Value = Get_Main_m7()
		_ = __t_tag_5
		if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 1830062304 {
			arrayIntrinsic_arg_6 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_6
			arrayIntrinsic_arg_7 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_7
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_7
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_6(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1830062304))
			goto end_branch_24
		}
	}
	{
		var __t_tag_8 gopurs_runtime.Value = Get_Main_m7()
		_ = __t_tag_8
		if __t_tag_8.Type == 9 && __t_tag_8.IntVal == 3190619783 {
			arrayIntrinsic_arg_9 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
					return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_383962043 {
					originalRecord := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0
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
					clone.P_a = v1_1
					clone.P_fa = v2_2
					clone.P_zArrayA = v3_3
					return clone
				}())}))}
			})
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := gopurs_runtime.Array1((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.P_a)
			_ = arrayIntrinsic_arg_10
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_11 gopurs_runtime.Value = Get_Main_m7()
		_ = __t_tag_11
		if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 108241190 {
			arrayIntrinsic_arg_12 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.P_nested
						clone.P_a = v1_1
						clone.P_fa = v2_2
						clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_3)
						return clone
					}()
					return clone
				}()}))}
			})
			_ = arrayIntrinsic_arg_12
			arrayIntrinsic_arg_13 := gopurs_runtime.Array1((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.P_nested.P_a)
			_ = arrayIntrinsic_arg_13
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_14 gopurs_runtime.Value = Get_Main_m7()
		_ = __t_tag_14
		if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2066233029 {
			arrayIntrinsic_arg_15 := gopurs_runtime.Func5(func(v8_1 gopurs_runtime.Value, v9_2 gopurs_runtime.Value, v10_3 gopurs_runtime.Value, v11_4 gopurs_runtime.Value, v12_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func4(func(v13_6 gopurs_runtime.Value, v14_7 gopurs_runtime.Value, v15_8 gopurs_runtime.Value, v16_9 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0, v8_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V2, gopurs_runtime.ArrayValues(v9_2), v10_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V5, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V6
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
						clone.P_a = v11_4
						clone.P_fa = v12_5
						clone.P_zArrayA = v13_6
						return clone
					}()), func() GRec_Main_1408298119 {
						clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V7.P_nested
							clone.P_a = v14_7
							clone.P_fa = v15_8
							clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_9)
							return clone
						}()
						return clone
					}()}))}
				})
			})
			_ = arrayIntrinsic_arg_15
			arrayIntrinsic_arg_16 := gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V1)
			_ = arrayIntrinsic_arg_16
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, v_arrayMap9)
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V4)), gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V6.P_a)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V6.P_zArrayA))), gopurs_runtime.Array1((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V7.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V7.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_17 gopurs_runtime.Value = Get_Main_m7()
		_ = __t_tag_17
		if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 1168316772 {
			arrayIntrinsic_arg_18 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_18
			arrayIntrinsic_arg_23 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_19 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordUpdate1(v1_1, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_1, "nested"), "a", v2_2, "fa", v3_3, "zArrayA", v4_4))
				})
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_20 := gopurs_runtime.Array1(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a"))
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "fa"))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "zArrayA")))
			}), func(v1_1 GRec_Main_1408298119) gopurs_runtime.Value {
				arrayIntrinsic_arg_21 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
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
							clone := v1_1
							clone.P_nested = func() struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							} {
								clone := v1_1.P_nested
								clone.P_a = v2_2
								clone.P_fa = v3_3
								clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
								return clone
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := gopurs_runtime.Array1(v1_1.P_nested.P_a)
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_23
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_18(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1168316772))
			goto end_branch_24
		}
	}
	{
		__t24 = gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_24:
	return __t24
}

func Call_Main_sequenceStr(dictTraversable_0 *Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Call_Data_Traversable_sequence(dictTraversable_0), gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
}

func Call_Main_sequenceStr__1310010878(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
}

func Call_Main_sequenceStr__3939787455(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	var __t24 []gopurs_runtime.Value
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m1_prime_()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_1 gopurs_runtime.Value = Get_Main_m1_prime_()
		_ = __t_tag_1
		if __t_tag_1.Type == 9 && __t_tag_1.IntVal == 769986722 {
			arrayIntrinsic_arg_2 := gopurs_runtime.Func2(func(v2_1 gopurs_runtime.Value, v3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, v2_1, gopurs_runtime.ArrayValues(v3_2)}))}
			})
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0
			_ = arrayIntrinsic_arg_3
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := gopurs_runtime.ArrayValues(arr_val_arrayMap2)
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap2)
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V1))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m1_prime_()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0}))}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_5 gopurs_runtime.Value = Get_Main_m1_prime_()
		_ = __t_tag_5
		if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 1830062304 {
			arrayIntrinsic_arg_6 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_6
			arrayIntrinsic_arg_7 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_7
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_7
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_6(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1830062304))
			goto end_branch_24
		}
	}
	{
		var __t_tag_8 gopurs_runtime.Value = Get_Main_m1_prime_()
		_ = __t_tag_8
		if __t_tag_8.Type == 9 && __t_tag_8.IntVal == 3190619783 {
			arrayIntrinsic_arg_9 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
					return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_383962043 {
					originalRecord := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0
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
					clone.P_a = v1_1
					clone.P_fa = v2_2
					clone.P_zArrayA = v3_3
					return clone
				}())}))}
			})
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0.P_a
			_ = arrayIntrinsic_arg_10
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_11 gopurs_runtime.Value = Get_Main_m1_prime_()
		_ = __t_tag_11
		if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 108241190 {
			arrayIntrinsic_arg_12 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0.P_nested
						clone.P_a = v1_1
						clone.P_fa = v2_2
						clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_3)
						return clone
					}()
					return clone
				}()}))}
			})
			_ = arrayIntrinsic_arg_12
			arrayIntrinsic_arg_13 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0.P_nested.P_a
			_ = arrayIntrinsic_arg_13
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_14 gopurs_runtime.Value = Get_Main_m1_prime_()
		_ = __t_tag_14
		if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2066233029 {
			arrayIntrinsic_arg_15 := gopurs_runtime.Func5(func(v8_1 gopurs_runtime.Value, v9_2 gopurs_runtime.Value, v10_3 gopurs_runtime.Value, v11_4 gopurs_runtime.Value, v12_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func4(func(v13_6 gopurs_runtime.Value, v14_7 gopurs_runtime.Value, v15_8 gopurs_runtime.Value, v16_9 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0, v8_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V2, gopurs_runtime.ArrayValues(v9_2), v10_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V5, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V6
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
						clone.P_a = v11_4
						clone.P_fa = v12_5
						clone.P_zArrayA = v13_6
						return clone
					}()), func() GRec_Main_1408298119 {
						clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V7.P_nested
							clone.P_a = v14_7
							clone.P_fa = v15_8
							clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_9)
							return clone
						}()
						return clone
					}()}))}
				})
			})
			_ = arrayIntrinsic_arg_15
			arrayIntrinsic_arg_16 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V1
			_ = arrayIntrinsic_arg_16
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, v_arrayMap9)
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V4)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V6.P_a), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V6.P_zArrayA))), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V7.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V7.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_17 gopurs_runtime.Value = Get_Main_m1_prime_()
		_ = __t_tag_17
		if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 1168316772 {
			arrayIntrinsic_arg_18 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_18
			arrayIntrinsic_arg_23 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_19 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordUpdate1(v1_1, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_1, "nested"), "a", v2_2, "fa", v3_3, "zArrayA", v4_4))
				})
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_20 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a")
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "fa"))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "zArrayA")))
			}), func(v1_1 GRec_Main_1408298119) gopurs_runtime.Value {
				arrayIntrinsic_arg_21 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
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
							clone := v1_1
							clone.P_nested = func() struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							} {
								clone := v1_1.P_nested
								clone.P_a = v2_2
								clone.P_fa = v3_3
								clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
								return clone
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := v1_1.P_nested.P_a
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_23
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_18(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1168316772))
			goto end_branch_24
		}
	}
	{
		__t24 = gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_24:
	return __t24
}

func Call_Main_sequenceStr__604862972(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}))
}

func Call_Main_sequenceStr__3339932093(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	var __t24 []gopurs_runtime.Value
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m3_prime_()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_1 gopurs_runtime.Value = Get_Main_m3_prime_()
		_ = __t_tag_1
		if __t_tag_1.Type == 9 && __t_tag_1.IntVal == 769986722 {
			arrayIntrinsic_arg_2 := gopurs_runtime.Func2(func(v2_1 gopurs_runtime.Value, v3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, v2_1, gopurs_runtime.ArrayValues(v3_2)}))}
			})
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0
			_ = arrayIntrinsic_arg_3
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := gopurs_runtime.ArrayValues(arr_val_arrayMap2)
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap2)
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V1))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m3_prime_()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0}))}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_5 gopurs_runtime.Value = Get_Main_m3_prime_()
		_ = __t_tag_5
		if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 1830062304 {
			arrayIntrinsic_arg_6 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_6
			arrayIntrinsic_arg_7 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_7
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_7
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_6(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1830062304))
			goto end_branch_24
		}
	}
	{
		var __t_tag_8 gopurs_runtime.Value = Get_Main_m3_prime_()
		_ = __t_tag_8
		if __t_tag_8.Type == 9 && __t_tag_8.IntVal == 3190619783 {
			arrayIntrinsic_arg_9 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
					return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_383962043 {
					originalRecord := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0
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
					clone.P_a = v1_1
					clone.P_fa = v2_2
					clone.P_zArrayA = v3_3
					return clone
				}())}))}
			})
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0.P_a
			_ = arrayIntrinsic_arg_10
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_11 gopurs_runtime.Value = Get_Main_m3_prime_()
		_ = __t_tag_11
		if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 108241190 {
			arrayIntrinsic_arg_12 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0.P_nested
						clone.P_a = v1_1
						clone.P_fa = v2_2
						clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_3)
						return clone
					}()
					return clone
				}()}))}
			})
			_ = arrayIntrinsic_arg_12
			arrayIntrinsic_arg_13 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0.P_nested.P_a
			_ = arrayIntrinsic_arg_13
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_14 gopurs_runtime.Value = Get_Main_m3_prime_()
		_ = __t_tag_14
		if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2066233029 {
			arrayIntrinsic_arg_15 := gopurs_runtime.Func5(func(v8_1 gopurs_runtime.Value, v9_2 gopurs_runtime.Value, v10_3 gopurs_runtime.Value, v11_4 gopurs_runtime.Value, v12_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func4(func(v13_6 gopurs_runtime.Value, v14_7 gopurs_runtime.Value, v15_8 gopurs_runtime.Value, v16_9 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0, v8_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V2, gopurs_runtime.ArrayValues(v9_2), v10_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V5, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V6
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
						clone.P_a = v11_4
						clone.P_fa = v12_5
						clone.P_zArrayA = v13_6
						return clone
					}()), func() GRec_Main_1408298119 {
						clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V7.P_nested
							clone.P_a = v14_7
							clone.P_fa = v15_8
							clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_9)
							return clone
						}()
						return clone
					}()}))}
				})
			})
			_ = arrayIntrinsic_arg_15
			arrayIntrinsic_arg_16 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V1
			_ = arrayIntrinsic_arg_16
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, v_arrayMap9)
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V4)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V6.P_a), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V6.P_zArrayA))), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V7.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V7.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_17 gopurs_runtime.Value = Get_Main_m3_prime_()
		_ = __t_tag_17
		if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 1168316772 {
			arrayIntrinsic_arg_18 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_18
			arrayIntrinsic_arg_23 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_19 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordUpdate1(v1_1, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_1, "nested"), "a", v2_2, "fa", v3_3, "zArrayA", v4_4))
				})
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_20 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a")
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "fa"))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "zArrayA")))
			}), func(v1_1 GRec_Main_1408298119) gopurs_runtime.Value {
				arrayIntrinsic_arg_21 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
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
							clone := v1_1
							clone.P_nested = func() struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							} {
								clone := v1_1.P_nested
								clone.P_a = v2_2
								clone.P_fa = v3_3
								clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
								return clone
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := v1_1.P_nested.P_a
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_23
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_18(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1168316772))
			goto end_branch_24
		}
	}
	{
		__t24 = gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_24:
	return __t24
}

func Call_Main_sequenceStr__1887960570(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	arrayIntrinsic_arg_0 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_878338854) GRec_Main_2562909917 {
			return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
		}(func() GRec_Main_878338854 {
			originalRecord := UnboxRec_Main_2023679871(Get_Main_recordValue_prime_())
			_ = originalRecord
			_ = originalRecord
			var clone struct {
				P_a           gopurs_runtime.Value
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          gopurs_runtime.Value
				P_ignore      int64
				P_zArrayA     gopurs_runtime.Value
			}
			clone.P_arrayIgnore = originalRecord.P_arrayIgnore
			clone.P_fIgnore = originalRecord.P_fIgnore
			clone.P_ignore = originalRecord.P_ignore
			clone.P_a = v1_1
			clone.P_fa = v2_2
			clone.P_zArrayA = v3_3
			return clone
		}())}))}
	})
	_ = arrayIntrinsic_arg_0
	arrayIntrinsic_arg_1 := UnboxRec_Main_2023679871(Get_Main_recordValue_prime_()).P_a
	_ = arrayIntrinsic_arg_1
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
		arr_val_arrayMap2 := arrayIntrinsic_arg_1
		_ = arr_val_arrayMap2
		arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
		arr_go_arrayMap2 := arr_val_arrayMap2
		_ = arr_go_arrayMap2
		res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
		for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
			res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, gopurs_runtime.Str(v_arrayMap2))
		}
		return res_go_arrayMap2
	}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}), func() gopurs_runtime.Value {
		arr := UnboxRec_Main_2023679871(Get_Main_recordValue_prime_()).P_fa
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.StringArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}())), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}), gopurs_runtime.Array(gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
		arr := UnboxRec_Main_2023679871(Get_Main_recordValue_prime_()).P_zArrayA
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.StringArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}())))))
}

func Call_Main_sequenceStr__222769851(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	var __t24 []gopurs_runtime.Value
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m5_prime_()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_1 gopurs_runtime.Value = Get_Main_m5_prime_()
		_ = __t_tag_1
		if __t_tag_1.Type == 9 && __t_tag_1.IntVal == 769986722 {
			arrayIntrinsic_arg_2 := gopurs_runtime.Func2(func(v2_1 gopurs_runtime.Value, v3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, v2_1, gopurs_runtime.ArrayValues(v3_2)}))}
			})
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0
			_ = arrayIntrinsic_arg_3
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := gopurs_runtime.ArrayValues(arr_val_arrayMap2)
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap2)
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V1))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m5_prime_()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0}))}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_5 gopurs_runtime.Value = Get_Main_m5_prime_()
		_ = __t_tag_5
		if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 1830062304 {
			arrayIntrinsic_arg_6 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_6
			arrayIntrinsic_arg_7 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_7
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_7
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_6(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1830062304))
			goto end_branch_24
		}
	}
	{
		var __t_tag_8 gopurs_runtime.Value = Get_Main_m5_prime_()
		_ = __t_tag_8
		if __t_tag_8.Type == 9 && __t_tag_8.IntVal == 3190619783 {
			arrayIntrinsic_arg_9 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
					return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_383962043 {
					originalRecord := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0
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
					clone.P_a = v1_1
					clone.P_fa = v2_2
					clone.P_zArrayA = v3_3
					return clone
				}())}))}
			})
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0.P_a
			_ = arrayIntrinsic_arg_10
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_11 gopurs_runtime.Value = Get_Main_m5_prime_()
		_ = __t_tag_11
		if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 108241190 {
			arrayIntrinsic_arg_12 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0.P_nested
						clone.P_a = v1_1
						clone.P_fa = v2_2
						clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_3)
						return clone
					}()
					return clone
				}()}))}
			})
			_ = arrayIntrinsic_arg_12
			arrayIntrinsic_arg_13 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0.P_nested.P_a
			_ = arrayIntrinsic_arg_13
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_14 gopurs_runtime.Value = Get_Main_m5_prime_()
		_ = __t_tag_14
		if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2066233029 {
			arrayIntrinsic_arg_15 := gopurs_runtime.Func5(func(v8_1 gopurs_runtime.Value, v9_2 gopurs_runtime.Value, v10_3 gopurs_runtime.Value, v11_4 gopurs_runtime.Value, v12_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func4(func(v13_6 gopurs_runtime.Value, v14_7 gopurs_runtime.Value, v15_8 gopurs_runtime.Value, v16_9 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0, v8_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V2, gopurs_runtime.ArrayValues(v9_2), v10_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V5, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V6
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
						clone.P_a = v11_4
						clone.P_fa = v12_5
						clone.P_zArrayA = v13_6
						return clone
					}()), func() GRec_Main_1408298119 {
						clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V7.P_nested
							clone.P_a = v14_7
							clone.P_fa = v15_8
							clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_9)
							return clone
						}()
						return clone
					}()}))}
				})
			})
			_ = arrayIntrinsic_arg_15
			arrayIntrinsic_arg_16 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V1
			_ = arrayIntrinsic_arg_16
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, v_arrayMap9)
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V4)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V6.P_a), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V6.P_zArrayA))), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V7.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V7.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_17 gopurs_runtime.Value = Get_Main_m5_prime_()
		_ = __t_tag_17
		if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 1168316772 {
			arrayIntrinsic_arg_18 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_18
			arrayIntrinsic_arg_23 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_19 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordUpdate1(v1_1, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_1, "nested"), "a", v2_2, "fa", v3_3, "zArrayA", v4_4))
				})
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_20 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a")
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "fa"))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "zArrayA")))
			}), func(v1_1 GRec_Main_1408298119) gopurs_runtime.Value {
				arrayIntrinsic_arg_21 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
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
							clone := v1_1
							clone.P_nested = func() struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							} {
								clone := v1_1.P_nested
								clone.P_a = v2_2
								clone.P_fa = v3_3
								clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
								return clone
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := v1_1.P_nested.P_a
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_23
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_18(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1168316772))
			goto end_branch_24
		}
	}
	{
		__t24 = gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_24:
	return __t24
}

func Call_Main_sequenceStr__1182812664(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	var __t24 []gopurs_runtime.Value
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m6_prime_()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_1 gopurs_runtime.Value = Get_Main_m6_prime_()
		_ = __t_tag_1
		if __t_tag_1.Type == 9 && __t_tag_1.IntVal == 769986722 {
			arrayIntrinsic_arg_2 := gopurs_runtime.Func2(func(v2_1 gopurs_runtime.Value, v3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, v2_1, gopurs_runtime.ArrayValues(v3_2)}))}
			})
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0
			_ = arrayIntrinsic_arg_3
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := gopurs_runtime.ArrayValues(arr_val_arrayMap2)
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap2)
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V1))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m6_prime_()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0}))}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_5 gopurs_runtime.Value = Get_Main_m6_prime_()
		_ = __t_tag_5
		if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 1830062304 {
			arrayIntrinsic_arg_6 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_6
			arrayIntrinsic_arg_7 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_7
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_7
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_6(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1830062304))
			goto end_branch_24
		}
	}
	{
		var __t_tag_8 gopurs_runtime.Value = Get_Main_m6_prime_()
		_ = __t_tag_8
		if __t_tag_8.Type == 9 && __t_tag_8.IntVal == 3190619783 {
			arrayIntrinsic_arg_9 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
					return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_383962043 {
					originalRecord := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0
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
					clone.P_a = v1_1
					clone.P_fa = v2_2
					clone.P_zArrayA = v3_3
					return clone
				}())}))}
			})
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0.P_a
			_ = arrayIntrinsic_arg_10
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_11 gopurs_runtime.Value = Get_Main_m6_prime_()
		_ = __t_tag_11
		if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 108241190 {
			arrayIntrinsic_arg_12 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0.P_nested
						clone.P_a = v1_1
						clone.P_fa = v2_2
						clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_3)
						return clone
					}()
					return clone
				}()}))}
			})
			_ = arrayIntrinsic_arg_12
			arrayIntrinsic_arg_13 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0.P_nested.P_a
			_ = arrayIntrinsic_arg_13
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_14 gopurs_runtime.Value = Get_Main_m6_prime_()
		_ = __t_tag_14
		if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2066233029 {
			arrayIntrinsic_arg_15 := gopurs_runtime.Func5(func(v8_1 gopurs_runtime.Value, v9_2 gopurs_runtime.Value, v10_3 gopurs_runtime.Value, v11_4 gopurs_runtime.Value, v12_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func4(func(v13_6 gopurs_runtime.Value, v14_7 gopurs_runtime.Value, v15_8 gopurs_runtime.Value, v16_9 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0, v8_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V2, gopurs_runtime.ArrayValues(v9_2), v10_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V5, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V6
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
						clone.P_a = v11_4
						clone.P_fa = v12_5
						clone.P_zArrayA = v13_6
						return clone
					}()), func() GRec_Main_1408298119 {
						clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V7.P_nested
							clone.P_a = v14_7
							clone.P_fa = v15_8
							clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_9)
							return clone
						}()
						return clone
					}()}))}
				})
			})
			_ = arrayIntrinsic_arg_15
			arrayIntrinsic_arg_16 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V1
			_ = arrayIntrinsic_arg_16
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, v_arrayMap9)
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V4)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V6.P_a), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V6.P_zArrayA))), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V7.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V7.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_17 gopurs_runtime.Value = Get_Main_m6_prime_()
		_ = __t_tag_17
		if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 1168316772 {
			arrayIntrinsic_arg_18 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_18
			arrayIntrinsic_arg_23 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_19 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordUpdate1(v1_1, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_1, "nested"), "a", v2_2, "fa", v3_3, "zArrayA", v4_4))
				})
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_20 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a")
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "fa"))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "zArrayA")))
			}), func(v1_1 GRec_Main_1408298119) gopurs_runtime.Value {
				arrayIntrinsic_arg_21 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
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
							clone := v1_1
							clone.P_nested = func() struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							} {
								clone := v1_1.P_nested
								clone.P_a = v2_2
								clone.P_fa = v3_3
								clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
								return clone
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := v1_1.P_nested.P_a
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_23
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_18(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1168316772))
			goto end_branch_24
		}
	}
	{
		__t24 = gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_24:
	return __t24
}

func Call_Main_sequenceStr__3917881785(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	var __t24 []gopurs_runtime.Value
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m7_prime_()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_1 gopurs_runtime.Value = Get_Main_m7_prime_()
		_ = __t_tag_1
		if __t_tag_1.Type == 9 && __t_tag_1.IntVal == 769986722 {
			arrayIntrinsic_arg_2 := gopurs_runtime.Func2(func(v2_1 gopurs_runtime.Value, v3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, v2_1, gopurs_runtime.ArrayValues(v3_2)}))}
			})
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0
			_ = arrayIntrinsic_arg_3
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := gopurs_runtime.ArrayValues(arr_val_arrayMap2)
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap2)
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V1))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m7_prime_()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0}))}))
			goto end_branch_24
		}
	}
	{
		var __t_tag_5 gopurs_runtime.Value = Get_Main_m7_prime_()
		_ = __t_tag_5
		if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 1830062304 {
			arrayIntrinsic_arg_6 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_6
			arrayIntrinsic_arg_7 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_7
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_7
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_6(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1830062304))
			goto end_branch_24
		}
	}
	{
		var __t_tag_8 gopurs_runtime.Value = Get_Main_m7_prime_()
		_ = __t_tag_8
		if __t_tag_8.Type == 9 && __t_tag_8.IntVal == 3190619783 {
			arrayIntrinsic_arg_9 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_383962043) GRec_Main_2562909917 {
					return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
				}(func() GRec_Main_383962043 {
					originalRecord := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0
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
					clone.P_a = v1_1
					clone.P_fa = v2_2
					clone.P_zArrayA = v3_3
					return clone
				}())}))}
			})
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0.P_a
			_ = arrayIntrinsic_arg_10
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_11 gopurs_runtime.Value = Get_Main_m7_prime_()
		_ = __t_tag_11
		if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 108241190 {
			arrayIntrinsic_arg_12 := gopurs_runtime.Func3(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
					clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0
					clone.P_nested = func() GRec_Main_2562909917 {
						clone := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0.P_nested
						clone.P_a = v1_1
						clone.P_fa = v2_2
						clone.P_zArrayA = gopurs_runtime.ArrayValues(v3_3)
						return clone
					}()
					return clone
				}()}))}
			})
			_ = arrayIntrinsic_arg_12
			arrayIntrinsic_arg_13 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0.P_nested.P_a
			_ = arrayIntrinsic_arg_13
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap3)
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_14 gopurs_runtime.Value = Get_Main_m7_prime_()
		_ = __t_tag_14
		if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2066233029 {
			arrayIntrinsic_arg_15 := gopurs_runtime.Func5(func(v8_1 gopurs_runtime.Value, v9_2 gopurs_runtime.Value, v10_3 gopurs_runtime.Value, v11_4 gopurs_runtime.Value, v12_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func4(func(v13_6 gopurs_runtime.Value, v14_7 gopurs_runtime.Value, v15_8 gopurs_runtime.Value, v16_9 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0, v8_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V2, gopurs_runtime.ArrayValues(v9_2), v10_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V5, func(record GRec_Main_383962043) GRec_Main_2562909917 {
						return GRec_Main_2562909917{record.P_a, record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.ArrayValues(record.P_zArrayA)}
					}(func() GRec_Main_383962043 {
						originalRecord := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V6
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
						clone.P_a = v11_4
						clone.P_fa = v12_5
						clone.P_zArrayA = v13_6
						return clone
					}()), func() GRec_Main_1408298119 {
						clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V7
						clone.P_nested = func() GRec_Main_2562909917 {
							clone := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V7.P_nested
							clone.P_a = v14_7
							clone.P_fa = v15_8
							clone.P_zArrayA = gopurs_runtime.ArrayValues(v16_9)
							return clone
						}()
						return clone
					}()}))}
				})
			})
			_ = arrayIntrinsic_arg_15
			arrayIntrinsic_arg_16 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V1
			_ = arrayIntrinsic_arg_16
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := gopurs_runtime.ArrayValues(arr_val_arrayMap9)
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, v_arrayMap9)
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V4)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V6.P_a), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V6.P_zArrayA))), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V7.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V7.P_nested.P_zArrayA))))
			goto end_branch_24
		}
	}
	{
		var __t_tag_17 gopurs_runtime.Value = Get_Main_m7_prime_()
		_ = __t_tag_17
		if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 1168316772 {
			arrayIntrinsic_arg_18 := func(v1_1 gopurs_runtime.Value) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				return (&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_1})
			}
			_ = arrayIntrinsic_arg_18
			arrayIntrinsic_arg_23 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_19 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordUpdate1(v1_1, "nested", gopurs_runtime.RecordUpdate3(gopurs_runtime.RecordGet(v1_1, "nested"), "a", v2_2, "fa", v3_3, "zArrayA", v4_4))
				})
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_20 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a")
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "fa"))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "zArrayA")))
			}), func(v1_1 GRec_Main_1408298119) gopurs_runtime.Value {
				arrayIntrinsic_arg_21 := gopurs_runtime.Func3(func(v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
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
							clone := v1_1
							clone.P_nested = func() struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							} {
								clone := v1_1.P_nested
								clone.P_a = v2_2
								clone.P_fa = v3_3
								clone.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
								return clone
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := v1_1.P_nested.P_a
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, v_arrayMap7)
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_2
				}), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			__t24 = gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
				arr_val_arrayMap1 := arrayIntrinsic_arg_23
				_ = arr_val_arrayMap1
				arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
				_ = arr_go_arrayMap1
				res_go_arrayMap1 := make([]*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value], len(arr_go_arrayMap1))
				for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
					res_go_arrayMap1[i_arrayMap1] = arrayIntrinsic_arg_18(v_arrayMap1)
				}
				return res_go_arrayMap1
			}(), 1168316772))
			goto end_branch_24
		}
	}
	{
		__t24 = gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_24:
	return __t24
}

func Rebox_Main_1019686859_2554376626(in *Constructor_Main_M3[gopurs_runtime.Value, []string]) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1039524714_2770120821(in *Constructor_Main_M4[gopurs_runtime.Value, string]) *Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = func(record struct {
		P_a           string
		P_arrayIgnore []int64
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_zArrayA     []gopurs_runtime.Value
	}) struct {
		P_a           gopurs_runtime.Value
		P_arrayIgnore []int64
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_zArrayA     []gopurs_runtime.Value
	} {
		return struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_zArrayA     []gopurs_runtime.Value
		}{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, record.P_zArrayA}
	}(in.V0)
	return out
}

func Rebox_Main_1302345387_2067946548(in *Constructor_Main_M5[gopurs_runtime.Value, string]) *Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = func(record struct {
		P_nested struct {
			P_a           string
			P_arrayIgnore []int64
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_zArrayA     []gopurs_runtime.Value
		}
	}) struct {
		P_nested struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_zArrayA     []gopurs_runtime.Value
		}
	} {
		return struct {
			P_nested struct {
				P_a           gopurs_runtime.Value
				P_arrayIgnore []int64
				P_fIgnore     gopurs_runtime.Value
				P_fa          gopurs_runtime.Value
				P_ignore      int64
				P_zArrayA     []gopurs_runtime.Value
			}
		}{func(record struct {
			P_a           string
			P_arrayIgnore []int64
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_zArrayA     []gopurs_runtime.Value
		}) struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_zArrayA     []gopurs_runtime.Value
		} {
			return struct {
				P_a           gopurs_runtime.Value
				P_arrayIgnore []int64
				P_fIgnore     gopurs_runtime.Value
				P_fa          gopurs_runtime.Value
				P_ignore      int64
				P_zArrayA     []gopurs_runtime.Value
			}{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, record.P_zArrayA}
		}(record.P_nested)}
	}(in.V0)
	return out
}

func Rebox_Main_1951009097_3660606000(in *Constructor_Main_M1[gopurs_runtime.Value, []string]) *Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.StringArray(in.V0)
	out.V1 = in.V1
	return out
}

func Rebox_Main_2381891596_2770120821(in *Constructor_Main_M4[gopurs_runtime.Value, []string]) *Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = func(record struct {
		P_a           []string
		P_arrayIgnore []int64
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_zArrayA     []gopurs_runtime.Value
	}) struct {
		P_a           gopurs_runtime.Value
		P_arrayIgnore []int64
		P_fIgnore     gopurs_runtime.Value
		P_fa          gopurs_runtime.Value
		P_ignore      int64
		P_zArrayA     []gopurs_runtime.Value
	} {
		return struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_zArrayA     []gopurs_runtime.Value
		}{gopurs_runtime.StringArray(record.P_a), record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, record.P_zArrayA}
	}(in.V0)
	return out
}

func Rebox_Main_2785108781_2554376626(in *Constructor_Main_M3[gopurs_runtime.Value, string]) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2857385098_1521903347(in *Constructor_Main_M2[gopurs_runtime.Value, []string]) *Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_358349645_2067946548(in *Constructor_Main_M5[gopurs_runtime.Value, []string]) *Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = func(record struct {
		P_nested struct {
			P_a           []string
			P_arrayIgnore []int64
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_zArrayA     []gopurs_runtime.Value
		}
	}) struct {
		P_nested struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_zArrayA     []gopurs_runtime.Value
		}
	} {
		return struct {
			P_nested struct {
				P_a           gopurs_runtime.Value
				P_arrayIgnore []int64
				P_fIgnore     gopurs_runtime.Value
				P_fa          gopurs_runtime.Value
				P_ignore      int64
				P_zArrayA     []gopurs_runtime.Value
			}
		}{func(record struct {
			P_a           []string
			P_arrayIgnore []int64
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_zArrayA     []gopurs_runtime.Value
		}) struct {
			P_a           gopurs_runtime.Value
			P_arrayIgnore []int64
			P_fIgnore     gopurs_runtime.Value
			P_fa          gopurs_runtime.Value
			P_ignore      int64
			P_zArrayA     []gopurs_runtime.Value
		} {
			return struct {
				P_a           gopurs_runtime.Value
				P_arrayIgnore []int64
				P_fIgnore     gopurs_runtime.Value
				P_fa          gopurs_runtime.Value
				P_ignore      int64
				P_zArrayA     []gopurs_runtime.Value
			}{gopurs_runtime.StringArray(record.P_a), record.P_arrayIgnore, record.P_fIgnore, record.P_fa, record.P_ignore, record.P_zArrayA}
		}(record.P_nested)}
	}(in.V0)
	return out
}

func Rebox_Main_3721994703_961717174(in *Constructor_Main_M7[gopurs_runtime.Value, []string]) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3741832558_67812977(in *Constructor_Main_M0[gopurs_runtime.Value, string]) *Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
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

func Rebox_Main_3974551048_67812977(in *Constructor_Main_M0[gopurs_runtime.Value, []string]) *Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_4004653231_3660606000(in *Constructor_Main_M1[gopurs_runtime.Value, string]) *Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Str(in.V0)
	out.V1 = in.V1
	return out
}

func Rebox_Main_4256935660_1521903347(in *Constructor_Main_M2[gopurs_runtime.Value, string]) *Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_82800937_961717174(in *Constructor_Main_M7[gopurs_runtime.Value, string]) *Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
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
	clone.P_arrayIgnore = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "arrayIgnore"))
	clone.P_fIgnore = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "fIgnore"))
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
	clone.P_arrayIgnore = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "arrayIgnore"))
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
	clone.P_arrayIgnore = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "arrayIgnore"))
	clone.P_fIgnore = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "fIgnore"))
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
