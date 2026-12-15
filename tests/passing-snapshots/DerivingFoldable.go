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

//go:noinline
func Get_Main_M2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1}))}
		})
	})
}

func Get_Main_M3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_M4() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, UnboxRec_Main_2562909917(value0)}))}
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

func Get_Main_M7() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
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
		cache_Main_m6 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(1), gopurs_runtime.StrWithCodeUnits("a", 1), []int64{}, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"b"})), gopurs_runtime.StringArray([]string{"c"}), gopurs_runtime.IntArray([]int64{}), func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue())), GRec_Main_1408298119{func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}}))}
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
		__ffi_effect_arg_9 := message_2_2
		__ffi_effect_arg_10 := result_1_1
		_dollar___unused_5_6 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_9, __ffi_effect_arg_10)
		_ = _dollar___unused_5_6
		__local_var_6_11 := Call_Main_foldlStr__358604661(gopurs_runtime.Value{})
		result_7_12 := (__local_var_6_11) == ("Start<a<b<c")
		_ = result_7_12
		message_8_13 := gopurs_runtime.ConcatString4("foldl - M1\x0aExpected: ", Data_Show_ShowStringImpl("Start<a<b<c"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_6_11))
		__local_var_9_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_13))
		_ = __local_var_9_14
		var __t17 gopurs_runtime.Value
		if (result_7_12) != (true) {
			__t17 = gopurs_runtime.Apply(__local_var_9_14, gopurs_runtime.Value{})
		} else {
			__t17 = Get_Data_Unit_unit()
		}
		_dollar___unused_10_16 := __t17
		_ = _dollar___unused_10_16
		__ffi_effect_arg_19 := message_8_13
		__ffi_effect_arg_20 := result_7_12
		_dollar___unused_10_15 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		_ = _dollar___unused_10_15
		__local_var_11_21 := Call_Main_foldlStr__329977814(gopurs_runtime.Value{})
		result_12_22 := (__local_var_11_21) == ("Start")
		_ = result_12_22
		message_13_23 := gopurs_runtime.ConcatString4("foldl - M2\x0aExpected: ", Data_Show_ShowStringImpl("Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_11_21))
		__local_var_14_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_23))
		_ = __local_var_14_24
		var __t27 gopurs_runtime.Value
		if (result_12_22) != (true) {
			__t27 = gopurs_runtime.Apply(__local_var_14_24, gopurs_runtime.Value{})
		} else {
			__t27 = Get_Data_Unit_unit()
		}
		_dollar___unused_15_26 := __t27
		_ = _dollar___unused_15_26
		__ffi_effect_arg_29 := message_13_23
		__ffi_effect_arg_30 := result_12_22
		_dollar___unused_15_25 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_29, __ffi_effect_arg_30)
		_ = _dollar___unused_15_25
		__local_var_16_31 := Call_Main_foldlStr__4182110391(gopurs_runtime.Value{})
		result_17_32 := (__local_var_16_31) == ("Start<a<b<c")
		_ = result_17_32
		message_18_33 := gopurs_runtime.ConcatString4("foldl - M3\x0aExpected: ", Data_Show_ShowStringImpl("Start<a<b<c"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_16_31))
		__local_var_19_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_33))
		_ = __local_var_19_34
		var __t37 gopurs_runtime.Value
		if (result_17_32) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_19_34, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_dollar___unused_20_36 := __t37
		_ = _dollar___unused_20_36
		__ffi_effect_arg_39 := message_18_33
		__ffi_effect_arg_40 := result_17_32
		_dollar___unused_20_35 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_39, __ffi_effect_arg_40)
		_ = _dollar___unused_20_35
		__local_var_21_41 := Call_Main_foldlStr__4107757840(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))})
		result_22_42 := (__local_var_21_41) == ("Start<a<b<c")
		_ = result_22_42
		message_23_43 := gopurs_runtime.ConcatString4("foldl - M4\x0aExpected: ", Data_Show_ShowStringImpl("Start<a<b<c"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_21_41))
		__local_var_24_44 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_43))
		_ = __local_var_24_44
		var __t47 gopurs_runtime.Value
		if (result_22_42) != (true) {
			__t47 = gopurs_runtime.Apply(__local_var_24_44, gopurs_runtime.Value{})
		} else {
			__t47 = Get_Data_Unit_unit()
		}
		_dollar___unused_25_46 := __t47
		_ = _dollar___unused_25_46
		__ffi_effect_arg_49 := message_23_43
		__ffi_effect_arg_50 := result_22_42
		_dollar___unused_25_45 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_49, __ffi_effect_arg_50)
		_ = _dollar___unused_25_45
		__local_var_26_51 := Call_Main_foldlStr__1083968241(gopurs_runtime.Value{})
		result_27_52 := (__local_var_26_51) == ("Start<a<b<c")
		_ = result_27_52
		message_28_53 := gopurs_runtime.ConcatString4("foldl - M5\x0aExpected: ", Data_Show_ShowStringImpl("Start<a<b<c"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_26_51))
		__local_var_29_54 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_53))
		_ = __local_var_29_54
		var __t57 gopurs_runtime.Value
		if (result_27_52) != (true) {
			__t57 = gopurs_runtime.Apply(__local_var_29_54, gopurs_runtime.Value{})
		} else {
			__t57 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_56 := __t57
		_ = _dollar___unused_30_56
		__ffi_effect_arg_59 := message_28_53
		__ffi_effect_arg_60 := result_27_52
		_dollar___unused_30_55 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_59, __ffi_effect_arg_60)
		_ = _dollar___unused_30_55
		__local_var_31_61 := Call_Main_foldlStr__1055341394(gopurs_runtime.Value{})
		result_32_62 := (__local_var_31_61) == ("Start<a<b<c<a<b<c<a<b<c")
		_ = result_32_62
		message_33_63 := gopurs_runtime.ConcatString4("foldl - M6\x0aExpected: ", Data_Show_ShowStringImpl("Start<a<b<c<a<b<c<a<b<c"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_31_61))
		__local_var_34_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_63))
		_ = __local_var_34_64
		var __t67 gopurs_runtime.Value
		if (result_32_62) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_34_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_66 := __t67
		_ = _dollar___unused_35_66
		__ffi_effect_arg_69 := message_33_63
		__ffi_effect_arg_70 := result_32_62
		_dollar___unused_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _dollar___unused_35_65
		__local_var_36_71 := Call_Main_foldlStr__612506675(gopurs_runtime.Value{})
		result_37_72 := (__local_var_36_71) == ("Start<a<b<c")
		_ = result_37_72
		message_38_73 := gopurs_runtime.ConcatString4("foldl - M7\x0aExpected: ", Data_Show_ShowStringImpl("Start<a<b<c"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_36_71))
		__local_var_39_74 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_73))
		_ = __local_var_39_74
		var __t77 gopurs_runtime.Value
		if (result_37_72) != (true) {
			__t77 = gopurs_runtime.Apply(__local_var_39_74, gopurs_runtime.Value{})
		} else {
			__t77 = Get_Data_Unit_unit()
		}
		_dollar___unused_40_76 := __t77
		_ = _dollar___unused_40_76
		__ffi_effect_arg_79 := message_38_73
		__ffi_effect_arg_80 := result_37_72
		_dollar___unused_40_75 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_79, __ffi_effect_arg_80)
		_ = _dollar___unused_40_75
		__local_var_41_81 := Call_Main_foldrStr__3382394260(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})
		result_42_82 := (__local_var_41_81) == ("Start")
		_ = result_42_82
		message_43_83 := gopurs_runtime.ConcatString4("foldr - M0\x0aExpected: ", Data_Show_ShowStringImpl("Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_41_81))
		__local_var_44_84 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_83))
		_ = __local_var_44_84
		var __t87 gopurs_runtime.Value
		if (result_42_82) != (true) {
			__t87 = gopurs_runtime.Apply(__local_var_44_84, gopurs_runtime.Value{})
		} else {
			__t87 = Get_Data_Unit_unit()
		}
		_dollar___unused_45_86 := __t87
		_ = _dollar___unused_45_86
		__ffi_effect_arg_89 := message_43_83
		__ffi_effect_arg_90 := result_42_82
		_dollar___unused_45_85 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_89, __ffi_effect_arg_90)
		_ = _dollar___unused_45_85
		__local_var_46_91 := Call_Main_foldrStr__358604661(gopurs_runtime.Value{})
		result_47_92 := (__local_var_46_91) == ("a>b>c>Start")
		_ = result_47_92
		message_48_93 := gopurs_runtime.ConcatString4("foldr - M1\x0aExpected: ", Data_Show_ShowStringImpl("a>b>c>Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_46_91))
		__local_var_49_94 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_93))
		_ = __local_var_49_94
		var __t97 gopurs_runtime.Value
		if (result_47_92) != (true) {
			__t97 = gopurs_runtime.Apply(__local_var_49_94, gopurs_runtime.Value{})
		} else {
			__t97 = Get_Data_Unit_unit()
		}
		_dollar___unused_50_96 := __t97
		_ = _dollar___unused_50_96
		__ffi_effect_arg_99 := message_48_93
		__ffi_effect_arg_100 := result_47_92
		_dollar___unused_50_95 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_99, __ffi_effect_arg_100)
		_ = _dollar___unused_50_95
		__local_var_51_101 := Call_Main_foldrStr__329977814(gopurs_runtime.Value{})
		result_52_102 := (__local_var_51_101) == ("Start")
		_ = result_52_102
		message_53_103 := gopurs_runtime.ConcatString4("foldr - M2\x0aExpected: ", Data_Show_ShowStringImpl("Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_51_101))
		__local_var_54_104 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_103))
		_ = __local_var_54_104
		var __t107 gopurs_runtime.Value
		if (result_52_102) != (true) {
			__t107 = gopurs_runtime.Apply(__local_var_54_104, gopurs_runtime.Value{})
		} else {
			__t107 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_106 := __t107
		_ = _dollar___unused_55_106
		__ffi_effect_arg_109 := message_53_103
		__ffi_effect_arg_110 := result_52_102
		_dollar___unused_55_105 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_109, __ffi_effect_arg_110)
		_ = _dollar___unused_55_105
		__local_var_56_111 := Call_Main_foldrStr__4182110391(gopurs_runtime.Value{})
		result_57_112 := (__local_var_56_111) == ("a>b>c>Start")
		_ = result_57_112
		message_58_113 := gopurs_runtime.ConcatString4("foldr - M3\x0aExpected: ", Data_Show_ShowStringImpl("a>b>c>Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_56_111))
		__local_var_59_114 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_113))
		_ = __local_var_59_114
		var __t117 gopurs_runtime.Value
		if (result_57_112) != (true) {
			__t117 = gopurs_runtime.Apply(__local_var_59_114, gopurs_runtime.Value{})
		} else {
			__t117 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_116 := __t117
		_ = _dollar___unused_60_116
		__ffi_effect_arg_119 := message_58_113
		__ffi_effect_arg_120 := result_57_112
		_dollar___unused_60_115 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_119, __ffi_effect_arg_120)
		_ = _dollar___unused_60_115
		__local_var_61_121 := Call_Main_foldrStr__4107757840(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))})
		result_62_122 := (__local_var_61_121) == ("a>b>c>Start")
		_ = result_62_122
		message_63_123 := gopurs_runtime.ConcatString4("foldr - M4\x0aExpected: ", Data_Show_ShowStringImpl("a>b>c>Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_61_121))
		__local_var_64_124 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_63_123))
		_ = __local_var_64_124
		var __t127 gopurs_runtime.Value
		if (result_62_122) != (true) {
			__t127 = gopurs_runtime.Apply(__local_var_64_124, gopurs_runtime.Value{})
		} else {
			__t127 = Get_Data_Unit_unit()
		}
		_dollar___unused_65_126 := __t127
		_ = _dollar___unused_65_126
		__ffi_effect_arg_129 := message_63_123
		__ffi_effect_arg_130 := result_62_122
		_dollar___unused_65_125 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_129, __ffi_effect_arg_130)
		_ = _dollar___unused_65_125
		__local_var_66_131 := Call_Main_foldrStr__1083968241(gopurs_runtime.Value{})
		result_67_132 := (__local_var_66_131) == ("a>b>c>Start")
		_ = result_67_132
		message_68_133 := gopurs_runtime.ConcatString4("foldr - M5\x0aExpected: ", Data_Show_ShowStringImpl("a>b>c>Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_66_131))
		__local_var_69_134 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_68_133))
		_ = __local_var_69_134
		var __t137 gopurs_runtime.Value
		if (result_67_132) != (true) {
			__t137 = gopurs_runtime.Apply(__local_var_69_134, gopurs_runtime.Value{})
		} else {
			__t137 = Get_Data_Unit_unit()
		}
		_dollar___unused_70_136 := __t137
		_ = _dollar___unused_70_136
		__ffi_effect_arg_139 := message_68_133
		__ffi_effect_arg_140 := result_67_132
		_dollar___unused_70_135 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_139, __ffi_effect_arg_140)
		_ = _dollar___unused_70_135
		__local_var_71_141 := Call_Main_foldrStr__1055341394(gopurs_runtime.Value{})
		result_72_142 := (__local_var_71_141) == ("a>b>c>a>b>c>a>b>c>Start")
		_ = result_72_142
		message_73_143 := gopurs_runtime.ConcatString4("foldr - M6\x0aExpected: ", Data_Show_ShowStringImpl("a>b>c>a>b>c>a>b>c>Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_71_141))
		__local_var_74_144 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_73_143))
		_ = __local_var_74_144
		var __t147 gopurs_runtime.Value
		if (result_72_142) != (true) {
			__t147 = gopurs_runtime.Apply(__local_var_74_144, gopurs_runtime.Value{})
		} else {
			__t147 = Get_Data_Unit_unit()
		}
		_dollar___unused_75_146 := __t147
		_ = _dollar___unused_75_146
		__ffi_effect_arg_149 := message_73_143
		__ffi_effect_arg_150 := result_72_142
		_dollar___unused_75_145 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_149, __ffi_effect_arg_150)
		_ = _dollar___unused_75_145
		__local_var_76_151 := Call_Main_foldrStr__612506675(gopurs_runtime.Value{})
		result_77_152 := (__local_var_76_151) == ("a>b>c>Start")
		_ = result_77_152
		message_78_153 := gopurs_runtime.ConcatString4("foldr - M7\x0aExpected: ", Data_Show_ShowStringImpl("a>b>c>Start"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_76_151))
		__local_var_79_154 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_78_153))
		_ = __local_var_79_154
		var __t157 gopurs_runtime.Value
		if (result_77_152) != (true) {
			__t157 = gopurs_runtime.Apply(__local_var_79_154, gopurs_runtime.Value{})
		} else {
			__t157 = Get_Data_Unit_unit()
		}
		_dollar___unused_80_156 := __t157
		_ = _dollar___unused_80_156
		__ffi_effect_arg_159 := message_78_153
		__ffi_effect_arg_160 := result_77_152
		_dollar___unused_80_155 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_159, __ffi_effect_arg_160)
		_ = _dollar___unused_80_155
		__local_var_81_161 := gopurs_runtime.Apply2(Get_Main___cached_dict_9(), gopurs_runtime.Func(func(x_81 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_81
		}), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}).StrVal()
		result_82_162 := (__local_var_81_161) == ("")
		_ = result_82_162
		message_83_163 := gopurs_runtime.ConcatString4("foldMap - M0\x0aExpected: ", Data_Show_ShowStringImpl(""), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_81_161))
		__local_var_84_164 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_83_163))
		_ = __local_var_84_164
		var __t167 gopurs_runtime.Value
		if (result_82_162) != (true) {
			__t167 = gopurs_runtime.Apply(__local_var_84_164, gopurs_runtime.Value{})
		} else {
			__t167 = Get_Data_Unit_unit()
		}
		_dollar___unused_85_166 := __t167
		_ = _dollar___unused_85_166
		__ffi_effect_arg_169 := message_83_163
		__ffi_effect_arg_170 := result_82_162
		_dollar___unused_85_165 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_169, __ffi_effect_arg_170)
		_ = _dollar___unused_85_165
		__local_var_86_171 := gopurs_runtime.Apply2(Get_Main___cached_dict_10(), gopurs_runtime.Func(func(x_86 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_86
		}), Get_Main_m1()).StrVal()
		result_87_172 := (__local_var_86_171) == ("abc")
		_ = result_87_172
		message_88_173 := gopurs_runtime.ConcatString4("foldMap - M1\x0aExpected: ", Data_Show_ShowStringImpl("abc"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_86_171))
		__local_var_89_174 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_88_173))
		_ = __local_var_89_174
		var __t177 gopurs_runtime.Value
		if (result_87_172) != (true) {
			__t177 = gopurs_runtime.Apply(__local_var_89_174, gopurs_runtime.Value{})
		} else {
			__t177 = Get_Data_Unit_unit()
		}
		_dollar___unused_90_176 := __t177
		_ = _dollar___unused_90_176
		__ffi_effect_arg_179 := message_88_173
		__ffi_effect_arg_180 := result_87_172
		_dollar___unused_90_175 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_179, __ffi_effect_arg_180)
		_ = _dollar___unused_90_175
		__local_var_91_181 := gopurs_runtime.Apply2(Get_Main___cached_dict_11(), gopurs_runtime.Func(func(x_91 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_91
		}), Get_Main_m2()).StrVal()
		result_92_182 := (__local_var_91_181) == ("")
		_ = result_92_182
		message_93_183 := gopurs_runtime.ConcatString4("foldMap - M2\x0aExpected: ", Data_Show_ShowStringImpl(""), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_91_181))
		__local_var_94_184 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_93_183))
		_ = __local_var_94_184
		var __t187 gopurs_runtime.Value
		if (result_92_182) != (true) {
			__t187 = gopurs_runtime.Apply(__local_var_94_184, gopurs_runtime.Value{})
		} else {
			__t187 = Get_Data_Unit_unit()
		}
		_dollar___unused_95_186 := __t187
		_ = _dollar___unused_95_186
		__ffi_effect_arg_189 := message_93_183
		__ffi_effect_arg_190 := result_92_182
		_dollar___unused_95_185 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_189, __ffi_effect_arg_190)
		_ = _dollar___unused_95_185
		__local_var_96_191 := gopurs_runtime.Apply2(Get_Main___cached_dict_12(), gopurs_runtime.Func(func(x_96 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_96
		}), Get_Main_m3()).StrVal()
		result_97_192 := (__local_var_96_191) == ("abc")
		_ = result_97_192
		message_98_193 := gopurs_runtime.ConcatString4("foldMap - M3\x0aExpected: ", Data_Show_ShowStringImpl("abc"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_96_191))
		__local_var_99_194 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_98_193))
		_ = __local_var_99_194
		var __t197 gopurs_runtime.Value
		if (result_97_192) != (true) {
			__t197 = gopurs_runtime.Apply(__local_var_99_194, gopurs_runtime.Value{})
		} else {
			__t197 = Get_Data_Unit_unit()
		}
		_dollar___unused_100_196 := __t197
		_ = _dollar___unused_100_196
		__ffi_effect_arg_199 := message_98_193
		__ffi_effect_arg_200 := result_97_192
		_dollar___unused_100_195 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_199, __ffi_effect_arg_200)
		_ = _dollar___unused_100_195
		__local_var_101_201 := gopurs_runtime.Apply2(Get_Main___cached_dict_13(), gopurs_runtime.Func(func(x_101 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_101
		}), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2827508889(Get_Main_recordValue()))}))}).StrVal()
		result_102_202 := (__local_var_101_201) == ("abc")
		_ = result_102_202
		message_103_203 := gopurs_runtime.ConcatString4("foldMap - M4\x0aExpected: ", Data_Show_ShowStringImpl("abc"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_101_201))
		__local_var_104_204 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_103_203))
		_ = __local_var_104_204
		var __t207 gopurs_runtime.Value
		if (result_102_202) != (true) {
			__t207 = gopurs_runtime.Apply(__local_var_104_204, gopurs_runtime.Value{})
		} else {
			__t207 = Get_Data_Unit_unit()
		}
		_dollar___unused_105_206 := __t207
		_ = _dollar___unused_105_206
		__ffi_effect_arg_209 := message_103_203
		__ffi_effect_arg_210 := result_102_202
		_dollar___unused_105_205 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_209, __ffi_effect_arg_210)
		_ = _dollar___unused_105_205
		__local_var_106_211 := gopurs_runtime.Apply2(Get_Main___cached_dict_14(), gopurs_runtime.Func(func(x_106 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_106
		}), Get_Main_m5()).StrVal()
		result_107_212 := (__local_var_106_211) == ("abc")
		_ = result_107_212
		message_108_213 := gopurs_runtime.ConcatString4("foldMap - M5\x0aExpected: ", Data_Show_ShowStringImpl("abc"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_106_211))
		__local_var_109_214 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_108_213))
		_ = __local_var_109_214
		var __t217 gopurs_runtime.Value
		if (result_107_212) != (true) {
			__t217 = gopurs_runtime.Apply(__local_var_109_214, gopurs_runtime.Value{})
		} else {
			__t217 = Get_Data_Unit_unit()
		}
		_dollar___unused_110_216 := __t217
		_ = _dollar___unused_110_216
		__ffi_effect_arg_219 := message_108_213
		__ffi_effect_arg_220 := result_107_212
		_dollar___unused_110_215 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_219, __ffi_effect_arg_220)
		_ = _dollar___unused_110_215
		__local_var_111_221 := gopurs_runtime.Apply2(Get_Main___cached_dict_15(), gopurs_runtime.Func(func(x_111 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_111
		}), Get_Main_m6()).StrVal()
		result_112_222 := (__local_var_111_221) == ("abcabcabc")
		_ = result_112_222
		message_113_223 := gopurs_runtime.ConcatString4("foldMap - M6\x0aExpected: ", Data_Show_ShowStringImpl("abcabcabc"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_111_221))
		__local_var_114_224 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_113_223))
		_ = __local_var_114_224
		var __t227 gopurs_runtime.Value
		if (result_112_222) != (true) {
			__t227 = gopurs_runtime.Apply(__local_var_114_224, gopurs_runtime.Value{})
		} else {
			__t227 = Get_Data_Unit_unit()
		}
		_dollar___unused_115_226 := __t227
		_ = _dollar___unused_115_226
		__ffi_effect_arg_229 := message_113_223
		__ffi_effect_arg_230 := result_112_222
		_dollar___unused_115_225 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_229, __ffi_effect_arg_230)
		_ = _dollar___unused_115_225
		__local_var_116_231 := gopurs_runtime.Apply2(Get_Main___cached_dict_16(), gopurs_runtime.Func(func(x_116 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_116
		}), Get_Main_m7()).StrVal()
		result_117_232 := (__local_var_116_231) == ("abc")
		_ = result_117_232
		message_118_233 := gopurs_runtime.ConcatString4("foldMap - M7\x0aExpected: ", Data_Show_ShowStringImpl("abc"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_116_231))
		__local_var_119_234 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_118_233))
		_ = __local_var_119_234
		var __t237 gopurs_runtime.Value
		if (result_117_232) != (true) {
			__t237 = gopurs_runtime.Apply(__local_var_119_234, gopurs_runtime.Value{})
		} else {
			__t237 = Get_Data_Unit_unit()
		}
		_dollar___unused_120_236 := __t237
		_ = _dollar___unused_120_236
		__ffi_effect_arg_239 := message_118_233
		__ffi_effect_arg_240 := result_117_232
		_dollar___unused_120_235 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_239, __ffi_effect_arg_240)
		_ = _dollar___unused_120_235
		__ffi_effect_arg_242 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_242)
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
					__native_fn_16 := func(v1_6 GRec_Main_1408298119) gopurs_runtime.Value {
						var Semigroup0_7_14 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_1, "Semigroup0"), gopurs_runtime.Value{}))
						_ = Semigroup0_7_14
						return gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply(f_4, v1_6.P_nested.P_a), gopurs_runtime.Apply2(Semigroup0_3_1.V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, f_4, v1_6.P_nested.P_fa), func() gopurs_runtime.Value {
							arr_val_fr_15 := v1_6.P_nested.P_zArrayA
							_ = arr_val_fr_15
							res_go_fr_15 := gopurs_runtime.RecordGet(dictMonoid_1, "mempty")
							arr_go_fr_15 := arr_val_fr_15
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
					}
					return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_6 gopurs_runtime.Value) gopurs_runtime.Value {
						return __native_fn_16(func() struct {
							P_nested struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							}
						} {
							orig := v1_6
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
						}())
					}), __native_fn_16)), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_5.UnsafePtr).V0)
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
				arrayIntrinsic_arg_18 := f_1
				arrayIntrinsic_arg_19 := gopurs_runtime.Apply2(f_1, z_2, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
				arrayIntrinsic_arg_20 := gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1)
				return func() gopurs_runtime.Value {
					arr_val_foldlArray3 := arrayIntrinsic_arg_20
					res_go_foldlArray3 := arrayIntrinsic_arg_19
					arr_go_foldlArray3 := gopurs_runtime.ArrayValues(arr_val_foldlArray3)
					_ = arr_go_foldlArray3
					for _, v_foldlArray3 := range arr_go_foldlArray3 {
						res_go_foldlArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_18, res_go_foldlArray3, v_foldlArray3)
					}
					return res_go_foldlArray3
				}()
			case 2727978561:
				return z_2
			case 1830062304:
				return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, z_2, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
			case 3190619783:
				arrayIntrinsic_arg_21 := f_1
				arrayIntrinsic_arg_22 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, z_2, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_a), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_fa)
				arrayIntrinsic_arg_23 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_zArrayA)
				return func() gopurs_runtime.Value {
					arr_val_foldlArray3 := arrayIntrinsic_arg_23
					res_go_foldlArray3 := arrayIntrinsic_arg_22
					arr_go_foldlArray3 := gopurs_runtime.ArrayValues(arr_val_foldlArray3)
					_ = arr_go_foldlArray3
					for _, v_foldlArray3 := range arr_go_foldlArray3 {
						res_go_foldlArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_21, res_go_foldlArray3, v_foldlArray3)
					}
					return res_go_foldlArray3
				}()
			case 108241190:
				arrayIntrinsic_arg_24 := f_1
				arrayIntrinsic_arg_25 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, z_2, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_a), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_fa)
				arrayIntrinsic_arg_26 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_zArrayA)
				return func() gopurs_runtime.Value {
					arr_val_foldlArray3 := arrayIntrinsic_arg_26
					res_go_foldlArray3 := arrayIntrinsic_arg_25
					arr_go_foldlArray3 := gopurs_runtime.ArrayValues(arr_val_foldlArray3)
					_ = arr_go_foldlArray3
					for _, v_foldlArray3 := range arr_go_foldlArray3 {
						res_go_foldlArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_24, res_go_foldlArray3, v_foldlArray3)
					}
					return res_go_foldlArray3
				}()
			case 2066233029:
				arrayIntrinsic_arg_27 := f_1
				arrayIntrinsic_arg_28 := f_1
				arrayIntrinsic_arg_29 := f_1
				arrayIntrinsic_arg_30 := gopurs_runtime.Apply2(f_1, z_2, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1)
				arrayIntrinsic_arg_31 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V3)
				arrayIntrinsic_arg_32 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, func() gopurs_runtime.Value {
					arr_val_foldlArray10 := arrayIntrinsic_arg_31
					res_go_foldlArray10 := arrayIntrinsic_arg_30
					arr_go_foldlArray10 := gopurs_runtime.ArrayValues(arr_val_foldlArray10)
					_ = arr_go_foldlArray10
					for _, v_foldlArray10 := range arr_go_foldlArray10 {
						res_go_foldlArray10 = gopurs_runtime.Apply2(arrayIntrinsic_arg_29, res_go_foldlArray10, v_foldlArray10)
					}
					return res_go_foldlArray10
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V4), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_a), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_fa)
				arrayIntrinsic_arg_33 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_zArrayA)
				arrayIntrinsic_arg_34 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, func() gopurs_runtime.Value {
					arr_val_foldlArray6 := arrayIntrinsic_arg_33
					res_go_foldlArray6 := arrayIntrinsic_arg_32
					arr_go_foldlArray6 := gopurs_runtime.ArrayValues(arr_val_foldlArray6)
					_ = arr_go_foldlArray6
					for _, v_foldlArray6 := range arr_go_foldlArray6 {
						res_go_foldlArray6 = gopurs_runtime.Apply2(arrayIntrinsic_arg_28, res_go_foldlArray6, v_foldlArray6)
					}
					return res_go_foldlArray6
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_a), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_fa)
				arrayIntrinsic_arg_35 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_zArrayA)
				return func() gopurs_runtime.Value {
					arr_val_foldlArray3 := arrayIntrinsic_arg_35
					res_go_foldlArray3 := arrayIntrinsic_arg_34
					arr_go_foldlArray3 := gopurs_runtime.ArrayValues(arr_val_foldlArray3)
					_ = arr_go_foldlArray3
					for _, v_foldlArray3 := range arr_go_foldlArray3 {
						res_go_foldlArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_27, res_go_foldlArray3, v_foldlArray3)
					}
					return res_go_foldlArray3
				}()
			case 1168316772:
				__native_fn_39 := func(v1_4 gopurs_runtime.Value, v2_5 GRec_Main_1408298119) gopurs_runtime.Value {
					arrayIntrinsic_arg_36 := f_1
					arrayIntrinsic_arg_37 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), f_1, gopurs_runtime.Apply2(f_1, v1_4, v2_5.P_nested.P_a), v2_5.P_nested.P_fa)
					arrayIntrinsic_arg_38 := gopurs_runtime.Array(v2_5.P_nested.P_zArrayA)
					return func() gopurs_runtime.Value {
						arr_val_foldlArray6 := arrayIntrinsic_arg_38
						res_go_foldlArray6 := arrayIntrinsic_arg_37
						arr_go_foldlArray6 := gopurs_runtime.ArrayValues(arr_val_foldlArray6)
						_ = arr_go_foldlArray6
						for _, v_foldlArray6 := range arr_go_foldlArray6 {
							res_go_foldlArray6 = gopurs_runtime.Apply2(arrayIntrinsic_arg_36, res_go_foldlArray6, v_foldlArray6)
						}
						return res_go_foldlArray6
					}()
				}
				return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(v1_4 gopurs_runtime.Value, v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
					return __native_fn_39(v1_4, func() struct {
						P_nested struct {
							P_a           gopurs_runtime.Value
							P_arrayIgnore []int64
							P_fIgnore     gopurs_runtime.Value
							P_fa          gopurs_runtime.Value
							P_ignore      int64
							P_zArrayA     []gopurs_runtime.Value
						}
					} {
						orig := v2_5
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
					}())
				}), __native_fn_39)), z_2, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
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
				arrayIntrinsic_arg_41 := f_1
				arrayIntrinsic_arg_42 := z_2
				arrayIntrinsic_arg_43 := gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1)
				return gopurs_runtime.Apply2(f_1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0, func() gopurs_runtime.Value {
					arr_val_foldrArray4 := arrayIntrinsic_arg_43
					res_go_foldrArray4 := arrayIntrinsic_arg_42
					arr_go_foldrArray4 := gopurs_runtime.ArrayValues(arr_val_foldrArray4)
					_ = arr_go_foldrArray4
					for i_foldrArray4 := len(arr_go_foldrArray4) - 1; i_foldrArray4 >= 0; i_foldrArray4-- {
						res_go_foldrArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_41, arr_go_foldrArray4[i_foldrArray4], res_go_foldrArray4)
					}
					return res_go_foldrArray4
				}())
			case 2727978561:
				return z_2
			case 1830062304:
				return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, z_2, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)
			case 3190619783:
				arrayIntrinsic_arg_44 := f_1
				arrayIntrinsic_arg_45 := z_2
				arrayIntrinsic_arg_46 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_zArrayA)
				return gopurs_runtime.Apply2(f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray5 := arrayIntrinsic_arg_46
					res_go_foldrArray5 := arrayIntrinsic_arg_45
					arr_go_foldrArray5 := gopurs_runtime.ArrayValues(arr_val_foldrArray5)
					_ = arr_go_foldrArray5
					for i_foldrArray5 := len(arr_go_foldrArray5) - 1; i_foldrArray5 >= 0; i_foldrArray5-- {
						res_go_foldrArray5 = gopurs_runtime.Apply2(arrayIntrinsic_arg_44, arr_go_foldrArray5[i_foldrArray5], res_go_foldrArray5)
					}
					return res_go_foldrArray5
				}(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_fa))
			case 108241190:
				arrayIntrinsic_arg_47 := f_1
				arrayIntrinsic_arg_48 := z_2
				arrayIntrinsic_arg_49 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_zArrayA)
				return gopurs_runtime.Apply2(f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray5 := arrayIntrinsic_arg_49
					res_go_foldrArray5 := arrayIntrinsic_arg_48
					arr_go_foldrArray5 := gopurs_runtime.ArrayValues(arr_val_foldrArray5)
					_ = arr_go_foldrArray5
					for i_foldrArray5 := len(arr_go_foldrArray5) - 1; i_foldrArray5 >= 0; i_foldrArray5-- {
						res_go_foldrArray5 = gopurs_runtime.Apply2(arrayIntrinsic_arg_47, arr_go_foldrArray5[i_foldrArray5], res_go_foldrArray5)
					}
					return res_go_foldrArray5
				}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested.P_fa))
			case 2066233029:
				arrayIntrinsic_arg_50 := f_1
				arrayIntrinsic_arg_51 := f_1
				arrayIntrinsic_arg_52 := f_1
				arrayIntrinsic_arg_53 := z_2
				arrayIntrinsic_arg_54 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_zArrayA)
				arrayIntrinsic_arg_55 := gopurs_runtime.Apply2(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray11 := arrayIntrinsic_arg_54
					res_go_foldrArray11 := arrayIntrinsic_arg_53
					arr_go_foldrArray11 := gopurs_runtime.ArrayValues(arr_val_foldrArray11)
					_ = arr_go_foldrArray11
					for i_foldrArray11 := len(arr_go_foldrArray11) - 1; i_foldrArray11 >= 0; i_foldrArray11-- {
						res_go_foldrArray11 = gopurs_runtime.Apply2(arrayIntrinsic_arg_52, arr_go_foldrArray11[i_foldrArray11], res_go_foldrArray11)
					}
					return res_go_foldrArray11
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V7.P_nested.P_fa))
				arrayIntrinsic_arg_56 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_zArrayA)
				arrayIntrinsic_arg_57 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, gopurs_runtime.Apply2(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray8 := arrayIntrinsic_arg_56
					res_go_foldrArray8 := arrayIntrinsic_arg_55
					arr_go_foldrArray8 := gopurs_runtime.ArrayValues(arr_val_foldrArray8)
					_ = arr_go_foldrArray8
					for i_foldrArray8 := len(arr_go_foldrArray8) - 1; i_foldrArray8 >= 0; i_foldrArray8-- {
						res_go_foldrArray8 = gopurs_runtime.Apply2(arrayIntrinsic_arg_51, arr_go_foldrArray8[i_foldrArray8], res_go_foldrArray8)
					}
					return res_go_foldrArray8
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V6.P_fa)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V4)
				arrayIntrinsic_arg_58 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V3)
				return gopurs_runtime.Apply2(f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1, func() gopurs_runtime.Value {
					arr_val_foldrArray4 := arrayIntrinsic_arg_58
					res_go_foldrArray4 := arrayIntrinsic_arg_57
					arr_go_foldrArray4 := gopurs_runtime.ArrayValues(arr_val_foldrArray4)
					_ = arr_go_foldrArray4
					for i_foldrArray4 := len(arr_go_foldrArray4) - 1; i_foldrArray4 >= 0; i_foldrArray4-- {
						res_go_foldrArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_50, arr_go_foldrArray4[i_foldrArray4], res_go_foldrArray4)
					}
					return res_go_foldrArray4
				}())
			case 1168316772:
				__native_fn_63 := func(v1_4 GRec_Main_1408298119, v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
					arrayIntrinsic_arg_60 := f_1
					arrayIntrinsic_arg_61 := v2_5
					arrayIntrinsic_arg_62 := gopurs_runtime.Array(v1_4.P_nested.P_zArrayA)
					return gopurs_runtime.Apply2(f_1, v1_4.P_nested.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), f_1, func() gopurs_runtime.Value {
						arr_val_foldrArray9 := arrayIntrinsic_arg_62
						res_go_foldrArray9 := arrayIntrinsic_arg_61
						arr_go_foldrArray9 := gopurs_runtime.ArrayValues(arr_val_foldrArray9)
						_ = arr_go_foldrArray9
						for i_foldrArray9 := len(arr_go_foldrArray9) - 1; i_foldrArray9 >= 0; i_foldrArray9-- {
							res_go_foldrArray9 = gopurs_runtime.Apply2(arrayIntrinsic_arg_60, arr_go_foldrArray9[i_foldrArray9], res_go_foldrArray9)
						}
						return res_go_foldrArray9
					}(), v1_4.P_nested.P_fa))
				}
				__local_var_4_59 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(v1_4 gopurs_runtime.Value, v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
					return __native_fn_63(func() struct {
						P_nested struct {
							P_a           gopurs_runtime.Value
							P_arrayIgnore []int64
							P_fIgnore     gopurs_runtime.Value
							P_fa          gopurs_runtime.Value
							P_ignore      int64
							P_zArrayA     []gopurs_runtime.Value
						}
					} {
						orig := v1_4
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
					}(), v2_5)
				}), __native_fn_63))
				return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), gopurs_runtime.Func2(func(b_5 gopurs_runtime.Value, a_6 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply2(__local_var_4_59, a_6, b_5)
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
