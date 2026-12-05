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

type GRec_Main_3399048802 = struct {
	P_a           string
	P_arrayIgnore []int64
	P_fIgnore     gopurs_runtime.Value
	P_fa          gopurs_runtime.Value
	P_ignore      int64
	P_zArrayA     []gopurs_runtime.Value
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
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2827508889(orig.P_nested))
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
		cache_Main_m5 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer(Rebox_Main_1302345387_2067946548((&Constructor_Main_M5[gopurs_runtime.Value, string]{1, struct {
			P_nested GRec_Main_3399048802
		}{func(record GRec_Main_2827508889) GRec_Main_3399048802 {
			return GRec_Main_3399048802{record.P_a, record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}})))}
	})
	return cache_Main_m5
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

var cache_Main_m3 gopurs_runtime.Value
var once_Main_m3 sync.Once

func Get_Main_m3() gopurs_runtime.Value {
	once_Main_m3.Do(func() {
		cache_Main_m3 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer(Rebox_Main_2785108781_2554376626((&Constructor_Main_M3[gopurs_runtime.Value, string]{1, gopurs_runtime.StringArray([]string{"a", "b", "c"})})))}
	})
	return cache_Main_m3
}

var cache_Main_m2 gopurs_runtime.Value
var once_Main_m2 sync.Once

func Get_Main_m2() gopurs_runtime.Value {
	once_Main_m2.Do(func() {
		cache_Main_m2 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer(Rebox_Main_4256935660_1521903347((&Constructor_Main_M2[gopurs_runtime.Value, string]{1, int64(0), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_0
		})})))}
	})
	return cache_Main_m2
}

var cache_Main_m1 gopurs_runtime.Value
var once_Main_m1 sync.Once

func Get_Main_m1() gopurs_runtime.Value {
	once_Main_m1.Do(func() {
		cache_Main_m1 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer(Rebox_Main_4004653231_3660606000((&Constructor_Main_M1[gopurs_runtime.Value, string]{1, "a", gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"b", "c"}))})))}
	})
	return cache_Main_m1
}

var cache_Main_m0 gopurs_runtime.Value
var once_Main_m0 sync.Once

func Get_Main_m0() gopurs_runtime.Value {
	once_Main_m0.Do(func() {
		cache_Main_m0 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(Rebox_Main_3741832558_67812977(nil))}
	})
	return cache_Main_m0
}

func Get_Main_foldrStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foldrStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box))
	})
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
		__local_var_0_0 := Call_Test_Assert_assertEqual_prime___2399920497("foldl - M0", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_0 gopurs_runtime.Value, next_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_0.StrVal(), "<", next_1.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}).StrVal(), "Start"})
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldl - M1", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_2 gopurs_runtime.Value, next_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_2.StrVal(), "<", next_3.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m1()).StrVal(), "Start<a<b<c"}), gopurs_runtime.Value{})
		_ = __local_var_2_2
		__local_var_3_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldl - M2", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_3 gopurs_runtime.Value, next_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_3.StrVal(), "<", next_4.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m2()).StrVal(), "Start"}), gopurs_runtime.Value{})
		_ = __local_var_3_3
		__local_var_4_4 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldl - M3", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_4 gopurs_runtime.Value, next_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_4.StrVal(), "<", next_5.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m3()).StrVal(), "Start<a<b<c"}), gopurs_runtime.Value{})
		_ = __local_var_4_4
		__local_var_5_5 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldl - M4", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_5 gopurs_runtime.Value, next_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_5.StrVal(), "<", next_6.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}).StrVal(), "Start<a<b<c"}), gopurs_runtime.Value{})
		_ = __local_var_5_5
		__local_var_6_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldl - M5", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_6 gopurs_runtime.Value, next_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_6.StrVal(), "<", next_7.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m5()).StrVal(), "Start<a<b<c"}), gopurs_runtime.Value{})
		_ = __local_var_6_6
		__local_var_7_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldl - M6", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_7 gopurs_runtime.Value, next_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_7.StrVal(), "<", next_8.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m6()).StrVal(), "Start<a<b<c<a<b<c<a<b<c"}), gopurs_runtime.Value{})
		_ = __local_var_7_7
		__local_var_8_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldl - M7", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V1, gopurs_runtime.Func2(func(acc_8 gopurs_runtime.Value, next_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_8.StrVal(), "<", next_9.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m7()).StrVal(), "Start<a<b<c"}), gopurs_runtime.Value{})
		_ = __local_var_8_8
		__local_var_9_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldr - M0", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_9 gopurs_runtime.Value, acc_10 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_9.StrVal(), ">", acc_10.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}).StrVal(), "Start"}), gopurs_runtime.Value{})
		_ = __local_var_9_9
		__local_var_10_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldr - M1", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_10 gopurs_runtime.Value, acc_11 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_10.StrVal(), ">", acc_11.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m1()).StrVal(), "a>b>c>Start"}), gopurs_runtime.Value{})
		_ = __local_var_10_10
		__local_var_11_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldr - M2", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_11 gopurs_runtime.Value, acc_12 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_11.StrVal(), ">", acc_12.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m2()).StrVal(), "Start"}), gopurs_runtime.Value{})
		_ = __local_var_11_11
		__local_var_12_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldr - M3", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_12 gopurs_runtime.Value, acc_13 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_12.StrVal(), ">", acc_13.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m3()).StrVal(), "a>b>c>Start"}), gopurs_runtime.Value{})
		_ = __local_var_12_12
		__local_var_13_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldr - M4", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_13 gopurs_runtime.Value, acc_14 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_13.StrVal(), ">", acc_14.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}).StrVal(), "a>b>c>Start"}), gopurs_runtime.Value{})
		_ = __local_var_13_13
		__local_var_14_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldr - M5", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_14 gopurs_runtime.Value, acc_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_14.StrVal(), ">", acc_15.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m5()).StrVal(), "a>b>c>Start"}), gopurs_runtime.Value{})
		_ = __local_var_14_14
		__local_var_15_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldr - M6", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_15 gopurs_runtime.Value, acc_16 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_15.StrVal(), ">", acc_16.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m6()).StrVal(), "a>b>c>a>b>c>a>b>c>Start"}), gopurs_runtime.Value{})
		_ = __local_var_15_15
		__local_var_16_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldr - M7", GRec_Main_220637390{gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V2, gopurs_runtime.Func2(func(next_16 gopurs_runtime.Value, acc_17 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_16.StrVal(), ">", acc_17.StrVal()))
		}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m7()).StrVal(), "a>b>c>Start"}), gopurs_runtime.Value{})
		_ = __local_var_16_16
		__local_var_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldMap - M0", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_9(), gopurs_runtime.Func(func(x_17 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_17
		}), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}).StrVal(), ""}), gopurs_runtime.Value{})
		_ = __local_var_17_17
		__local_var_18_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldMap - M1", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_10(), gopurs_runtime.Func(func(x_18 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_18
		}), Get_Main_m1()).StrVal(), "abc"}), gopurs_runtime.Value{})
		_ = __local_var_18_18
		__local_var_19_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldMap - M2", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_11(), gopurs_runtime.Func(func(x_19 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_19
		}), Get_Main_m2()).StrVal(), ""}), gopurs_runtime.Value{})
		_ = __local_var_19_19
		__local_var_20_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldMap - M3", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_12(), gopurs_runtime.Func(func(x_20 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_20
		}), Get_Main_m3()).StrVal(), "abc"}), gopurs_runtime.Value{})
		_ = __local_var_20_20
		__local_var_21_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldMap - M4", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_13(), gopurs_runtime.Func(func(x_21 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_21
		}), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}).StrVal(), "abc"}), gopurs_runtime.Value{})
		_ = __local_var_21_21
		__local_var_22_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldMap - M5", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_14(), gopurs_runtime.Func(func(x_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_22
		}), Get_Main_m5()).StrVal(), "abc"}), gopurs_runtime.Value{})
		_ = __local_var_22_22
		__local_var_23_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldMap - M6", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_15(), gopurs_runtime.Func(func(x_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_23
		}), Get_Main_m6()).StrVal(), "abcabcabc"}), gopurs_runtime.Value{})
		_ = __local_var_23_23
		__local_var_24_24 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("foldMap - M7", GRec_Main_220637390{gopurs_runtime.Apply2(Get_Main___cached_dict_16(), gopurs_runtime.Func(func(x_24 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_24
		}), Get_Main_m7()).StrVal(), "abc"}), gopurs_runtime.Value{})
		_ = __local_var_24_24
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

func Call_Main_foldrStr__3382394260(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}).StrVal()
}

func Call_Main_foldrStr__358604661(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m1()).StrVal()
}

func Call_Main_foldrStr__329977814(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m2()).StrVal()
}

func Call_Main_foldrStr__4182110391(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m3()).StrVal()
}

func Call_Main_foldrStr__4107757840(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
		return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
	}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}).StrVal()
}

func Call_Main_foldrStr__1083968241(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m5()).StrVal()
}

func Call_Main_foldrStr__1055341394(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m6()).StrVal()
}

func Call_Main_foldrStr__612506675(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V2, gopurs_runtime.Func2(func(next_1 gopurs_runtime.Value, acc_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(next_1.StrVal(), ">", acc_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m7()).StrVal()
}

func Call_Main_foldlStr(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictFoldable_0.V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5))
}

func Call_Main_foldlStr__3382394260(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}).StrVal()
}

func Call_Main_foldlStr__358604661(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m1()).StrVal()
}

func Call_Main_foldlStr__329977814(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m2()).StrVal()
}

func Call_Main_foldlStr__4182110391(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m3()).StrVal()
}

func Call_Main_foldlStr__4107757840(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
		return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
	}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}).StrVal()
}

func Call_Main_foldlStr__1083968241(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m5()).StrVal()
}

func Call_Main_foldlStr__1055341394(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m6()).StrVal()
}

func Call_Main_foldlStr__612506675(__eta_norm_0_unused_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableM1()).V1, gopurs_runtime.Func2(func(acc_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString3(acc_1.StrVal(), "<", next_2.StrVal()))
	}), gopurs_runtime.StrWithCodeUnits("Start", 5), Get_Main_m7()).StrVal()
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

func Rebox_Main_1201789390_1950344881(in *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]) *Constructor_Data_Monoid_Monoid[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Monoid_Monoid[string]{}
	out.V0 = in.V0
	out.V1 = in.V1.StrVal()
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

func Rebox_Main_2785108781_2554376626(in *Constructor_Main_M3[gopurs_runtime.Value, string]) *Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3741832558_67812977(in *Constructor_Main_M0[gopurs_runtime.Value, string]) *Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value] {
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

func BoxRec_Main_2827508889(orig GRec_Main_2827508889) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(orig.P_a), gopurs_runtime.IntArray(orig.P_arrayIgnore), gopurs_runtime.IntArray(orig.P_fIgnore), gopurs_runtime.StringArray(orig.P_fa), gopurs_runtime.Int(orig.P_ignore), gopurs_runtime.StringArray(orig.P_zArrayA)})
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("nested")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("a", "arrayIgnore", "fIgnore", "fa", "ignore", "zArrayA")
