package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1408298119 = struct {
	P_nested GRec_Main_2562909917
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

func Get_Main_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_identity(x_0_box.StrVal()))
	})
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

func Get_Main_foldrStr__3382394260() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldrStr__3382394260(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldrStr__358604661() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldrStr__358604661(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldrStr__329977814() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldrStr__329977814(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldrStr__4182110391() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldrStr__4182110391(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldrStr__4107757840() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldrStr__4107757840(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldrStr__1083968241() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldrStr__1083968241(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldrStr__1055341394() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldrStr__1055341394(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldrStr__612506675() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldrStr__612506675(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldlStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foldlStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box))
	})
}

func Get_Main_foldlStr__3382394260() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldlStr__3382394260(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldlStr__358604661() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldlStr__358604661(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldlStr__329977814() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldlStr__329977814(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldlStr__4182110391() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldlStr__4182110391(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldlStr__4107757840() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldlStr__4107757840(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldlStr__1083968241() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldlStr__1083968241(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldlStr__1055341394() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldlStr__1055341394(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldlStr__612506675() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldlStr__612506675(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldMapStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foldMapStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box))
	})
}

func Get_Main_foldMapStr__3382394260() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldMapStr__3382394260(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldMapStr__358604661() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldMapStr__358604661(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldMapStr__329977814() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldMapStr__329977814(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldMapStr__4182110391() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldMapStr__4182110391(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldMapStr__4107757840() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldMapStr__4107757840(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldMapStr__1083968241() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldMapStr__1083968241(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldMapStr__1055341394() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldMapStr__1055341394(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_foldMapStr__612506675() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_foldMapStr__612506675(__eta_norm_0_unused_0_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_foldlStr__3382394260(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})
		result_1_1 := (__local_var_0_0) == ("Start")
		_ = result_1_1
		message_2_2 := gopurs_runtime.ConcatString4("foldl - M0\x0aExpected: ", Data_Show_ShowStringImpl("Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_0_0))
		__local_var_3_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_2_2))
		_ = __local_var_3_3
		var __t5 gopurs_runtime.Value
		if (result_1_1) != (true) {
			__t5 = __local_var_3_3
		} else {
			__t5 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_4_4 := __t5
		_dollar___unused_5_7 := gopurs_runtime.Apply(__local_var_4_4, gopurs_runtime.Value{})
		_ = _dollar___unused_5_7
		_dollar___unused_5_6 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_2_2), gopurs_runtime.Bool(result_1_1), gopurs_runtime.Value{})
		_ = _dollar___unused_5_6
		__local_var_6_8 := Call_Main_foldlStr__358604661(gopurs_runtime.Value{})
		result_7_9 := (__local_var_6_8) == ("Start<a<b<c")
		_ = result_7_9
		message_8_10 := gopurs_runtime.ConcatString4("foldl - M1\x0aExpected: ", Data_Show_ShowStringImpl("Start<a<b<c"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_6_8))
		__local_var_9_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_10))
		_ = __local_var_9_11
		var __t14 gopurs_runtime.Value
		if (result_7_9) != (true) {
			__t14 = gopurs_runtime.Apply(__local_var_9_11, gopurs_runtime.Value{})
		} else {
			__t14 = Get_Data_Unit_unit()
		}
		_dollar___unused_10_13 := __t14
		_ = _dollar___unused_10_13
		_dollar___unused_10_12 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_8_10), gopurs_runtime.Bool(result_7_9), gopurs_runtime.Value{})
		_ = _dollar___unused_10_12
		__local_var_11_15 := Call_Main_foldlStr__329977814(gopurs_runtime.Value{})
		result_12_16 := (__local_var_11_15) == ("Start")
		_ = result_12_16
		message_13_17 := gopurs_runtime.ConcatString4("foldl - M2\x0aExpected: ", Data_Show_ShowStringImpl("Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_11_15))
		__local_var_14_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_17))
		_ = __local_var_14_18
		var __t21 gopurs_runtime.Value
		if (result_12_16) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_14_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_dollar___unused_15_20 := __t21
		_ = _dollar___unused_15_20
		_dollar___unused_15_19 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_13_17), gopurs_runtime.Bool(result_12_16), gopurs_runtime.Value{})
		_ = _dollar___unused_15_19
		__local_var_16_22 := Call_Main_foldlStr__4182110391(gopurs_runtime.Value{})
		result_17_23 := (__local_var_16_22) == ("Start<a<b<c")
		_ = result_17_23
		message_18_24 := gopurs_runtime.ConcatString4("foldl - M3\x0aExpected: ", Data_Show_ShowStringImpl("Start<a<b<c"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_16_22))
		__local_var_19_25 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_24))
		_ = __local_var_19_25
		var __t28 gopurs_runtime.Value
		if (result_17_23) != (true) {
			__t28 = gopurs_runtime.Apply(__local_var_19_25, gopurs_runtime.Value{})
		} else {
			__t28 = Get_Data_Unit_unit()
		}
		_dollar___unused_20_27 := __t28
		_ = _dollar___unused_20_27
		_dollar___unused_20_26 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_18_24), gopurs_runtime.Bool(result_17_23), gopurs_runtime.Value{})
		_ = _dollar___unused_20_26
		__local_var_21_29 := Call_Main_foldlStr__4107757840(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))})
		result_22_30 := (__local_var_21_29) == ("Start<a<b<c")
		_ = result_22_30
		message_23_31 := gopurs_runtime.ConcatString4("foldl - M4\x0aExpected: ", Data_Show_ShowStringImpl("Start<a<b<c"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_21_29))
		__local_var_24_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_31))
		_ = __local_var_24_32
		var __t35 gopurs_runtime.Value
		if (result_22_30) != (true) {
			__t35 = gopurs_runtime.Apply(__local_var_24_32, gopurs_runtime.Value{})
		} else {
			__t35 = Get_Data_Unit_unit()
		}
		_dollar___unused_25_34 := __t35
		_ = _dollar___unused_25_34
		_dollar___unused_25_33 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_23_31), gopurs_runtime.Bool(result_22_30), gopurs_runtime.Value{})
		_ = _dollar___unused_25_33
		__local_var_26_36 := Call_Main_foldlStr__1083968241(gopurs_runtime.Value{})
		result_27_37 := (__local_var_26_36) == ("Start<a<b<c")
		_ = result_27_37
		message_28_38 := gopurs_runtime.ConcatString4("foldl - M5\x0aExpected: ", Data_Show_ShowStringImpl("Start<a<b<c"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_26_36))
		__local_var_29_39 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_38))
		_ = __local_var_29_39
		var __t42 gopurs_runtime.Value
		if (result_27_37) != (true) {
			__t42 = gopurs_runtime.Apply(__local_var_29_39, gopurs_runtime.Value{})
		} else {
			__t42 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_41 := __t42
		_ = _dollar___unused_30_41
		_dollar___unused_30_40 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_38), gopurs_runtime.Bool(result_27_37), gopurs_runtime.Value{})
		_ = _dollar___unused_30_40
		__local_var_31_43 := Call_Main_foldlStr__1055341394(gopurs_runtime.Value{})
		result_32_44 := (__local_var_31_43) == ("Start<a<b<c<a<b<c<a<b<c")
		_ = result_32_44
		message_33_45 := gopurs_runtime.ConcatString4("foldl - M6\x0aExpected: ", Data_Show_ShowStringImpl("Start<a<b<c<a<b<c<a<b<c"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_31_43))
		__local_var_34_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_45))
		_ = __local_var_34_46
		var __t49 gopurs_runtime.Value
		if (result_32_44) != (true) {
			__t49 = gopurs_runtime.Apply(__local_var_34_46, gopurs_runtime.Value{})
		} else {
			__t49 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_48 := __t49
		_ = _dollar___unused_35_48
		_dollar___unused_35_47 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_33_45), gopurs_runtime.Bool(result_32_44), gopurs_runtime.Value{})
		_ = _dollar___unused_35_47
		__local_var_36_50 := Call_Main_foldlStr__612506675(gopurs_runtime.Value{})
		result_37_51 := (__local_var_36_50) == ("Start<a<b<c")
		_ = result_37_51
		message_38_52 := gopurs_runtime.ConcatString4("foldl - M7\x0aExpected: ", Data_Show_ShowStringImpl("Start<a<b<c"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_36_50))
		__local_var_39_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_52))
		_ = __local_var_39_53
		var __t56 gopurs_runtime.Value
		if (result_37_51) != (true) {
			__t56 = gopurs_runtime.Apply(__local_var_39_53, gopurs_runtime.Value{})
		} else {
			__t56 = Get_Data_Unit_unit()
		}
		_dollar___unused_40_55 := __t56
		_ = _dollar___unused_40_55
		_dollar___unused_40_54 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_38_52), gopurs_runtime.Bool(result_37_51), gopurs_runtime.Value{})
		_ = _dollar___unused_40_54
		__local_var_41_57 := Call_Main_foldrStr__3382394260(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})
		result_42_58 := (__local_var_41_57) == ("Start")
		_ = result_42_58
		message_43_59 := gopurs_runtime.ConcatString4("foldr - M0\x0aExpected: ", Data_Show_ShowStringImpl("Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_41_57))
		__local_var_44_60 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_59))
		_ = __local_var_44_60
		var __t63 gopurs_runtime.Value
		if (result_42_58) != (true) {
			__t63 = gopurs_runtime.Apply(__local_var_44_60, gopurs_runtime.Value{})
		} else {
			__t63 = Get_Data_Unit_unit()
		}
		_dollar___unused_45_62 := __t63
		_ = _dollar___unused_45_62
		_dollar___unused_45_61 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_43_59), gopurs_runtime.Bool(result_42_58), gopurs_runtime.Value{})
		_ = _dollar___unused_45_61
		__local_var_46_64 := Call_Main_foldrStr__358604661(gopurs_runtime.Value{})
		result_47_65 := (__local_var_46_64) == ("a>b>c>Start")
		_ = result_47_65
		message_48_66 := gopurs_runtime.ConcatString4("foldr - M1\x0aExpected: ", Data_Show_ShowStringImpl("a>b>c>Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_46_64))
		__local_var_49_67 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_66))
		_ = __local_var_49_67
		var __t70 gopurs_runtime.Value
		if (result_47_65) != (true) {
			__t70 = gopurs_runtime.Apply(__local_var_49_67, gopurs_runtime.Value{})
		} else {
			__t70 = Get_Data_Unit_unit()
		}
		_dollar___unused_50_69 := __t70
		_ = _dollar___unused_50_69
		_dollar___unused_50_68 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_48_66), gopurs_runtime.Bool(result_47_65), gopurs_runtime.Value{})
		_ = _dollar___unused_50_68
		__local_var_51_71 := Call_Main_foldrStr__329977814(gopurs_runtime.Value{})
		result_52_72 := (__local_var_51_71) == ("Start")
		_ = result_52_72
		message_53_73 := gopurs_runtime.ConcatString4("foldr - M2\x0aExpected: ", Data_Show_ShowStringImpl("Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_51_71))
		__local_var_54_74 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_73))
		_ = __local_var_54_74
		var __t77 gopurs_runtime.Value
		if (result_52_72) != (true) {
			__t77 = gopurs_runtime.Apply(__local_var_54_74, gopurs_runtime.Value{})
		} else {
			__t77 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_76 := __t77
		_ = _dollar___unused_55_76
		_dollar___unused_55_75 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_53_73), gopurs_runtime.Bool(result_52_72), gopurs_runtime.Value{})
		_ = _dollar___unused_55_75
		__local_var_56_78 := Call_Main_foldrStr__4182110391(gopurs_runtime.Value{})
		result_57_79 := (__local_var_56_78) == ("a>b>c>Start")
		_ = result_57_79
		message_58_80 := gopurs_runtime.ConcatString4("foldr - M3\x0aExpected: ", Data_Show_ShowStringImpl("a>b>c>Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_56_78))
		__local_var_59_81 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_80))
		_ = __local_var_59_81
		var __t84 gopurs_runtime.Value
		if (result_57_79) != (true) {
			__t84 = gopurs_runtime.Apply(__local_var_59_81, gopurs_runtime.Value{})
		} else {
			__t84 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_83 := __t84
		_ = _dollar___unused_60_83
		_dollar___unused_60_82 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_58_80), gopurs_runtime.Bool(result_57_79), gopurs_runtime.Value{})
		_ = _dollar___unused_60_82
		__local_var_61_85 := Call_Main_foldrStr__4107757840(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))})
		result_62_86 := (__local_var_61_85) == ("a>b>c>Start")
		_ = result_62_86
		message_63_87 := gopurs_runtime.ConcatString4("foldr - M4\x0aExpected: ", Data_Show_ShowStringImpl("a>b>c>Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_61_85))
		__local_var_64_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_63_87))
		_ = __local_var_64_88
		var __t91 gopurs_runtime.Value
		if (result_62_86) != (true) {
			__t91 = gopurs_runtime.Apply(__local_var_64_88, gopurs_runtime.Value{})
		} else {
			__t91 = Get_Data_Unit_unit()
		}
		_dollar___unused_65_90 := __t91
		_ = _dollar___unused_65_90
		_dollar___unused_65_89 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_63_87), gopurs_runtime.Bool(result_62_86), gopurs_runtime.Value{})
		_ = _dollar___unused_65_89
		__local_var_66_92 := Call_Main_foldrStr__1083968241(gopurs_runtime.Value{})
		result_67_93 := (__local_var_66_92) == ("a>b>c>Start")
		_ = result_67_93
		message_68_94 := gopurs_runtime.ConcatString4("foldr - M5\x0aExpected: ", Data_Show_ShowStringImpl("a>b>c>Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_66_92))
		__local_var_69_95 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_68_94))
		_ = __local_var_69_95
		var __t98 gopurs_runtime.Value
		if (result_67_93) != (true) {
			__t98 = gopurs_runtime.Apply(__local_var_69_95, gopurs_runtime.Value{})
		} else {
			__t98 = Get_Data_Unit_unit()
		}
		_dollar___unused_70_97 := __t98
		_ = _dollar___unused_70_97
		_dollar___unused_70_96 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_68_94), gopurs_runtime.Bool(result_67_93), gopurs_runtime.Value{})
		_ = _dollar___unused_70_96
		__local_var_71_99 := Call_Main_foldrStr__1055341394(gopurs_runtime.Value{})
		result_72_100 := (__local_var_71_99) == ("a>b>c>a>b>c>a>b>c>Start")
		_ = result_72_100
		message_73_101 := gopurs_runtime.ConcatString4("foldr - M6\x0aExpected: ", Data_Show_ShowStringImpl("a>b>c>a>b>c>a>b>c>Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_71_99))
		__local_var_74_102 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_73_101))
		_ = __local_var_74_102
		var __t105 gopurs_runtime.Value
		if (result_72_100) != (true) {
			__t105 = gopurs_runtime.Apply(__local_var_74_102, gopurs_runtime.Value{})
		} else {
			__t105 = Get_Data_Unit_unit()
		}
		_dollar___unused_75_104 := __t105
		_ = _dollar___unused_75_104
		_dollar___unused_75_103 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_73_101), gopurs_runtime.Bool(result_72_100), gopurs_runtime.Value{})
		_ = _dollar___unused_75_103
		__local_var_76_106 := Call_Main_foldrStr__612506675(gopurs_runtime.Value{})
		result_77_107 := (__local_var_76_106) == ("a>b>c>Start")
		_ = result_77_107
		message_78_108 := gopurs_runtime.ConcatString4("foldr - M7\x0aExpected: ", Data_Show_ShowStringImpl("a>b>c>Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_76_106))
		__local_var_79_109 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_78_108))
		_ = __local_var_79_109
		var __t112 gopurs_runtime.Value
		if (result_77_107) != (true) {
			__t112 = gopurs_runtime.Apply(__local_var_79_109, gopurs_runtime.Value{})
		} else {
			__t112 = Get_Data_Unit_unit()
		}
		_dollar___unused_80_111 := __t112
		_ = _dollar___unused_80_111
		_dollar___unused_80_110 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_78_108), gopurs_runtime.Bool(result_77_107), gopurs_runtime.Value{})
		_ = _dollar___unused_80_110
		__local_var_81_113 := gopurs_runtime.Apply2(Get_Main___cached_dict_9(), gopurs_runtime.Func(func(x_81 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_81
		}), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}).StrVal()
		result_82_114 := (__local_var_81_113) == ("")
		_ = result_82_114
		message_83_115 := gopurs_runtime.ConcatString4("foldMap - M0\x0aExpected: ", Data_Show_ShowStringImpl(""), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_81_113))
		__local_var_84_116 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_83_115))
		_ = __local_var_84_116
		var __t119 gopurs_runtime.Value
		if (result_82_114) != (true) {
			__t119 = gopurs_runtime.Apply(__local_var_84_116, gopurs_runtime.Value{})
		} else {
			__t119 = Get_Data_Unit_unit()
		}
		_dollar___unused_85_118 := __t119
		_ = _dollar___unused_85_118
		_dollar___unused_85_117 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_83_115), gopurs_runtime.Bool(result_82_114), gopurs_runtime.Value{})
		_ = _dollar___unused_85_117
		__local_var_86_120 := gopurs_runtime.Apply2(Get_Main___cached_dict_10(), gopurs_runtime.Func(func(x_86 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_86
		}), Get_Main_m1()).StrVal()
		result_87_121 := (__local_var_86_120) == ("abc")
		_ = result_87_121
		message_88_122 := gopurs_runtime.ConcatString4("foldMap - M1\x0aExpected: ", Data_Show_ShowStringImpl("abc"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_86_120))
		__local_var_89_123 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_88_122))
		_ = __local_var_89_123
		var __t126 gopurs_runtime.Value
		if (result_87_121) != (true) {
			__t126 = gopurs_runtime.Apply(__local_var_89_123, gopurs_runtime.Value{})
		} else {
			__t126 = Get_Data_Unit_unit()
		}
		_dollar___unused_90_125 := __t126
		_ = _dollar___unused_90_125
		_dollar___unused_90_124 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_88_122), gopurs_runtime.Bool(result_87_121), gopurs_runtime.Value{})
		_ = _dollar___unused_90_124
		__local_var_91_127 := gopurs_runtime.Apply2(Get_Main___cached_dict_11(), gopurs_runtime.Func(func(x_91 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_91
		}), Get_Main_m2()).StrVal()
		result_92_128 := (__local_var_91_127) == ("")
		_ = result_92_128
		message_93_129 := gopurs_runtime.ConcatString4("foldMap - M2\x0aExpected: ", Data_Show_ShowStringImpl(""), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_91_127))
		__local_var_94_130 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_93_129))
		_ = __local_var_94_130
		var __t133 gopurs_runtime.Value
		if (result_92_128) != (true) {
			__t133 = gopurs_runtime.Apply(__local_var_94_130, gopurs_runtime.Value{})
		} else {
			__t133 = Get_Data_Unit_unit()
		}
		_dollar___unused_95_132 := __t133
		_ = _dollar___unused_95_132
		_dollar___unused_95_131 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_93_129), gopurs_runtime.Bool(result_92_128), gopurs_runtime.Value{})
		_ = _dollar___unused_95_131
		__local_var_96_134 := gopurs_runtime.Apply2(Get_Main___cached_dict_12(), gopurs_runtime.Func(func(x_96 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_96
		}), Get_Main_m3()).StrVal()
		result_97_135 := (__local_var_96_134) == ("abc")
		_ = result_97_135
		message_98_136 := gopurs_runtime.ConcatString4("foldMap - M3\x0aExpected: ", Data_Show_ShowStringImpl("abc"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_96_134))
		__local_var_99_137 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_98_136))
		_ = __local_var_99_137
		var __t140 gopurs_runtime.Value
		if (result_97_135) != (true) {
			__t140 = gopurs_runtime.Apply(__local_var_99_137, gopurs_runtime.Value{})
		} else {
			__t140 = Get_Data_Unit_unit()
		}
		_dollar___unused_100_139 := __t140
		_ = _dollar___unused_100_139
		_dollar___unused_100_138 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_98_136), gopurs_runtime.Bool(result_97_135), gopurs_runtime.Value{})
		_ = _dollar___unused_100_138
		__local_var_101_141 := gopurs_runtime.Apply2(Get_Main___cached_dict_13(), gopurs_runtime.Func(func(x_101 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_101
		}), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}).StrVal()
		result_102_142 := (__local_var_101_141) == ("abc")
		_ = result_102_142
		message_103_143 := gopurs_runtime.ConcatString4("foldMap - M4\x0aExpected: ", Data_Show_ShowStringImpl("abc"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_101_141))
		__local_var_104_144 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_103_143))
		_ = __local_var_104_144
		var __t147 gopurs_runtime.Value
		if (result_102_142) != (true) {
			__t147 = gopurs_runtime.Apply(__local_var_104_144, gopurs_runtime.Value{})
		} else {
			__t147 = Get_Data_Unit_unit()
		}
		_dollar___unused_105_146 := __t147
		_ = _dollar___unused_105_146
		_dollar___unused_105_145 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_103_143), gopurs_runtime.Bool(result_102_142), gopurs_runtime.Value{})
		_ = _dollar___unused_105_145
		__local_var_106_148 := gopurs_runtime.Apply2(Get_Main___cached_dict_14(), gopurs_runtime.Func(func(x_106 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_106
		}), Get_Main_m5()).StrVal()
		result_107_149 := (__local_var_106_148) == ("abc")
		_ = result_107_149
		message_108_150 := gopurs_runtime.ConcatString4("foldMap - M5\x0aExpected: ", Data_Show_ShowStringImpl("abc"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_106_148))
		__local_var_109_151 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_108_150))
		_ = __local_var_109_151
		var __t154 gopurs_runtime.Value
		if (result_107_149) != (true) {
			__t154 = gopurs_runtime.Apply(__local_var_109_151, gopurs_runtime.Value{})
		} else {
			__t154 = Get_Data_Unit_unit()
		}
		_dollar___unused_110_153 := __t154
		_ = _dollar___unused_110_153
		_dollar___unused_110_152 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_108_150), gopurs_runtime.Bool(result_107_149), gopurs_runtime.Value{})
		_ = _dollar___unused_110_152
		__local_var_111_155 := gopurs_runtime.Apply2(Get_Main___cached_dict_15(), gopurs_runtime.Func(func(x_111 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_111
		}), Get_Main_m6()).StrVal()
		result_112_156 := (__local_var_111_155) == ("abcabcabc")
		_ = result_112_156
		message_113_157 := gopurs_runtime.ConcatString4("foldMap - M6\x0aExpected: ", Data_Show_ShowStringImpl("abcabcabc"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_111_155))
		__local_var_114_158 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_113_157))
		_ = __local_var_114_158
		var __t161 gopurs_runtime.Value
		if (result_112_156) != (true) {
			__t161 = gopurs_runtime.Apply(__local_var_114_158, gopurs_runtime.Value{})
		} else {
			__t161 = Get_Data_Unit_unit()
		}
		_dollar___unused_115_160 := __t161
		_ = _dollar___unused_115_160
		_dollar___unused_115_159 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_113_157), gopurs_runtime.Bool(result_112_156), gopurs_runtime.Value{})
		_ = _dollar___unused_115_159
		__local_var_116_162 := gopurs_runtime.Apply2(Get_Main___cached_dict_16(), gopurs_runtime.Func(func(x_116 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_116
		}), Get_Main_m7()).StrVal()
		result_117_163 := (__local_var_116_162) == ("abc")
		_ = result_117_163
		message_118_164 := gopurs_runtime.ConcatString4("foldMap - M7\x0aExpected: ", Data_Show_ShowStringImpl("abc"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_116_162))
		__local_var_119_165 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_118_164))
		_ = __local_var_119_165
		var __t168 gopurs_runtime.Value
		if (result_117_163) != (true) {
			__t168 = gopurs_runtime.Apply(__local_var_119_165, gopurs_runtime.Value{})
		} else {
			__t168 = Get_Data_Unit_unit()
		}
		_dollar___unused_120_167 := __t168
		_ = _dollar___unused_120_167
		_dollar___unused_120_166 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_118_164), gopurs_runtime.Bool(result_117_163), gopurs_runtime.Value{})
		_ = _dollar___unused_120_166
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

var cache_Main___cached_dict_10 gopurs_runtime.Value
var once_Main___cached_dict_10 sync.Once

func Get_Main___cached_dict_10() gopurs_runtime.Value {
	once_Main___cached_dict_10.Do(func() {
		cache_Main___cached_dict_10 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_10
}

var cache_Main___cached_dict_11 gopurs_runtime.Value
var once_Main___cached_dict_11 sync.Once

func Get_Main___cached_dict_11() gopurs_runtime.Value {
	once_Main___cached_dict_11.Do(func() {
		cache_Main___cached_dict_11 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_11
}

var cache_Main___cached_dict_12 gopurs_runtime.Value
var once_Main___cached_dict_12 sync.Once

func Get_Main___cached_dict_12() gopurs_runtime.Value {
	once_Main___cached_dict_12.Do(func() {
		cache_Main___cached_dict_12 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_12
}

var cache_Main___cached_dict_13 gopurs_runtime.Value
var once_Main___cached_dict_13 sync.Once

func Get_Main___cached_dict_13() gopurs_runtime.Value {
	once_Main___cached_dict_13.Do(func() {
		cache_Main___cached_dict_13 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_13
}

var cache_Main___cached_dict_14 gopurs_runtime.Value
var once_Main___cached_dict_14 sync.Once

func Get_Main___cached_dict_14() gopurs_runtime.Value {
	once_Main___cached_dict_14.Do(func() {
		cache_Main___cached_dict_14 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_14
}

var cache_Main___cached_dict_15 gopurs_runtime.Value
var once_Main___cached_dict_15 sync.Once

func Get_Main___cached_dict_15() gopurs_runtime.Value {
	once_Main___cached_dict_15.Do(func() {
		cache_Main___cached_dict_15 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_15
}

var cache_Main___cached_dict_16 gopurs_runtime.Value
var once_Main___cached_dict_16 sync.Once

func Get_Main___cached_dict_16() gopurs_runtime.Value {
	once_Main___cached_dict_16.Do(func() {
		cache_Main___cached_dict_16 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_16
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

func Call_Main_foldrStr__3382394260(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}).StrVal()
}

func Call_Main_foldrStr__358604661(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m1()).StrVal()
}

func Call_Main_foldrStr__329977814(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m2()).StrVal()
}

func Call_Main_foldrStr__4182110391(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m3()).StrVal()
}

func Call_Main_foldrStr__4107757840(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
		return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
	}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}).StrVal()
}

func Call_Main_foldrStr__1083968241(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m5()).StrVal()
}

func Call_Main_foldrStr__1055341394(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m6()).StrVal()
}

func Call_Main_foldrStr__612506675(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m7()).StrVal()
}

func Call_Main_foldlStr(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictFoldable_0.V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5))
}

func Call_Main_foldlStr__3382394260(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}).StrVal()
}

func Call_Main_foldlStr__358604661(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m1()).StrVal()
}

func Call_Main_foldlStr__329977814(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m2()).StrVal()
}

func Call_Main_foldlStr__4182110391(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m3()).StrVal()
}

func Call_Main_foldlStr__4107757840(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
		return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
	}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}).StrVal()
}

func Call_Main_foldlStr__1083968241(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m5()).StrVal()
}

func Call_Main_foldlStr__1055341394(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m6()).StrVal()
}

func Call_Main_foldlStr__612506675(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m7()).StrVal()
}

func Call_Main_foldMapStr(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictFoldable_0.V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}))
}

func Call_Main_foldMapStr__3382394260(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply2(Get_Main___cached_dict_1(), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}).StrVal()
}

func Call_Main_foldMapStr__358604661(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply2(Get_Main___cached_dict_2(), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}), Get_Main_m1()).StrVal()
}

func Call_Main_foldMapStr__329977814(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply2(Get_Main___cached_dict_3(), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}), Get_Main_m2()).StrVal()
}

func Call_Main_foldMapStr__4182110391(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply2(Get_Main___cached_dict_4(), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}), Get_Main_m3()).StrVal()
}

func Call_Main_foldMapStr__4107757840(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply2(Get_Main___cached_dict_5(), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
		return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
	}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}).StrVal()
}

func Call_Main_foldMapStr__1083968241(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply2(Get_Main___cached_dict_6(), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}), Get_Main_m5()).StrVal()
}

func Call_Main_foldMapStr__1055341394(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply2(Get_Main___cached_dict_7(), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}), Get_Main_m6()).StrVal()
}

func Call_Main_foldMapStr__612506675(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply2(Get_Main___cached_dict_8(), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_1
	}), Get_Main_m7()).StrVal()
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
