package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1408298119 = struct {
	P_nested GRec_Main_2562909917
}

type GRec_Main_220637390 = struct {
	P_actual   string
	P_expected string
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

type GRec_Main_419578083 = struct {
	P_nested GRec_Main_2827508889
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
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

func Get_Main_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_identity(x_0_box.StrVal()))
	})
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_assertEqual_prime_() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual_prime___4134488799()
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

func Get_Main_M1__203000413() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M1__203000413(__eta_norm_1_0_box.StrVal(), gopurs_runtime.BorrowStringArray(__eta_norm_0_1_box))
	})
}

//go:noinline
func Get_Main_M2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1}))}
		})
	})
}

func Get_Main_M2__380096317() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_M2__380096317(__eta_norm_1_0_box.IntVal, __eta_norm_0_unused_1_box)
	})
}

func Get_Main_M3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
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

func Get_Main_M7() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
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
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2827508889(orig.P_nested))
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

var cache_Main_m3 gopurs_runtime.Value
var once_Main_m3 sync.Once

func Get_Main_m3() gopurs_runtime.Value {
	once_Main_m3.Do(func() {
		cache_Main_m3 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray([]string{"a", "b", "c"})}))}
	})
	return cache_Main_m3
}

var cache_Main_m2 gopurs_runtime.Value
var once_Main_m2 sync.Once

func Get_Main_m2() gopurs_runtime.Value {
	once_Main_m2.Do(func() {
		cache_Main_m2 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_0
		})}))}
	})
	return cache_Main_m2
}

var cache_Main_m1 gopurs_runtime.Value
var once_Main_m1 sync.Once

func Get_Main_m1() gopurs_runtime.Value {
	once_Main_m1.Do(func() {
		cache_Main_m1 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("a", 1), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"b", "c"}))}))}
	})
	return cache_Main_m1
}

var cache_Main_m0 gopurs_runtime.Value
var once_Main_m0 sync.Once

func Get_Main_m0() gopurs_runtime.Value {
	once_Main_m0.Do(func() {
		cache_Main_m0 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_m0
}

func Get_Main_foldrStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foldrStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box))
	})
}

func Get_Main_foldableM() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_foldableM)
}

var cache_Main_foldableM1 gopurs_runtime.Value
var once_Main_foldableM1 sync.Once

func Get_Main_foldableM1() gopurs_runtime.Value {
	once_Main_foldableM1.Do(func() {
		cache_Main_foldableM1 = Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))})
	})
	return cache_Main_foldableM1
}

func Get_Main_foldrStr__2101753855() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldrStr__2101753855(__eta0_0_box))
	})
}

func Get_Main_foldlStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foldlStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box))
	})
}

func Get_Main_foldlStr__2101753855() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldlStr__2101753855(__eta0_0_box))
	})
}

func Get_Main_foldlStr1() gopurs_runtime.Value {
	return Get_Main_foldlStr__2101753855()
}

func Get_Main_foldrStr1() gopurs_runtime.Value {
	return Get_Main_foldrStr__2101753855()
}

func Get_Main_foldMapStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foldMapStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box))
	})
}

func Get_Main_foldMapStr__2101753855() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldMapStr__2101753855(__eta0_0_box))
	})
}

func Get_Main_foldMapStr1() gopurs_runtime.Value {
	return Get_Main_foldMapStr__2101753855()
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Test_Assert_assertEqual_prime___4134488799("foldl - M0", GRec_Main_220637390{Call_Main_foldlStr__2101753855(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}), "Start"})
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldl - M1", GRec_Main_220637390{Call_Main_foldlStr__2101753855(Get_Main_m1()), "Start<a<b<c"}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldl - M2", GRec_Main_220637390{Call_Main_foldlStr__2101753855(Get_Main_m2()), "Start"}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldl - M3", GRec_Main_220637390{Call_Main_foldlStr__2101753855(Get_Main_m3()), "Start<a<b<c"}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldl - M4", GRec_Main_220637390{Call_Main_foldlStr__2101753855(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}), "Start<a<b<c"}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldl - M5", GRec_Main_220637390{Call_Main_foldlStr__2101753855(Get_Main_m5()), "Start<a<b<c"}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldl - M6", GRec_Main_220637390{Call_Main_foldlStr__2101753855(Get_Main_m6()), "Start<a<b<c<a<b<c<a<b<c"}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldl - M7", GRec_Main_220637390{Call_Main_foldlStr__2101753855(Get_Main_m7()), "Start<a<b<c"}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldr - M0", GRec_Main_220637390{Call_Main_foldrStr__2101753855(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}), "Start"}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldr - M1", GRec_Main_220637390{Call_Main_foldrStr__2101753855(Get_Main_m1()), "a>b>c>Start"}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldr - M2", GRec_Main_220637390{Call_Main_foldrStr__2101753855(Get_Main_m2()), "Start"}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldr - M3", GRec_Main_220637390{Call_Main_foldrStr__2101753855(Get_Main_m3()), "a>b>c>Start"}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		_dollar___unused_13_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldr - M4", GRec_Main_220637390{Call_Main_foldrStr__2101753855(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}), "a>b>c>Start"}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		_dollar___unused_14_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldr - M5", GRec_Main_220637390{Call_Main_foldrStr__2101753855(Get_Main_m5()), "a>b>c>Start"}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_14
		_dollar___unused_15_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldr - M6", GRec_Main_220637390{Call_Main_foldrStr__2101753855(Get_Main_m6()), "a>b>c>a>b>c>a>b>c>Start"}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_15
		_dollar___unused_16_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldr - M7", GRec_Main_220637390{Call_Main_foldrStr__2101753855(Get_Main_m7()), "a>b>c>Start"}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_16
		_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldMap - M0", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_2(), gopurs_runtime.Func(func(x_17 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_17
		}), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}).StrVal(), ""}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		_dollar___unused_18_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldMap - M1", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_3(), gopurs_runtime.Func(func(x_18 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_18
		}), Get_Main_m1()).StrVal(), "abc"}), gopurs_runtime.Value{})
		_ = _dollar___unused_18_18
		_dollar___unused_19_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldMap - M2", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_4(), gopurs_runtime.Func(func(x_19 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_19
		}), Get_Main_m2()).StrVal(), ""}), gopurs_runtime.Value{})
		_ = _dollar___unused_19_19
		_dollar___unused_20_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldMap - M3", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_5(), gopurs_runtime.Func(func(x_20 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_20
		}), Get_Main_m3()).StrVal(), "abc"}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_20
		_dollar___unused_21_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldMap - M4", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_6(), gopurs_runtime.Func(func(x_21 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_21
		}), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}).StrVal(), "abc"}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_21
		_dollar___unused_22_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldMap - M5", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_7(), gopurs_runtime.Func(func(x_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_22
		}), Get_Main_m5()).StrVal(), "abc"}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_22
		_dollar___unused_23_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldMap - M6", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_8(), gopurs_runtime.Func(func(x_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_23
		}), Get_Main_m6()).StrVal(), "abcabcabc"}), gopurs_runtime.Value{})
		_ = _dollar___unused_23_23
		_dollar___unused_24_24 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4134488799("foldMap - M7", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_9(), gopurs_runtime.Func(func(x_24 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_24
		}), Get_Main_m7()).StrVal(), "abc"}), gopurs_runtime.Value{})
		_ = _dollar___unused_24_24
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Main_foldableM(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_6
}

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_7
}

var cache_Main___cached_dict_8 gopurs_runtime.Value
var once_Main___cached_dict_8 sync.Once

func Get_Main___cached_dict_8() gopurs_runtime.Value {
	once_Main___cached_dict_8.Do(func() {
		cache_Main___cached_dict_8 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_8
}

var cache_Main___cached_dict_9 gopurs_runtime.Value
var once_Main___cached_dict_9 sync.Once

func Get_Main___cached_dict_9() gopurs_runtime.Value {
	once_Main___cached_dict_9.Do(func() {
		cache_Main___cached_dict_9 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_9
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
	V1 gopurs_runtime.Value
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

func Call_Main_identity(x_0 string) string {
	return x_0
}

func Call_Main_M1__203000413(__eta_norm_1_0 string, __eta_norm_0_1 []string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(__eta_norm_1_0), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(__eta_norm_0_1))}))}
}

func Call_Main_M2__380096317(__eta_norm_1_0 int64, __eta_norm_0_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_1_0, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_2
	})}))}
}

func Call_Main_M3__1636493957(__eta_norm_0_0 []string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(__eta_norm_0_0)}))}
}

func Call_Main_M4__2325076973(__eta_norm_0_unused_0 GRec_Main_2827508889) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
		return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
	}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}
}

func Call_Main_M5__3760928254(__eta_norm_0_0 GRec_Main_419578083) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_419578083) GRec_Main_1408298119 {
		return GRec_Main_1408298119{func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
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
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2827508889(orig.P_nested))
					}()
				}
				return gopurs_runtime.Array(boxed)
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()}))}
}

func Call_Main_foldrStr(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictFoldable_0.V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5))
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

func Call_Main_foldrStr__2101753855(__eta0_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), __eta0_0).StrVal()
}

func Call_Main_foldlStr(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictFoldable_0.V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5))
}

func Call_Main_foldlStr__2101753855(__eta0_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), __eta0_0).StrVal()
}

func Call_Main_foldMapStr(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictFoldable_0.V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}))
}

func Call_Main_foldMapStr__2101753855(__eta0_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply2(Get_Main___cached_dict_1(), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}), __eta0_0).StrVal()
}

func Rebox_Main_1201789390_1950344881(in *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]) *Constructor_Data_Monoid_Monoid[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Monoid_Monoid[string]{}
	out.V0 = in.V0
	out.V1 = in.V1.StrVal()
	return out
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

func BoxRec_Main_2827508889(orig GRec_Main_2827508889) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(orig.P_a), gopurs_runtime.IntArray(orig.P_arrayIgnore), gopurs_runtime.IntArray(orig.P_fIgnore), gopurs_runtime.StringArray(orig.P_fa), gopurs_runtime.Int(orig.P_ignore), gopurs_runtime.StringArray(orig.P_zArrayA)})
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("nested")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("a", "arrayIgnore", "fIgnore", "fa", "ignore", "zArrayA")
