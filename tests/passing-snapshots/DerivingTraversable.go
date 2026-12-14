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
		cache_Main_pure = Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))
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
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_0_0
			var __local_var_1_1 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_1_1
			__local_var_2_2 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			_ = __local_var_2_2
			__local_var_3_3 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			_ = __local_var_3_3
			return Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
				orig := struct {
					P_eq gopurs_runtime.Value
				}{gopurs_runtime.Func2(func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_3_3.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_2_2.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_1_1.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "zArrayA")).IntVal) != (0)))))))
				})}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
			}())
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
	return gopurs_runtime.Func4(Call_Main_eqM)
}

var cache_Main_eqArray4 gopurs_runtime.Value
var once_Main_eqArray4 sync.Once

func Get_Main_eqArray4() gopurs_runtime.Value {
	once_Main_eqArray4.Do(func() {
		cache_Main_eqArray4 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_0_0
			var __local_var_1_1 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_1_1
			__local_var_2_2 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			_ = __local_var_2_2
			__local_var_3_3 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			_ = __local_var_3_3
			var __local_var_0_4 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_0_4
			var __local_var_1_5 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_1_5
			__local_var_2_6 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			_ = __local_var_2_6
			__local_var_3_7 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			_ = __local_var_3_7
			return Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
				orig := struct {
					P_eq gopurs_runtime.Value
				}{gopurs_runtime.Func2(func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_3_3.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_2_2.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_1_1.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "zArrayA")).IntVal) != (0)))))))
				})}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
			}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
				orig := struct {
					P_eq gopurs_runtime.Value
				}{gopurs_runtime.Func2(func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_3_7.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_2_6.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_1_5.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_0_4.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "zArrayA")).IntVal) != (0)))))))
				})}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
			}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}))
		}()
	})
	return cache_Main_eqArray4
}

func Get_Main_traverseStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictTraversable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_traverseStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](dictTraversable_0_box))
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

func Get_Main_traverseStr__200967768() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__200967768(__eta_norm_0_unused_0_box))
	})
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

func Get_Main_traverseStr__2196212058() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__2196212058(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m1 gopurs_runtime.Value
var once_Main_m1 sync.Once

func Get_Main_m1() gopurs_runtime.Value {
	once_Main_m1.Do(func() {
		cache_Main_m1 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("a", 1), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"b", "c"}))}))}
	})
	return cache_Main_m1
}

func Get_Main_traverseStr__2707862366() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__2707862366(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m0 gopurs_runtime.Value
var once_Main_m0 sync.Once

func Get_Main_m0() gopurs_runtime.Value {
	once_Main_m0.Do(func() {
		cache_Main_m0 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_m0
}

func Get_Main_traverseStr__380323039() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__380323039(__eta_norm_0_unused_0_box))
	})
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

func Get_Main_traverseStr__4163640027() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__4163640027(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m2 gopurs_runtime.Value
var once_Main_m2 sync.Once

func Get_Main_m2() gopurs_runtime.Value {
	once_Main_m2.Do(func() {
		cache_Main_m2 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}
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
		cache_Main_m3 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray([]string{"a", "b", "c"})}))}
	})
	return cache_Main_m3
}

func Get_Main_traverseStr__712618076() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__712618076(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_sequenceStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictTraversable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sequenceStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](dictTraversable_0_box))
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

var cache_Main_m0_prime_ gopurs_runtime.Value
var once_Main_m0_prime_ sync.Once

func Get_Main_m0_prime_() gopurs_runtime.Value {
	once_Main_m0_prime_.Do(func() {
		cache_Main_m0_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_m0_prime_
}

func Get_Main_sequenceStr__1310010878() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__1310010878(__eta_norm_0_unused_0_box))
	})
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

func Get_Main_sequenceStr__1887960570() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__1887960570(__eta_norm_0_unused_0_box))
	})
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

func Get_Main_sequenceStr__222769851() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__222769851(__eta_norm_0_unused_0_box))
	})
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

func Get_Main_sequenceStr__3339932093() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__3339932093(__eta_norm_0_unused_0_box))
	})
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

func Get_Main_sequenceStr__3917881785() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__3917881785(__eta_norm_0_unused_0_box))
	})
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

func Get_Main_sequenceStr__3939787455() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__3939787455(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m2_prime_ gopurs_runtime.Value
var once_Main_m2_prime_ sync.Once

func Get_Main_m2_prime_() gopurs_runtime.Value {
	once_Main_m2_prime_.Do(func() {
		cache_Main_m2_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}
	})
	return cache_Main_m2_prime_
}

func Get_Main_sequenceStr__604862972() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__604862972(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m0", 13))
			_ = __local_var_0_0
			var __local_var_1_2 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_1_2
			var __local_var_2_3 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_2_3
			__local_var_3_4 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			_ = __local_var_3_4
			__local_var_4_5 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			_ = __local_var_4_5
			var __local_var_1_6 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_1_6
			var __local_var_2_7 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_2_7
			__local_var_3_8 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			_ = __local_var_3_8
			__local_var_4_9 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			_ = __local_var_4_9
			__local_var_1_1 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
				orig := struct {
					P_eq gopurs_runtime.Value
				}{gopurs_runtime.Func2(func(ra_5 gopurs_runtime.Value, rb_6 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_4_5.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_3_4.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_2_3.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_1_2.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "zArrayA")).IntVal) != (0)))))))
				})}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
			}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
				orig := struct {
					P_eq gopurs_runtime.Value
				}{gopurs_runtime.Func2(func(ra_5 gopurs_runtime.Value, rb_6 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_4_9.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_3_8.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_2_7.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_1_6.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "zArrayA")).IntVal) != (0)))))))
				})}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
			}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})).IntVal) != (0)
			__local_var_2_10 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Bool(__local_var_1_1))
			__local_var_3_11 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				_dollar___unused_3_12 := gopurs_runtime.Apply(__local_var_2_10, gopurs_runtime.Value{})
				_ = _dollar___unused_3_12
				__local_var_4_13 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m1", 13))
				_ = __local_var_4_13
				var __local_var_5_15 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
				_ = __local_var_5_15
				var __local_var_6_16 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
				_ = __local_var_6_16
				__local_var_7_17 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
				_ = __local_var_7_17
				__local_var_8_18 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
				_ = __local_var_8_18
				var __local_var_5_19 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
				_ = __local_var_5_19
				var __local_var_6_20 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
				_ = __local_var_6_20
				__local_var_7_21 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
				_ = __local_var_7_21
				__local_var_8_22 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
				_ = __local_var_8_22
				__local_var_5_14 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
					orig := struct {
						P_eq gopurs_runtime.Value
					}{gopurs_runtime.Func2(func(ra_9 gopurs_runtime.Value, rb_10 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_8_18.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_7_17.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_6_16.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_5_15.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "zArrayA")).IntVal) != (0)))))))
					})}
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
				}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
					orig := struct {
						P_eq gopurs_runtime.Value
					}{gopurs_runtime.Func2(func(ra_9 gopurs_runtime.Value, rb_10 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_8_22.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_7_21.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_6_20.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_5_19.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "zArrayA")).IntVal) != (0)))))))
					})}
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
				}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__2707862366(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m1())).IntVal) != (0)
				__local_var_6_23 := gopurs_runtime.Apply(__local_var_4_13, gopurs_runtime.Bool(__local_var_5_14))
				__local_var_7_24 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					_dollar___unused_7_25 := gopurs_runtime.Apply(__local_var_6_23, gopurs_runtime.Value{})
					_ = _dollar___unused_7_25
					__local_var_8_26 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m2", 13))
					_ = __local_var_8_26
					var __local_var_9_28 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
					_ = __local_var_9_28
					var __local_var_10_29 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
					_ = __local_var_10_29
					__local_var_11_30 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
					_ = __local_var_11_30
					__local_var_12_31 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
					_ = __local_var_12_31
					var __local_var_9_32 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
					_ = __local_var_9_32
					var __local_var_10_33 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
					_ = __local_var_10_33
					__local_var_11_34 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
					_ = __local_var_11_34
					__local_var_12_35 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
					_ = __local_var_12_35
					__local_var_9_27 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
						orig := struct {
							P_eq gopurs_runtime.Value
						}{gopurs_runtime.Func2(func(ra_13 gopurs_runtime.Value, rb_14 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_12_31.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_11_30.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_10_29.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_9_28.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "zArrayA")).IntVal) != (0)))))))
						})}
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
					}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
						orig := struct {
							P_eq gopurs_runtime.Value
						}{gopurs_runtime.Func2(func(ra_13 gopurs_runtime.Value, rb_14 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_12_35.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_11_34.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_10_33.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_9_32.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "zArrayA")).IntVal) != (0)))))))
						})}
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
					}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))})).IntVal) != (0)
					__local_var_10_36 := gopurs_runtime.Apply(__local_var_8_26, gopurs_runtime.Bool(__local_var_9_27))
					__local_var_11_37 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						_dollar___unused_11_38 := gopurs_runtime.Apply(__local_var_10_36, gopurs_runtime.Value{})
						_ = _dollar___unused_11_38
						__local_var_12_39 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m3", 13))
						_ = __local_var_12_39
						var __local_var_13_41 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
						_ = __local_var_13_41
						var __local_var_14_42 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
						_ = __local_var_14_42
						__local_var_15_43 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
						_ = __local_var_15_43
						__local_var_16_44 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
						_ = __local_var_16_44
						var __local_var_13_45 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
						_ = __local_var_13_45
						var __local_var_14_46 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
						_ = __local_var_14_46
						__local_var_15_47 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
						_ = __local_var_15_47
						__local_var_16_48 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
						_ = __local_var_16_48
						__local_var_13_40 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
							orig := struct {
								P_eq gopurs_runtime.Value
							}{gopurs_runtime.Func2(func(ra_17 gopurs_runtime.Value, rb_18 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_16_44.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_15_43.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_14_42.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_13_41.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "zArrayA")).IntVal) != (0)))))))
							})}
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
						}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
							orig := struct {
								P_eq gopurs_runtime.Value
							}{gopurs_runtime.Func2(func(ra_17 gopurs_runtime.Value, rb_18 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_16_48.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_15_47.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_14_46.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_13_45.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "zArrayA")).IntVal) != (0)))))))
							})}
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
						}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__712618076(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m3())).IntVal) != (0)
						__local_var_14_49 := gopurs_runtime.Apply(__local_var_12_39, gopurs_runtime.Bool(__local_var_13_40))
						__local_var_15_50 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							_dollar___unused_15_51 := gopurs_runtime.Apply(__local_var_14_49, gopurs_runtime.Value{})
							_ = _dollar___unused_15_51
							__local_var_16_52 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m4", 13))
							_ = __local_var_16_52
							var __local_var_17_54 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
							_ = __local_var_17_54
							var __local_var_18_55 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
							_ = __local_var_18_55
							__local_var_19_56 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
							_ = __local_var_19_56
							__local_var_20_57 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
							_ = __local_var_20_57
							var __local_var_17_58 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
							_ = __local_var_17_58
							var __local_var_18_59 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
							_ = __local_var_18_59
							__local_var_19_60 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
							_ = __local_var_19_60
							__local_var_20_61 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
							_ = __local_var_20_61
							__local_var_17_53 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
								orig := struct {
									P_eq gopurs_runtime.Value
								}{gopurs_runtime.Func2(func(ra_21 gopurs_runtime.Value, rb_22 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_21, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_22, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_20_57.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_21, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_22, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_19_56.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_21, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_22, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_18_55.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_21, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_22, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_21, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_22, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_17_54.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_21, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_22, "nested"), "zArrayA")).IntVal) != (0)))))))
								})}
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
							}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
								orig := struct {
									P_eq gopurs_runtime.Value
								}{gopurs_runtime.Func2(func(ra_21 gopurs_runtime.Value, rb_22 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_21, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_22, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_20_61.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_21, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_22, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_19_60.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_21, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_22, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_18_59.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_21, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_22, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_21, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_22, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_17_58.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_21, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_22, "nested"), "zArrayA")).IntVal) != (0)))))))
								})}
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
							}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__4163640027(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
								return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))})), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
								return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))})).IntVal) != (0)
							__local_var_18_62 := gopurs_runtime.Apply(__local_var_16_52, gopurs_runtime.Bool(__local_var_17_53))
							__local_var_19_63 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								_dollar___unused_19_64 := gopurs_runtime.Apply(__local_var_18_62, gopurs_runtime.Value{})
								_ = _dollar___unused_19_64
								__local_var_20_65 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m5", 13))
								_ = __local_var_20_65
								var __local_var_21_67 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
								_ = __local_var_21_67
								var __local_var_22_68 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
								_ = __local_var_22_68
								__local_var_23_69 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
								_ = __local_var_23_69
								__local_var_24_70 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
								_ = __local_var_24_70
								var __local_var_21_71 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
								_ = __local_var_21_71
								var __local_var_22_72 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
								_ = __local_var_22_72
								__local_var_23_73 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
								_ = __local_var_23_73
								__local_var_24_74 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
								_ = __local_var_24_74
								__local_var_21_66 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
									orig := struct {
										P_eq gopurs_runtime.Value
									}{gopurs_runtime.Func2(func(ra_25 gopurs_runtime.Value, rb_26 gopurs_runtime.Value) gopurs_runtime.Value {
										return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_25, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_26, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_24_70.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_25, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_26, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_23_69.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_25, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_26, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_22_68.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_25, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_26, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_25, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_26, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_21_67.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_25, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_26, "nested"), "zArrayA")).IntVal) != (0)))))))
									})}
									_ = orig
									return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
								}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
									orig := struct {
										P_eq gopurs_runtime.Value
									}{gopurs_runtime.Func2(func(ra_25 gopurs_runtime.Value, rb_26 gopurs_runtime.Value) gopurs_runtime.Value {
										return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_25, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_26, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_24_74.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_25, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_26, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_23_73.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_25, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_26, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_22_72.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_25, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_26, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_25, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_26, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_21_71.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_25, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_26, "nested"), "zArrayA")).IntVal) != (0)))))))
									})}
									_ = orig
									return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
								}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__2196212058(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m5())).IntVal) != (0)
								__local_var_22_75 := gopurs_runtime.Apply(__local_var_20_65, gopurs_runtime.Bool(__local_var_21_66))
								__local_var_23_76 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									_dollar___unused_23_77 := gopurs_runtime.Apply(__local_var_22_75, gopurs_runtime.Value{})
									_ = _dollar___unused_23_77
									__local_var_24_78 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m6", 13))
									_ = __local_var_24_78
									var __local_var_25_80 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
									_ = __local_var_25_80
									var __local_var_26_81 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
									_ = __local_var_26_81
									__local_var_27_82 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
									_ = __local_var_27_82
									__local_var_28_83 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
									_ = __local_var_28_83
									var __local_var_25_84 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
									_ = __local_var_25_84
									var __local_var_26_85 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
									_ = __local_var_26_85
									__local_var_27_86 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
									_ = __local_var_27_86
									__local_var_28_87 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
									_ = __local_var_28_87
									__local_var_25_79 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
										orig := struct {
											P_eq gopurs_runtime.Value
										}{gopurs_runtime.Func2(func(ra_29 gopurs_runtime.Value, rb_30 gopurs_runtime.Value) gopurs_runtime.Value {
											return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_28_83.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_27_82.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_26_81.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_25_80.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "nested"), "zArrayA")).IntVal) != (0)))))))
										})}
										_ = orig
										return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
									}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
										orig := struct {
											P_eq gopurs_runtime.Value
										}{gopurs_runtime.Func2(func(ra_29 gopurs_runtime.Value, rb_30 gopurs_runtime.Value) gopurs_runtime.Value {
											return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_28_87.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_27_86.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_26_85.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_25_84.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "nested"), "zArrayA")).IntVal) != (0)))))))
										})}
										_ = orig
										return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
									}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__147041497(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m6())).IntVal) != (0)
									__local_var_26_88 := gopurs_runtime.Apply(__local_var_24_78, gopurs_runtime.Bool(__local_var_25_79))
									__local_var_27_89 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
										_dollar___unused_27_90 := gopurs_runtime.Apply(__local_var_26_88, gopurs_runtime.Value{})
										_ = _dollar___unused_27_90
										__local_var_28_91 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m7", 13))
										_ = __local_var_28_91
										var __local_var_29_93 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
										_ = __local_var_29_93
										var __local_var_30_94 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
										_ = __local_var_30_94
										__local_var_31_95 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
										_ = __local_var_31_95
										__local_var_32_96 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
										_ = __local_var_32_96
										var __local_var_29_97 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
										_ = __local_var_29_97
										var __local_var_30_98 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
										_ = __local_var_30_98
										__local_var_31_99 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
										_ = __local_var_31_99
										__local_var_32_100 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
										_ = __local_var_32_100
										__local_var_29_92 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
											orig := struct {
												P_eq gopurs_runtime.Value
											}{gopurs_runtime.Func2(func(ra_33 gopurs_runtime.Value, rb_34 gopurs_runtime.Value) gopurs_runtime.Value {
												return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_33, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_34, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_32_96.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_33, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_34, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_31_95.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_33, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_34, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_30_94.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_33, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_34, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_33, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_34, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_29_93.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_33, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_34, "nested"), "zArrayA")).IntVal) != (0)))))))
											})}
											_ = orig
											return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
										}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
											orig := struct {
												P_eq gopurs_runtime.Value
											}{gopurs_runtime.Func2(func(ra_33 gopurs_runtime.Value, rb_34 gopurs_runtime.Value) gopurs_runtime.Value {
												return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_33, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_34, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_32_100.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_33, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_34, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_31_99.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_33, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_34, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_30_98.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_33, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_34, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_33, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_34, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_29_97.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_33, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_34, "nested"), "zArrayA")).IntVal) != (0)))))))
											})}
											_ = orig
											return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
										}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_traverseStr__200967768(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m7())).IntVal) != (0)
										__local_var_30_101 := gopurs_runtime.Apply(__local_var_28_91, gopurs_runtime.Bool(__local_var_29_92))
										__local_var_31_102 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
											_dollar___unused_31_103 := gopurs_runtime.Apply(__local_var_30_101, gopurs_runtime.Value{})
											_ = _dollar___unused_31_103
											__local_var_32_104 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m0", 13))
											_ = __local_var_32_104
											var __local_var_33_106 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
											_ = __local_var_33_106
											var __local_var_34_107 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
											_ = __local_var_34_107
											__local_var_35_108 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
											_ = __local_var_35_108
											__local_var_36_109 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
											_ = __local_var_36_109
											var __local_var_33_110 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
											_ = __local_var_33_110
											var __local_var_34_111 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
											_ = __local_var_34_111
											__local_var_35_112 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
											_ = __local_var_35_112
											__local_var_36_113 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
											_ = __local_var_36_113
											__local_var_33_105 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
												orig := struct {
													P_eq gopurs_runtime.Value
												}{gopurs_runtime.Func2(func(ra_37 gopurs_runtime.Value, rb_38 gopurs_runtime.Value) gopurs_runtime.Value {
													return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_37, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_38, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_36_109.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_37, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_38, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_35_108.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_37, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_38, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_34_107.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_37, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_38, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_37, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_38, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_33_106.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_37, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_38, "nested"), "zArrayA")).IntVal) != (0)))))))
												})}
												_ = orig
												return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
											}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
												orig := struct {
													P_eq gopurs_runtime.Value
												}{gopurs_runtime.Func2(func(ra_37 gopurs_runtime.Value, rb_38 gopurs_runtime.Value) gopurs_runtime.Value {
													return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_37, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_38, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_36_113.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_37, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_38, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_35_112.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_37, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_38, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_34_111.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_37, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_38, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_37, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_38, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_33_110.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_37, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_38, "nested"), "zArrayA")).IntVal) != (0)))))))
												})}
												_ = orig
												return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
											}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})).IntVal) != (0)
											__local_var_34_114 := gopurs_runtime.Apply(__local_var_32_104, gopurs_runtime.Bool(__local_var_33_105))
											__local_var_35_115 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												_dollar___unused_35_116 := gopurs_runtime.Apply(__local_var_34_114, gopurs_runtime.Value{})
												_ = _dollar___unused_35_116
												__local_var_36_117 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m1", 13))
												_ = __local_var_36_117
												var __local_var_37_119 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
												_ = __local_var_37_119
												var __local_var_38_120 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
												_ = __local_var_38_120
												__local_var_39_121 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
												_ = __local_var_39_121
												__local_var_40_122 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
												_ = __local_var_40_122
												var __local_var_37_123 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
												_ = __local_var_37_123
												var __local_var_38_124 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
												_ = __local_var_38_124
												__local_var_39_125 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
												_ = __local_var_39_125
												__local_var_40_126 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
												_ = __local_var_40_126
												__local_var_37_118 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
													orig := struct {
														P_eq gopurs_runtime.Value
													}{gopurs_runtime.Func2(func(ra_41 gopurs_runtime.Value, rb_42 gopurs_runtime.Value) gopurs_runtime.Value {
														return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_41, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_42, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_40_122.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_41, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_42, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_39_121.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_41, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_42, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_38_120.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_41, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_42, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_41, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_42, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_37_119.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_41, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_42, "nested"), "zArrayA")).IntVal) != (0)))))))
													})}
													_ = orig
													return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
												}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
													orig := struct {
														P_eq gopurs_runtime.Value
													}{gopurs_runtime.Func2(func(ra_41 gopurs_runtime.Value, rb_42 gopurs_runtime.Value) gopurs_runtime.Value {
														return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_41, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_42, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_40_126.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_41, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_42, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_39_125.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_41, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_42, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_38_124.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_41, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_42, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_41, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_42, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_37_123.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_41, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_42, "nested"), "zArrayA")).IntVal) != (0)))))))
													})}
													_ = orig
													return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
												}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__3939787455(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m1())).IntVal) != (0)
												__local_var_38_127 := gopurs_runtime.Apply(__local_var_36_117, gopurs_runtime.Bool(__local_var_37_118))
												__local_var_39_128 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
													_dollar___unused_39_129 := gopurs_runtime.Apply(__local_var_38_127, gopurs_runtime.Value{})
													_ = _dollar___unused_39_129
													__local_var_40_130 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m2", 13))
													_ = __local_var_40_130
													var __local_var_41_132 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
													_ = __local_var_41_132
													var __local_var_42_133 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
													_ = __local_var_42_133
													__local_var_43_134 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
													_ = __local_var_43_134
													__local_var_44_135 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
													_ = __local_var_44_135
													var __local_var_41_136 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
													_ = __local_var_41_136
													var __local_var_42_137 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
													_ = __local_var_42_137
													__local_var_43_138 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
													_ = __local_var_43_138
													__local_var_44_139 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
													_ = __local_var_44_139
													__local_var_41_131 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
														orig := struct {
															P_eq gopurs_runtime.Value
														}{gopurs_runtime.Func2(func(ra_45 gopurs_runtime.Value, rb_46 gopurs_runtime.Value) gopurs_runtime.Value {
															return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_45, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_46, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_44_135.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_45, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_46, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_43_134.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_45, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_46, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_42_133.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_45, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_46, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_45, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_46, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_41_132.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_45, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_46, "nested"), "zArrayA")).IntVal) != (0)))))))
														})}
														_ = orig
														return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
													}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
														orig := struct {
															P_eq gopurs_runtime.Value
														}{gopurs_runtime.Func2(func(ra_45 gopurs_runtime.Value, rb_46 gopurs_runtime.Value) gopurs_runtime.Value {
															return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_45, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_46, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_44_139.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_45, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_46, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_43_138.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_45, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_46, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_42_137.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_45, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_46, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_45, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_46, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_41_136.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_45, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_46, "nested"), "zArrayA")).IntVal) != (0)))))))
														})}
														_ = orig
														return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
													}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))})).IntVal) != (0)
													__local_var_42_140 := gopurs_runtime.Apply(__local_var_40_130, gopurs_runtime.Bool(__local_var_41_131))
													__local_var_43_141 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														_dollar___unused_43_142 := gopurs_runtime.Apply(__local_var_42_140, gopurs_runtime.Value{})
														_ = _dollar___unused_43_142
														__local_var_44_143 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m3", 13))
														_ = __local_var_44_143
														var __local_var_45_145 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
														_ = __local_var_45_145
														var __local_var_46_146 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
														_ = __local_var_46_146
														__local_var_47_147 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
														_ = __local_var_47_147
														__local_var_48_148 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
														_ = __local_var_48_148
														var __local_var_45_149 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
														_ = __local_var_45_149
														var __local_var_46_150 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
														_ = __local_var_46_150
														__local_var_47_151 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
														_ = __local_var_47_151
														__local_var_48_152 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
														_ = __local_var_48_152
														__local_var_45_144 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
															orig := struct {
																P_eq gopurs_runtime.Value
															}{gopurs_runtime.Func2(func(ra_49 gopurs_runtime.Value, rb_50 gopurs_runtime.Value) gopurs_runtime.Value {
																return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_49, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_50, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_48_148.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_49, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_50, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_47_147.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_49, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_50, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_46_146.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_49, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_50, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_49, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_50, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_45_145.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_49, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_50, "nested"), "zArrayA")).IntVal) != (0)))))))
															})}
															_ = orig
															return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
														}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
															orig := struct {
																P_eq gopurs_runtime.Value
															}{gopurs_runtime.Func2(func(ra_49 gopurs_runtime.Value, rb_50 gopurs_runtime.Value) gopurs_runtime.Value {
																return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_49, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_50, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_48_152.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_49, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_50, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_47_151.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_49, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_50, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_46_150.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_49, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_50, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_49, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_50, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_45_149.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_49, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_50, "nested"), "zArrayA")).IntVal) != (0)))))))
															})}
															_ = orig
															return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
														}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__3339932093(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m3())).IntVal) != (0)
														__local_var_46_153 := gopurs_runtime.Apply(__local_var_44_143, gopurs_runtime.Bool(__local_var_45_144))
														__local_var_47_154 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
															_dollar___unused_47_155 := gopurs_runtime.Apply(__local_var_46_153, gopurs_runtime.Value{})
															_ = _dollar___unused_47_155
															__local_var_48_156 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m4", 13))
															_ = __local_var_48_156
															var __local_var_49_158 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
															_ = __local_var_49_158
															var __local_var_50_159 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
															_ = __local_var_50_159
															__local_var_51_160 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
															_ = __local_var_51_160
															__local_var_52_161 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
															_ = __local_var_52_161
															var __local_var_49_162 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
															_ = __local_var_49_162
															var __local_var_50_163 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
															_ = __local_var_50_163
															__local_var_51_164 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
															_ = __local_var_51_164
															__local_var_52_165 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
															_ = __local_var_52_165
															__local_var_49_157 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
																orig := struct {
																	P_eq gopurs_runtime.Value
																}{gopurs_runtime.Func2(func(ra_53 gopurs_runtime.Value, rb_54 gopurs_runtime.Value) gopurs_runtime.Value {
																	return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_53, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_54, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_52_161.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_53, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_54, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_51_160.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_53, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_54, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_50_159.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_53, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_54, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_53, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_54, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_49_158.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_53, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_54, "nested"), "zArrayA")).IntVal) != (0)))))))
																})}
																_ = orig
																return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
															}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
																orig := struct {
																	P_eq gopurs_runtime.Value
																}{gopurs_runtime.Func2(func(ra_53 gopurs_runtime.Value, rb_54 gopurs_runtime.Value) gopurs_runtime.Value {
																	return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_53, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_54, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_52_165.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_53, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_54, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_51_164.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_53, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_54, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_50_163.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_53, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_54, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_53, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_54, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_49_162.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_53, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_54, "nested"), "zArrayA")).IntVal) != (0)))))))
																})}
																_ = orig
																return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
															}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__1887960570(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2023679871) GRec_Main_2562909917 {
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
															}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))})).IntVal) != (0)
															__local_var_50_166 := gopurs_runtime.Apply(__local_var_48_156, gopurs_runtime.Bool(__local_var_49_157))
															__local_var_51_167 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																_dollar___unused_51_168 := gopurs_runtime.Apply(__local_var_50_166, gopurs_runtime.Value{})
																_ = _dollar___unused_51_168
																__local_var_52_169 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m5", 13))
																_ = __local_var_52_169
																var __local_var_53_171 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
																_ = __local_var_53_171
																var __local_var_54_172 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
																_ = __local_var_54_172
																__local_var_55_173 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																_ = __local_var_55_173
																__local_var_56_174 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																_ = __local_var_56_174
																var __local_var_53_175 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
																_ = __local_var_53_175
																var __local_var_54_176 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
																_ = __local_var_54_176
																__local_var_55_177 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																_ = __local_var_55_177
																__local_var_56_178 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																_ = __local_var_56_178
																__local_var_53_170 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
																	orig := struct {
																		P_eq gopurs_runtime.Value
																	}{gopurs_runtime.Func2(func(ra_57 gopurs_runtime.Value, rb_58 gopurs_runtime.Value) gopurs_runtime.Value {
																		return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_57, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_58, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_56_174.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_57, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_58, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_55_173.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_57, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_58, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_54_172.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_57, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_58, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_57, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_58, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_53_171.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_57, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_58, "nested"), "zArrayA")).IntVal) != (0)))))))
																	})}
																	_ = orig
																	return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
																}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
																	orig := struct {
																		P_eq gopurs_runtime.Value
																	}{gopurs_runtime.Func2(func(ra_57 gopurs_runtime.Value, rb_58 gopurs_runtime.Value) gopurs_runtime.Value {
																		return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_57, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_58, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_56_178.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_57, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_58, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_55_177.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_57, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_58, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_54_176.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_57, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_58, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_57, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_58, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_53_175.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_57, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_58, "nested"), "zArrayA")).IntVal) != (0)))))))
																	})}
																	_ = orig
																	return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
																}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__222769851(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m5())).IntVal) != (0)
																__local_var_54_179 := gopurs_runtime.Apply(__local_var_52_169, gopurs_runtime.Bool(__local_var_53_170))
																__local_var_55_180 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	_dollar___unused_55_181 := gopurs_runtime.Apply(__local_var_54_179, gopurs_runtime.Value{})
																	_ = _dollar___unused_55_181
																	__local_var_56_182 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m6", 13))
																	_ = __local_var_56_182
																	var __local_var_57_184 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
																	_ = __local_var_57_184
																	var __local_var_58_185 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
																	_ = __local_var_58_185
																	__local_var_59_186 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																	_ = __local_var_59_186
																	__local_var_60_187 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																	_ = __local_var_60_187
																	var __local_var_57_188 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
																	_ = __local_var_57_188
																	var __local_var_58_189 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
																	_ = __local_var_58_189
																	__local_var_59_190 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																	_ = __local_var_59_190
																	__local_var_60_191 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																	_ = __local_var_60_191
																	__local_var_57_183 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
																		orig := struct {
																			P_eq gopurs_runtime.Value
																		}{gopurs_runtime.Func2(func(ra_61 gopurs_runtime.Value, rb_62 gopurs_runtime.Value) gopurs_runtime.Value {
																			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_61, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_62, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_60_187.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_61, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_62, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_59_186.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_61, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_62, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_58_185.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_61, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_62, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_61, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_62, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_57_184.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_61, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_62, "nested"), "zArrayA")).IntVal) != (0)))))))
																		})}
																		_ = orig
																		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
																	}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
																		orig := struct {
																			P_eq gopurs_runtime.Value
																		}{gopurs_runtime.Func2(func(ra_61 gopurs_runtime.Value, rb_62 gopurs_runtime.Value) gopurs_runtime.Value {
																			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_61, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_62, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_60_191.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_61, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_62, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_59_190.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_61, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_62, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_58_189.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_61, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_62, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_61, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_62, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_57_188.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_61, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_62, "nested"), "zArrayA")).IntVal) != (0)))))))
																		})}
																		_ = orig
																		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
																	}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__1182812664(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m6())).IntVal) != (0)
																	__local_var_58_192 := gopurs_runtime.Apply(__local_var_56_182, gopurs_runtime.Bool(__local_var_57_183))
																	__local_var_59_193 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																		_dollar___unused_59_194 := gopurs_runtime.Apply(__local_var_58_192, gopurs_runtime.Value{})
																		_ = _dollar___unused_59_194
																		__local_var_60_195 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m7", 13))
																		_ = __local_var_60_195
																		var __local_var_61_197 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
																		_ = __local_var_61_197
																		var __local_var_62_198 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
																		_ = __local_var_62_198
																		__local_var_63_199 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																		_ = __local_var_63_199
																		__local_var_64_200 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																		_ = __local_var_64_200
																		var __local_var_61_201 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
																		_ = __local_var_61_201
																		var __local_var_62_202 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
																		_ = __local_var_62_202
																		__local_var_63_203 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																		_ = __local_var_63_203
																		__local_var_64_204 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																		_ = __local_var_64_204
																		__local_var_61_196 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
																			orig := struct {
																				P_eq gopurs_runtime.Value
																			}{gopurs_runtime.Func2(func(ra_65 gopurs_runtime.Value, rb_66 gopurs_runtime.Value) gopurs_runtime.Value {
																				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_65, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_66, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_64_200.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_65, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_66, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_63_199.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_65, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_66, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_62_198.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_65, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_66, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_65, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_66, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_61_197.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_65, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_66, "nested"), "zArrayA")).IntVal) != (0)))))))
																			})}
																			_ = orig
																			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
																		}())), Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
																			orig := struct {
																				P_eq gopurs_runtime.Value
																			}{gopurs_runtime.Func2(func(ra_65 gopurs_runtime.Value, rb_66 gopurs_runtime.Value) gopurs_runtime.Value {
																				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_65, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_66, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_64_204.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_65, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_66, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_63_203.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_65, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_66, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_62_202.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_65, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_66, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_65, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_66, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_61_201.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_65, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_66, "nested"), "zArrayA")).IntVal) != (0)))))))
																			})}
																			_ = orig
																			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_eq)
																		}()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Array(Call_Main_sequenceStr__3917881785(gopurs_runtime.Value{})), gopurs_runtime.Array1(Get_Main_m7())).IntVal) != (0)
																		__local_var_62_205 := gopurs_runtime.Apply(__local_var_60_195, gopurs_runtime.Bool(__local_var_61_196))
																		__local_var_63_206 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																			_dollar___unused_63_207 := gopurs_runtime.Apply(__local_var_62_205, gopurs_runtime.Value{})
																			_ = _dollar___unused_63_207
																			return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
																		})
																		__local_var_64_208 := __local_var_63_206
																		return gopurs_runtime.Apply(__local_var_64_208, gopurs_runtime.Value{})
																	})
																	__local_var_60_209 := __local_var_59_193
																	return gopurs_runtime.Apply(__local_var_60_209, gopurs_runtime.Value{})
																})
																__local_var_56_210 := __local_var_55_180
																return gopurs_runtime.Apply(__local_var_56_210, gopurs_runtime.Value{})
															})
															__local_var_52_211 := __local_var_51_167
															return gopurs_runtime.Apply(__local_var_52_211, gopurs_runtime.Value{})
														})
														__local_var_48_212 := __local_var_47_154
														return gopurs_runtime.Apply(__local_var_48_212, gopurs_runtime.Value{})
													})
													__local_var_44_213 := __local_var_43_141
													return gopurs_runtime.Apply(__local_var_44_213, gopurs_runtime.Value{})
												})
												__local_var_40_214 := __local_var_39_128
												return gopurs_runtime.Apply(__local_var_40_214, gopurs_runtime.Value{})
											})
											__local_var_36_215 := __local_var_35_115
											return gopurs_runtime.Apply(__local_var_36_215, gopurs_runtime.Value{})
										})
										__local_var_32_216 := __local_var_31_102
										return gopurs_runtime.Apply(__local_var_32_216, gopurs_runtime.Value{})
									})
									__local_var_28_217 := __local_var_27_89
									return gopurs_runtime.Apply(__local_var_28_217, gopurs_runtime.Value{})
								})
								__local_var_24_218 := __local_var_23_76
								return gopurs_runtime.Apply(__local_var_24_218, gopurs_runtime.Value{})
							}
							__local_var_20_219 := __local_var_19_63
							return __local_var_20_219(gopurs_runtime.Value{})
						}
						__local_var_16_220 := __local_var_15_50
						return __local_var_16_220(gopurs_runtime.Value{})
					}
					__local_var_12_221 := __local_var_11_37
					return __local_var_12_221(gopurs_runtime.Value{})
				}
				__local_var_8_222 := __local_var_7_24
				return __local_var_8_222(gopurs_runtime.Value{})
			})
			__local_var_4_223 := __local_var_3_11
			return __local_var_4_223
		}()
	})
	return cache_Main_main
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_0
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
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		if m_2.Type == 9 {
			switch m_2.IntVal {
			case 3852365315:
				return gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}
			case 769986722:
				arrayIntrinsic_arg_0 := f_1
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1
				_ = arrayIntrinsic_arg_1
				return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(f_1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0), func() []gopurs_runtime.Value {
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
			case 2727978561:
				return m_2
			case 1830062304:
				return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0)}))}
			case 3190619783:
				arrayIntrinsic_arg_2 := f_1
				_ = arrayIntrinsic_arg_2
				arrayIntrinsic_arg_3 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_3
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_2562909917 {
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
			case 108241190:
				arrayIntrinsic_arg_4 := f_1
				_ = arrayIntrinsic_arg_4
				arrayIntrinsic_arg_5 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_5
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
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
				return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V2, func() []gopurs_runtime.Value {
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
			case 1168316772:
				return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFunctor_0, "map"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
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
							clone.P_nested.P_a = gopurs_runtime.Apply(f_1, v1_3.P_nested.P_a)
							clone.P_nested.P_fa = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), f_1, v1_3.P_nested.P_fa)
							clone.P_nested.P_zArrayA = func() []gopurs_runtime.Value {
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
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0)}))}
			}
		}
		{
			return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	})}))}
}

func Call_Main_foldableM(dictFoldable_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictMonoid_1 gopurs_runtime.Value) gopurs_runtime.Value {
		mempty_2_0 := gopurs_runtime.RecordGet(dictMonoid_1, "mempty")
		_ = mempty_2_0
		var Semigroup0_3_1 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_1, "Semigroup0"), gopurs_runtime.Value{}))
		_ = Semigroup0_3_1
		return gopurs_runtime.Func2(func(f_4 gopurs_runtime.Value, m_5 gopurs_runtime.Value) gopurs_runtime.Value {
			if m_5.Type == 9 {
				switch m_5.IntVal {
				case 3852365315:
					return mempty_2_0
				case 769986722:
					var Semigroup0_6_2 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_1, "Semigroup0"), gopurs_runtime.Value{}))
					_ = Semigroup0_6_2
					return gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0), func() gopurs_runtime.Value {
						arr_val_fr_3 := (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V1
						_ = arr_val_fr_3
						res_go_fr_3 := gopurs_runtime.RecordGet(dictMonoid_1, "mempty")
						arr_go_fr_3 := arr_val_fr_3
						_ = arr_go_fr_3
						for i_fr_3 := len(arr_go_fr_3) - 1; i_fr_3 >= 0; i_fr_3-- {
							acc_fr_3 := res_go_fr_3
							_ = acc_fr_3
							v_fr_3 := arr_go_fr_3[i_fr_3]
							_ = v_fr_3
							res_go_fr_3 = gopurs_runtime.Apply2(Semigroup0_6_2.V0, gopurs_runtime.Apply(f_4, v_fr_3), acc_fr_3)
						}
						return res_go_fr_3
					}())
				case 2727978561:
					return mempty_2_0
				case 1830062304:
					return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0)
				case 3190619783:
					var Semigroup0_6_4 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_1, "Semigroup0"), gopurs_runtime.Value{}))
					_ = Semigroup0_6_4
					return gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_a), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_fa), func() gopurs_runtime.Value {
						arr_val_fr_5 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_zArrayA
						_ = arr_val_fr_5
						res_go_fr_5 := gopurs_runtime.RecordGet(dictMonoid_1, "mempty")
						arr_go_fr_5 := arr_val_fr_5
						_ = arr_go_fr_5
						for i_fr_5 := len(arr_go_fr_5) - 1; i_fr_5 >= 0; i_fr_5-- {
							acc_fr_5 := res_go_fr_5
							_ = acc_fr_5
							v_fr_5 := arr_go_fr_5[i_fr_5]
							_ = v_fr_5
							res_go_fr_5 = gopurs_runtime.Apply2(Semigroup0_6_4.V0, gopurs_runtime.Apply(f_4, v_fr_5), acc_fr_5)
						}
						return res_go_fr_5
					}()))
				case 108241190:
					var Semigroup0_6_6 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_1, "Semigroup0"), gopurs_runtime.Value{}))
					_ = Semigroup0_6_6
					return gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_nested.P_a), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_nested.P_fa), func() gopurs_runtime.Value {
						arr_val_fr_7 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_nested.P_zArrayA
						_ = arr_val_fr_7
						res_go_fr_7 := gopurs_runtime.RecordGet(dictMonoid_1, "mempty")
						arr_go_fr_7 := arr_val_fr_7
						_ = arr_go_fr_7
						for i_fr_7 := len(arr_go_fr_7) - 1; i_fr_7 >= 0; i_fr_7-- {
							acc_fr_7 := res_go_fr_7
							_ = acc_fr_7
							v_fr_7 := arr_go_fr_7[i_fr_7]
							_ = v_fr_7
							res_go_fr_7 = gopurs_runtime.Apply2(Semigroup0_6_6.V0, gopurs_runtime.Apply(f_4, v_fr_7), acc_fr_7)
						}
						return res_go_fr_7
					}()))
				case 2066233029:
					var Semigroup0_6_8 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_1, "Semigroup0"), gopurs_runtime.Value{}))
					_ = Semigroup0_6_8
					var Semigroup0_6_10 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_1, "Semigroup0"), gopurs_runtime.Value{}))
					_ = Semigroup0_6_10
					var Semigroup0_6_12 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_1, "Semigroup0"), gopurs_runtime.Value{}))
					_ = Semigroup0_6_12
					return gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V1), gopurs_runtime.Apply2(Semigroup0_3_1.V0, func() gopurs_runtime.Value {
						arr_val_fr_9 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V3
						_ = arr_val_fr_9
						res_go_fr_9 := gopurs_runtime.RecordGet(dictMonoid_1, "mempty")
						arr_go_fr_9 := arr_val_fr_9
						_ = arr_go_fr_9
						for i_fr_9 := len(arr_go_fr_9) - 1; i_fr_9 >= 0; i_fr_9-- {
							acc_fr_9 := res_go_fr_9
							_ = acc_fr_9
							v_fr_9 := arr_go_fr_9[i_fr_9]
							_ = v_fr_9
							res_go_fr_9 = gopurs_runtime.Apply2(Semigroup0_6_8.V0, gopurs_runtime.Apply(f_4, v_fr_9), acc_fr_9)
						}
						return res_go_fr_9
					}(), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V4), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V6.P_a), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V6.P_fa), gopurs_runtime.Apply2(Semigroup0_3_1.V0, func() gopurs_runtime.Value {
						arr_val_fr_11 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V6.P_zArrayA
						_ = arr_val_fr_11
						res_go_fr_11 := gopurs_runtime.RecordGet(dictMonoid_1, "mempty")
						arr_go_fr_11 := arr_val_fr_11
						_ = arr_go_fr_11
						for i_fr_11 := len(arr_go_fr_11) - 1; i_fr_11 >= 0; i_fr_11-- {
							acc_fr_11 := res_go_fr_11
							_ = acc_fr_11
							v_fr_11 := arr_go_fr_11[i_fr_11]
							_ = v_fr_11
							res_go_fr_11 = gopurs_runtime.Apply2(Semigroup0_6_10.V0, gopurs_runtime.Apply(f_4, v_fr_11), acc_fr_11)
						}
						return res_go_fr_11
					}(), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V7.P_nested.P_a), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V7.P_nested.P_fa), func() gopurs_runtime.Value {
						arr_val_fr_13 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V7.P_nested.P_zArrayA
						_ = arr_val_fr_13
						res_go_fr_13 := gopurs_runtime.RecordGet(dictMonoid_1, "mempty")
						arr_go_fr_13 := arr_val_fr_13
						_ = arr_go_fr_13
						for i_fr_13 := len(arr_go_fr_13) - 1; i_fr_13 >= 0; i_fr_13-- {
							acc_fr_13 := res_go_fr_13
							_ = acc_fr_13
							v_fr_13 := arr_go_fr_13[i_fr_13]
							_ = v_fr_13
							res_go_fr_13 = gopurs_runtime.Apply2(Semigroup0_6_12.V0, gopurs_runtime.Apply(f_4, v_fr_13), acc_fr_13)
						}
						return res_go_fr_13
					}()))))))))
				case 1168316772:
					return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_6 gopurs_runtime.Value) gopurs_runtime.Value {
						var Semigroup0_7_14 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_1, "Semigroup0"), gopurs_runtime.Value{}))
						_ = Semigroup0_7_14
						return gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_6, "nested"), "a")), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_6, "nested"), "fa")), func() gopurs_runtime.Value {
							arr_val_fr_15 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_6, "nested"), "zArrayA")
							_ = arr_val_fr_15
							res_go_fr_15 := gopurs_runtime.RecordGet(dictMonoid_1, "mempty")
							arr_go_fr_15 := gopurs_runtime.ArrayValues(arr_val_fr_15)
							_ = arr_go_fr_15
							for i_fr_15 := len(arr_go_fr_15) - 1; i_fr_15 >= 0; i_fr_15-- {
								acc_fr_15 := res_go_fr_15
								_ = acc_fr_15
								v_fr_15 := arr_go_fr_15[i_fr_15]
								_ = v_fr_15
								res_go_fr_15 = gopurs_runtime.Apply2(Semigroup0_7_14.V0, gopurs_runtime.Apply(f_4, v_fr_15), acc_fr_15)
							}
							return res_go_fr_15
						}()))
					}), func(v1_6 GRec_Main_1408298119) gopurs_runtime.Value {
						var Semigroup0_7_16 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_1, "Semigroup0"), gopurs_runtime.Value{}))
						_ = Semigroup0_7_16
						return gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, v1_6.P_nested.P_a), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, v1_6.P_nested.P_fa), func() gopurs_runtime.Value {
							arr_val_fr_17 := v1_6.P_nested.P_zArrayA
							_ = arr_val_fr_17
							res_go_fr_17 := gopurs_runtime.RecordGet(dictMonoid_1, "mempty")
							arr_go_fr_17 := arr_val_fr_17
							_ = arr_go_fr_17
							for i_fr_17 := len(arr_go_fr_17) - 1; i_fr_17 >= 0; i_fr_17-- {
								acc_fr_17 := res_go_fr_17
								_ = acc_fr_17
								v_fr_17 := arr_go_fr_17[i_fr_17]
								_ = v_fr_17
								res_go_fr_17 = gopurs_runtime.Apply2(Semigroup0_7_16.V0, gopurs_runtime.Apply(f_4, v_fr_17), acc_fr_17)
							}
							return res_go_fr_17
						}()))
					})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0)
				}
			}
			{
				return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		})
	}), gopurs_runtime.Func3(func(f_1 gopurs_runtime.Value, z_2 gopurs_runtime.Value, m_3 gopurs_runtime.Value) gopurs_runtime.Value {
		if m_3.Type == 9 {
			switch m_3.IntVal {
			case 3852365315:
				return z_2
			case 769986722:
				arrayIntrinsic_arg_19 := f_1
				arrayIntrinsic_arg_20 := gopurs_runtime.Apply2(f_1, z_2, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
				arrayIntrinsic_arg_21 := gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1)
				return func() gopurs_runtime.Value {
					arr_val_foldlArray3 := arrayIntrinsic_arg_21
					res_go_foldlArray3 := arrayIntrinsic_arg_20
					arr_go_foldlArray3 := gopurs_runtime.ArrayValues(arr_val_foldlArray3)
					_ = arr_go_foldlArray3
					for _, v_foldlArray3 := range arr_go_foldlArray3 {
						res_go_foldlArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_19, res_go_foldlArray3, v_foldlArray3)
					}
					return res_go_foldlArray3
				}()
			case 2727978561:
				return z_2
			case 1830062304:
				return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, z_2, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
			case 3190619783:
				arrayIntrinsic_arg_22 := f_1
				arrayIntrinsic_arg_23 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, z_2, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_a), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_fa)
				arrayIntrinsic_arg_24 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_zArrayA)
				return func() gopurs_runtime.Value {
					arr_val_foldlArray3 := arrayIntrinsic_arg_24
					res_go_foldlArray3 := arrayIntrinsic_arg_23
					arr_go_foldlArray3 := gopurs_runtime.ArrayValues(arr_val_foldlArray3)
					_ = arr_go_foldlArray3
					for _, v_foldlArray3 := range arr_go_foldlArray3 {
						res_go_foldlArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_22, res_go_foldlArray3, v_foldlArray3)
					}
					return res_go_foldlArray3
				}()
			case 108241190:
				arrayIntrinsic_arg_25 := f_1
				arrayIntrinsic_arg_26 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, z_2, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_a), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_fa)
				arrayIntrinsic_arg_27 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_zArrayA)
				return func() gopurs_runtime.Value {
					arr_val_foldlArray3 := arrayIntrinsic_arg_27
					res_go_foldlArray3 := arrayIntrinsic_arg_26
					arr_go_foldlArray3 := gopurs_runtime.ArrayValues(arr_val_foldlArray3)
					_ = arr_go_foldlArray3
					for _, v_foldlArray3 := range arr_go_foldlArray3 {
						res_go_foldlArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_25, res_go_foldlArray3, v_foldlArray3)
					}
					return res_go_foldlArray3
				}()
			case 2066233029:
				arrayIntrinsic_arg_28 := f_1
				arrayIntrinsic_arg_29 := f_1
				arrayIntrinsic_arg_30 := f_1
				arrayIntrinsic_arg_31 := gopurs_runtime.Apply2(f_1, z_2, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1)
				arrayIntrinsic_arg_32 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V3)
				arrayIntrinsic_arg_33 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, func() gopurs_runtime.Value {
					arr_val_foldlArray10 := arrayIntrinsic_arg_32
					res_go_foldlArray10 := arrayIntrinsic_arg_31
					arr_go_foldlArray10 := gopurs_runtime.ArrayValues(arr_val_foldlArray10)
					_ = arr_go_foldlArray10
					for _, v_foldlArray10 := range arr_go_foldlArray10 {
						res_go_foldlArray10 = gopurs_runtime.Apply2(arrayIntrinsic_arg_30, res_go_foldlArray10, v_foldlArray10)
					}
					return res_go_foldlArray10
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V4), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_a), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_fa)
				arrayIntrinsic_arg_34 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_zArrayA)
				arrayIntrinsic_arg_35 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, func() gopurs_runtime.Value {
					arr_val_foldlArray6 := arrayIntrinsic_arg_34
					res_go_foldlArray6 := arrayIntrinsic_arg_33
					arr_go_foldlArray6 := gopurs_runtime.ArrayValues(arr_val_foldlArray6)
					_ = arr_go_foldlArray6
					for _, v_foldlArray6 := range arr_go_foldlArray6 {
						res_go_foldlArray6 = gopurs_runtime.Apply2(arrayIntrinsic_arg_29, res_go_foldlArray6, v_foldlArray6)
					}
					return res_go_foldlArray6
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_a), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_fa)
				arrayIntrinsic_arg_36 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_zArrayA)
				return func() gopurs_runtime.Value {
					arr_val_foldlArray3 := arrayIntrinsic_arg_36
					res_go_foldlArray3 := arrayIntrinsic_arg_35
					arr_go_foldlArray3 := gopurs_runtime.ArrayValues(arr_val_foldlArray3)
					_ = arr_go_foldlArray3
					for _, v_foldlArray3 := range arr_go_foldlArray3 {
						res_go_foldlArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_28, res_go_foldlArray3, v_foldlArray3)
					}
					return res_go_foldlArray3
				}()
			case 1168316772:
				return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(v1_4 gopurs_runtime.Value, v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
					arrayIntrinsic_arg_37 := f_1
					arrayIntrinsic_arg_38 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, v1_4, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v2_5, "nested"), "a")), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v2_5, "nested"), "fa"))
					arrayIntrinsic_arg_39 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v2_5, "nested"), "zArrayA")
					return func() gopurs_runtime.Value {
						arr_val_foldlArray6 := arrayIntrinsic_arg_39
						res_go_foldlArray6 := arrayIntrinsic_arg_38
						arr_go_foldlArray6 := gopurs_runtime.ArrayValues(arr_val_foldlArray6)
						_ = arr_go_foldlArray6
						for _, v_foldlArray6 := range arr_go_foldlArray6 {
							res_go_foldlArray6 = gopurs_runtime.Apply2(arrayIntrinsic_arg_37, res_go_foldlArray6, v_foldlArray6)
						}
						return res_go_foldlArray6
					}()
				}), func(v1_4 gopurs_runtime.Value, v2_5 GRec_Main_1408298119) gopurs_runtime.Value {
					arrayIntrinsic_arg_40 := f_1
					arrayIntrinsic_arg_41 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, v1_4, v2_5.P_nested.P_a), v2_5.P_nested.P_fa)
					arrayIntrinsic_arg_42 := gopurs_runtime.Array(v2_5.P_nested.P_zArrayA)
					return func() gopurs_runtime.Value {
						arr_val_foldlArray6 := arrayIntrinsic_arg_42
						res_go_foldlArray6 := arrayIntrinsic_arg_41
						arr_go_foldlArray6 := gopurs_runtime.ArrayValues(arr_val_foldlArray6)
						_ = arr_go_foldlArray6
						for _, v_foldlArray6 := range arr_go_foldlArray6 {
							res_go_foldlArray6 = gopurs_runtime.Apply2(arrayIntrinsic_arg_40, res_go_foldlArray6, v_foldlArray6)
						}
						return res_go_foldlArray6
					}()
				})), z_2, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
			}
		}
		{
			return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	}), gopurs_runtime.Func3(func(f_1 gopurs_runtime.Value, z_2 gopurs_runtime.Value, m_3 gopurs_runtime.Value) gopurs_runtime.Value {
		if m_3.Type == 9 {
			switch m_3.IntVal {
			case 3852365315:
				return z_2
			case 769986722:
				arrayIntrinsic_arg_44 := f_1
				arrayIntrinsic_arg_45 := z_2
				arrayIntrinsic_arg_46 := gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1)
				return gopurs_runtime.Apply2(f_1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0, func() gopurs_runtime.Value {
					arr_val_foldrArray4 := arrayIntrinsic_arg_46
					res_go_foldrArray4 := arrayIntrinsic_arg_45
					arr_go_foldrArray4 := gopurs_runtime.ArrayValues(arr_val_foldrArray4)
					_ = arr_go_foldrArray4
					for i_foldrArray4 := len(arr_go_foldrArray4) - 1; i_foldrArray4 >= 0; i_foldrArray4-- {
						res_go_foldrArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_44, arr_go_foldrArray4[i_foldrArray4], res_go_foldrArray4)
					}
					return res_go_foldrArray4
				}())
			case 2727978561:
				return z_2
			case 1830062304:
				return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, z_2, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
			case 3190619783:
				arrayIntrinsic_arg_47 := f_1
				arrayIntrinsic_arg_48 := z_2
				arrayIntrinsic_arg_49 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_zArrayA)
				return gopurs_runtime.Apply2(f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray5 := arrayIntrinsic_arg_49
					res_go_foldrArray5 := arrayIntrinsic_arg_48
					arr_go_foldrArray5 := gopurs_runtime.ArrayValues(arr_val_foldrArray5)
					_ = arr_go_foldrArray5
					for i_foldrArray5 := len(arr_go_foldrArray5) - 1; i_foldrArray5 >= 0; i_foldrArray5-- {
						res_go_foldrArray5 = gopurs_runtime.Apply2(arrayIntrinsic_arg_47, arr_go_foldrArray5[i_foldrArray5], res_go_foldrArray5)
					}
					return res_go_foldrArray5
				}(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_fa))
			case 108241190:
				arrayIntrinsic_arg_50 := f_1
				arrayIntrinsic_arg_51 := z_2
				arrayIntrinsic_arg_52 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_zArrayA)
				return gopurs_runtime.Apply2(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray5 := arrayIntrinsic_arg_52
					res_go_foldrArray5 := arrayIntrinsic_arg_51
					arr_go_foldrArray5 := gopurs_runtime.ArrayValues(arr_val_foldrArray5)
					_ = arr_go_foldrArray5
					for i_foldrArray5 := len(arr_go_foldrArray5) - 1; i_foldrArray5 >= 0; i_foldrArray5-- {
						res_go_foldrArray5 = gopurs_runtime.Apply2(arrayIntrinsic_arg_50, arr_go_foldrArray5[i_foldrArray5], res_go_foldrArray5)
					}
					return res_go_foldrArray5
				}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_fa))
			case 2066233029:
				arrayIntrinsic_arg_53 := f_1
				arrayIntrinsic_arg_54 := f_1
				arrayIntrinsic_arg_55 := f_1
				arrayIntrinsic_arg_56 := z_2
				arrayIntrinsic_arg_57 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_zArrayA)
				arrayIntrinsic_arg_58 := gopurs_runtime.Apply2(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray11 := arrayIntrinsic_arg_57
					res_go_foldrArray11 := arrayIntrinsic_arg_56
					arr_go_foldrArray11 := gopurs_runtime.ArrayValues(arr_val_foldrArray11)
					_ = arr_go_foldrArray11
					for i_foldrArray11 := len(arr_go_foldrArray11) - 1; i_foldrArray11 >= 0; i_foldrArray11-- {
						res_go_foldrArray11 = gopurs_runtime.Apply2(arrayIntrinsic_arg_55, arr_go_foldrArray11[i_foldrArray11], res_go_foldrArray11)
					}
					return res_go_foldrArray11
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_fa))
				arrayIntrinsic_arg_59 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_zArrayA)
				arrayIntrinsic_arg_60 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, gopurs_runtime.Apply2(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray8 := arrayIntrinsic_arg_59
					res_go_foldrArray8 := arrayIntrinsic_arg_58
					arr_go_foldrArray8 := gopurs_runtime.ArrayValues(arr_val_foldrArray8)
					_ = arr_go_foldrArray8
					for i_foldrArray8 := len(arr_go_foldrArray8) - 1; i_foldrArray8 >= 0; i_foldrArray8-- {
						res_go_foldrArray8 = gopurs_runtime.Apply2(arrayIntrinsic_arg_54, arr_go_foldrArray8[i_foldrArray8], res_go_foldrArray8)
					}
					return res_go_foldrArray8
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_fa)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V4)
				arrayIntrinsic_arg_61 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V3)
				return gopurs_runtime.Apply2(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1, func() gopurs_runtime.Value {
					arr_val_foldrArray4 := arrayIntrinsic_arg_61
					res_go_foldrArray4 := arrayIntrinsic_arg_60
					arr_go_foldrArray4 := gopurs_runtime.ArrayValues(arr_val_foldrArray4)
					_ = arr_go_foldrArray4
					for i_foldrArray4 := len(arr_go_foldrArray4) - 1; i_foldrArray4 >= 0; i_foldrArray4-- {
						res_go_foldrArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_53, arr_go_foldrArray4[i_foldrArray4], res_go_foldrArray4)
					}
					return res_go_foldrArray4
				}())
			case 1168316772:
				__local_var_4_62 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(v1_4 gopurs_runtime.Value, v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
					arrayIntrinsic_arg_63 := f_1
					arrayIntrinsic_arg_64 := v2_5
					arrayIntrinsic_arg_65 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_4, "nested"), "zArrayA")
					return gopurs_runtime.Apply2(f_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_4, "nested"), "a"), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
						arr_val_foldrArray9 := arrayIntrinsic_arg_65
						res_go_foldrArray9 := arrayIntrinsic_arg_64
						arr_go_foldrArray9 := gopurs_runtime.ArrayValues(arr_val_foldrArray9)
						_ = arr_go_foldrArray9
						for i_foldrArray9 := len(arr_go_foldrArray9) - 1; i_foldrArray9 >= 0; i_foldrArray9-- {
							res_go_foldrArray9 = gopurs_runtime.Apply2(arrayIntrinsic_arg_63, arr_go_foldrArray9[i_foldrArray9], res_go_foldrArray9)
						}
						return res_go_foldrArray9
					}(), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_4, "nested"), "fa")))
				}), func(v1_4 GRec_Main_1408298119, v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
					arrayIntrinsic_arg_66 := f_1
					arrayIntrinsic_arg_67 := v2_5
					arrayIntrinsic_arg_68 := gopurs_runtime.Array(v1_4.P_nested.P_zArrayA)
					return gopurs_runtime.Apply2(f_1, v1_4.P_nested.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
						arr_val_foldrArray9 := arrayIntrinsic_arg_68
						res_go_foldrArray9 := arrayIntrinsic_arg_67
						arr_go_foldrArray9 := gopurs_runtime.ArrayValues(arr_val_foldrArray9)
						_ = arr_go_foldrArray9
						for i_foldrArray9 := len(arr_go_foldrArray9) - 1; i_foldrArray9 >= 0; i_foldrArray9-- {
							res_go_foldrArray9 = gopurs_runtime.Apply2(arrayIntrinsic_arg_66, arr_go_foldrArray9[i_foldrArray9], res_go_foldrArray9)
						}
						return res_go_foldrArray9
					}(), v1_4.P_nested.P_fa))
				}))
				return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), gopurs_runtime.Func2(func(b_5 gopurs_runtime.Value, a_6 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply2(__local_var_4_62, a_6, b_5)
				}), z_2, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
			}
		}
		{
			return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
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
			if m_7.Type == 9 {
				switch m_7.IntVal {
				case 3852365315:
					return gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_3, "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})
				case 769986722:
					return gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func2(func(v2_8 gopurs_runtime.Value, v3_9 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, v2_8, gopurs_runtime.ArrayValues(v3_9)}))}
					}), gopurs_runtime.Apply(f_6, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V1)))
				case 2727978561:
					return gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_3, "pure"), m_7)
				case 1830062304:
					return gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func(func(v1_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, v1_8}))}
					}), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0))
				case 3190619783:
					__local_var_8_4 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0
					return gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func3(func(v1_9 gopurs_runtime.Value, v2_10 gopurs_runtime.Value, v3_11 gopurs_runtime.Value) gopurs_runtime.Value {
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
				case 108241190:
					__local_var_8_5 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0
					return gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func3(func(v1_9 gopurs_runtime.Value, v2_10 gopurs_runtime.Value, v3_11 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_1408298119 {
							clone := __local_var_8_5
							clone.P_nested.P_a = v1_9
							clone.P_nested.P_fa = v2_10
							clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(v3_11)
							return clone
						}()}))}
					}), gopurs_runtime.Apply(f_6, __local_var_8_5.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, __local_var_8_5.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.Array(__local_var_8_5.P_nested.P_zArrayA)))
				case 2066233029:
					__local_var_8_6 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0
					__local_var_9_7 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V2
					__local_var_10_8 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V5
					__local_var_11_9 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V6
					__local_var_12_10 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V7
					return gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Apply0_4_2.V1, gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func5(func(v8_13 gopurs_runtime.Value, v9_14 gopurs_runtime.Value, v10_15 gopurs_runtime.Value, v11_16 gopurs_runtime.Value, v12_17 gopurs_runtime.Value) gopurs_runtime.Value {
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
								clone.P_nested.P_a = v14_19
								clone.P_nested.P_fa = v15_20
								clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(v16_21)
								return clone
							}()}))}
						})
					}), gopurs_runtime.Apply(f_6, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V1)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V4)), gopurs_runtime.Apply(f_6, __local_var_11_9.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, __local_var_11_9.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.Array(__local_var_11_9.P_zArrayA))), gopurs_runtime.Apply(f_6, __local_var_12_10.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, __local_var_12_10.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.Array(__local_var_12_10.P_nested.P_zArrayA)))
				case 1168316772:
					return gopurs_runtime.Apply2(Functor0_5_3.V0, gopurs_runtime.Func(func(v1_8 gopurs_runtime.Value) gopurs_runtime.Value {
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
									clone.P_nested.P_a = v2_9
									clone.P_nested.P_fa = v3_10
									clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(v4_11)
									return clone
								}()
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
							}()
						}), gopurs_runtime.Apply(f_6, v1_8.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3, f_6, v1_8.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_3, f_6, gopurs_runtime.Array(v1_8.P_nested.P_zArrayA)))
					})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0))
				}
			}
			{
				return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		})
	})}))}
}

func Call_Main_eqM(dictEq1_0 gopurs_runtime.Value, dictEq_1 gopurs_runtime.Value, dictEq2_2 gopurs_runtime.Value, dictEq3_3 gopurs_runtime.Value) gopurs_runtime.Value {
	var eqArray5_4_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(dictEq3_3)))
	_ = eqArray5_4_0
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_5 gopurs_runtime.Value, y_6 gopurs_runtime.Value) gopurs_runtime.Value {
		if x_5.Type == 9 {
			switch x_5.IntVal {
			case 3852365315:
				return gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 3852365315))
			case 769986722:
				return gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 769986722) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq3_3, "eq"), (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply2(eqArray5_4_0.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V1)).IntVal) != (0))))
			case 2727978561:
				return gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0)))
			case 1830062304:
				return gopurs_runtime.Bool((y_6.Type == 9 && y_6.IntVal == 1830062304) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq3_3, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0).IntVal) != (0)))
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
				return gopurs_runtime.Bool(__t_and_4)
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
				return gopurs_runtime.Bool(__t_and_8)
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
				return gopurs_runtime.Bool(__t_and_20)
			}
		}
		{
			return gopurs_runtime.Bool((x_5.Type == 9 && x_5.IntVal == 1168316772) && ((y_6.Type == 9 && y_6.IntVal == 1168316772) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq2_2, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(x_5.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(y_6.UnsafePtr).V0).IntVal) != (0))))
		}
	})}))}
}

func Call_Main_traverseStr(dictTraversable_0 *Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictTraversable_0.V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure())
}

func Call_Main_traverseStr__147041497(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m6()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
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
			arrayIntrinsic_arg_3 := []string{(*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.StrVal()}
			_ = arrayIntrinsic_arg_3
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := arr_val_arrayMap2
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, gopurs_runtime.Str(v_arrayMap2))
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V1))))
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m6()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0}))}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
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
			arrayIntrinsic_arg_10 := []string{(*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.P_a.StrVal()}
			_ = arrayIntrinsic_arg_10
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, gopurs_runtime.Str(v_arrayMap3))
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.P_zArrayA))))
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
			arrayIntrinsic_arg_13 := []string{(*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.P_nested.P_a.StrVal()}
			_ = arrayIntrinsic_arg_13
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, gopurs_runtime.Str(v_arrayMap3))
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0.P_nested.P_zArrayA))))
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
			arrayIntrinsic_arg_16 := []string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V1.StrVal()}
			_ = arrayIntrinsic_arg_16
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := arr_val_arrayMap9
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, gopurs_runtime.Str(v_arrayMap9))
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V4)), gopurs_runtime.StringArray([]string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V6.P_a.StrVal()})), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V6.P_zArrayA))), gopurs_runtime.StringArray([]string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V7.P_nested.P_a.StrVal()})), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V7.P_nested.P_zArrayA))))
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
				arrayIntrinsic_arg_20 := []string{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a").StrVal()}
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := arr_val_arrayMap7
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, gopurs_runtime.Str(v_arrayMap7))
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
							clone.P_nested.P_a = v2_2
							clone.P_nested.P_fa = v3_3
							clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := []string{v1_1.P_nested.P_a.StrVal()}
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := arr_val_arrayMap7
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, gopurs_runtime.Str(v_arrayMap7))
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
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
		}
	}
	{
		return gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_traverseStr__200967768(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m7()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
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
			arrayIntrinsic_arg_3 := []string{(*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.StrVal()}
			_ = arrayIntrinsic_arg_3
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := arr_val_arrayMap2
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, gopurs_runtime.Str(v_arrayMap2))
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V1))))
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m7()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0}))}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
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
			arrayIntrinsic_arg_10 := []string{(*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.P_a.StrVal()}
			_ = arrayIntrinsic_arg_10
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, gopurs_runtime.Str(v_arrayMap3))
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.P_zArrayA))))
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
			arrayIntrinsic_arg_13 := []string{(*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.P_nested.P_a.StrVal()}
			_ = arrayIntrinsic_arg_13
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, gopurs_runtime.Str(v_arrayMap3))
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0.P_nested.P_zArrayA))))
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
			arrayIntrinsic_arg_16 := []string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V1.StrVal()}
			_ = arrayIntrinsic_arg_16
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := arr_val_arrayMap9
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, gopurs_runtime.Str(v_arrayMap9))
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V4)), gopurs_runtime.StringArray([]string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V6.P_a.StrVal()})), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V6.P_zArrayA))), gopurs_runtime.StringArray([]string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V7.P_nested.P_a.StrVal()})), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V7.P_nested.P_zArrayA))))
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
				arrayIntrinsic_arg_20 := []string{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a").StrVal()}
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := arr_val_arrayMap7
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, gopurs_runtime.Str(v_arrayMap7))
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
							clone.P_nested.P_a = v2_2
							clone.P_nested.P_fa = v3_3
							clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := []string{v1_1.P_nested.P_a.StrVal()}
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := arr_val_arrayMap7
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, gopurs_runtime.Str(v_arrayMap7))
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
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
		}
	}
	{
		return gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_traverseStr__2196212058(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m5()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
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
			arrayIntrinsic_arg_3 := []string{(*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.StrVal()}
			_ = arrayIntrinsic_arg_3
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := arr_val_arrayMap2
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, gopurs_runtime.Str(v_arrayMap2))
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V1))))
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m5()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0}))}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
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
			arrayIntrinsic_arg_10 := []string{(*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.P_a.StrVal()}
			_ = arrayIntrinsic_arg_10
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, gopurs_runtime.Str(v_arrayMap3))
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.P_zArrayA))))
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
			arrayIntrinsic_arg_13 := []string{(*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.P_nested.P_a.StrVal()}
			_ = arrayIntrinsic_arg_13
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, gopurs_runtime.Str(v_arrayMap3))
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0.P_nested.P_zArrayA))))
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
			arrayIntrinsic_arg_16 := []string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V1.StrVal()}
			_ = arrayIntrinsic_arg_16
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := arr_val_arrayMap9
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, gopurs_runtime.Str(v_arrayMap9))
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V4)), gopurs_runtime.StringArray([]string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V6.P_a.StrVal()})), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V6.P_zArrayA))), gopurs_runtime.StringArray([]string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V7.P_nested.P_a.StrVal()})), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V7.P_nested.P_zArrayA))))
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
				arrayIntrinsic_arg_20 := []string{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a").StrVal()}
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := arr_val_arrayMap7
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, gopurs_runtime.Str(v_arrayMap7))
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
							clone.P_nested.P_a = v2_2
							clone.P_nested.P_fa = v3_3
							clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := []string{v1_1.P_nested.P_a.StrVal()}
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := arr_val_arrayMap7
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, gopurs_runtime.Str(v_arrayMap7))
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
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
		}
	}
	{
		return gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_traverseStr__2707862366(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m1()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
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
			arrayIntrinsic_arg_3 := []string{(*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.StrVal()}
			_ = arrayIntrinsic_arg_3
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := arr_val_arrayMap2
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, gopurs_runtime.Str(v_arrayMap2))
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V1))))
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m1()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0}))}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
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
			arrayIntrinsic_arg_10 := []string{(*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.P_a.StrVal()}
			_ = arrayIntrinsic_arg_10
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, gopurs_runtime.Str(v_arrayMap3))
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.P_zArrayA))))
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
			arrayIntrinsic_arg_13 := []string{(*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.P_nested.P_a.StrVal()}
			_ = arrayIntrinsic_arg_13
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, gopurs_runtime.Str(v_arrayMap3))
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0.P_nested.P_zArrayA))))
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
			arrayIntrinsic_arg_16 := []string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V1.StrVal()}
			_ = arrayIntrinsic_arg_16
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := arr_val_arrayMap9
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, gopurs_runtime.Str(v_arrayMap9))
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V4)), gopurs_runtime.StringArray([]string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V6.P_a.StrVal()})), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V6.P_zArrayA))), gopurs_runtime.StringArray([]string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V7.P_nested.P_a.StrVal()})), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V7.P_nested.P_zArrayA))))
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
				arrayIntrinsic_arg_20 := []string{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a").StrVal()}
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := arr_val_arrayMap7
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, gopurs_runtime.Str(v_arrayMap7))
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
							clone.P_nested.P_a = v2_2
							clone.P_nested.P_fa = v3_3
							clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := []string{v1_1.P_nested.P_a.StrVal()}
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := arr_val_arrayMap7
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, gopurs_runtime.Str(v_arrayMap7))
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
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
		}
	}
	{
		return gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_traverseStr__380323039(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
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
	arrayIntrinsic_arg_1 := []string{"a"}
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
	}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.StringArray(UnboxRec_Main_2827508889(Get_Main_recordValue()).P_fa))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.StringArray(UnboxRec_Main_2827508889(Get_Main_recordValue()).P_zArrayA))))
}

func Call_Main_traverseStr__658691805(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(Get_Main___const_adt_0()))
}

func Call_Main_traverseStr__712618076(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m3()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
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
			arrayIntrinsic_arg_3 := []string{(*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.StrVal()}
			_ = arrayIntrinsic_arg_3
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
				arr_go_arrayMap2 := arr_val_arrayMap2
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, gopurs_runtime.Str(v_arrayMap2))
				}
				return res_go_arrayMap2
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V1))))
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m3()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0}))}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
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
			arrayIntrinsic_arg_10 := []string{(*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.P_a.StrVal()}
			_ = arrayIntrinsic_arg_10
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, gopurs_runtime.Str(v_arrayMap3))
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.P_zArrayA))))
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
			arrayIntrinsic_arg_13 := []string{(*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.P_nested.P_a.StrVal()}
			_ = arrayIntrinsic_arg_13
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap3 := arrayIntrinsic_arg_13
				_ = arr_val_arrayMap3
				arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, gopurs_runtime.Str(v_arrayMap3))
				}
				return res_go_arrayMap3
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0.P_nested.P_zArrayA))))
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
			arrayIntrinsic_arg_16 := []string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V1.StrVal()}
			_ = arrayIntrinsic_arg_16
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap9 := arrayIntrinsic_arg_16
				_ = arr_val_arrayMap9
				arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
				arr_go_arrayMap9 := arr_val_arrayMap9
				_ = arr_go_arrayMap9
				res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
				for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
					res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, gopurs_runtime.Str(v_arrayMap9))
				}
				return res_go_arrayMap9
			}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V4)), gopurs_runtime.StringArray([]string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V6.P_a.StrVal()})), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V6.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V6.P_zArrayA))), gopurs_runtime.StringArray([]string{(*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V7.P_nested.P_a.StrVal()})), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V7.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V7.P_nested.P_zArrayA))))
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
				arrayIntrinsic_arg_20 := []string{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v1_1, "nested"), "a").StrVal()}
				_ = arrayIntrinsic_arg_20
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_20
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_21 := arrayIntrinsic_arg_19
					arr_go_arrayMap7 := arr_val_arrayMap7
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_21, gopurs_runtime.Str(v_arrayMap7))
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
							clone.P_nested.P_a = v2_2
							clone.P_nested.P_fa = v3_3
							clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, BoxRec_Main_2562909917(orig.P_nested))
					}()
				})
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_22 := []string{v1_1.P_nested.P_a.StrVal()}
				_ = arrayIntrinsic_arg_22
				return gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap7 := arrayIntrinsic_arg_22
					_ = arr_val_arrayMap7
					arrayIntrinsic_callback_23 := arrayIntrinsic_arg_21
					arr_go_arrayMap7 := arr_val_arrayMap7
					_ = arr_go_arrayMap7
					res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
					for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
						res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_23, gopurs_runtime.Str(v_arrayMap7))
					}
					return res_go_arrayMap7
				}()), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), v1_1.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Get_Main_pure(), gopurs_runtime.Array(v1_1.P_nested.P_zArrayA)))
			})), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3().UnsafePtr).V0)
			_ = arrayIntrinsic_arg_23
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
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
		}
	}
	{
		return gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_sequenceStr(dictTraversable_0 *Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply(dictTraversable_0.V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
}

func Call_Main_sequenceStr__1182812664(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m6_prime_()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m6_prime_()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6_prime_().UnsafePtr).V0}))}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
							clone.P_nested.P_a = v2_2
							clone.P_nested.P_fa = v3_3
							clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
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
		}
	}
	{
		return gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_sequenceStr__1310010878(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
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
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m5_prime_()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m5_prime_()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5_prime_().UnsafePtr).V0}))}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
							clone.P_nested.P_a = v2_2
							clone.P_nested.P_fa = v3_3
							clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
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
		}
	}
	{
		return gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_sequenceStr__3339932093(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m3_prime_()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m3_prime_()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m3_prime_().UnsafePtr).V0}))}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
							clone.P_nested.P_a = v2_2
							clone.P_nested.P_fa = v3_3
							clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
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
		}
	}
	{
		return gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_sequenceStr__3917881785(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m7_prime_()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m7_prime_()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m7_prime_().UnsafePtr).V0}))}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
							clone.P_nested.P_a = v2_2
							clone.P_nested.P_fa = v3_3
							clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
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
		}
	}
	{
		return gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_sequenceStr__3939787455(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	{
		var __t_tag_0 gopurs_runtime.Value = Get_Main_m1_prime_()
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3852365315 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = Get_Main_m1_prime_()
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 2727978561 {
			return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m1_prime_().UnsafePtr).V0}))}))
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Apply2(Get_Control_Apply_arrayApply(), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
							clone.P_nested.P_a = v2_2
							clone.P_nested.P_fa = v3_3
							clone.P_nested.P_zArrayA = gopurs_runtime.ArrayValues(v4_4)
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
			return gopurs_runtime.ArrayValues(gopurs_runtime.BoxStructPtrSlice(func() []*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value] {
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
		}
	}
	{
		return gopurs_runtime.Fail[[]gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_sequenceStr__604862972(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Array1(Get_Main___const_adt_1()))
}

var cache_Main___const_adt_0 gopurs_runtime.Value = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{V0: int64(0)}))}

func Get_Main___const_adt_0() gopurs_runtime.Value {
	return cache_Main___const_adt_0
}

var cache_Main___const_adt_1 gopurs_runtime.Value = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{V0: int64(0)}))}

func Get_Main___const_adt_1() gopurs_runtime.Value {
	return cache_Main___const_adt_1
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
