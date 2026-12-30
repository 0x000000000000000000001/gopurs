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

type GRec_Main_419578083 = struct {
	P_nested GRec_Main_2827508889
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

func Get_Main_M2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal}))}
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

func Get_Main_derived_Foldable_42() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Foldable_42)
}

func Get_Main_derived_Functor_41() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Functor_41)
}

func Get_Main_derived_Traversable_43() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Traversable_43)
}

var cache_Main_m1 gopurs_runtime.Value
var once_Main_m1 sync.Once

func Get_Main_m1() gopurs_runtime.Value {
	once_Main_m1.Do(func() {
		cache_Main_m1 = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("a", 1), func(_ca_src []string) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
			}
			return _ca_out
		}([]string{"b", "c"})}))}
	})
	return cache_Main_m1
}

var cache_Main_m3 gopurs_runtime.Value
var once_Main_m3 sync.Once

func Get_Main_m3() gopurs_runtime.Value {
	once_Main_m3.Do(func() {
		cache_Main_m3 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray([]string{"a", "b", "c"})}))}
	})
	return cache_Main_m3
}

var cache_Main_recordValue gopurs_runtime.Value
var once_Main_recordValue sync.Once

func Get_Main_recordValue() gopurs_runtime.Value {
	once_Main_recordValue.Do(func() {
		cache_Main_recordValue = BoxRec_Main_2827508889(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})
	})
	return cache_Main_recordValue
}

var cache_Main_m5 gopurs_runtime.Value
var once_Main_m5 sync.Once

func Get_Main_m5() gopurs_runtime.Value {
	once_Main_m5.Do(func() {
		cache_Main_m5 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1408298119{func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, func(_ca_src []string) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})}}))}
	})
	return cache_Main_m5
}

var cache_Main_m6 gopurs_runtime.Value
var once_Main_m6 sync.Once

func Get_Main_m6() gopurs_runtime.Value {
	once_Main_m6.Do(func() {
		cache_Main_m6 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(1), gopurs_runtime.StrWithCodeUnits("a", 1), []int64{}, func(_ca_src []string) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
			}
			return _ca_out
		}([]string{"b"}), gopurs_runtime.StringArray([]string{"c"}), gopurs_runtime.IntArray([]int64{}), func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, func(_ca_src []string) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}}), GRec_Main_1408298119{func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, func(_ca_src []string) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})}}))}
	})
	return cache_Main_m6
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

var cache_Main_m1_prime_ gopurs_runtime.Value
var once_Main_m1_prime_ sync.Once

func Get_Main_m1_prime_() gopurs_runtime.Value {
	once_Main_m1_prime_.Do(func() {
		cache_Main_m1_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray([]string{"a"}), func(_ca_src [][]string) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.StringArray(_ca_v)
			}
			return _ca_out
		}([][]string{[]string{"b"}, []string{"c"}})}))}
	})
	return cache_Main_m1_prime_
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

var cache_Main_recordValue_prime_ gopurs_runtime.Value
var once_Main_recordValue_prime_ sync.Once

func Get_Main_recordValue_prime_() gopurs_runtime.Value {
	once_Main_recordValue_prime_.Do(func() {
		cache_Main_recordValue_prime_ = BoxRec_Main_2023679871(Get_Main_recordValue_prime____nat())
	})
	return cache_Main_recordValue_prime_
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
			}(), record.P_ignore, func(_ca_src [][]string) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.StringArray(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(Get_Main_recordValue_prime____nat())}}))}
	})
	return cache_Main_m5_prime_
}

var cache_Main_m6_prime_ gopurs_runtime.Value
var once_Main_m6_prime_ sync.Once

func Get_Main_m6_prime_() gopurs_runtime.Value {
	once_Main_m6_prime_.Do(func() {
		cache_Main_m6_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(1), gopurs_runtime.StringArray([]string{"a"}), []int64{}, func(_ca_src [][]string) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.StringArray(_ca_v)
			}
			return _ca_out
		}([][]string{[]string{"b"}}), func() gopurs_runtime.Value {
			arr := [][]string{[]string{"c"}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.StringArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}(), gopurs_runtime.IntArray([]int64{}), func(record GRec_Main_2023679871) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.StringArray(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), func() gopurs_runtime.Value {
				arr := record.P_fa
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}(), record.P_ignore, func(_ca_src [][]string) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.StringArray(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(Get_Main_recordValue_prime____nat()), GRec_Main_1408298119{func(record GRec_Main_2023679871) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.StringArray(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), func() gopurs_runtime.Value {
				arr := record.P_fa
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}(), record.P_ignore, func(_ca_src [][]string) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.StringArray(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(Get_Main_recordValue_prime____nat())}}))}
	})
	return cache_Main_m6_prime_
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
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2023679871(orig.P_nested))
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

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "traverse - m0"
		_ = __ffi_effect_arg_1
		var __local_var_0_2 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
		_ = __local_var_0_2
		var _dollar_cse_34_1_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
		_ = _dollar_cse_34_1_3
		__local_var_2_4 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_2_4
		__local_var_3_5 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_3_5
		var __local_var_4_6 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = __local_var_4_6
		__ffi_effect_arg_22 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_6 gopurs_runtime.Value, _dollar_y_7 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t21 gopurs_runtime.Value
			if _dollar_x_6.Type == 9 {
				switch _dollar_x_6.IntVal {
				case 3852365315:
					__t21 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 3852365315))
					goto end_branch_21
				case 769986722:
					__t21 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_1_3.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_21
				case 2727978561:
					__t21 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0)))
					goto end_branch_21
				case 1830062304:
					var __t_and_10 bool = false
					if _dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 1830062304 {
						arrayEq_arg_8 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0
						_ = arrayEq_arg_8
						arrayEq_arg_9 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0
						_ = arrayEq_arg_9
						__t_and_10 = func() bool {
							arrayEq_leftValue := arrayEq_arg_8
							arrayEq_rightValue := arrayEq_arg_9
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t21 = gopurs_runtime.Bool(__t_and_10)
					goto end_branch_21
				case 3190619783:
					__t21 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 3190619783) && (Call_Main___gopurs_lifted_0(__local_var_2_4, __local_var_3_5, __local_var_4_6, _dollar_cse_34_1_3, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0))))
					goto end_branch_21
				case 108241190:
					__t21 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 108241190) && (Call_Main___gopurs_lifted_0(__local_var_2_4, __local_var_3_5, __local_var_4_6, _dollar_cse_34_1_3, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0.P_nested))))
					goto end_branch_21
				case 2066233029:
					var __t_and_20 bool = false
					if _dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 2066233029 {
						var __t_and_13 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_11 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V2
							_ = arrayEq_arg_11
							arrayEq_arg_12 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V2
							_ = arrayEq_arg_12
							__t_and_13 = func() bool {
								arrayEq_leftValue := arrayEq_arg_11
								arrayEq_rightValue := arrayEq_arg_12
								arrayEq_left_13 := arrayEq_leftValue
								_ = arrayEq_left_13
								arrayEq_right_13 := arrayEq_rightValue
								_ = arrayEq_right_13
								return gopurs_runtime.EqualIntArray(arrayEq_left_13, arrayEq_right_13)
								return true
							}()
						}
						var __t_and_16 bool = false
						if (__t_and_13) && ((gopurs_runtime.Apply2(_dollar_cse_34_1_3.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_14 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V4
							_ = arrayEq_arg_14
							arrayEq_arg_15 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V4
							_ = arrayEq_arg_15
							__t_and_16 = func() bool {
								arrayEq_leftValue := arrayEq_arg_14
								arrayEq_rightValue := arrayEq_arg_15
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_19 bool = false
						if __t_and_16 {
							arrayEq_arg_17 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V5
							_ = arrayEq_arg_17
							arrayEq_arg_18 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V5
							_ = arrayEq_arg_18
							__t_and_19 = func() bool {
								arrayEq_leftValue := arrayEq_arg_17
								arrayEq_rightValue := arrayEq_arg_18
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_20 = ((__t_and_19) && (Call_Main___gopurs_lifted_0(__local_var_2_4, __local_var_3_5, __local_var_4_6, _dollar_cse_34_1_3, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_0(__local_var_2_4, __local_var_3_5, __local_var_4_6, _dollar_cse_34_1_3, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V7.P_nested)))
					}
					__t21 = gopurs_runtime.Bool(__t_and_20)
					goto end_branch_21
				}
			}
			{
				__t21 = gopurs_runtime.Bool((_dollar_x_6.Type == 9 && _dollar_x_6.IntVal == 1168316772) && ((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_0_2.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_21:
			return __t21
		})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_4(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_22)
		__ffi_effect_arg_24 := "traverse - m1"
		_ = __ffi_effect_arg_24
		var __local_var_2_25 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_5()))
		_ = __local_var_2_25
		var _dollar_cse_34_3_26 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_6()))
		_ = _dollar_cse_34_3_26
		__local_var_4_27 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_4_27
		__local_var_5_28 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_5_28
		var __local_var_6_29 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_7()))
		_ = __local_var_6_29
		__ffi_effect_arg_45 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_8 gopurs_runtime.Value, _dollar_y_9 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t44 gopurs_runtime.Value
			if _dollar_x_8.Type == 9 {
				switch _dollar_x_8.IntVal {
				case 3852365315:
					__t44 = gopurs_runtime.Bool((_dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 3852365315))
					goto end_branch_44
				case 769986722:
					__t44 = gopurs_runtime.Bool((_dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_3_26.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_44
				case 2727978561:
					__t44 = gopurs_runtime.Bool((_dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0)))
					goto end_branch_44
				case 1830062304:
					var __t_and_33 bool = false
					if _dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 1830062304 {
						arrayEq_arg_31 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0
						_ = arrayEq_arg_31
						arrayEq_arg_32 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0
						_ = arrayEq_arg_32
						__t_and_33 = func() bool {
							arrayEq_leftValue := arrayEq_arg_31
							arrayEq_rightValue := arrayEq_arg_32
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t44 = gopurs_runtime.Bool(__t_and_33)
					goto end_branch_44
				case 3190619783:
					__t44 = gopurs_runtime.Bool((_dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 3190619783) && (Call_Main___gopurs_lifted_1(__local_var_4_27, __local_var_5_28, __local_var_6_29, _dollar_cse_34_3_26, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0))))
					goto end_branch_44
				case 108241190:
					__t44 = gopurs_runtime.Bool((_dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 108241190) && (Call_Main___gopurs_lifted_1(__local_var_4_27, __local_var_5_28, __local_var_6_29, _dollar_cse_34_3_26, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0.P_nested))))
					goto end_branch_44
				case 2066233029:
					var __t_and_43 bool = false
					if _dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 2066233029 {
						var __t_and_36 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_34 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V2
							_ = arrayEq_arg_34
							arrayEq_arg_35 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V2
							_ = arrayEq_arg_35
							__t_and_36 = func() bool {
								arrayEq_leftValue := arrayEq_arg_34
								arrayEq_rightValue := arrayEq_arg_35
								arrayEq_left_36 := arrayEq_leftValue
								_ = arrayEq_left_36
								arrayEq_right_36 := arrayEq_rightValue
								_ = arrayEq_right_36
								return gopurs_runtime.EqualIntArray(arrayEq_left_36, arrayEq_right_36)
								return true
							}()
						}
						var __t_and_39 bool = false
						if (__t_and_36) && ((gopurs_runtime.Apply2(_dollar_cse_34_3_26.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_37 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V4
							_ = arrayEq_arg_37
							arrayEq_arg_38 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V4
							_ = arrayEq_arg_38
							__t_and_39 = func() bool {
								arrayEq_leftValue := arrayEq_arg_37
								arrayEq_rightValue := arrayEq_arg_38
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_42 bool = false
						if __t_and_39 {
							arrayEq_arg_40 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V5
							_ = arrayEq_arg_40
							arrayEq_arg_41 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V5
							_ = arrayEq_arg_41
							__t_and_42 = func() bool {
								arrayEq_leftValue := arrayEq_arg_40
								arrayEq_rightValue := arrayEq_arg_41
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_43 = ((__t_and_42) && (Call_Main___gopurs_lifted_1(__local_var_4_27, __local_var_5_28, __local_var_6_29, _dollar_cse_34_3_26, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_1(__local_var_4_27, __local_var_5_28, __local_var_6_29, _dollar_cse_34_3_26, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V7.P_nested)))
					}
					__t44 = gopurs_runtime.Bool(__t_and_43)
					goto end_branch_44
				}
			}
			{
				__t44 = gopurs_runtime.Bool((_dollar_x_8.Type == 9 && _dollar_x_8.IntVal == 1168316772) && ((_dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_2_25.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_44:
			return __t44
		})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_9(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m1()), gopurs_runtime.Array1(Get_Main_m1())).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_24, __ffi_effect_arg_45)
		__ffi_effect_arg_47 := "traverse - m2"
		_ = __ffi_effect_arg_47
		var __local_var_3_48 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_10()))
		_ = __local_var_3_48
		var _dollar_cse_34_4_49 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_11()))
		_ = _dollar_cse_34_4_49
		__local_var_5_50 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_5_50
		__local_var_6_51 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_6_51
		var __local_var_7_52 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_12()))
		_ = __local_var_7_52
		__ffi_effect_arg_68 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_9 gopurs_runtime.Value, _dollar_y_10 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t67 gopurs_runtime.Value
			if _dollar_x_9.Type == 9 {
				switch _dollar_x_9.IntVal {
				case 3852365315:
					__t67 = gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 3852365315))
					goto end_branch_67
				case 769986722:
					__t67 = gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_4_49.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_67
				case 2727978561:
					__t67 = gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0)))
					goto end_branch_67
				case 1830062304:
					var __t_and_56 bool = false
					if _dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 1830062304 {
						arrayEq_arg_54 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0
						_ = arrayEq_arg_54
						arrayEq_arg_55 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0
						_ = arrayEq_arg_55
						__t_and_56 = func() bool {
							arrayEq_leftValue := arrayEq_arg_54
							arrayEq_rightValue := arrayEq_arg_55
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t67 = gopurs_runtime.Bool(__t_and_56)
					goto end_branch_67
				case 3190619783:
					__t67 = gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 3190619783) && (Call_Main___gopurs_lifted_2(__local_var_5_50, __local_var_6_51, __local_var_7_52, _dollar_cse_34_4_49, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0))))
					goto end_branch_67
				case 108241190:
					__t67 = gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 108241190) && (Call_Main___gopurs_lifted_2(__local_var_5_50, __local_var_6_51, __local_var_7_52, _dollar_cse_34_4_49, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0.P_nested))))
					goto end_branch_67
				case 2066233029:
					var __t_and_66 bool = false
					if _dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 2066233029 {
						var __t_and_59 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_57 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V2
							_ = arrayEq_arg_57
							arrayEq_arg_58 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V2
							_ = arrayEq_arg_58
							__t_and_59 = func() bool {
								arrayEq_leftValue := arrayEq_arg_57
								arrayEq_rightValue := arrayEq_arg_58
								arrayEq_left_59 := arrayEq_leftValue
								_ = arrayEq_left_59
								arrayEq_right_59 := arrayEq_rightValue
								_ = arrayEq_right_59
								return gopurs_runtime.EqualIntArray(arrayEq_left_59, arrayEq_right_59)
								return true
							}()
						}
						var __t_and_62 bool = false
						if (__t_and_59) && ((gopurs_runtime.Apply2(_dollar_cse_34_4_49.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_60 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V4
							_ = arrayEq_arg_60
							arrayEq_arg_61 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V4
							_ = arrayEq_arg_61
							__t_and_62 = func() bool {
								arrayEq_leftValue := arrayEq_arg_60
								arrayEq_rightValue := arrayEq_arg_61
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_65 bool = false
						if __t_and_62 {
							arrayEq_arg_63 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V5
							_ = arrayEq_arg_63
							arrayEq_arg_64 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V5
							_ = arrayEq_arg_64
							__t_and_65 = func() bool {
								arrayEq_leftValue := arrayEq_arg_63
								arrayEq_rightValue := arrayEq_arg_64
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_66 = ((__t_and_65) && (Call_Main___gopurs_lifted_2(__local_var_5_50, __local_var_6_51, __local_var_7_52, _dollar_cse_34_4_49, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_2(__local_var_5_50, __local_var_6_51, __local_var_7_52, _dollar_cse_34_4_49, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V7.P_nested)))
					}
					__t67 = gopurs_runtime.Bool(__t_and_66)
					goto end_branch_67
				}
			}
			{
				__t67 = gopurs_runtime.Bool((_dollar_x_9.Type == 9 && _dollar_x_9.IntVal == 1168316772) && ((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_3_48.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_67:
			return __t67
		})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_14(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))})).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_47, __ffi_effect_arg_68)
		__ffi_effect_arg_70 := "traverse - m3"
		_ = __ffi_effect_arg_70
		var __local_var_4_71 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_15()))
		_ = __local_var_4_71
		var _dollar_cse_34_5_72 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_16()))
		_ = _dollar_cse_34_5_72
		__local_var_6_73 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_6_73
		__local_var_7_74 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_7_74
		var __local_var_8_75 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_17()))
		_ = __local_var_8_75
		__ffi_effect_arg_91 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_10 gopurs_runtime.Value, _dollar_y_11 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t90 gopurs_runtime.Value
			if _dollar_x_10.Type == 9 {
				switch _dollar_x_10.IntVal {
				case 3852365315:
					__t90 = gopurs_runtime.Bool((_dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 3852365315))
					goto end_branch_90
				case 769986722:
					__t90 = gopurs_runtime.Bool((_dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_5_72.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_90
				case 2727978561:
					__t90 = gopurs_runtime.Bool((_dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0)))
					goto end_branch_90
				case 1830062304:
					var __t_and_79 bool = false
					if _dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 1830062304 {
						arrayEq_arg_77 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0
						_ = arrayEq_arg_77
						arrayEq_arg_78 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0
						_ = arrayEq_arg_78
						__t_and_79 = func() bool {
							arrayEq_leftValue := arrayEq_arg_77
							arrayEq_rightValue := arrayEq_arg_78
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t90 = gopurs_runtime.Bool(__t_and_79)
					goto end_branch_90
				case 3190619783:
					__t90 = gopurs_runtime.Bool((_dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 3190619783) && (Call_Main___gopurs_lifted_3(__local_var_6_73, __local_var_7_74, __local_var_8_75, _dollar_cse_34_5_72, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0))))
					goto end_branch_90
				case 108241190:
					__t90 = gopurs_runtime.Bool((_dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 108241190) && (Call_Main___gopurs_lifted_3(__local_var_6_73, __local_var_7_74, __local_var_8_75, _dollar_cse_34_5_72, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0.P_nested))))
					goto end_branch_90
				case 2066233029:
					var __t_and_89 bool = false
					if _dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 2066233029 {
						var __t_and_82 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_80 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V2
							_ = arrayEq_arg_80
							arrayEq_arg_81 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V2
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
						var __t_and_85 bool = false
						if (__t_and_82) && ((gopurs_runtime.Apply2(_dollar_cse_34_5_72.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_83 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V4
							_ = arrayEq_arg_83
							arrayEq_arg_84 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V4
							_ = arrayEq_arg_84
							__t_and_85 = func() bool {
								arrayEq_leftValue := arrayEq_arg_83
								arrayEq_rightValue := arrayEq_arg_84
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_88 bool = false
						if __t_and_85 {
							arrayEq_arg_86 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V5
							_ = arrayEq_arg_86
							arrayEq_arg_87 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V5
							_ = arrayEq_arg_87
							__t_and_88 = func() bool {
								arrayEq_leftValue := arrayEq_arg_86
								arrayEq_rightValue := arrayEq_arg_87
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_89 = ((__t_and_88) && (Call_Main___gopurs_lifted_3(__local_var_6_73, __local_var_7_74, __local_var_8_75, _dollar_cse_34_5_72, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_3(__local_var_6_73, __local_var_7_74, __local_var_8_75, _dollar_cse_34_5_72, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V7.P_nested)))
					}
					__t90 = gopurs_runtime.Bool(__t_and_89)
					goto end_branch_90
				}
			}
			{
				__t90 = gopurs_runtime.Bool((_dollar_x_10.Type == 9 && _dollar_x_10.IntVal == 1168316772) && ((_dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_4_71.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_90:
			return __t90
		})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_19(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m3()), gopurs_runtime.Array1(Get_Main_m3())).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_70, __ffi_effect_arg_91)
		__ffi_effect_arg_93 := "traverse - m4"
		_ = __ffi_effect_arg_93
		var __local_var_5_94 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_20()))
		_ = __local_var_5_94
		var _dollar_cse_34_6_95 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_21()))
		_ = _dollar_cse_34_6_95
		__local_var_7_96 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_7_96
		__local_var_8_97 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_8_97
		var __local_var_9_98 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_22()))
		_ = __local_var_9_98
		__ffi_effect_arg_114 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_11 gopurs_runtime.Value, _dollar_y_12 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t113 gopurs_runtime.Value
			if _dollar_x_11.Type == 9 {
				switch _dollar_x_11.IntVal {
				case 3852365315:
					__t113 = gopurs_runtime.Bool((_dollar_y_12.Type == 9 && _dollar_y_12.IntVal == 3852365315))
					goto end_branch_113
				case 769986722:
					__t113 = gopurs_runtime.Bool((_dollar_y_12.Type == 9 && _dollar_y_12.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_6_95.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_113
				case 2727978561:
					__t113 = gopurs_runtime.Bool((_dollar_y_12.Type == 9 && _dollar_y_12.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V0)))
					goto end_branch_113
				case 1830062304:
					var __t_and_102 bool = false
					if _dollar_y_12.Type == 9 && _dollar_y_12.IntVal == 1830062304 {
						arrayEq_arg_100 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V0
						_ = arrayEq_arg_100
						arrayEq_arg_101 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V0
						_ = arrayEq_arg_101
						__t_and_102 = func() bool {
							arrayEq_leftValue := arrayEq_arg_100
							arrayEq_rightValue := arrayEq_arg_101
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t113 = gopurs_runtime.Bool(__t_and_102)
					goto end_branch_113
				case 3190619783:
					__t113 = gopurs_runtime.Bool((_dollar_y_12.Type == 9 && _dollar_y_12.IntVal == 3190619783) && (Call_Main___gopurs_lifted_4(__local_var_7_96, __local_var_8_97, __local_var_9_98, _dollar_cse_34_6_95, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V0))))
					goto end_branch_113
				case 108241190:
					__t113 = gopurs_runtime.Bool((_dollar_y_12.Type == 9 && _dollar_y_12.IntVal == 108241190) && (Call_Main___gopurs_lifted_4(__local_var_7_96, __local_var_8_97, __local_var_9_98, _dollar_cse_34_6_95, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V0.P_nested))))
					goto end_branch_113
				case 2066233029:
					var __t_and_112 bool = false
					if _dollar_y_12.Type == 9 && _dollar_y_12.IntVal == 2066233029 {
						var __t_and_105 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_103 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V2
							_ = arrayEq_arg_103
							arrayEq_arg_104 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V2
							_ = arrayEq_arg_104
							__t_and_105 = func() bool {
								arrayEq_leftValue := arrayEq_arg_103
								arrayEq_rightValue := arrayEq_arg_104
								arrayEq_left_105 := arrayEq_leftValue
								_ = arrayEq_left_105
								arrayEq_right_105 := arrayEq_rightValue
								_ = arrayEq_right_105
								return gopurs_runtime.EqualIntArray(arrayEq_left_105, arrayEq_right_105)
								return true
							}()
						}
						var __t_and_108 bool = false
						if (__t_and_105) && ((gopurs_runtime.Apply2(_dollar_cse_34_6_95.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_106 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V4
							_ = arrayEq_arg_106
							arrayEq_arg_107 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V4
							_ = arrayEq_arg_107
							__t_and_108 = func() bool {
								arrayEq_leftValue := arrayEq_arg_106
								arrayEq_rightValue := arrayEq_arg_107
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_111 bool = false
						if __t_and_108 {
							arrayEq_arg_109 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V5
							_ = arrayEq_arg_109
							arrayEq_arg_110 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V5
							_ = arrayEq_arg_110
							__t_and_111 = func() bool {
								arrayEq_leftValue := arrayEq_arg_109
								arrayEq_rightValue := arrayEq_arg_110
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_112 = ((__t_and_111) && (Call_Main___gopurs_lifted_4(__local_var_7_96, __local_var_8_97, __local_var_9_98, _dollar_cse_34_6_95, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_4(__local_var_7_96, __local_var_8_97, __local_var_9_98, _dollar_cse_34_6_95, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V7.P_nested)))
					}
					__t113 = gopurs_runtime.Bool(__t_and_112)
					goto end_branch_113
				}
			}
			{
				__t113 = gopurs_runtime.Bool((_dollar_x_11.Type == 9 && _dollar_x_11.IntVal == 1168316772) && ((_dollar_y_12.Type == 9 && _dollar_y_12.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_5_94.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_113:
			return __t113
		})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_24(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, func(_ca_src []string) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})}))}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, func(_ca_src []string) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})}))})).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_93, __ffi_effect_arg_114)
		__ffi_effect_arg_116 := "traverse - m5"
		_ = __ffi_effect_arg_116
		var __local_var_6_117 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_25()))
		_ = __local_var_6_117
		var _dollar_cse_34_7_118 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_26()))
		_ = _dollar_cse_34_7_118
		__local_var_8_119 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_8_119
		__local_var_9_120 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_9_120
		var __local_var_10_121 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_27()))
		_ = __local_var_10_121
		__ffi_effect_arg_137 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_12 gopurs_runtime.Value, _dollar_y_13 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t136 gopurs_runtime.Value
			if _dollar_x_12.Type == 9 {
				switch _dollar_x_12.IntVal {
				case 3852365315:
					__t136 = gopurs_runtime.Bool((_dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 3852365315))
					goto end_branch_136
				case 769986722:
					__t136 = gopurs_runtime.Bool((_dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_7_118.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_136
				case 2727978561:
					__t136 = gopurs_runtime.Bool((_dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0)))
					goto end_branch_136
				case 1830062304:
					var __t_and_125 bool = false
					if _dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 1830062304 {
						arrayEq_arg_123 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0
						_ = arrayEq_arg_123
						arrayEq_arg_124 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0
						_ = arrayEq_arg_124
						__t_and_125 = func() bool {
							arrayEq_leftValue := arrayEq_arg_123
							arrayEq_rightValue := arrayEq_arg_124
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t136 = gopurs_runtime.Bool(__t_and_125)
					goto end_branch_136
				case 3190619783:
					__t136 = gopurs_runtime.Bool((_dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 3190619783) && (Call_Main___gopurs_lifted_5(__local_var_10_121, __local_var_8_119, __local_var_9_120, _dollar_cse_34_7_118, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0))))
					goto end_branch_136
				case 108241190:
					__t136 = gopurs_runtime.Bool((_dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 108241190) && (Call_Main___gopurs_lifted_5(__local_var_10_121, __local_var_8_119, __local_var_9_120, _dollar_cse_34_7_118, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0.P_nested))))
					goto end_branch_136
				case 2066233029:
					var __t_and_135 bool = false
					if _dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 2066233029 {
						var __t_and_128 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_126 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V2
							_ = arrayEq_arg_126
							arrayEq_arg_127 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V2
							_ = arrayEq_arg_127
							__t_and_128 = func() bool {
								arrayEq_leftValue := arrayEq_arg_126
								arrayEq_rightValue := arrayEq_arg_127
								arrayEq_left_128 := arrayEq_leftValue
								_ = arrayEq_left_128
								arrayEq_right_128 := arrayEq_rightValue
								_ = arrayEq_right_128
								return gopurs_runtime.EqualIntArray(arrayEq_left_128, arrayEq_right_128)
								return true
							}()
						}
						var __t_and_131 bool = false
						if (__t_and_128) && ((gopurs_runtime.Apply2(_dollar_cse_34_7_118.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_129 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V4
							_ = arrayEq_arg_129
							arrayEq_arg_130 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V4
							_ = arrayEq_arg_130
							__t_and_131 = func() bool {
								arrayEq_leftValue := arrayEq_arg_129
								arrayEq_rightValue := arrayEq_arg_130
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_134 bool = false
						if __t_and_131 {
							arrayEq_arg_132 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V5
							_ = arrayEq_arg_132
							arrayEq_arg_133 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V5
							_ = arrayEq_arg_133
							__t_and_134 = func() bool {
								arrayEq_leftValue := arrayEq_arg_132
								arrayEq_rightValue := arrayEq_arg_133
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_135 = ((__t_and_134) && (Call_Main___gopurs_lifted_5(__local_var_10_121, __local_var_8_119, __local_var_9_120, _dollar_cse_34_7_118, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_5(__local_var_10_121, __local_var_8_119, __local_var_9_120, _dollar_cse_34_7_118, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V7.P_nested)))
					}
					__t136 = gopurs_runtime.Bool(__t_and_135)
					goto end_branch_136
				}
			}
			{
				__t136 = gopurs_runtime.Bool((_dollar_x_12.Type == 9 && _dollar_x_12.IntVal == 1168316772) && ((_dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_6_117.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_136:
			return __t136
		})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_29(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m5()), gopurs_runtime.Array1(Get_Main_m5())).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_116, __ffi_effect_arg_137)
		__ffi_effect_arg_139 := "traverse - m6"
		_ = __ffi_effect_arg_139
		var __local_var_7_140 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_30()))
		_ = __local_var_7_140
		var _dollar_cse_34_8_141 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_31()))
		_ = _dollar_cse_34_8_141
		__local_var_9_142 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_9_142
		__local_var_10_143 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_10_143
		var __local_var_11_144 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_32()))
		_ = __local_var_11_144
		__ffi_effect_arg_160 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_13 gopurs_runtime.Value, _dollar_y_14 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t159 gopurs_runtime.Value
			if _dollar_x_13.Type == 9 {
				switch _dollar_x_13.IntVal {
				case 3852365315:
					__t159 = gopurs_runtime.Bool((_dollar_y_14.Type == 9 && _dollar_y_14.IntVal == 3852365315))
					goto end_branch_159
				case 769986722:
					__t159 = gopurs_runtime.Bool((_dollar_y_14.Type == 9 && _dollar_y_14.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_8_141.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_159
				case 2727978561:
					__t159 = gopurs_runtime.Bool((_dollar_y_14.Type == 9 && _dollar_y_14.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V0)))
					goto end_branch_159
				case 1830062304:
					var __t_and_148 bool = false
					if _dollar_y_14.Type == 9 && _dollar_y_14.IntVal == 1830062304 {
						arrayEq_arg_146 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V0
						_ = arrayEq_arg_146
						arrayEq_arg_147 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V0
						_ = arrayEq_arg_147
						__t_and_148 = func() bool {
							arrayEq_leftValue := arrayEq_arg_146
							arrayEq_rightValue := arrayEq_arg_147
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t159 = gopurs_runtime.Bool(__t_and_148)
					goto end_branch_159
				case 3190619783:
					__t159 = gopurs_runtime.Bool((_dollar_y_14.Type == 9 && _dollar_y_14.IntVal == 3190619783) && (Call_Main___gopurs_lifted_6(__local_var_10_143, __local_var_11_144, __local_var_9_142, _dollar_cse_34_8_141, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V0))))
					goto end_branch_159
				case 108241190:
					__t159 = gopurs_runtime.Bool((_dollar_y_14.Type == 9 && _dollar_y_14.IntVal == 108241190) && (Call_Main___gopurs_lifted_6(__local_var_10_143, __local_var_11_144, __local_var_9_142, _dollar_cse_34_8_141, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V0.P_nested))))
					goto end_branch_159
				case 2066233029:
					var __t_and_158 bool = false
					if _dollar_y_14.Type == 9 && _dollar_y_14.IntVal == 2066233029 {
						var __t_and_151 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_149 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V2
							_ = arrayEq_arg_149
							arrayEq_arg_150 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V2
							_ = arrayEq_arg_150
							__t_and_151 = func() bool {
								arrayEq_leftValue := arrayEq_arg_149
								arrayEq_rightValue := arrayEq_arg_150
								arrayEq_left_151 := arrayEq_leftValue
								_ = arrayEq_left_151
								arrayEq_right_151 := arrayEq_rightValue
								_ = arrayEq_right_151
								return gopurs_runtime.EqualIntArray(arrayEq_left_151, arrayEq_right_151)
								return true
							}()
						}
						var __t_and_154 bool = false
						if (__t_and_151) && ((gopurs_runtime.Apply2(_dollar_cse_34_8_141.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_152 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V4
							_ = arrayEq_arg_152
							arrayEq_arg_153 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V4
							_ = arrayEq_arg_153
							__t_and_154 = func() bool {
								arrayEq_leftValue := arrayEq_arg_152
								arrayEq_rightValue := arrayEq_arg_153
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_157 bool = false
						if __t_and_154 {
							arrayEq_arg_155 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V5
							_ = arrayEq_arg_155
							arrayEq_arg_156 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V5
							_ = arrayEq_arg_156
							__t_and_157 = func() bool {
								arrayEq_leftValue := arrayEq_arg_155
								arrayEq_rightValue := arrayEq_arg_156
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_158 = ((__t_and_157) && (Call_Main___gopurs_lifted_6(__local_var_10_143, __local_var_11_144, __local_var_9_142, _dollar_cse_34_8_141, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_6(__local_var_10_143, __local_var_11_144, __local_var_9_142, _dollar_cse_34_8_141, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V7.P_nested)))
					}
					__t159 = gopurs_runtime.Bool(__t_and_158)
					goto end_branch_159
				}
			}
			{
				__t159 = gopurs_runtime.Bool((_dollar_x_13.Type == 9 && _dollar_x_13.IntVal == 1168316772) && ((_dollar_y_14.Type == 9 && _dollar_y_14.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_7_140.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_159:
			return __t159
		})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_34(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m6()), gopurs_runtime.Array1(Get_Main_m6())).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_139, __ffi_effect_arg_160)
		__ffi_effect_arg_162 := "traverse - m7"
		_ = __ffi_effect_arg_162
		var __local_var_8_163 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_35()))
		_ = __local_var_8_163
		var _dollar_cse_34_9_164 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_36()))
		_ = _dollar_cse_34_9_164
		__local_var_10_165 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_10_165
		__local_var_11_166 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_11_166
		var __local_var_12_167 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_37()))
		_ = __local_var_12_167
		__ffi_effect_arg_183 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_14 gopurs_runtime.Value, _dollar_y_15 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t182 gopurs_runtime.Value
			if _dollar_x_14.Type == 9 {
				switch _dollar_x_14.IntVal {
				case 3852365315:
					__t182 = gopurs_runtime.Bool((_dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 3852365315))
					goto end_branch_182
				case 769986722:
					__t182 = gopurs_runtime.Bool((_dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_9_164.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_182
				case 2727978561:
					__t182 = gopurs_runtime.Bool((_dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0)))
					goto end_branch_182
				case 1830062304:
					var __t_and_171 bool = false
					if _dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 1830062304 {
						arrayEq_arg_169 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0
						_ = arrayEq_arg_169
						arrayEq_arg_170 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0
						_ = arrayEq_arg_170
						__t_and_171 = func() bool {
							arrayEq_leftValue := arrayEq_arg_169
							arrayEq_rightValue := arrayEq_arg_170
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t182 = gopurs_runtime.Bool(__t_and_171)
					goto end_branch_182
				case 3190619783:
					__t182 = gopurs_runtime.Bool((_dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 3190619783) && (Call_Main___gopurs_lifted_7(__local_var_10_165, __local_var_11_166, __local_var_12_167, _dollar_cse_34_9_164, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0))))
					goto end_branch_182
				case 108241190:
					__t182 = gopurs_runtime.Bool((_dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 108241190) && (Call_Main___gopurs_lifted_7(__local_var_10_165, __local_var_11_166, __local_var_12_167, _dollar_cse_34_9_164, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0.P_nested))))
					goto end_branch_182
				case 2066233029:
					var __t_and_181 bool = false
					if _dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 2066233029 {
						var __t_and_174 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_172 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V2
							_ = arrayEq_arg_172
							arrayEq_arg_173 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V2
							_ = arrayEq_arg_173
							__t_and_174 = func() bool {
								arrayEq_leftValue := arrayEq_arg_172
								arrayEq_rightValue := arrayEq_arg_173
								arrayEq_left_174 := arrayEq_leftValue
								_ = arrayEq_left_174
								arrayEq_right_174 := arrayEq_rightValue
								_ = arrayEq_right_174
								return gopurs_runtime.EqualIntArray(arrayEq_left_174, arrayEq_right_174)
								return true
							}()
						}
						var __t_and_177 bool = false
						if (__t_and_174) && ((gopurs_runtime.Apply2(_dollar_cse_34_9_164.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_175 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V4
							_ = arrayEq_arg_175
							arrayEq_arg_176 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V4
							_ = arrayEq_arg_176
							__t_and_177 = func() bool {
								arrayEq_leftValue := arrayEq_arg_175
								arrayEq_rightValue := arrayEq_arg_176
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_180 bool = false
						if __t_and_177 {
							arrayEq_arg_178 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V5
							_ = arrayEq_arg_178
							arrayEq_arg_179 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V5
							_ = arrayEq_arg_179
							__t_and_180 = func() bool {
								arrayEq_leftValue := arrayEq_arg_178
								arrayEq_rightValue := arrayEq_arg_179
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_181 = ((__t_and_180) && (Call_Main___gopurs_lifted_7(__local_var_10_165, __local_var_11_166, __local_var_12_167, _dollar_cse_34_9_164, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_7(__local_var_10_165, __local_var_11_166, __local_var_12_167, _dollar_cse_34_9_164, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V7.P_nested)))
					}
					__t182 = gopurs_runtime.Bool(__t_and_181)
					goto end_branch_182
				}
			}
			{
				__t182 = gopurs_runtime.Bool((_dollar_x_14.Type == 9 && _dollar_x_14.IntVal == 1168316772) && ((_dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_8_163.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_182:
			return __t182
		})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_39(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m7()), gopurs_runtime.Array1(Get_Main_m7())).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_162, __ffi_effect_arg_183)
		__ffi_effect_arg_185 := "sequence - m0"
		_ = __ffi_effect_arg_185
		var __local_var_9_186 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_40()))
		_ = __local_var_9_186
		var _dollar_cse_34_10_187 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_41()))
		_ = _dollar_cse_34_10_187
		__local_var_11_188 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_11_188
		__local_var_12_189 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_12_189
		var __local_var_13_190 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_42()))
		_ = __local_var_13_190
		__ffi_effect_arg_206 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_15 gopurs_runtime.Value, _dollar_y_16 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t205 gopurs_runtime.Value
			if _dollar_x_15.Type == 9 {
				switch _dollar_x_15.IntVal {
				case 3852365315:
					__t205 = gopurs_runtime.Bool((_dollar_y_16.Type == 9 && _dollar_y_16.IntVal == 3852365315))
					goto end_branch_205
				case 769986722:
					__t205 = gopurs_runtime.Bool((_dollar_y_16.Type == 9 && _dollar_y_16.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_10_187.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_205
				case 2727978561:
					__t205 = gopurs_runtime.Bool((_dollar_y_16.Type == 9 && _dollar_y_16.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V0)))
					goto end_branch_205
				case 1830062304:
					var __t_and_194 bool = false
					if _dollar_y_16.Type == 9 && _dollar_y_16.IntVal == 1830062304 {
						arrayEq_arg_192 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V0
						_ = arrayEq_arg_192
						arrayEq_arg_193 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V0
						_ = arrayEq_arg_193
						__t_and_194 = func() bool {
							arrayEq_leftValue := arrayEq_arg_192
							arrayEq_rightValue := arrayEq_arg_193
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t205 = gopurs_runtime.Bool(__t_and_194)
					goto end_branch_205
				case 3190619783:
					__t205 = gopurs_runtime.Bool((_dollar_y_16.Type == 9 && _dollar_y_16.IntVal == 3190619783) && (Call_Main___gopurs_lifted_8(__local_var_11_188, __local_var_12_189, __local_var_13_190, _dollar_cse_34_10_187, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V0))))
					goto end_branch_205
				case 108241190:
					__t205 = gopurs_runtime.Bool((_dollar_y_16.Type == 9 && _dollar_y_16.IntVal == 108241190) && (Call_Main___gopurs_lifted_8(__local_var_11_188, __local_var_12_189, __local_var_13_190, _dollar_cse_34_10_187, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V0.P_nested))))
					goto end_branch_205
				case 2066233029:
					var __t_and_204 bool = false
					if _dollar_y_16.Type == 9 && _dollar_y_16.IntVal == 2066233029 {
						var __t_and_197 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_195 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V2
							_ = arrayEq_arg_195
							arrayEq_arg_196 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V2
							_ = arrayEq_arg_196
							__t_and_197 = func() bool {
								arrayEq_leftValue := arrayEq_arg_195
								arrayEq_rightValue := arrayEq_arg_196
								arrayEq_left_197 := arrayEq_leftValue
								_ = arrayEq_left_197
								arrayEq_right_197 := arrayEq_rightValue
								_ = arrayEq_right_197
								return gopurs_runtime.EqualIntArray(arrayEq_left_197, arrayEq_right_197)
								return true
							}()
						}
						var __t_and_200 bool = false
						if (__t_and_197) && ((gopurs_runtime.Apply2(_dollar_cse_34_10_187.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_198 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V4
							_ = arrayEq_arg_198
							arrayEq_arg_199 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V4
							_ = arrayEq_arg_199
							__t_and_200 = func() bool {
								arrayEq_leftValue := arrayEq_arg_198
								arrayEq_rightValue := arrayEq_arg_199
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_203 bool = false
						if __t_and_200 {
							arrayEq_arg_201 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V5
							_ = arrayEq_arg_201
							arrayEq_arg_202 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V5
							_ = arrayEq_arg_202
							__t_and_203 = func() bool {
								arrayEq_leftValue := arrayEq_arg_201
								arrayEq_rightValue := arrayEq_arg_202
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_204 = ((__t_and_203) && (Call_Main___gopurs_lifted_8(__local_var_11_188, __local_var_12_189, __local_var_13_190, _dollar_cse_34_10_187, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_8(__local_var_11_188, __local_var_12_189, __local_var_13_190, _dollar_cse_34_10_187, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V7.P_nested)))
					}
					__t205 = gopurs_runtime.Bool(__t_and_204)
					goto end_branch_205
				}
			}
			{
				__t205 = gopurs_runtime.Bool((_dollar_x_15.Type == 9 && _dollar_x_15.IntVal == 1168316772) && ((_dollar_y_16.Type == 9 && _dollar_y_16.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_9_186.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_15.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_16.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_205:
			return __t205
		})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_44(), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_185, __ffi_effect_arg_206)
		__ffi_effect_arg_208 := "sequence - m1"
		_ = __ffi_effect_arg_208
		var __local_var_10_209 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_45()))
		_ = __local_var_10_209
		var _dollar_cse_34_11_210 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_46()))
		_ = _dollar_cse_34_11_210
		__local_var_12_211 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_12_211
		__local_var_13_212 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_13_212
		var __local_var_14_213 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_47()))
		_ = __local_var_14_213
		__ffi_effect_arg_229 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_16 gopurs_runtime.Value, _dollar_y_17 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t228 gopurs_runtime.Value
			if _dollar_x_16.Type == 9 {
				switch _dollar_x_16.IntVal {
				case 3852365315:
					__t228 = gopurs_runtime.Bool((_dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 3852365315))
					goto end_branch_228
				case 769986722:
					__t228 = gopurs_runtime.Bool((_dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_11_210.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_228
				case 2727978561:
					__t228 = gopurs_runtime.Bool((_dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0)))
					goto end_branch_228
				case 1830062304:
					var __t_and_217 bool = false
					if _dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 1830062304 {
						arrayEq_arg_215 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0
						_ = arrayEq_arg_215
						arrayEq_arg_216 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0
						_ = arrayEq_arg_216
						__t_and_217 = func() bool {
							arrayEq_leftValue := arrayEq_arg_215
							arrayEq_rightValue := arrayEq_arg_216
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t228 = gopurs_runtime.Bool(__t_and_217)
					goto end_branch_228
				case 3190619783:
					__t228 = gopurs_runtime.Bool((_dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 3190619783) && (Call_Main___gopurs_lifted_9(__local_var_12_211, __local_var_13_212, __local_var_14_213, _dollar_cse_34_11_210, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0))))
					goto end_branch_228
				case 108241190:
					__t228 = gopurs_runtime.Bool((_dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 108241190) && (Call_Main___gopurs_lifted_9(__local_var_12_211, __local_var_13_212, __local_var_14_213, _dollar_cse_34_11_210, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0.P_nested))))
					goto end_branch_228
				case 2066233029:
					var __t_and_227 bool = false
					if _dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 2066233029 {
						var __t_and_220 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_218 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V2
							_ = arrayEq_arg_218
							arrayEq_arg_219 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V2
							_ = arrayEq_arg_219
							__t_and_220 = func() bool {
								arrayEq_leftValue := arrayEq_arg_218
								arrayEq_rightValue := arrayEq_arg_219
								arrayEq_left_220 := arrayEq_leftValue
								_ = arrayEq_left_220
								arrayEq_right_220 := arrayEq_rightValue
								_ = arrayEq_right_220
								return gopurs_runtime.EqualIntArray(arrayEq_left_220, arrayEq_right_220)
								return true
							}()
						}
						var __t_and_223 bool = false
						if (__t_and_220) && ((gopurs_runtime.Apply2(_dollar_cse_34_11_210.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_221 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V4
							_ = arrayEq_arg_221
							arrayEq_arg_222 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V4
							_ = arrayEq_arg_222
							__t_and_223 = func() bool {
								arrayEq_leftValue := arrayEq_arg_221
								arrayEq_rightValue := arrayEq_arg_222
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_226 bool = false
						if __t_and_223 {
							arrayEq_arg_224 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V5
							_ = arrayEq_arg_224
							arrayEq_arg_225 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V5
							_ = arrayEq_arg_225
							__t_and_226 = func() bool {
								arrayEq_leftValue := arrayEq_arg_224
								arrayEq_rightValue := arrayEq_arg_225
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_227 = ((__t_and_226) && (Call_Main___gopurs_lifted_9(__local_var_12_211, __local_var_13_212, __local_var_14_213, _dollar_cse_34_11_210, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_9(__local_var_12_211, __local_var_13_212, __local_var_14_213, _dollar_cse_34_11_210, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V7.P_nested)))
					}
					__t228 = gopurs_runtime.Bool(__t_and_227)
					goto end_branch_228
				}
			}
			{
				__t228 = gopurs_runtime.Bool((_dollar_x_16.Type == 9 && _dollar_x_16.IntVal == 1168316772) && ((_dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_10_209.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_228:
			return __t228
		})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_49(), Get_Main_m1_prime_()), gopurs_runtime.Array1(Get_Main_m1())).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_208, __ffi_effect_arg_229)
		__ffi_effect_arg_231 := "sequence - m2"
		_ = __ffi_effect_arg_231
		var __local_var_11_232 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_50()))
		_ = __local_var_11_232
		var _dollar_cse_34_12_233 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_51()))
		_ = _dollar_cse_34_12_233
		__local_var_13_234 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_13_234
		__local_var_14_235 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_14_235
		var __local_var_15_236 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_52()))
		_ = __local_var_15_236
		__ffi_effect_arg_252 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_17 gopurs_runtime.Value, _dollar_y_18 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t251 gopurs_runtime.Value
			if _dollar_x_17.Type == 9 {
				switch _dollar_x_17.IntVal {
				case 3852365315:
					__t251 = gopurs_runtime.Bool((_dollar_y_18.Type == 9 && _dollar_y_18.IntVal == 3852365315))
					goto end_branch_251
				case 769986722:
					__t251 = gopurs_runtime.Bool((_dollar_y_18.Type == 9 && _dollar_y_18.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_12_233.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_251
				case 2727978561:
					__t251 = gopurs_runtime.Bool((_dollar_y_18.Type == 9 && _dollar_y_18.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V0)))
					goto end_branch_251
				case 1830062304:
					var __t_and_240 bool = false
					if _dollar_y_18.Type == 9 && _dollar_y_18.IntVal == 1830062304 {
						arrayEq_arg_238 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V0
						_ = arrayEq_arg_238
						arrayEq_arg_239 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V0
						_ = arrayEq_arg_239
						__t_and_240 = func() bool {
							arrayEq_leftValue := arrayEq_arg_238
							arrayEq_rightValue := arrayEq_arg_239
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t251 = gopurs_runtime.Bool(__t_and_240)
					goto end_branch_251
				case 3190619783:
					__t251 = gopurs_runtime.Bool((_dollar_y_18.Type == 9 && _dollar_y_18.IntVal == 3190619783) && (Call_Main___gopurs_lifted_10(__local_var_13_234, __local_var_14_235, __local_var_15_236, _dollar_cse_34_12_233, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V0))))
					goto end_branch_251
				case 108241190:
					__t251 = gopurs_runtime.Bool((_dollar_y_18.Type == 9 && _dollar_y_18.IntVal == 108241190) && (Call_Main___gopurs_lifted_10(__local_var_13_234, __local_var_14_235, __local_var_15_236, _dollar_cse_34_12_233, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V0.P_nested))))
					goto end_branch_251
				case 2066233029:
					var __t_and_250 bool = false
					if _dollar_y_18.Type == 9 && _dollar_y_18.IntVal == 2066233029 {
						var __t_and_243 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_241 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V2
							_ = arrayEq_arg_241
							arrayEq_arg_242 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V2
							_ = arrayEq_arg_242
							__t_and_243 = func() bool {
								arrayEq_leftValue := arrayEq_arg_241
								arrayEq_rightValue := arrayEq_arg_242
								arrayEq_left_243 := arrayEq_leftValue
								_ = arrayEq_left_243
								arrayEq_right_243 := arrayEq_rightValue
								_ = arrayEq_right_243
								return gopurs_runtime.EqualIntArray(arrayEq_left_243, arrayEq_right_243)
								return true
							}()
						}
						var __t_and_246 bool = false
						if (__t_and_243) && ((gopurs_runtime.Apply2(_dollar_cse_34_12_233.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_244 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V4
							_ = arrayEq_arg_244
							arrayEq_arg_245 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V4
							_ = arrayEq_arg_245
							__t_and_246 = func() bool {
								arrayEq_leftValue := arrayEq_arg_244
								arrayEq_rightValue := arrayEq_arg_245
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_249 bool = false
						if __t_and_246 {
							arrayEq_arg_247 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V5
							_ = arrayEq_arg_247
							arrayEq_arg_248 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V5
							_ = arrayEq_arg_248
							__t_and_249 = func() bool {
								arrayEq_leftValue := arrayEq_arg_247
								arrayEq_rightValue := arrayEq_arg_248
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_250 = ((__t_and_249) && (Call_Main___gopurs_lifted_10(__local_var_13_234, __local_var_14_235, __local_var_15_236, _dollar_cse_34_12_233, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_10(__local_var_13_234, __local_var_14_235, __local_var_15_236, _dollar_cse_34_12_233, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V7.P_nested)))
					}
					__t251 = gopurs_runtime.Bool(__t_and_250)
					goto end_branch_251
				}
			}
			{
				__t251 = gopurs_runtime.Bool((_dollar_x_17.Type == 9 && _dollar_x_17.IntVal == 1168316772) && ((_dollar_y_18.Type == 9 && _dollar_y_18.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_11_232.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_17.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_18.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_251:
			return __t251
		})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_54(), gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))})).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_231, __ffi_effect_arg_252)
		__ffi_effect_arg_254 := "sequence - m3"
		_ = __ffi_effect_arg_254
		var __local_var_12_255 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_55()))
		_ = __local_var_12_255
		var _dollar_cse_34_13_256 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_56()))
		_ = _dollar_cse_34_13_256
		__local_var_14_257 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_14_257
		__local_var_15_258 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_15_258
		var __local_var_16_259 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_57()))
		_ = __local_var_16_259
		__ffi_effect_arg_275 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_18 gopurs_runtime.Value, _dollar_y_19 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t274 gopurs_runtime.Value
			if _dollar_x_18.Type == 9 {
				switch _dollar_x_18.IntVal {
				case 3852365315:
					__t274 = gopurs_runtime.Bool((_dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 3852365315))
					goto end_branch_274
				case 769986722:
					__t274 = gopurs_runtime.Bool((_dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_13_256.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_274
				case 2727978561:
					__t274 = gopurs_runtime.Bool((_dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0)))
					goto end_branch_274
				case 1830062304:
					var __t_and_263 bool = false
					if _dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 1830062304 {
						arrayEq_arg_261 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0
						_ = arrayEq_arg_261
						arrayEq_arg_262 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0
						_ = arrayEq_arg_262
						__t_and_263 = func() bool {
							arrayEq_leftValue := arrayEq_arg_261
							arrayEq_rightValue := arrayEq_arg_262
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t274 = gopurs_runtime.Bool(__t_and_263)
					goto end_branch_274
				case 3190619783:
					__t274 = gopurs_runtime.Bool((_dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 3190619783) && (Call_Main___gopurs_lifted_11(__local_var_14_257, __local_var_15_258, __local_var_16_259, _dollar_cse_34_13_256, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0))))
					goto end_branch_274
				case 108241190:
					__t274 = gopurs_runtime.Bool((_dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 108241190) && (Call_Main___gopurs_lifted_11(__local_var_14_257, __local_var_15_258, __local_var_16_259, _dollar_cse_34_13_256, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0.P_nested))))
					goto end_branch_274
				case 2066233029:
					var __t_and_273 bool = false
					if _dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 2066233029 {
						var __t_and_266 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_264 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V2
							_ = arrayEq_arg_264
							arrayEq_arg_265 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V2
							_ = arrayEq_arg_265
							__t_and_266 = func() bool {
								arrayEq_leftValue := arrayEq_arg_264
								arrayEq_rightValue := arrayEq_arg_265
								arrayEq_left_266 := arrayEq_leftValue
								_ = arrayEq_left_266
								arrayEq_right_266 := arrayEq_rightValue
								_ = arrayEq_right_266
								return gopurs_runtime.EqualIntArray(arrayEq_left_266, arrayEq_right_266)
								return true
							}()
						}
						var __t_and_269 bool = false
						if (__t_and_266) && ((gopurs_runtime.Apply2(_dollar_cse_34_13_256.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_267 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V4
							_ = arrayEq_arg_267
							arrayEq_arg_268 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V4
							_ = arrayEq_arg_268
							__t_and_269 = func() bool {
								arrayEq_leftValue := arrayEq_arg_267
								arrayEq_rightValue := arrayEq_arg_268
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_272 bool = false
						if __t_and_269 {
							arrayEq_arg_270 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V5
							_ = arrayEq_arg_270
							arrayEq_arg_271 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V5
							_ = arrayEq_arg_271
							__t_and_272 = func() bool {
								arrayEq_leftValue := arrayEq_arg_270
								arrayEq_rightValue := arrayEq_arg_271
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_273 = ((__t_and_272) && (Call_Main___gopurs_lifted_11(__local_var_14_257, __local_var_15_258, __local_var_16_259, _dollar_cse_34_13_256, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_11(__local_var_14_257, __local_var_15_258, __local_var_16_259, _dollar_cse_34_13_256, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V7.P_nested)))
					}
					__t274 = gopurs_runtime.Bool(__t_and_273)
					goto end_branch_274
				}
			}
			{
				__t274 = gopurs_runtime.Bool((_dollar_x_18.Type == 9 && _dollar_x_18.IntVal == 1168316772) && ((_dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_12_255.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_274:
			return __t274
		})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_59(), Get_Main_m3_prime_()), gopurs_runtime.Array1(Get_Main_m3())).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_254, __ffi_effect_arg_275)
		__ffi_effect_arg_277 := "sequence - m4"
		_ = __ffi_effect_arg_277
		var __local_var_13_278 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_60()))
		_ = __local_var_13_278
		var _dollar_cse_34_14_279 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_61()))
		_ = _dollar_cse_34_14_279
		__local_var_15_280 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_15_280
		__local_var_16_281 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_16_281
		var __local_var_17_282 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_62()))
		_ = __local_var_17_282
		__ffi_effect_arg_298 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_19 gopurs_runtime.Value, _dollar_y_20 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t297 gopurs_runtime.Value
			if _dollar_x_19.Type == 9 {
				switch _dollar_x_19.IntVal {
				case 3852365315:
					__t297 = gopurs_runtime.Bool((_dollar_y_20.Type == 9 && _dollar_y_20.IntVal == 3852365315))
					goto end_branch_297
				case 769986722:
					__t297 = gopurs_runtime.Bool((_dollar_y_20.Type == 9 && _dollar_y_20.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_14_279.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_297
				case 2727978561:
					__t297 = gopurs_runtime.Bool((_dollar_y_20.Type == 9 && _dollar_y_20.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V0)))
					goto end_branch_297
				case 1830062304:
					var __t_and_286 bool = false
					if _dollar_y_20.Type == 9 && _dollar_y_20.IntVal == 1830062304 {
						arrayEq_arg_284 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V0
						_ = arrayEq_arg_284
						arrayEq_arg_285 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V0
						_ = arrayEq_arg_285
						__t_and_286 = func() bool {
							arrayEq_leftValue := arrayEq_arg_284
							arrayEq_rightValue := arrayEq_arg_285
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t297 = gopurs_runtime.Bool(__t_and_286)
					goto end_branch_297
				case 3190619783:
					__t297 = gopurs_runtime.Bool((_dollar_y_20.Type == 9 && _dollar_y_20.IntVal == 3190619783) && (Call_Main___gopurs_lifted_12(__local_var_15_280, __local_var_16_281, __local_var_17_282, _dollar_cse_34_14_279, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V0))))
					goto end_branch_297
				case 108241190:
					__t297 = gopurs_runtime.Bool((_dollar_y_20.Type == 9 && _dollar_y_20.IntVal == 108241190) && (Call_Main___gopurs_lifted_12(__local_var_15_280, __local_var_16_281, __local_var_17_282, _dollar_cse_34_14_279, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V0.P_nested))))
					goto end_branch_297
				case 2066233029:
					var __t_and_296 bool = false
					if _dollar_y_20.Type == 9 && _dollar_y_20.IntVal == 2066233029 {
						var __t_and_289 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_287 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V2
							_ = arrayEq_arg_287
							arrayEq_arg_288 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V2
							_ = arrayEq_arg_288
							__t_and_289 = func() bool {
								arrayEq_leftValue := arrayEq_arg_287
								arrayEq_rightValue := arrayEq_arg_288
								arrayEq_left_289 := arrayEq_leftValue
								_ = arrayEq_left_289
								arrayEq_right_289 := arrayEq_rightValue
								_ = arrayEq_right_289
								return gopurs_runtime.EqualIntArray(arrayEq_left_289, arrayEq_right_289)
								return true
							}()
						}
						var __t_and_292 bool = false
						if (__t_and_289) && ((gopurs_runtime.Apply2(_dollar_cse_34_14_279.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_290 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V4
							_ = arrayEq_arg_290
							arrayEq_arg_291 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V4
							_ = arrayEq_arg_291
							__t_and_292 = func() bool {
								arrayEq_leftValue := arrayEq_arg_290
								arrayEq_rightValue := arrayEq_arg_291
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_295 bool = false
						if __t_and_292 {
							arrayEq_arg_293 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V5
							_ = arrayEq_arg_293
							arrayEq_arg_294 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V5
							_ = arrayEq_arg_294
							__t_and_295 = func() bool {
								arrayEq_leftValue := arrayEq_arg_293
								arrayEq_rightValue := arrayEq_arg_294
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_296 = ((__t_and_295) && (Call_Main___gopurs_lifted_12(__local_var_15_280, __local_var_16_281, __local_var_17_282, _dollar_cse_34_14_279, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_12(__local_var_15_280, __local_var_16_281, __local_var_17_282, _dollar_cse_34_14_279, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V7.P_nested)))
					}
					__t297 = gopurs_runtime.Bool(__t_and_296)
					goto end_branch_297
				}
			}
			{
				__t297 = gopurs_runtime.Bool((_dollar_x_19.Type == 9 && _dollar_x_19.IntVal == 1168316772) && ((_dollar_y_20.Type == 9 && _dollar_y_20.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_13_278.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_19.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_20.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_297:
			return __t297
		})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_64(), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2023679871) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.StringArray(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), func() gopurs_runtime.Value {
				arr := record.P_fa
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}(), record.P_ignore, func(_ca_src [][]string) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.StringArray(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(Get_Main_recordValue_prime____nat())}))}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, func(_ca_src []string) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})}))})).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_277, __ffi_effect_arg_298)
		__ffi_effect_arg_300 := "sequence - m5"
		_ = __ffi_effect_arg_300
		var __local_var_14_301 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_65()))
		_ = __local_var_14_301
		var _dollar_cse_34_15_302 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_66()))
		_ = _dollar_cse_34_15_302
		__local_var_16_303 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_16_303
		__local_var_17_304 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_17_304
		var __local_var_18_305 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_67()))
		_ = __local_var_18_305
		__ffi_effect_arg_321 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_20 gopurs_runtime.Value, _dollar_y_21 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t320 gopurs_runtime.Value
			if _dollar_x_20.Type == 9 {
				switch _dollar_x_20.IntVal {
				case 3852365315:
					__t320 = gopurs_runtime.Bool((_dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 3852365315))
					goto end_branch_320
				case 769986722:
					__t320 = gopurs_runtime.Bool((_dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_15_302.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_320
				case 2727978561:
					__t320 = gopurs_runtime.Bool((_dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0)))
					goto end_branch_320
				case 1830062304:
					var __t_and_309 bool = false
					if _dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 1830062304 {
						arrayEq_arg_307 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0
						_ = arrayEq_arg_307
						arrayEq_arg_308 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0
						_ = arrayEq_arg_308
						__t_and_309 = func() bool {
							arrayEq_leftValue := arrayEq_arg_307
							arrayEq_rightValue := arrayEq_arg_308
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t320 = gopurs_runtime.Bool(__t_and_309)
					goto end_branch_320
				case 3190619783:
					__t320 = gopurs_runtime.Bool((_dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 3190619783) && (Call_Main___gopurs_lifted_13(__local_var_16_303, __local_var_17_304, __local_var_18_305, _dollar_cse_34_15_302, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0))))
					goto end_branch_320
				case 108241190:
					__t320 = gopurs_runtime.Bool((_dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 108241190) && (Call_Main___gopurs_lifted_13(__local_var_16_303, __local_var_17_304, __local_var_18_305, _dollar_cse_34_15_302, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0.P_nested))))
					goto end_branch_320
				case 2066233029:
					var __t_and_319 bool = false
					if _dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 2066233029 {
						var __t_and_312 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_310 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V2
							_ = arrayEq_arg_310
							arrayEq_arg_311 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V2
							_ = arrayEq_arg_311
							__t_and_312 = func() bool {
								arrayEq_leftValue := arrayEq_arg_310
								arrayEq_rightValue := arrayEq_arg_311
								arrayEq_left_312 := arrayEq_leftValue
								_ = arrayEq_left_312
								arrayEq_right_312 := arrayEq_rightValue
								_ = arrayEq_right_312
								return gopurs_runtime.EqualIntArray(arrayEq_left_312, arrayEq_right_312)
								return true
							}()
						}
						var __t_and_315 bool = false
						if (__t_and_312) && ((gopurs_runtime.Apply2(_dollar_cse_34_15_302.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_313 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V4
							_ = arrayEq_arg_313
							arrayEq_arg_314 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V4
							_ = arrayEq_arg_314
							__t_and_315 = func() bool {
								arrayEq_leftValue := arrayEq_arg_313
								arrayEq_rightValue := arrayEq_arg_314
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_318 bool = false
						if __t_and_315 {
							arrayEq_arg_316 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V5
							_ = arrayEq_arg_316
							arrayEq_arg_317 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V5
							_ = arrayEq_arg_317
							__t_and_318 = func() bool {
								arrayEq_leftValue := arrayEq_arg_316
								arrayEq_rightValue := arrayEq_arg_317
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_319 = ((__t_and_318) && (Call_Main___gopurs_lifted_13(__local_var_16_303, __local_var_17_304, __local_var_18_305, _dollar_cse_34_15_302, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_13(__local_var_16_303, __local_var_17_304, __local_var_18_305, _dollar_cse_34_15_302, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V7.P_nested)))
					}
					__t320 = gopurs_runtime.Bool(__t_and_319)
					goto end_branch_320
				}
			}
			{
				__t320 = gopurs_runtime.Bool((_dollar_x_20.Type == 9 && _dollar_x_20.IntVal == 1168316772) && ((_dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_14_301.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_320:
			return __t320
		})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_69(), Get_Main_m5_prime_()), gopurs_runtime.Array1(Get_Main_m5())).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_300, __ffi_effect_arg_321)
		__ffi_effect_arg_323 := "sequence - m6"
		_ = __ffi_effect_arg_323
		var __local_var_15_324 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_70()))
		_ = __local_var_15_324
		var _dollar_cse_34_16_325 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_71()))
		_ = _dollar_cse_34_16_325
		__local_var_17_326 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_17_326
		__local_var_18_327 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_18_327
		var __local_var_19_328 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_72()))
		_ = __local_var_19_328
		__ffi_effect_arg_344 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_21 gopurs_runtime.Value, _dollar_y_22 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t343 gopurs_runtime.Value
			if _dollar_x_21.Type == 9 {
				switch _dollar_x_21.IntVal {
				case 3852365315:
					__t343 = gopurs_runtime.Bool((_dollar_y_22.Type == 9 && _dollar_y_22.IntVal == 3852365315))
					goto end_branch_343
				case 769986722:
					__t343 = gopurs_runtime.Bool((_dollar_y_22.Type == 9 && _dollar_y_22.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_16_325.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_343
				case 2727978561:
					__t343 = gopurs_runtime.Bool((_dollar_y_22.Type == 9 && _dollar_y_22.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V0)))
					goto end_branch_343
				case 1830062304:
					var __t_and_332 bool = false
					if _dollar_y_22.Type == 9 && _dollar_y_22.IntVal == 1830062304 {
						arrayEq_arg_330 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V0
						_ = arrayEq_arg_330
						arrayEq_arg_331 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V0
						_ = arrayEq_arg_331
						__t_and_332 = func() bool {
							arrayEq_leftValue := arrayEq_arg_330
							arrayEq_rightValue := arrayEq_arg_331
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t343 = gopurs_runtime.Bool(__t_and_332)
					goto end_branch_343
				case 3190619783:
					__t343 = gopurs_runtime.Bool((_dollar_y_22.Type == 9 && _dollar_y_22.IntVal == 3190619783) && (Call_Main___gopurs_lifted_14(__local_var_17_326, __local_var_18_327, __local_var_19_328, _dollar_cse_34_16_325, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V0))))
					goto end_branch_343
				case 108241190:
					__t343 = gopurs_runtime.Bool((_dollar_y_22.Type == 9 && _dollar_y_22.IntVal == 108241190) && (Call_Main___gopurs_lifted_14(__local_var_17_326, __local_var_18_327, __local_var_19_328, _dollar_cse_34_16_325, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V0.P_nested))))
					goto end_branch_343
				case 2066233029:
					var __t_and_342 bool = false
					if _dollar_y_22.Type == 9 && _dollar_y_22.IntVal == 2066233029 {
						var __t_and_335 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_333 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V2
							_ = arrayEq_arg_333
							arrayEq_arg_334 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V2
							_ = arrayEq_arg_334
							__t_and_335 = func() bool {
								arrayEq_leftValue := arrayEq_arg_333
								arrayEq_rightValue := arrayEq_arg_334
								arrayEq_left_335 := arrayEq_leftValue
								_ = arrayEq_left_335
								arrayEq_right_335 := arrayEq_rightValue
								_ = arrayEq_right_335
								return gopurs_runtime.EqualIntArray(arrayEq_left_335, arrayEq_right_335)
								return true
							}()
						}
						var __t_and_338 bool = false
						if (__t_and_335) && ((gopurs_runtime.Apply2(_dollar_cse_34_16_325.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_336 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V4
							_ = arrayEq_arg_336
							arrayEq_arg_337 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V4
							_ = arrayEq_arg_337
							__t_and_338 = func() bool {
								arrayEq_leftValue := arrayEq_arg_336
								arrayEq_rightValue := arrayEq_arg_337
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_341 bool = false
						if __t_and_338 {
							arrayEq_arg_339 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V5
							_ = arrayEq_arg_339
							arrayEq_arg_340 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V5
							_ = arrayEq_arg_340
							__t_and_341 = func() bool {
								arrayEq_leftValue := arrayEq_arg_339
								arrayEq_rightValue := arrayEq_arg_340
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_342 = ((__t_and_341) && (Call_Main___gopurs_lifted_14(__local_var_17_326, __local_var_18_327, __local_var_19_328, _dollar_cse_34_16_325, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_14(__local_var_17_326, __local_var_18_327, __local_var_19_328, _dollar_cse_34_16_325, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V7.P_nested)))
					}
					__t343 = gopurs_runtime.Bool(__t_and_342)
					goto end_branch_343
				}
			}
			{
				__t343 = gopurs_runtime.Bool((_dollar_x_21.Type == 9 && _dollar_x_21.IntVal == 1168316772) && ((_dollar_y_22.Type == 9 && _dollar_y_22.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_15_324.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_21.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_22.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_343:
			return __t343
		})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_74(), Get_Main_m6_prime_()), gopurs_runtime.Array1(Get_Main_m6())).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_323, __ffi_effect_arg_344)
		__ffi_effect_arg_346 := "sequence - m7"
		_ = __ffi_effect_arg_346
		var __local_var_16_347 *Constructor_Data_Eq_Eq[[][]struct {
			P_nested struct {
				P_a           string
				P_arrayIgnore []int64
				P_fIgnore     []int64
				P_fa          []string
				P_ignore      int64
				P_zArrayA     []string
			}
		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_75()))
		_ = __local_var_16_347
		var _dollar_cse_34_17_348 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_76()))
		_ = _dollar_cse_34_17_348
		__local_var_18_349 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_18_349
		__local_var_19_350 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_19_350
		var __local_var_20_351 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_77()))
		_ = __local_var_20_351
		__ffi_effect_arg_367 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_22 gopurs_runtime.Value, _dollar_y_23 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t366 gopurs_runtime.Value
			if _dollar_x_22.Type == 9 {
				switch _dollar_x_22.IntVal {
				case 3852365315:
					__t366 = gopurs_runtime.Bool((_dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 3852365315))
					goto end_branch_366
				case 769986722:
					__t366 = gopurs_runtime.Bool((_dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_17_348.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V1)).IntVal) != (0))))
					goto end_branch_366
				case 2727978561:
					__t366 = gopurs_runtime.Bool((_dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0)))
					goto end_branch_366
				case 1830062304:
					var __t_and_355 bool = false
					if _dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 1830062304 {
						arrayEq_arg_353 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0
						_ = arrayEq_arg_353
						arrayEq_arg_354 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0
						_ = arrayEq_arg_354
						__t_and_355 = func() bool {
							arrayEq_leftValue := arrayEq_arg_353
							arrayEq_rightValue := arrayEq_arg_354
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t366 = gopurs_runtime.Bool(__t_and_355)
					goto end_branch_366
				case 3190619783:
					__t366 = gopurs_runtime.Bool((_dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 3190619783) && (Call_Main___gopurs_lifted_15(__local_var_18_349, __local_var_19_350, __local_var_20_351, _dollar_cse_34_17_348, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0))))
					goto end_branch_366
				case 108241190:
					__t366 = gopurs_runtime.Bool((_dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 108241190) && (Call_Main___gopurs_lifted_15(__local_var_18_349, __local_var_19_350, __local_var_20_351, _dollar_cse_34_17_348, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0.P_nested))))
					goto end_branch_366
				case 2066233029:
					var __t_and_365 bool = false
					if _dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 2066233029 {
						var __t_and_358 bool = false
						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V1.StrVal())) {
							arrayEq_arg_356 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V2
							_ = arrayEq_arg_356
							arrayEq_arg_357 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V2
							_ = arrayEq_arg_357
							__t_and_358 = func() bool {
								arrayEq_leftValue := arrayEq_arg_356
								arrayEq_rightValue := arrayEq_arg_357
								arrayEq_left_358 := arrayEq_leftValue
								_ = arrayEq_left_358
								arrayEq_right_358 := arrayEq_rightValue
								_ = arrayEq_right_358
								return gopurs_runtime.EqualIntArray(arrayEq_left_358, arrayEq_right_358)
								return true
							}()
						}
						var __t_and_361 bool = false
						if (__t_and_358) && ((gopurs_runtime.Apply2(_dollar_cse_34_17_348.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_359 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V4
							_ = arrayEq_arg_359
							arrayEq_arg_360 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V4
							_ = arrayEq_arg_360
							__t_and_361 = func() bool {
								arrayEq_leftValue := arrayEq_arg_359
								arrayEq_rightValue := arrayEq_arg_360
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_364 bool = false
						if __t_and_361 {
							arrayEq_arg_362 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V5
							_ = arrayEq_arg_362
							arrayEq_arg_363 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V5
							_ = arrayEq_arg_363
							__t_and_364 = func() bool {
								arrayEq_leftValue := arrayEq_arg_362
								arrayEq_rightValue := arrayEq_arg_363
								if arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray {
									return gopurs_runtime.EqualByteArray(gopurs_runtime.ByteSlice(arrayEq_leftValue), gopurs_runtime.ByteSlice(arrayEq_rightValue))
								} else {
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
								}
								return true
							}()
						}
						__t_and_365 = ((__t_and_364) && (Call_Main___gopurs_lifted_15(__local_var_18_349, __local_var_19_350, __local_var_20_351, _dollar_cse_34_17_348, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_15(__local_var_18_349, __local_var_19_350, __local_var_20_351, _dollar_cse_34_17_348, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V7.P_nested)))
					}
					__t366 = gopurs_runtime.Bool(__t_and_365)
					goto end_branch_366
				}
			}
			{
				__t366 = gopurs_runtime.Bool((_dollar_x_22.Type == 9 && _dollar_x_22.IntVal == 1168316772) && ((_dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_16_347.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0).IntVal) != (0))))
			}
		end_branch_366:
			return __t366
		})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_79(), Get_Main_m7_prime_()), gopurs_runtime.Array1(Get_Main_m7())).IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_346, __ffi_effect_arg_367)
		__ffi_effect_arg_369 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_369)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_1_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_2_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_3_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_0_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_3()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = func() gopurs_runtime.Value {
			__local_var_2_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_3_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_4_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_5_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_6 gopurs_runtime.Value, rb_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_4_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_6
}

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_7
}

var cache_Main___cached_dict_8 gopurs_runtime.Value
var once_Main___cached_dict_8 sync.Once

func Get_Main___cached_dict_8() gopurs_runtime.Value {
	once_Main___cached_dict_8.Do(func() {
		cache_Main___cached_dict_8 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_8
}

var cache_Main___cached_dict_9 gopurs_runtime.Value
var once_Main___cached_dict_9 sync.Once

func Get_Main___cached_dict_9() gopurs_runtime.Value {
	once_Main___cached_dict_9.Do(func() {
		cache_Main___cached_dict_9 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_8()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_9
}

var cache_Main___cached_dict_10 gopurs_runtime.Value
var once_Main___cached_dict_10 sync.Once

func Get_Main___cached_dict_10() gopurs_runtime.Value {
	once_Main___cached_dict_10.Do(func() {
		cache_Main___cached_dict_10 = func() gopurs_runtime.Value {
			__local_var_3_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_4_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_5_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_6_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_7 gopurs_runtime.Value, rb_8 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_7, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_8, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_7, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_8, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_7, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_8, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_4_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_7, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_8, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_7, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_8, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_7, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_8, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_10
}

var cache_Main___cached_dict_11 gopurs_runtime.Value
var once_Main___cached_dict_11 sync.Once

func Get_Main___cached_dict_11() gopurs_runtime.Value {
	once_Main___cached_dict_11.Do(func() {
		cache_Main___cached_dict_11 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_11
}

var cache_Main___cached_dict_12 gopurs_runtime.Value
var once_Main___cached_dict_12 sync.Once

func Get_Main___cached_dict_12() gopurs_runtime.Value {
	once_Main___cached_dict_12.Do(func() {
		cache_Main___cached_dict_12 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_12
}

var cache_Main___cached_dict_13 gopurs_runtime.Value
var once_Main___cached_dict_13 sync.Once

func Get_Main___cached_dict_13() gopurs_runtime.Value {
	once_Main___cached_dict_13.Do(func() {
		cache_Main___cached_dict_13 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_13
}

var cache_Main___cached_dict_14 gopurs_runtime.Value
var once_Main___cached_dict_14 sync.Once

func Get_Main___cached_dict_14() gopurs_runtime.Value {
	once_Main___cached_dict_14.Do(func() {
		cache_Main___cached_dict_14 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_13()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_14
}

var cache_Main___cached_dict_15 gopurs_runtime.Value
var once_Main___cached_dict_15 sync.Once

func Get_Main___cached_dict_15() gopurs_runtime.Value {
	once_Main___cached_dict_15.Do(func() {
		cache_Main___cached_dict_15 = func() gopurs_runtime.Value {
			__local_var_4_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_5_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_6_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_7_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_8 gopurs_runtime.Value, rb_9 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_8, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_9, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_8, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_9, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_8, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_9, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_8, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_9, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_8, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_9, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_4_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_8, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_9, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_15
}

var cache_Main___cached_dict_16 gopurs_runtime.Value
var once_Main___cached_dict_16 sync.Once

func Get_Main___cached_dict_16() gopurs_runtime.Value {
	once_Main___cached_dict_16.Do(func() {
		cache_Main___cached_dict_16 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_16
}

var cache_Main___cached_dict_17 gopurs_runtime.Value
var once_Main___cached_dict_17 sync.Once

func Get_Main___cached_dict_17() gopurs_runtime.Value {
	once_Main___cached_dict_17.Do(func() {
		cache_Main___cached_dict_17 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_17
}

var cache_Main___cached_dict_18 gopurs_runtime.Value
var once_Main___cached_dict_18 sync.Once

func Get_Main___cached_dict_18() gopurs_runtime.Value {
	once_Main___cached_dict_18.Do(func() {
		cache_Main___cached_dict_18 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_18
}

var cache_Main___cached_dict_19 gopurs_runtime.Value
var once_Main___cached_dict_19 sync.Once

func Get_Main___cached_dict_19() gopurs_runtime.Value {
	once_Main___cached_dict_19.Do(func() {
		cache_Main___cached_dict_19 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_18()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_19
}

var cache_Main___cached_dict_20 gopurs_runtime.Value
var once_Main___cached_dict_20 sync.Once

func Get_Main___cached_dict_20() gopurs_runtime.Value {
	once_Main___cached_dict_20.Do(func() {
		cache_Main___cached_dict_20 = func() gopurs_runtime.Value {
			__local_var_5_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_6_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_7_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_8_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_9 gopurs_runtime.Value, rb_10 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_8_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_9, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_10, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_20
}

var cache_Main___cached_dict_21 gopurs_runtime.Value
var once_Main___cached_dict_21 sync.Once

func Get_Main___cached_dict_21() gopurs_runtime.Value {
	once_Main___cached_dict_21.Do(func() {
		cache_Main___cached_dict_21 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_21
}

var cache_Main___cached_dict_22 gopurs_runtime.Value
var once_Main___cached_dict_22 sync.Once

func Get_Main___cached_dict_22() gopurs_runtime.Value {
	once_Main___cached_dict_22.Do(func() {
		cache_Main___cached_dict_22 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_22
}

var cache_Main___cached_dict_23 gopurs_runtime.Value
var once_Main___cached_dict_23 sync.Once

func Get_Main___cached_dict_23() gopurs_runtime.Value {
	once_Main___cached_dict_23.Do(func() {
		cache_Main___cached_dict_23 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_23
}

var cache_Main___cached_dict_24 gopurs_runtime.Value
var once_Main___cached_dict_24 sync.Once

func Get_Main___cached_dict_24() gopurs_runtime.Value {
	once_Main___cached_dict_24.Do(func() {
		cache_Main___cached_dict_24 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_23()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_24
}

var cache_Main___cached_dict_25 gopurs_runtime.Value
var once_Main___cached_dict_25 sync.Once

func Get_Main___cached_dict_25() gopurs_runtime.Value {
	once_Main___cached_dict_25.Do(func() {
		cache_Main___cached_dict_25 = func() gopurs_runtime.Value {
			__local_var_6_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_7_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_8_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_9_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_10 gopurs_runtime.Value, rb_11 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_10, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_11, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_9_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_10, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_11, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_8_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_10, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_11, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_10, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_11, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_10, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_11, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_10, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_11, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_25
}

var cache_Main___cached_dict_26 gopurs_runtime.Value
var once_Main___cached_dict_26 sync.Once

func Get_Main___cached_dict_26() gopurs_runtime.Value {
	once_Main___cached_dict_26.Do(func() {
		cache_Main___cached_dict_26 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_26
}

var cache_Main___cached_dict_27 gopurs_runtime.Value
var once_Main___cached_dict_27 sync.Once

func Get_Main___cached_dict_27() gopurs_runtime.Value {
	once_Main___cached_dict_27.Do(func() {
		cache_Main___cached_dict_27 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_27
}

var cache_Main___cached_dict_28 gopurs_runtime.Value
var once_Main___cached_dict_28 sync.Once

func Get_Main___cached_dict_28() gopurs_runtime.Value {
	once_Main___cached_dict_28.Do(func() {
		cache_Main___cached_dict_28 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_28
}

var cache_Main___cached_dict_29 gopurs_runtime.Value
var once_Main___cached_dict_29 sync.Once

func Get_Main___cached_dict_29() gopurs_runtime.Value {
	once_Main___cached_dict_29.Do(func() {
		cache_Main___cached_dict_29 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_28()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_29
}

var cache_Main___cached_dict_30 gopurs_runtime.Value
var once_Main___cached_dict_30 sync.Once

func Get_Main___cached_dict_30() gopurs_runtime.Value {
	once_Main___cached_dict_30.Do(func() {
		cache_Main___cached_dict_30 = func() gopurs_runtime.Value {
			__local_var_7_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_8_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_9_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_10_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_11 gopurs_runtime.Value, rb_12 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_11, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_12, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_10_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_11, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_12, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_9_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_11, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_12, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_8_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_11, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_12, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_11, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_12, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_11, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_12, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_30
}

var cache_Main___cached_dict_31 gopurs_runtime.Value
var once_Main___cached_dict_31 sync.Once

func Get_Main___cached_dict_31() gopurs_runtime.Value {
	once_Main___cached_dict_31.Do(func() {
		cache_Main___cached_dict_31 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_31
}

var cache_Main___cached_dict_32 gopurs_runtime.Value
var once_Main___cached_dict_32 sync.Once

func Get_Main___cached_dict_32() gopurs_runtime.Value {
	once_Main___cached_dict_32.Do(func() {
		cache_Main___cached_dict_32 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_32
}

var cache_Main___cached_dict_33 gopurs_runtime.Value
var once_Main___cached_dict_33 sync.Once

func Get_Main___cached_dict_33() gopurs_runtime.Value {
	once_Main___cached_dict_33.Do(func() {
		cache_Main___cached_dict_33 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_33
}

var cache_Main___cached_dict_34 gopurs_runtime.Value
var once_Main___cached_dict_34 sync.Once

func Get_Main___cached_dict_34() gopurs_runtime.Value {
	once_Main___cached_dict_34.Do(func() {
		cache_Main___cached_dict_34 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_33()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_34
}

var cache_Main___cached_dict_35 gopurs_runtime.Value
var once_Main___cached_dict_35 sync.Once

func Get_Main___cached_dict_35() gopurs_runtime.Value {
	once_Main___cached_dict_35.Do(func() {
		cache_Main___cached_dict_35 = func() gopurs_runtime.Value {
			__local_var_8_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_9_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_10_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_11_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_12 gopurs_runtime.Value, rb_13 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_12, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_13, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_11_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_12, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_13, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_10_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_12, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_13, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_9_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_12, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_13, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_12, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_13, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_8_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_12, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_13, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_35
}

var cache_Main___cached_dict_36 gopurs_runtime.Value
var once_Main___cached_dict_36 sync.Once

func Get_Main___cached_dict_36() gopurs_runtime.Value {
	once_Main___cached_dict_36.Do(func() {
		cache_Main___cached_dict_36 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_36
}

var cache_Main___cached_dict_37 gopurs_runtime.Value
var once_Main___cached_dict_37 sync.Once

func Get_Main___cached_dict_37() gopurs_runtime.Value {
	once_Main___cached_dict_37.Do(func() {
		cache_Main___cached_dict_37 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_37
}

var cache_Main___cached_dict_38 gopurs_runtime.Value
var once_Main___cached_dict_38 sync.Once

func Get_Main___cached_dict_38() gopurs_runtime.Value {
	once_Main___cached_dict_38.Do(func() {
		cache_Main___cached_dict_38 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_38
}

var cache_Main___cached_dict_39 gopurs_runtime.Value
var once_Main___cached_dict_39 sync.Once

func Get_Main___cached_dict_39() gopurs_runtime.Value {
	once_Main___cached_dict_39.Do(func() {
		cache_Main___cached_dict_39 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_38()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_39
}

var cache_Main___cached_dict_40 gopurs_runtime.Value
var once_Main___cached_dict_40 sync.Once

func Get_Main___cached_dict_40() gopurs_runtime.Value {
	once_Main___cached_dict_40.Do(func() {
		cache_Main___cached_dict_40 = func() gopurs_runtime.Value {
			__local_var_9_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_10_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_11_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_12_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_13 gopurs_runtime.Value, rb_14 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_12_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_11_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_10_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_9_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_13, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_14, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_40
}

var cache_Main___cached_dict_41 gopurs_runtime.Value
var once_Main___cached_dict_41 sync.Once

func Get_Main___cached_dict_41() gopurs_runtime.Value {
	once_Main___cached_dict_41.Do(func() {
		cache_Main___cached_dict_41 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_41
}

var cache_Main___cached_dict_42 gopurs_runtime.Value
var once_Main___cached_dict_42 sync.Once

func Get_Main___cached_dict_42() gopurs_runtime.Value {
	once_Main___cached_dict_42.Do(func() {
		cache_Main___cached_dict_42 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_42
}

var cache_Main___cached_dict_43 gopurs_runtime.Value
var once_Main___cached_dict_43 sync.Once

func Get_Main___cached_dict_43() gopurs_runtime.Value {
	once_Main___cached_dict_43.Do(func() {
		cache_Main___cached_dict_43 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_43
}

var cache_Main___cached_dict_44 gopurs_runtime.Value
var once_Main___cached_dict_44 sync.Once

func Get_Main___cached_dict_44() gopurs_runtime.Value {
	once_Main___cached_dict_44.Do(func() {
		cache_Main___cached_dict_44 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_43()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_44
}

var cache_Main___cached_dict_45 gopurs_runtime.Value
var once_Main___cached_dict_45 sync.Once

func Get_Main___cached_dict_45() gopurs_runtime.Value {
	once_Main___cached_dict_45.Do(func() {
		cache_Main___cached_dict_45 = func() gopurs_runtime.Value {
			__local_var_10_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_11_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_12_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_13_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_14 gopurs_runtime.Value, rb_15 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_14, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_15, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_13_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_14, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_15, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_12_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_14, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_15, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_11_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_14, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_15, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_14, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_15, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_10_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_14, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_15, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_45
}

var cache_Main___cached_dict_46 gopurs_runtime.Value
var once_Main___cached_dict_46 sync.Once

func Get_Main___cached_dict_46() gopurs_runtime.Value {
	once_Main___cached_dict_46.Do(func() {
		cache_Main___cached_dict_46 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_46
}

var cache_Main___cached_dict_47 gopurs_runtime.Value
var once_Main___cached_dict_47 sync.Once

func Get_Main___cached_dict_47() gopurs_runtime.Value {
	once_Main___cached_dict_47.Do(func() {
		cache_Main___cached_dict_47 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_47
}

var cache_Main___cached_dict_48 gopurs_runtime.Value
var once_Main___cached_dict_48 sync.Once

func Get_Main___cached_dict_48() gopurs_runtime.Value {
	once_Main___cached_dict_48.Do(func() {
		cache_Main___cached_dict_48 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_48
}

var cache_Main___cached_dict_49 gopurs_runtime.Value
var once_Main___cached_dict_49 sync.Once

func Get_Main___cached_dict_49() gopurs_runtime.Value {
	once_Main___cached_dict_49.Do(func() {
		cache_Main___cached_dict_49 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_48()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_49
}

var cache_Main___cached_dict_50 gopurs_runtime.Value
var once_Main___cached_dict_50 sync.Once

func Get_Main___cached_dict_50() gopurs_runtime.Value {
	once_Main___cached_dict_50.Do(func() {
		cache_Main___cached_dict_50 = func() gopurs_runtime.Value {
			__local_var_11_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_12_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_13_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_14_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_15 gopurs_runtime.Value, rb_16 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_15, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_16, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_14_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_15, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_16, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_13_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_15, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_16, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_12_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_15, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_16, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_15, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_16, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_11_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_15, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_16, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_50
}

var cache_Main___cached_dict_51 gopurs_runtime.Value
var once_Main___cached_dict_51 sync.Once

func Get_Main___cached_dict_51() gopurs_runtime.Value {
	once_Main___cached_dict_51.Do(func() {
		cache_Main___cached_dict_51 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_51
}

var cache_Main___cached_dict_52 gopurs_runtime.Value
var once_Main___cached_dict_52 sync.Once

func Get_Main___cached_dict_52() gopurs_runtime.Value {
	once_Main___cached_dict_52.Do(func() {
		cache_Main___cached_dict_52 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_52
}

var cache_Main___cached_dict_53 gopurs_runtime.Value
var once_Main___cached_dict_53 sync.Once

func Get_Main___cached_dict_53() gopurs_runtime.Value {
	once_Main___cached_dict_53.Do(func() {
		cache_Main___cached_dict_53 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_53
}

var cache_Main___cached_dict_54 gopurs_runtime.Value
var once_Main___cached_dict_54 sync.Once

func Get_Main___cached_dict_54() gopurs_runtime.Value {
	once_Main___cached_dict_54.Do(func() {
		cache_Main___cached_dict_54 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_53()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_54
}

var cache_Main___cached_dict_55 gopurs_runtime.Value
var once_Main___cached_dict_55 sync.Once

func Get_Main___cached_dict_55() gopurs_runtime.Value {
	once_Main___cached_dict_55.Do(func() {
		cache_Main___cached_dict_55 = func() gopurs_runtime.Value {
			__local_var_12_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_13_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_14_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_15_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_16 gopurs_runtime.Value, rb_17 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_15_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_14_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_13_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_12_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_55
}

var cache_Main___cached_dict_56 gopurs_runtime.Value
var once_Main___cached_dict_56 sync.Once

func Get_Main___cached_dict_56() gopurs_runtime.Value {
	once_Main___cached_dict_56.Do(func() {
		cache_Main___cached_dict_56 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_56
}

var cache_Main___cached_dict_57 gopurs_runtime.Value
var once_Main___cached_dict_57 sync.Once

func Get_Main___cached_dict_57() gopurs_runtime.Value {
	once_Main___cached_dict_57.Do(func() {
		cache_Main___cached_dict_57 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_57
}

var cache_Main___cached_dict_58 gopurs_runtime.Value
var once_Main___cached_dict_58 sync.Once

func Get_Main___cached_dict_58() gopurs_runtime.Value {
	once_Main___cached_dict_58.Do(func() {
		cache_Main___cached_dict_58 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_58
}

var cache_Main___cached_dict_59 gopurs_runtime.Value
var once_Main___cached_dict_59 sync.Once

func Get_Main___cached_dict_59() gopurs_runtime.Value {
	once_Main___cached_dict_59.Do(func() {
		cache_Main___cached_dict_59 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_58()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_59
}

var cache_Main___cached_dict_60 gopurs_runtime.Value
var once_Main___cached_dict_60 sync.Once

func Get_Main___cached_dict_60() gopurs_runtime.Value {
	once_Main___cached_dict_60.Do(func() {
		cache_Main___cached_dict_60 = func() gopurs_runtime.Value {
			__local_var_13_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_14_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_15_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_16_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_17 gopurs_runtime.Value, rb_18 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_16_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_15_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_14_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_13_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_17, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_18, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_60
}

var cache_Main___cached_dict_61 gopurs_runtime.Value
var once_Main___cached_dict_61 sync.Once

func Get_Main___cached_dict_61() gopurs_runtime.Value {
	once_Main___cached_dict_61.Do(func() {
		cache_Main___cached_dict_61 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_61
}

var cache_Main___cached_dict_62 gopurs_runtime.Value
var once_Main___cached_dict_62 sync.Once

func Get_Main___cached_dict_62() gopurs_runtime.Value {
	once_Main___cached_dict_62.Do(func() {
		cache_Main___cached_dict_62 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_62
}

var cache_Main___cached_dict_63 gopurs_runtime.Value
var once_Main___cached_dict_63 sync.Once

func Get_Main___cached_dict_63() gopurs_runtime.Value {
	once_Main___cached_dict_63.Do(func() {
		cache_Main___cached_dict_63 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_63
}

var cache_Main___cached_dict_64 gopurs_runtime.Value
var once_Main___cached_dict_64 sync.Once

func Get_Main___cached_dict_64() gopurs_runtime.Value {
	once_Main___cached_dict_64.Do(func() {
		cache_Main___cached_dict_64 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_63()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_64
}

var cache_Main___cached_dict_65 gopurs_runtime.Value
var once_Main___cached_dict_65 sync.Once

func Get_Main___cached_dict_65() gopurs_runtime.Value {
	once_Main___cached_dict_65.Do(func() {
		cache_Main___cached_dict_65 = func() gopurs_runtime.Value {
			__local_var_14_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_15_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_16_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_17_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_18 gopurs_runtime.Value, rb_19 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_18, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_19, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_17_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_18, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_19, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_16_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_18, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_19, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_15_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_18, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_19, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_18, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_19, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_14_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_18, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_19, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_65
}

var cache_Main___cached_dict_66 gopurs_runtime.Value
var once_Main___cached_dict_66 sync.Once

func Get_Main___cached_dict_66() gopurs_runtime.Value {
	once_Main___cached_dict_66.Do(func() {
		cache_Main___cached_dict_66 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_66
}

var cache_Main___cached_dict_67 gopurs_runtime.Value
var once_Main___cached_dict_67 sync.Once

func Get_Main___cached_dict_67() gopurs_runtime.Value {
	once_Main___cached_dict_67.Do(func() {
		cache_Main___cached_dict_67 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_67
}

var cache_Main___cached_dict_68 gopurs_runtime.Value
var once_Main___cached_dict_68 sync.Once

func Get_Main___cached_dict_68() gopurs_runtime.Value {
	once_Main___cached_dict_68.Do(func() {
		cache_Main___cached_dict_68 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_68
}

var cache_Main___cached_dict_69 gopurs_runtime.Value
var once_Main___cached_dict_69 sync.Once

func Get_Main___cached_dict_69() gopurs_runtime.Value {
	once_Main___cached_dict_69.Do(func() {
		cache_Main___cached_dict_69 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_68()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_69
}

var cache_Main___cached_dict_70 gopurs_runtime.Value
var once_Main___cached_dict_70 sync.Once

func Get_Main___cached_dict_70() gopurs_runtime.Value {
	once_Main___cached_dict_70.Do(func() {
		cache_Main___cached_dict_70 = func() gopurs_runtime.Value {
			__local_var_15_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_16_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_17_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_18_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_19 gopurs_runtime.Value, rb_20 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_19, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_20, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_18_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_19, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_20, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_17_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_19, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_20, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_16_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_19, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_20, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_19, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_20, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_15_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_19, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_20, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_70
}

var cache_Main___cached_dict_71 gopurs_runtime.Value
var once_Main___cached_dict_71 sync.Once

func Get_Main___cached_dict_71() gopurs_runtime.Value {
	once_Main___cached_dict_71.Do(func() {
		cache_Main___cached_dict_71 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_71
}

var cache_Main___cached_dict_72 gopurs_runtime.Value
var once_Main___cached_dict_72 sync.Once

func Get_Main___cached_dict_72() gopurs_runtime.Value {
	once_Main___cached_dict_72.Do(func() {
		cache_Main___cached_dict_72 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_72
}

var cache_Main___cached_dict_73 gopurs_runtime.Value
var once_Main___cached_dict_73 sync.Once

func Get_Main___cached_dict_73() gopurs_runtime.Value {
	once_Main___cached_dict_73.Do(func() {
		cache_Main___cached_dict_73 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_73
}

var cache_Main___cached_dict_74 gopurs_runtime.Value
var once_Main___cached_dict_74 sync.Once

func Get_Main___cached_dict_74() gopurs_runtime.Value {
	once_Main___cached_dict_74.Do(func() {
		cache_Main___cached_dict_74 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_73()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_74
}

var cache_Main___cached_dict_75 gopurs_runtime.Value
var once_Main___cached_dict_75 sync.Once

func Get_Main___cached_dict_75() gopurs_runtime.Value {
	once_Main___cached_dict_75.Do(func() {
		cache_Main___cached_dict_75 = func() gopurs_runtime.Value {
			__local_var_16_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_17_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_18_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_19_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_20 gopurs_runtime.Value, rb_21 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_20, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_21, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_19_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_20, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_21, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_18_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_20, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_21, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_17_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_20, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_21, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_20, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_21, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_16_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_20, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_21, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_75
}

var cache_Main___cached_dict_76 gopurs_runtime.Value
var once_Main___cached_dict_76 sync.Once

func Get_Main___cached_dict_76() gopurs_runtime.Value {
	once_Main___cached_dict_76.Do(func() {
		cache_Main___cached_dict_76 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_76
}

var cache_Main___cached_dict_77 gopurs_runtime.Value
var once_Main___cached_dict_77 sync.Once

func Get_Main___cached_dict_77() gopurs_runtime.Value {
	once_Main___cached_dict_77.Do(func() {
		cache_Main___cached_dict_77 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_77
}

var cache_Main___cached_dict_78 gopurs_runtime.Value
var once_Main___cached_dict_78 sync.Once

func Get_Main___cached_dict_78() gopurs_runtime.Value {
	once_Main___cached_dict_78.Do(func() {
		cache_Main___cached_dict_78 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_78
}

var cache_Main___cached_dict_79 gopurs_runtime.Value
var once_Main___cached_dict_79 sync.Once

func Get_Main___cached_dict_79() gopurs_runtime.Value {
	once_Main___cached_dict_79.Do(func() {
		cache_Main___cached_dict_79 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_78()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_79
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

func Call_Main_derived_Foldable_42(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(mdict_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar_cse_71_2_0 := gopurs_runtime.RecordGet(mdict_0_1, "mempty")
		_ = _dollar_cse_71_2_0
		var _dollar_cse_72_3_1 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_1, "Semigroup0"), gopurs_runtime.Value{}))
		_ = _dollar_cse_72_3_1
		return gopurs_runtime.Func2(func(_dollar_f_4 gopurs_runtime.Value, _dollar_m_5 gopurs_runtime.Value) gopurs_runtime.Value {
			if _dollar_m_5.Type == 9 {
				switch _dollar_m_5.IntVal {
				case 3852365315:
					return _dollar_cse_71_2_0
				case 769986722:
					var _dollar_cse_0_6_2 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_1, "Semigroup0"), gopurs_runtime.Value{}))
					_ = _dollar_cse_0_6_2
					return gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply(_dollar_f_4, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V0), func() gopurs_runtime.Value {
						arr_val_fr_3 := (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V1
						_ = arr_val_fr_3
						res_go_fr_3 := gopurs_runtime.RecordGet(mdict_0_1, "mempty")
						arr_go_fr_3 := arr_val_fr_3
						_ = arr_go_fr_3
						for i_fr_3 := len(arr_go_fr_3) - 1; i_fr_3 >= 0; i_fr_3-- {
							acc_fr_3 := res_go_fr_3
							_ = acc_fr_3
							v_fr_3 := arr_go_fr_3[i_fr_3]
							_ = v_fr_3
							res_go_fr_3 = gopurs_runtime.Apply2(_dollar_cse_0_6_2.V0, gopurs_runtime.Apply(_dollar_f_4, v_fr_3), acc_fr_3)
						}
						return res_go_fr_3
					}())
				case 2727978561:
					return _dollar_cse_71_2_0
				case 1830062304:
					return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldMap"), mdict_0_1, _dollar_f_4, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V0)
				case 3190619783:
					var _dollar_cse_0_6_4 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_1, "Semigroup0"), gopurs_runtime.Value{}))
					_ = _dollar_cse_0_6_4
					return gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply(_dollar_f_4, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V0.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldMap"), mdict_0_1, _dollar_f_4, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V0.P_fa)), func() gopurs_runtime.Value {
						arr_val_fr_5 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V0.P_zArrayA
						_ = arr_val_fr_5
						res_go_fr_5 := gopurs_runtime.RecordGet(mdict_0_1, "mempty")
						arr_go_fr_5 := arr_val_fr_5
						_ = arr_go_fr_5
						for i_fr_5 := len(arr_go_fr_5) - 1; i_fr_5 >= 0; i_fr_5-- {
							acc_fr_5 := res_go_fr_5
							_ = acc_fr_5
							v_fr_5 := arr_go_fr_5[i_fr_5]
							_ = v_fr_5
							res_go_fr_5 = gopurs_runtime.Apply2(_dollar_cse_0_6_4.V0, gopurs_runtime.Apply(_dollar_f_4, v_fr_5), acc_fr_5)
						}
						return res_go_fr_5
					}())
				case 108241190:
					var _dollar_cse_0_6_6 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_1, "Semigroup0"), gopurs_runtime.Value{}))
					_ = _dollar_cse_0_6_6
					return gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply(_dollar_f_4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V0.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldMap"), mdict_0_1, _dollar_f_4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V0.P_nested.P_fa)), func() gopurs_runtime.Value {
						arr_val_fr_7 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V0.P_nested.P_zArrayA
						_ = arr_val_fr_7
						res_go_fr_7 := gopurs_runtime.RecordGet(mdict_0_1, "mempty")
						arr_go_fr_7 := arr_val_fr_7
						_ = arr_go_fr_7
						for i_fr_7 := len(arr_go_fr_7) - 1; i_fr_7 >= 0; i_fr_7-- {
							acc_fr_7 := res_go_fr_7
							_ = acc_fr_7
							v_fr_7 := arr_go_fr_7[i_fr_7]
							_ = v_fr_7
							res_go_fr_7 = gopurs_runtime.Apply2(_dollar_cse_0_6_6.V0, gopurs_runtime.Apply(_dollar_f_4, v_fr_7), acc_fr_7)
						}
						return res_go_fr_7
					}())
				case 2066233029:
					var _dollar_cse_0_6_8 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_1, "Semigroup0"), gopurs_runtime.Value{}))
					_ = _dollar_cse_0_6_8
					var _dollar_cse_0_6_10 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_1, "Semigroup0"), gopurs_runtime.Value{}))
					_ = _dollar_cse_0_6_10
					var _dollar_cse_0_6_12 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_1, "Semigroup0"), gopurs_runtime.Value{}))
					_ = _dollar_cse_0_6_12
					return gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply(_dollar_f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V1), func() gopurs_runtime.Value {
						arr_val_fr_9 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V3
						_ = arr_val_fr_9
						res_go_fr_9 := gopurs_runtime.RecordGet(mdict_0_1, "mempty")
						arr_go_fr_9 := arr_val_fr_9
						_ = arr_go_fr_9
						for i_fr_9 := len(arr_go_fr_9) - 1; i_fr_9 >= 0; i_fr_9-- {
							acc_fr_9 := res_go_fr_9
							_ = acc_fr_9
							v_fr_9 := arr_go_fr_9[i_fr_9]
							_ = v_fr_9
							res_go_fr_9 = gopurs_runtime.Apply2(_dollar_cse_0_6_8.V0, gopurs_runtime.Apply(_dollar_f_4, v_fr_9), acc_fr_9)
						}
						return res_go_fr_9
					}()), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldMap"), mdict_0_1, _dollar_f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V4)), gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply(_dollar_f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V6.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldMap"), mdict_0_1, _dollar_f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V6.P_fa)), func() gopurs_runtime.Value {
						arr_val_fr_11 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V6.P_zArrayA
						_ = arr_val_fr_11
						res_go_fr_11 := gopurs_runtime.RecordGet(mdict_0_1, "mempty")
						arr_go_fr_11 := arr_val_fr_11
						_ = arr_go_fr_11
						for i_fr_11 := len(arr_go_fr_11) - 1; i_fr_11 >= 0; i_fr_11-- {
							acc_fr_11 := res_go_fr_11
							_ = acc_fr_11
							v_fr_11 := arr_go_fr_11[i_fr_11]
							_ = v_fr_11
							res_go_fr_11 = gopurs_runtime.Apply2(_dollar_cse_0_6_10.V0, gopurs_runtime.Apply(_dollar_f_4, v_fr_11), acc_fr_11)
						}
						return res_go_fr_11
					}())), gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply(_dollar_f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V7.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldMap"), mdict_0_1, _dollar_f_4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V7.P_nested.P_fa)), func() gopurs_runtime.Value {
						arr_val_fr_13 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V7.P_nested.P_zArrayA
						_ = arr_val_fr_13
						res_go_fr_13 := gopurs_runtime.RecordGet(mdict_0_1, "mempty")
						arr_go_fr_13 := arr_val_fr_13
						_ = arr_go_fr_13
						for i_fr_13 := len(arr_go_fr_13) - 1; i_fr_13 >= 0; i_fr_13-- {
							acc_fr_13 := res_go_fr_13
							_ = acc_fr_13
							v_fr_13 := arr_go_fr_13[i_fr_13]
							_ = v_fr_13
							res_go_fr_13 = gopurs_runtime.Apply2(_dollar_cse_0_6_12.V0, gopurs_runtime.Apply(_dollar_f_4, v_fr_13), acc_fr_13)
						}
						return res_go_fr_13
					}()))
				case 1168316772:
					return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldMap"), mdict_0_1, gopurs_runtime.Func(func(_dollar_mv0_6 gopurs_runtime.Value) gopurs_runtime.Value {
						__native_fn_16 := func(_dollar_mv1_7 GRec_Main_1408298119) gopurs_runtime.Value {
							var _dollar_cse_0_8_14 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_1, "Semigroup0"), gopurs_runtime.Value{}))
							_ = _dollar_cse_0_8_14
							return gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply2(_dollar_cse_72_3_1.V0, gopurs_runtime.Apply(_dollar_f_4, _dollar_mv1_7.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldMap"), mdict_0_1, _dollar_f_4, _dollar_mv1_7.P_nested.P_fa)), func() gopurs_runtime.Value {
								arr_val_fr_15 := _dollar_mv1_7.P_nested.P_zArrayA
								_ = arr_val_fr_15
								res_go_fr_15 := gopurs_runtime.RecordGet(mdict_0_1, "mempty")
								arr_go_fr_15 := arr_val_fr_15
								_ = arr_go_fr_15
								for i_fr_15 := len(arr_go_fr_15) - 1; i_fr_15 >= 0; i_fr_15-- {
									acc_fr_15 := res_go_fr_15
									_ = acc_fr_15
									v_fr_15 := arr_go_fr_15[i_fr_15]
									_ = v_fr_15
									res_go_fr_15 = gopurs_runtime.Apply2(_dollar_cse_0_8_14.V0, gopurs_runtime.Apply(_dollar_f_4, v_fr_15), acc_fr_15)
								}
								return res_go_fr_15
							}())
						}
						return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldMap"), mdict_0_1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_mv1_7 gopurs_runtime.Value) gopurs_runtime.Value {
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
								orig := _dollar_mv1_7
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
						}), __native_fn_16), _dollar_mv0_6)
					}), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_5.UnsafePtr).V0)
				}
			}
			{
				return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		})
	}), gopurs_runtime.Func3(func(_dollar_f_1 gopurs_runtime.Value, _dollar_z_2 gopurs_runtime.Value, _dollar_m_3 gopurs_runtime.Value) gopurs_runtime.Value {
		if _dollar_m_3.Type == 9 {
			switch _dollar_m_3.IntVal {
			case 3852365315:
				return _dollar_z_2
			case 769986722:
				arrayIntrinsic_arg_18 := _dollar_f_1
				arrayIntrinsic_arg_19 := gopurs_runtime.Apply2(_dollar_f_1, _dollar_z_2, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0)
				arrayIntrinsic_arg_20 := gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V1)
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
				return _dollar_z_2
			case 1830062304:
				return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldl"), _dollar_f_1, _dollar_z_2, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0)
			case 3190619783:
				arrayIntrinsic_arg_21 := _dollar_f_1
				arrayIntrinsic_arg_22 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldl"), _dollar_f_1, gopurs_runtime.Apply2(_dollar_f_1, _dollar_z_2, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_a), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_fa)
				arrayIntrinsic_arg_23 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_zArrayA)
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
				arrayIntrinsic_arg_24 := _dollar_f_1
				arrayIntrinsic_arg_25 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldl"), _dollar_f_1, gopurs_runtime.Apply2(_dollar_f_1, _dollar_z_2, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_nested.P_a), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_nested.P_fa)
				arrayIntrinsic_arg_26 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_nested.P_zArrayA)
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
				arrayIntrinsic_arg_27 := _dollar_f_1
				arrayIntrinsic_arg_28 := _dollar_f_1
				arrayIntrinsic_arg_29 := _dollar_f_1
				arrayIntrinsic_arg_30 := gopurs_runtime.Apply2(_dollar_f_1, _dollar_z_2, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V1)
				arrayIntrinsic_arg_31 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V3)
				arrayIntrinsic_arg_32 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldl"), _dollar_f_1, gopurs_runtime.Apply2(_dollar_f_1, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldl"), _dollar_f_1, func() gopurs_runtime.Value {
					arr_val_foldlArray10 := arrayIntrinsic_arg_31
					res_go_foldlArray10 := arrayIntrinsic_arg_30
					arr_go_foldlArray10 := gopurs_runtime.ArrayValues(arr_val_foldlArray10)
					_ = arr_go_foldlArray10
					for _, v_foldlArray10 := range arr_go_foldlArray10 {
						res_go_foldlArray10 = gopurs_runtime.Apply2(arrayIntrinsic_arg_29, res_go_foldlArray10, v_foldlArray10)
					}
					return res_go_foldlArray10
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V4), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V6.P_a), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V6.P_fa)
				arrayIntrinsic_arg_33 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V6.P_zArrayA)
				arrayIntrinsic_arg_34 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldl"), _dollar_f_1, gopurs_runtime.Apply2(_dollar_f_1, func() gopurs_runtime.Value {
					arr_val_foldlArray6 := arrayIntrinsic_arg_33
					res_go_foldlArray6 := arrayIntrinsic_arg_32
					arr_go_foldlArray6 := gopurs_runtime.ArrayValues(arr_val_foldlArray6)
					_ = arr_go_foldlArray6
					for _, v_foldlArray6 := range arr_go_foldlArray6 {
						res_go_foldlArray6 = gopurs_runtime.Apply2(arrayIntrinsic_arg_28, res_go_foldlArray6, v_foldlArray6)
					}
					return res_go_foldlArray6
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V7.P_nested.P_a), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V7.P_nested.P_fa)
				arrayIntrinsic_arg_35 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V7.P_nested.P_zArrayA)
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
				return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldl"), gopurs_runtime.Func2(func(_dollar_la0_4 gopurs_runtime.Value, _dollar_lv0_5 gopurs_runtime.Value) gopurs_runtime.Value {
					__native_fn_39 := func(_dollar_la1_6 gopurs_runtime.Value, _dollar_lv1_7 GRec_Main_1408298119) gopurs_runtime.Value {
						arrayIntrinsic_arg_36 := _dollar_f_1
						arrayIntrinsic_arg_37 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldl"), _dollar_f_1, gopurs_runtime.Apply2(_dollar_f_1, _dollar_la1_6, _dollar_lv1_7.P_nested.P_a), _dollar_lv1_7.P_nested.P_fa)
						arrayIntrinsic_arg_38 := gopurs_runtime.Array(_dollar_lv1_7.P_nested.P_zArrayA)
						return func() gopurs_runtime.Value {
							arr_val_foldlArray7 := arrayIntrinsic_arg_38
							res_go_foldlArray7 := arrayIntrinsic_arg_37
							arr_go_foldlArray7 := gopurs_runtime.ArrayValues(arr_val_foldlArray7)
							_ = arr_go_foldlArray7
							for _, v_foldlArray7 := range arr_go_foldlArray7 {
								res_go_foldlArray7 = gopurs_runtime.Apply2(arrayIntrinsic_arg_36, res_go_foldlArray7, v_foldlArray7)
							}
							return res_go_foldlArray7
						}()
					}
					return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldl"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(_dollar_la1_6 gopurs_runtime.Value, _dollar_lv1_7 gopurs_runtime.Value) gopurs_runtime.Value {
						return __native_fn_39(_dollar_la1_6, func() struct {
							P_nested struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							}
						} {
							orig := _dollar_lv1_7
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
					}), __native_fn_39), _dollar_la0_4, _dollar_lv0_5)
				}), _dollar_z_2, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0)
			}
		}
		{
			return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	}), gopurs_runtime.Func3(func(_dollar_f_1 gopurs_runtime.Value, _dollar_z_2 gopurs_runtime.Value, _dollar_m_3 gopurs_runtime.Value) gopurs_runtime.Value {
		if _dollar_m_3.Type == 9 {
			switch _dollar_m_3.IntVal {
			case 3852365315:
				return _dollar_z_2
			case 769986722:
				arrayIntrinsic_arg_41 := _dollar_f_1
				arrayIntrinsic_arg_42 := _dollar_z_2
				arrayIntrinsic_arg_43 := gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V1)
				return gopurs_runtime.Apply2(_dollar_f_1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0, func() gopurs_runtime.Value {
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
				return _dollar_z_2
			case 1830062304:
				return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldr"), _dollar_f_1, _dollar_z_2, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0)
			case 3190619783:
				arrayIntrinsic_arg_44 := _dollar_f_1
				arrayIntrinsic_arg_45 := _dollar_z_2
				arrayIntrinsic_arg_46 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_zArrayA)
				return gopurs_runtime.Apply2(_dollar_f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldr"), _dollar_f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray5 := arrayIntrinsic_arg_46
					res_go_foldrArray5 := arrayIntrinsic_arg_45
					arr_go_foldrArray5 := gopurs_runtime.ArrayValues(arr_val_foldrArray5)
					_ = arr_go_foldrArray5
					for i_foldrArray5 := len(arr_go_foldrArray5) - 1; i_foldrArray5 >= 0; i_foldrArray5-- {
						res_go_foldrArray5 = gopurs_runtime.Apply2(arrayIntrinsic_arg_44, arr_go_foldrArray5[i_foldrArray5], res_go_foldrArray5)
					}
					return res_go_foldrArray5
				}(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_fa))
			case 108241190:
				arrayIntrinsic_arg_47 := _dollar_f_1
				arrayIntrinsic_arg_48 := _dollar_z_2
				arrayIntrinsic_arg_49 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_nested.P_zArrayA)
				return gopurs_runtime.Apply2(_dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_nested.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldr"), _dollar_f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray5 := arrayIntrinsic_arg_49
					res_go_foldrArray5 := arrayIntrinsic_arg_48
					arr_go_foldrArray5 := gopurs_runtime.ArrayValues(arr_val_foldrArray5)
					_ = arr_go_foldrArray5
					for i_foldrArray5 := len(arr_go_foldrArray5) - 1; i_foldrArray5 >= 0; i_foldrArray5-- {
						res_go_foldrArray5 = gopurs_runtime.Apply2(arrayIntrinsic_arg_47, arr_go_foldrArray5[i_foldrArray5], res_go_foldrArray5)
					}
					return res_go_foldrArray5
				}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_nested.P_fa))
			case 2066233029:
				arrayIntrinsic_arg_50 := _dollar_f_1
				arrayIntrinsic_arg_51 := _dollar_f_1
				arrayIntrinsic_arg_52 := _dollar_f_1
				arrayIntrinsic_arg_53 := _dollar_z_2
				arrayIntrinsic_arg_54 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V7.P_nested.P_zArrayA)
				arrayIntrinsic_arg_55 := gopurs_runtime.Apply2(_dollar_f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V7.P_nested.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldr"), _dollar_f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray11 := arrayIntrinsic_arg_54
					res_go_foldrArray11 := arrayIntrinsic_arg_53
					arr_go_foldrArray11 := gopurs_runtime.ArrayValues(arr_val_foldrArray11)
					_ = arr_go_foldrArray11
					for i_foldrArray11 := len(arr_go_foldrArray11) - 1; i_foldrArray11 >= 0; i_foldrArray11-- {
						res_go_foldrArray11 = gopurs_runtime.Apply2(arrayIntrinsic_arg_52, arr_go_foldrArray11[i_foldrArray11], res_go_foldrArray11)
					}
					return res_go_foldrArray11
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V7.P_nested.P_fa))
				arrayIntrinsic_arg_56 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V6.P_zArrayA)
				arrayIntrinsic_arg_57 := gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldr"), _dollar_f_1, gopurs_runtime.Apply2(_dollar_f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V6.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldr"), _dollar_f_1, func() gopurs_runtime.Value {
					arr_val_foldrArray8 := arrayIntrinsic_arg_56
					res_go_foldrArray8 := arrayIntrinsic_arg_55
					arr_go_foldrArray8 := gopurs_runtime.ArrayValues(arr_val_foldrArray8)
					_ = arr_go_foldrArray8
					for i_foldrArray8 := len(arr_go_foldrArray8) - 1; i_foldrArray8 >= 0; i_foldrArray8-- {
						res_go_foldrArray8 = gopurs_runtime.Apply2(arrayIntrinsic_arg_51, arr_go_foldrArray8[i_foldrArray8], res_go_foldrArray8)
					}
					return res_go_foldrArray8
				}(), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V6.P_fa)), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V4)
				arrayIntrinsic_arg_58 := gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V3)
				return gopurs_runtime.Apply2(_dollar_f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V1, func() gopurs_runtime.Value {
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
				return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldr"), gopurs_runtime.Func2(func(_dollar_fv0_4 gopurs_runtime.Value, _dollar_fa0_5 gopurs_runtime.Value) gopurs_runtime.Value {
					__native_fn_62 := func(_dollar_fv1_6 GRec_Main_1408298119, _dollar_fa1_7 gopurs_runtime.Value) gopurs_runtime.Value {
						arrayIntrinsic_arg_59 := _dollar_f_1
						arrayIntrinsic_arg_60 := _dollar_fa1_7
						arrayIntrinsic_arg_61 := gopurs_runtime.Array(_dollar_fv1_6.P_nested.P_zArrayA)
						return gopurs_runtime.Apply2(_dollar_f_1, _dollar_fv1_6.P_nested.P_a, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldr"), _dollar_f_1, func() gopurs_runtime.Value {
							arr_val_foldrArray9 := arrayIntrinsic_arg_61
							res_go_foldrArray9 := arrayIntrinsic_arg_60
							arr_go_foldrArray9 := gopurs_runtime.ArrayValues(arr_val_foldrArray9)
							_ = arr_go_foldrArray9
							for i_foldrArray9 := len(arr_go_foldrArray9) - 1; i_foldrArray9 >= 0; i_foldrArray9-- {
								res_go_foldrArray9 = gopurs_runtime.Apply2(arrayIntrinsic_arg_59, arr_go_foldrArray9[i_foldrArray9], res_go_foldrArray9)
							}
							return res_go_foldrArray9
						}(), _dollar_fv1_6.P_nested.P_fa))
					}
					return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "foldr"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(_dollar_fv1_6 gopurs_runtime.Value, _dollar_fa1_7 gopurs_runtime.Value) gopurs_runtime.Value {
						return __native_fn_62(func() struct {
							P_nested struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							}
						} {
							orig := _dollar_fv1_6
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
						}(), _dollar_fa1_7)
					}), __native_fn_62), _dollar_fa0_5, _dollar_fv0_4)
				}), _dollar_z_2, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0)
			}
		}
		{
			return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	})}))}
}

func Call_Main_derived_Functor_41(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		if _dollar_m_2.Type == 9 {
			switch _dollar_m_2.IntVal {
			case 3852365315:
				return gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}
			case 769986722:
				arrayIntrinsic_arg_0 := _dollar_f_1
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1
				_ = arrayIntrinsic_arg_1
				return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0), func() []gopurs_runtime.Value {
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
				return _dollar_m_2
			case 1830062304:
				return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0)}))}
			case 3190619783:
				arrayIntrinsic_arg_2 := _dollar_f_1
				_ = arrayIntrinsic_arg_2
				arrayIntrinsic_arg_3 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_3
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2562909917{gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_a), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_arrayIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_fa), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_ignore, func() []gopurs_runtime.Value {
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
				}()}}))}
			case 108241190:
				arrayIntrinsic_arg_4 := _dollar_f_1
				_ = arrayIntrinsic_arg_4
				arrayIntrinsic_arg_5 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_5
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1408298119{GRec_Main_2562909917{gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_a), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_fa), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_ignore, func() []gopurs_runtime.Value {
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
				}()}}}))}
			case 2066233029:
				arrayIntrinsic_arg_6 := _dollar_f_1
				_ = arrayIntrinsic_arg_6
				arrayIntrinsic_arg_7 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V3
				_ = arrayIntrinsic_arg_7
				arrayIntrinsic_arg_8 := _dollar_f_1
				_ = arrayIntrinsic_arg_8
				arrayIntrinsic_arg_9 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_9
				arrayIntrinsic_arg_10 := _dollar_f_1
				_ = arrayIntrinsic_arg_10
				arrayIntrinsic_arg_11 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_11
				return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V2, func() []gopurs_runtime.Value {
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
				}(), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V4), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V5, GRec_Main_2562909917{gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_a), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_arrayIgnore, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_fa), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_ignore, func() []gopurs_runtime.Value {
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
				}()}, GRec_Main_1408298119{GRec_Main_2562909917{gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_a), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_arrayIgnore, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_fa), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_ignore, func() []gopurs_runtime.Value {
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
				}()}}}))}
			case 1168316772:
				__unboxed_fn_14 := func(_dollar_v2_3 GRec_Main_1408298119) GRec_Main_1408298119 {
					arrayIntrinsic_arg_12 := _dollar_f_1
					_ = arrayIntrinsic_arg_12
					arrayIntrinsic_arg_13 := _dollar_v2_3.P_nested.P_zArrayA
					_ = arrayIntrinsic_arg_13
					return GRec_Main_1408298119{GRec_Main_2562909917{gopurs_runtime.Apply(_dollar_f_1, _dollar_v2_3.P_nested.P_a), _dollar_v2_3.P_nested.P_arrayIgnore, _dollar_v2_3.P_nested.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, _dollar_v2_3.P_nested.P_fa), _dollar_v2_3.P_nested.P_ignore, func() []gopurs_runtime.Value {
						arr_val_arrayMap9 := arrayIntrinsic_arg_13
						_ = arr_val_arrayMap9
						arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
						arr_go_arrayMap9 := arr_val_arrayMap9
						_ = arr_go_arrayMap9
						res_go_arrayMap9 := make([]gopurs_runtime.Value, len(arr_go_arrayMap9))
						for i_arrayMap9, v_arrayMap9 := range arr_go_arrayMap9 {
							res_go_arrayMap9[i_arrayMap9] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap9)
						}
						return res_go_arrayMap9
					}()}}
				}
				__native_fn_15 := func(_dollar_v2_3 GRec_Main_1408298119) gopurs_runtime.Value {
					return func() gopurs_runtime.Value {
						orig := __unboxed_fn_14(_dollar_v2_3)
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2562909917(orig.P_nested))
					}()
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "map"), gopurs_runtime.WithFunctionDataPair(gopurs_runtime.Func(func(_dollar_v2_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return __native_fn_15(func() struct {
						P_nested struct {
							P_a           gopurs_runtime.Value
							P_arrayIgnore []int64
							P_fIgnore     gopurs_runtime.Value
							P_fa          gopurs_runtime.Value
							P_ignore      int64
							P_zArrayA     []gopurs_runtime.Value
						}
					} {
						orig := _dollar_v2_3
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
				}), __native_fn_15, __unboxed_fn_14)), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0)}))}
			}
		}
		{
			return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	})}))}
}

func Call_Main_derived_Traversable_43(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var _dollar_cse_78_1_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Call_Main_derived_Functor_41(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "Functor0"), gopurs_runtime.Value{})))
	_ = _dollar_cse_78_1_0
	var _dollar_cse_80_2_1 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Call_Main_derived_Foldable_42(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "Foldable1"), gopurs_runtime.Value{})))
	_ = _dollar_cse_80_2_1
	return gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer((&Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(_dollar_cse_80_2_1)}
	}), gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(_dollar_cse_78_1_0)}
	}), gopurs_runtime.Func(func(mdict_0_3 gopurs_runtime.Value) gopurs_runtime.Value {
		var _dollar_cse_75_4_2 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_3, "Apply0"), gopurs_runtime.Value{}))
		_ = _dollar_cse_75_4_2
		var _dollar_cse_76_5_3 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_75_4_2.V0, gopurs_runtime.Value{}))
		_ = _dollar_cse_76_5_3
		return gopurs_runtime.Func(func(_dollar_m_6 gopurs_runtime.Value) gopurs_runtime.Value {
			if _dollar_m_6.Type == 9 {
				switch _dollar_m_6.IntVal {
				case 3852365315:
					return gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_3, "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})
				case 769986722:
					return gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.Func2(func(_dollar_t0_7 gopurs_runtime.Value, _dollar_t1_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_7, gopurs_runtime.ArrayValues(_dollar_t1_8)}))}
					}), (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V0), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, gopurs_runtime.Func(func(_dollar_id_7 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_7
					}), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V1)))
				case 2727978561:
					return gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_3, "pure"), _dollar_m_6)
				case 1830062304:
					return gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.Func(func(_dollar_t0_7 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_7}))}
					}), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_id_7 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_7
					}), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V0))
				case 3190619783:
					__local_var_7_4 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V0
					__fcap_5 := __local_var_7_4.P_arrayIgnore
					__fcap_6 := __local_var_7_4.P_fIgnore
					__fcap_7 := __local_var_7_4.P_ignore
					__unboxed_fn_8 := func(_dollar_rt0_0_8 gopurs_runtime.Value, _dollar_rt0_3_9 gopurs_runtime.Value, _dollar_rt0_5_10 gopurs_runtime.Value) GRec_Main_2562909917 {
						return GRec_Main_2562909917{_dollar_rt0_0_8, __fcap_5, __fcap_6, _dollar_rt0_3_9, __fcap_7, gopurs_runtime.ArrayValues(_dollar_rt0_5_10)}
					}
					return gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_t0_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, UnboxRec_Main_2562909917(_dollar_t0_8)}))}
					}), func(_dollar_t0_8 GRec_Main_2562909917) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_8}))}
					}), gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(_dollar_rt0_0_8 gopurs_runtime.Value, _dollar_rt0_3_9 gopurs_runtime.Value, _dollar_rt0_5_10 gopurs_runtime.Value) gopurs_runtime.Value {
						return BoxRec_Main_2562909917(__unboxed_fn_8(_dollar_rt0_0_8, _dollar_rt0_3_9, _dollar_rt0_5_10))
					}), __unboxed_fn_8), __local_var_7_4.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_id_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_8
					}), __local_var_7_4.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, gopurs_runtime.Func(func(_dollar_id_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_8
					}), gopurs_runtime.Array(__local_var_7_4.P_zArrayA))))
				case 108241190:
					__local_var_7_9 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V0
					__unboxed_fn_10 := func(_dollar_rt0_0_8 GRec_Main_2562909917) GRec_Main_1408298119 {
						return GRec_Main_1408298119{_dollar_rt0_0_8}
					}
					__native_fn_11 := func(_dollar_rt0_0_8 GRec_Main_2562909917) gopurs_runtime.Value {
						return func() gopurs_runtime.Value {
							orig := __unboxed_fn_10(_dollar_rt0_0_8)
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2562909917(orig.P_nested))
						}()
					}
					__fcap_12 := __local_var_7_9.P_nested
					__unboxed_fn_13 := func(_dollar_rt1_0_8 gopurs_runtime.Value, _dollar_rt1_3_9 gopurs_runtime.Value, _dollar_rt1_5_10 gopurs_runtime.Value) GRec_Main_2562909917 {
						return GRec_Main_2562909917{_dollar_rt1_0_8, __fcap_12.P_arrayIgnore, __fcap_12.P_fIgnore, _dollar_rt1_3_9, __fcap_12.P_ignore, gopurs_runtime.ArrayValues(_dollar_rt1_5_10)}
					}
					return gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_t0_8 gopurs_runtime.Value) gopurs_runtime.Value {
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
							orig := _dollar_t0_8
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
					}), func(_dollar_t0_8 GRec_Main_1408298119) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_8}))}
					}), gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionDataPair(gopurs_runtime.Func(func(_dollar_rt0_0_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return __native_fn_11(UnboxRec_Main_2562909917(_dollar_rt0_0_8))
					}), __native_fn_11, __unboxed_fn_10), gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(_dollar_rt1_0_8 gopurs_runtime.Value, _dollar_rt1_3_9 gopurs_runtime.Value, _dollar_rt1_5_10 gopurs_runtime.Value) gopurs_runtime.Value {
						return BoxRec_Main_2562909917(__unboxed_fn_13(_dollar_rt1_0_8, _dollar_rt1_3_9, _dollar_rt1_5_10))
					}), __unboxed_fn_13), __local_var_7_9.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_id_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_8
					}), __local_var_7_9.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, gopurs_runtime.Func(func(_dollar_id_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_8
					}), gopurs_runtime.Array(__local_var_7_9.P_nested.P_zArrayA)))))
				case 2066233029:
					__local_var_7_14 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V0
					__local_var_8_15 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V2
					__local_var_9_16 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V5
					__local_var_10_17 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V6
					__local_var_11_18 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V7
					__fcap_19 := __local_var_10_17.P_arrayIgnore
					__fcap_20 := __local_var_10_17.P_fIgnore
					__fcap_21 := __local_var_10_17.P_ignore
					__unboxed_fn_22 := func(_dollar_rt0_0_12 gopurs_runtime.Value, _dollar_rt0_3_13 gopurs_runtime.Value, _dollar_rt0_5_14 gopurs_runtime.Value) GRec_Main_2562909917 {
						return GRec_Main_2562909917{_dollar_rt0_0_12, __fcap_19, __fcap_20, _dollar_rt0_3_13, __fcap_21, gopurs_runtime.ArrayValues(_dollar_rt0_5_14)}
					}
					__unboxed_fn_23 := func(_dollar_rt0_0_12 GRec_Main_2562909917) GRec_Main_1408298119 {
						return GRec_Main_1408298119{_dollar_rt0_0_12}
					}
					__native_fn_24 := func(_dollar_rt0_0_12 GRec_Main_2562909917) gopurs_runtime.Value {
						return func() gopurs_runtime.Value {
							orig := __unboxed_fn_23(_dollar_rt0_0_12)
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2562909917(orig.P_nested))
						}()
					}
					__fcap_25 := __local_var_11_18.P_nested
					__unboxed_fn_26 := func(_dollar_rt1_0_12 gopurs_runtime.Value, _dollar_rt1_3_13 gopurs_runtime.Value, _dollar_rt1_5_14 gopurs_runtime.Value) GRec_Main_2562909917 {
						return GRec_Main_2562909917{_dollar_rt1_0_12, __fcap_25.P_arrayIgnore, __fcap_25.P_fIgnore, _dollar_rt1_3_13, __fcap_25.P_ignore, gopurs_runtime.ArrayValues(_dollar_rt1_5_14)}
					}
					return gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func5(func(_dollar_t1_12 gopurs_runtime.Value, _dollar_t3_13 gopurs_runtime.Value, _dollar_t4_14 gopurs_runtime.Value, _dollar_t6_15 gopurs_runtime.Value, _dollar_t7_16 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __local_var_7_14, _dollar_t1_12, __local_var_8_15, gopurs_runtime.ArrayValues(_dollar_t3_13), _dollar_t4_14, __local_var_9_16, UnboxRec_Main_2562909917(_dollar_t6_15), func() struct {
							P_nested struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							}
						} {
							orig := _dollar_t7_16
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
					}), func(_dollar_t1_12 gopurs_runtime.Value, _dollar_t3_13 []gopurs_runtime.Value, _dollar_t4_14 gopurs_runtime.Value, _dollar_t6_15 GRec_Main_2562909917, _dollar_t7_16 GRec_Main_1408298119) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __local_var_7_14, _dollar_t1_12, __local_var_8_15, _dollar_t3_13, _dollar_t4_14, __local_var_9_16, _dollar_t6_15, _dollar_t7_16}))}
					}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V1), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, gopurs_runtime.Func(func(_dollar_id_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_12
					}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_id_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_12
					}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V4)), gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(_dollar_rt0_0_12 gopurs_runtime.Value, _dollar_rt0_3_13 gopurs_runtime.Value, _dollar_rt0_5_14 gopurs_runtime.Value) gopurs_runtime.Value {
						return BoxRec_Main_2562909917(__unboxed_fn_22(_dollar_rt0_0_12, _dollar_rt0_3_13, _dollar_rt0_5_14))
					}), __unboxed_fn_22), __local_var_10_17.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_id_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_12
					}), __local_var_10_17.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, gopurs_runtime.Func(func(_dollar_id_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_12
					}), gopurs_runtime.Array(__local_var_10_17.P_zArrayA)))), gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionDataPair(gopurs_runtime.Func(func(_dollar_rt0_0_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return __native_fn_24(UnboxRec_Main_2562909917(_dollar_rt0_0_12))
					}), __native_fn_24, __unboxed_fn_23), gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(_dollar_rt1_0_12 gopurs_runtime.Value, _dollar_rt1_3_13 gopurs_runtime.Value, _dollar_rt1_5_14 gopurs_runtime.Value) gopurs_runtime.Value {
						return BoxRec_Main_2562909917(__unboxed_fn_26(_dollar_rt1_0_12, _dollar_rt1_3_13, _dollar_rt1_5_14))
					}), __unboxed_fn_26), __local_var_11_18.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_id_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_12
					}), __local_var_11_18.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, gopurs_runtime.Func(func(_dollar_id_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_12
					}), gopurs_runtime.Array(__local_var_11_18.P_nested.P_zArrayA)))))
				case 1168316772:
					return gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.Func(func(_dollar_t0_7 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_7}))}
					}), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_tv0_7 gopurs_runtime.Value) gopurs_runtime.Value {
						__native_fn_31 := func(_dollar_tv1_8 GRec_Main_1408298119) gopurs_runtime.Value {
							__unboxed_fn_27 := func(_dollar_rt2_0_9 GRec_Main_2562909917) GRec_Main_1408298119 {
								return GRec_Main_1408298119{_dollar_rt2_0_9}
							}
							__native_fn_28 := func(_dollar_rt2_0_9 GRec_Main_2562909917) gopurs_runtime.Value {
								return func() gopurs_runtime.Value {
									orig := __unboxed_fn_27(_dollar_rt2_0_9)
									_ = orig
									return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2562909917(orig.P_nested))
								}()
							}
							__fcap_29 := _dollar_tv1_8.P_nested
							__unboxed_fn_30 := func(_dollar_rt3_0_9 gopurs_runtime.Value, _dollar_rt3_3_10 gopurs_runtime.Value, _dollar_rt3_5_11 gopurs_runtime.Value) GRec_Main_2562909917 {
								return GRec_Main_2562909917{_dollar_rt3_0_9, __fcap_29.P_arrayIgnore, __fcap_29.P_fIgnore, _dollar_rt3_3_10, __fcap_29.P_ignore, gopurs_runtime.ArrayValues(_dollar_rt3_5_11)}
							}
							return gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionDataPair(gopurs_runtime.Func(func(_dollar_rt2_0_9 gopurs_runtime.Value) gopurs_runtime.Value {
								return __native_fn_28(UnboxRec_Main_2562909917(_dollar_rt2_0_9))
							}), __native_fn_28, __unboxed_fn_27), gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(_dollar_rt3_0_9 gopurs_runtime.Value, _dollar_rt3_3_10 gopurs_runtime.Value, _dollar_rt3_5_11 gopurs_runtime.Value) gopurs_runtime.Value {
								return BoxRec_Main_2562909917(__unboxed_fn_30(_dollar_rt3_0_9, _dollar_rt3_3_10, _dollar_rt3_5_11))
							}), __unboxed_fn_30), _dollar_tv1_8.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_id_9 gopurs_runtime.Value) gopurs_runtime.Value {
								return _dollar_id_9
							}), _dollar_tv1_8.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, gopurs_runtime.Func(func(_dollar_id_9 gopurs_runtime.Value) gopurs_runtime.Value {
								return _dollar_id_9
							}), gopurs_runtime.Array(_dollar_tv1_8.P_nested.P_zArrayA))))
						}
						return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_tv1_8 gopurs_runtime.Value) gopurs_runtime.Value {
							return __native_fn_31(func() struct {
								P_nested struct {
									P_a           gopurs_runtime.Value
									P_arrayIgnore []int64
									P_fIgnore     gopurs_runtime.Value
									P_fa          gopurs_runtime.Value
									P_ignore      int64
									P_zArrayA     []gopurs_runtime.Value
								}
							} {
								orig := _dollar_tv1_8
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
						}), __native_fn_31), _dollar_tv0_7)
					}), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V0))
				}
			}
			{
				return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		})
	}), gopurs_runtime.Func(func(mdict_0_3 gopurs_runtime.Value) gopurs_runtime.Value {
		var _dollar_cse_73_4_33 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_3, "Apply0"), gopurs_runtime.Value{}))
		_ = _dollar_cse_73_4_33
		var _dollar_cse_74_5_34 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_73_4_33.V0, gopurs_runtime.Value{}))
		_ = _dollar_cse_74_5_34
		return gopurs_runtime.Func2(func(_dollar_f_6 gopurs_runtime.Value, _dollar_m_7 gopurs_runtime.Value) gopurs_runtime.Value {
			if _dollar_m_7.Type == 9 {
				switch _dollar_m_7.IntVal {
				case 3852365315:
					return gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_3, "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})
				case 769986722:
					return gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.Func2(func(_dollar_t0_8 gopurs_runtime.Value, _dollar_t1_9 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_8, gopurs_runtime.ArrayValues(_dollar_t1_9)}))}
					}), gopurs_runtime.Apply(_dollar_f_6, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V0)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V1)))
				case 2727978561:
					return gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_3, "pure"), _dollar_m_7)
				case 1830062304:
					return gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.Func(func(_dollar_t0_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_8}))}
					}), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V0))
				case 3190619783:
					__local_var_8_35 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V0
					__fcap_36 := __local_var_8_35.P_arrayIgnore
					__fcap_37 := __local_var_8_35.P_fIgnore
					__fcap_38 := __local_var_8_35.P_ignore
					__unboxed_fn_39 := func(_dollar_rt0_0_9 gopurs_runtime.Value, _dollar_rt0_3_10 gopurs_runtime.Value, _dollar_rt0_5_11 gopurs_runtime.Value) GRec_Main_2562909917 {
						return GRec_Main_2562909917{_dollar_rt0_0_9, __fcap_36, __fcap_37, _dollar_rt0_3_10, __fcap_38, gopurs_runtime.ArrayValues(_dollar_rt0_5_11)}
					}
					return gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_t0_9 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, UnboxRec_Main_2562909917(_dollar_t0_9)}))}
					}), func(_dollar_t0_9 GRec_Main_2562909917) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_9}))}
					}), gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(_dollar_rt0_0_9 gopurs_runtime.Value, _dollar_rt0_3_10 gopurs_runtime.Value, _dollar_rt0_5_11 gopurs_runtime.Value) gopurs_runtime.Value {
						return BoxRec_Main_2562909917(__unboxed_fn_39(_dollar_rt0_0_9, _dollar_rt0_3_10, _dollar_rt0_5_11))
					}), __unboxed_fn_39), gopurs_runtime.Apply(_dollar_f_6, __local_var_8_35.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, __local_var_8_35.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array(__local_var_8_35.P_zArrayA))))
				case 108241190:
					__local_var_8_40 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V0
					__unboxed_fn_41 := func(_dollar_rt0_0_9 GRec_Main_2562909917) GRec_Main_1408298119 {
						return GRec_Main_1408298119{_dollar_rt0_0_9}
					}
					__native_fn_42 := func(_dollar_rt0_0_9 GRec_Main_2562909917) gopurs_runtime.Value {
						return func() gopurs_runtime.Value {
							orig := __unboxed_fn_41(_dollar_rt0_0_9)
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2562909917(orig.P_nested))
						}()
					}
					__fcap_43 := __local_var_8_40.P_nested
					__unboxed_fn_44 := func(_dollar_rt1_0_9 gopurs_runtime.Value, _dollar_rt1_3_10 gopurs_runtime.Value, _dollar_rt1_5_11 gopurs_runtime.Value) GRec_Main_2562909917 {
						return GRec_Main_2562909917{_dollar_rt1_0_9, __fcap_43.P_arrayIgnore, __fcap_43.P_fIgnore, _dollar_rt1_3_10, __fcap_43.P_ignore, gopurs_runtime.ArrayValues(_dollar_rt1_5_11)}
					}
					return gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_t0_9 gopurs_runtime.Value) gopurs_runtime.Value {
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
							orig := _dollar_t0_9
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
					}), func(_dollar_t0_9 GRec_Main_1408298119) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_9}))}
					}), gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.WithFunctionDataPair(gopurs_runtime.Func(func(_dollar_rt0_0_9 gopurs_runtime.Value) gopurs_runtime.Value {
						return __native_fn_42(UnboxRec_Main_2562909917(_dollar_rt0_0_9))
					}), __native_fn_42, __unboxed_fn_41), gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(_dollar_rt1_0_9 gopurs_runtime.Value, _dollar_rt1_3_10 gopurs_runtime.Value, _dollar_rt1_5_11 gopurs_runtime.Value) gopurs_runtime.Value {
						return BoxRec_Main_2562909917(__unboxed_fn_44(_dollar_rt1_0_9, _dollar_rt1_3_10, _dollar_rt1_5_11))
					}), __unboxed_fn_44), gopurs_runtime.Apply(_dollar_f_6, __local_var_8_40.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, __local_var_8_40.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array(__local_var_8_40.P_nested.P_zArrayA)))))
				case 2066233029:
					__local_var_8_45 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V0
					__local_var_9_46 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V2
					__local_var_10_47 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V5
					__local_var_11_48 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V6
					__local_var_12_49 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V7
					__fcap_50 := __local_var_11_48.P_arrayIgnore
					__fcap_51 := __local_var_11_48.P_fIgnore
					__fcap_52 := __local_var_11_48.P_ignore
					__unboxed_fn_53 := func(_dollar_rt0_0_13 gopurs_runtime.Value, _dollar_rt0_3_14 gopurs_runtime.Value, _dollar_rt0_5_15 gopurs_runtime.Value) GRec_Main_2562909917 {
						return GRec_Main_2562909917{_dollar_rt0_0_13, __fcap_50, __fcap_51, _dollar_rt0_3_14, __fcap_52, gopurs_runtime.ArrayValues(_dollar_rt0_5_15)}
					}
					__unboxed_fn_54 := func(_dollar_rt0_0_13 GRec_Main_2562909917) GRec_Main_1408298119 {
						return GRec_Main_1408298119{_dollar_rt0_0_13}
					}
					__native_fn_55 := func(_dollar_rt0_0_13 GRec_Main_2562909917) gopurs_runtime.Value {
						return func() gopurs_runtime.Value {
							orig := __unboxed_fn_54(_dollar_rt0_0_13)
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2562909917(orig.P_nested))
						}()
					}
					__fcap_56 := __local_var_12_49.P_nested
					__unboxed_fn_57 := func(_dollar_rt1_0_13 gopurs_runtime.Value, _dollar_rt1_3_14 gopurs_runtime.Value, _dollar_rt1_5_15 gopurs_runtime.Value) GRec_Main_2562909917 {
						return GRec_Main_2562909917{_dollar_rt1_0_13, __fcap_56.P_arrayIgnore, __fcap_56.P_fIgnore, _dollar_rt1_3_14, __fcap_56.P_ignore, gopurs_runtime.ArrayValues(_dollar_rt1_5_15)}
					}
					return gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func5(func(_dollar_t1_13 gopurs_runtime.Value, _dollar_t3_14 gopurs_runtime.Value, _dollar_t4_15 gopurs_runtime.Value, _dollar_t6_16 gopurs_runtime.Value, _dollar_t7_17 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __local_var_8_45, _dollar_t1_13, __local_var_9_46, gopurs_runtime.ArrayValues(_dollar_t3_14), _dollar_t4_15, __local_var_10_47, UnboxRec_Main_2562909917(_dollar_t6_16), func() struct {
							P_nested struct {
								P_a           gopurs_runtime.Value
								P_arrayIgnore []int64
								P_fIgnore     gopurs_runtime.Value
								P_fa          gopurs_runtime.Value
								P_ignore      int64
								P_zArrayA     []gopurs_runtime.Value
							}
						} {
							orig := _dollar_t7_17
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
					}), func(_dollar_t1_13 gopurs_runtime.Value, _dollar_t3_14 []gopurs_runtime.Value, _dollar_t4_15 gopurs_runtime.Value, _dollar_t6_16 GRec_Main_2562909917, _dollar_t7_17 GRec_Main_1408298119) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __local_var_8_45, _dollar_t1_13, __local_var_9_46, _dollar_t3_14, _dollar_t4_15, __local_var_10_47, _dollar_t6_16, _dollar_t7_17}))}
					}), gopurs_runtime.Apply(_dollar_f_6, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V1)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V4)), gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(_dollar_rt0_0_13 gopurs_runtime.Value, _dollar_rt0_3_14 gopurs_runtime.Value, _dollar_rt0_5_15 gopurs_runtime.Value) gopurs_runtime.Value {
						return BoxRec_Main_2562909917(__unboxed_fn_53(_dollar_rt0_0_13, _dollar_rt0_3_14, _dollar_rt0_5_15))
					}), __unboxed_fn_53), gopurs_runtime.Apply(_dollar_f_6, __local_var_11_48.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, __local_var_11_48.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array(__local_var_11_48.P_zArrayA)))), gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.WithFunctionDataPair(gopurs_runtime.Func(func(_dollar_rt0_0_13 gopurs_runtime.Value) gopurs_runtime.Value {
						return __native_fn_55(UnboxRec_Main_2562909917(_dollar_rt0_0_13))
					}), __native_fn_55, __unboxed_fn_54), gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(_dollar_rt1_0_13 gopurs_runtime.Value, _dollar_rt1_3_14 gopurs_runtime.Value, _dollar_rt1_5_15 gopurs_runtime.Value) gopurs_runtime.Value {
						return BoxRec_Main_2562909917(__unboxed_fn_57(_dollar_rt1_0_13, _dollar_rt1_3_14, _dollar_rt1_5_15))
					}), __unboxed_fn_57), gopurs_runtime.Apply(_dollar_f_6, __local_var_12_49.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, __local_var_12_49.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array(__local_var_12_49.P_nested.P_zArrayA)))))
				case 1168316772:
					return gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.Func(func(_dollar_t0_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_8}))}
					}), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_tv0_8 gopurs_runtime.Value) gopurs_runtime.Value {
						__native_fn_62 := func(_dollar_tv1_9 GRec_Main_1408298119) gopurs_runtime.Value {
							__unboxed_fn_58 := func(_dollar_rt2_0_10 GRec_Main_2562909917) GRec_Main_1408298119 {
								return GRec_Main_1408298119{_dollar_rt2_0_10}
							}
							__native_fn_59 := func(_dollar_rt2_0_10 GRec_Main_2562909917) gopurs_runtime.Value {
								return func() gopurs_runtime.Value {
									orig := __unboxed_fn_58(_dollar_rt2_0_10)
									_ = orig
									return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2562909917(orig.P_nested))
								}()
							}
							__fcap_60 := _dollar_tv1_9.P_nested
							__unboxed_fn_61 := func(_dollar_rt3_0_10 gopurs_runtime.Value, _dollar_rt3_3_11 gopurs_runtime.Value, _dollar_rt3_5_12 gopurs_runtime.Value) GRec_Main_2562909917 {
								return GRec_Main_2562909917{_dollar_rt3_0_10, __fcap_60.P_arrayIgnore, __fcap_60.P_fIgnore, _dollar_rt3_3_11, __fcap_60.P_ignore, gopurs_runtime.ArrayValues(_dollar_rt3_5_12)}
							}
							return gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.WithFunctionDataPair(gopurs_runtime.Func(func(_dollar_rt2_0_10 gopurs_runtime.Value) gopurs_runtime.Value {
								return __native_fn_59(UnboxRec_Main_2562909917(_dollar_rt2_0_10))
							}), __native_fn_59, __unboxed_fn_58), gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_33.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_34.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(_dollar_rt3_0_10 gopurs_runtime.Value, _dollar_rt3_3_11 gopurs_runtime.Value, _dollar_rt3_5_12 gopurs_runtime.Value) gopurs_runtime.Value {
								return BoxRec_Main_2562909917(__unboxed_fn_61(_dollar_rt3_0_10, _dollar_rt3_3_11, _dollar_rt3_5_12))
							}), __unboxed_fn_61), gopurs_runtime.Apply(_dollar_f_6, _dollar_tv1_9.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, _dollar_tv1_9.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array(_dollar_tv1_9.P_nested.P_zArrayA))))
						}
						return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_tv1_9 gopurs_runtime.Value) gopurs_runtime.Value {
							return __native_fn_62(func() struct {
								P_nested struct {
									P_a           gopurs_runtime.Value
									P_arrayIgnore []int64
									P_fIgnore     gopurs_runtime.Value
									P_fa          gopurs_runtime.Value
									P_ignore      int64
									P_zArrayA     []gopurs_runtime.Value
								}
							} {
								orig := _dollar_tv1_9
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
						}), __native_fn_62), _dollar_tv0_8)
					}), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V0))
				}
			}
			{
				return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		})
	})}))}
}

func Call_Main___gopurs_lifted_0(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_5_loop gopurs_runtime.Value, rb_6_loop gopurs_runtime.Value) bool {
	var ra_5 gopurs_runtime.Value = ra_5_loop
	_ = ra_5
	var rb_6 gopurs_runtime.Value = rb_6_loop
	_ = rb_6
	return ((gopurs_runtime.RecordGet(ra_5, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_6, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_5, "arrayIgnore"), gopurs_runtime.RecordGet(rb_6, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_5, "fIgnore"), gopurs_runtime.RecordGet(rb_6, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_5, "fa"), gopurs_runtime.RecordGet(rb_6, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_5, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_6, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_5, "zArrayA"), gopurs_runtime.RecordGet(rb_6, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_1(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_7_loop gopurs_runtime.Value, rb_8_loop gopurs_runtime.Value) bool {
	var ra_7 gopurs_runtime.Value = ra_7_loop
	_ = ra_7
	var rb_8 gopurs_runtime.Value = rb_8_loop
	_ = rb_8
	return ((gopurs_runtime.RecordGet(ra_7, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_8, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_7, "arrayIgnore"), gopurs_runtime.RecordGet(rb_8, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_7, "fIgnore"), gopurs_runtime.RecordGet(rb_8, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_7, "fa"), gopurs_runtime.RecordGet(rb_8, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_7, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_8, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_7, "zArrayA"), gopurs_runtime.RecordGet(rb_8, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_2(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_8_loop gopurs_runtime.Value, rb_9_loop gopurs_runtime.Value) bool {
	var ra_8 gopurs_runtime.Value = ra_8_loop
	_ = ra_8
	var rb_9 gopurs_runtime.Value = rb_9_loop
	_ = rb_9
	return ((gopurs_runtime.RecordGet(ra_8, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_9, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_8, "arrayIgnore"), gopurs_runtime.RecordGet(rb_9, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_8, "fIgnore"), gopurs_runtime.RecordGet(rb_9, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_8, "fa"), gopurs_runtime.RecordGet(rb_9, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_8, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_9, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_8, "zArrayA"), gopurs_runtime.RecordGet(rb_9, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_3(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_9_loop gopurs_runtime.Value, rb_10_loop gopurs_runtime.Value) bool {
	var ra_9 gopurs_runtime.Value = ra_9_loop
	_ = ra_9
	var rb_10 gopurs_runtime.Value = rb_10_loop
	_ = rb_10
	return ((gopurs_runtime.RecordGet(ra_9, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_10, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_9, "arrayIgnore"), gopurs_runtime.RecordGet(rb_10, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_9, "fIgnore"), gopurs_runtime.RecordGet(rb_10, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_9, "fa"), gopurs_runtime.RecordGet(rb_10, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_9, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_10, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_9, "zArrayA"), gopurs_runtime.RecordGet(rb_10, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_4(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_10_loop gopurs_runtime.Value, rb_11_loop gopurs_runtime.Value) bool {
	var ra_10 gopurs_runtime.Value = ra_10_loop
	_ = ra_10
	var rb_11 gopurs_runtime.Value = rb_11_loop
	_ = rb_11
	return ((gopurs_runtime.RecordGet(ra_10, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_11, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_10, "arrayIgnore"), gopurs_runtime.RecordGet(rb_11, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_10, "fIgnore"), gopurs_runtime.RecordGet(rb_11, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_10, "fa"), gopurs_runtime.RecordGet(rb_11, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_10, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_11, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_10, "zArrayA"), gopurs_runtime.RecordGet(rb_11, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_5(__cap_0 *Constructor_Data_Eq_Eq[[]int64], __cap_1 gopurs_runtime.Value, __cap_2 gopurs_runtime.Value, __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_11_loop gopurs_runtime.Value, rb_12_loop gopurs_runtime.Value) bool {
	var ra_11 gopurs_runtime.Value = ra_11_loop
	_ = ra_11
	var rb_12 gopurs_runtime.Value = rb_12_loop
	_ = rb_12
	return ((gopurs_runtime.RecordGet(ra_11, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_12, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_0.V0, gopurs_runtime.RecordGet(ra_11, "arrayIgnore"), gopurs_runtime.RecordGet(rb_12, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_2, gopurs_runtime.RecordGet(ra_11, "fIgnore"), gopurs_runtime.RecordGet(rb_12, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_11, "fa"), gopurs_runtime.RecordGet(rb_12, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_11, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_12, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_11, "zArrayA"), gopurs_runtime.RecordGet(rb_12, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_6(__cap_0 gopurs_runtime.Value, __cap_1 *Constructor_Data_Eq_Eq[[]int64], __cap_2 gopurs_runtime.Value, __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_12_loop gopurs_runtime.Value, rb_13_loop gopurs_runtime.Value) bool {
	var ra_12 gopurs_runtime.Value = ra_12_loop
	_ = ra_12
	var rb_13 gopurs_runtime.Value = rb_13_loop
	_ = rb_13
	return ((gopurs_runtime.RecordGet(ra_12, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_13, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_1.V0, gopurs_runtime.RecordGet(ra_12, "arrayIgnore"), gopurs_runtime.RecordGet(rb_13, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_12, "fIgnore"), gopurs_runtime.RecordGet(rb_13, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_2, gopurs_runtime.RecordGet(ra_12, "fa"), gopurs_runtime.RecordGet(rb_13, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_12, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_13, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_12, "zArrayA"), gopurs_runtime.RecordGet(rb_13, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_7(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_13_loop gopurs_runtime.Value, rb_14_loop gopurs_runtime.Value) bool {
	var ra_13 gopurs_runtime.Value = ra_13_loop
	_ = ra_13
	var rb_14 gopurs_runtime.Value = rb_14_loop
	_ = rb_14
	return ((gopurs_runtime.RecordGet(ra_13, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_14, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_13, "arrayIgnore"), gopurs_runtime.RecordGet(rb_14, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_13, "fIgnore"), gopurs_runtime.RecordGet(rb_14, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_13, "fa"), gopurs_runtime.RecordGet(rb_14, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_13, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_14, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_13, "zArrayA"), gopurs_runtime.RecordGet(rb_14, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_8(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_14_loop gopurs_runtime.Value, rb_15_loop gopurs_runtime.Value) bool {
	var ra_14 gopurs_runtime.Value = ra_14_loop
	_ = ra_14
	var rb_15 gopurs_runtime.Value = rb_15_loop
	_ = rb_15
	return ((gopurs_runtime.RecordGet(ra_14, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_15, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_14, "arrayIgnore"), gopurs_runtime.RecordGet(rb_15, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_14, "fIgnore"), gopurs_runtime.RecordGet(rb_15, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_14, "fa"), gopurs_runtime.RecordGet(rb_15, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_14, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_15, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_14, "zArrayA"), gopurs_runtime.RecordGet(rb_15, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_9(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_15_loop gopurs_runtime.Value, rb_16_loop gopurs_runtime.Value) bool {
	var ra_15 gopurs_runtime.Value = ra_15_loop
	_ = ra_15
	var rb_16 gopurs_runtime.Value = rb_16_loop
	_ = rb_16
	return ((gopurs_runtime.RecordGet(ra_15, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_16, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_15, "arrayIgnore"), gopurs_runtime.RecordGet(rb_16, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_15, "fIgnore"), gopurs_runtime.RecordGet(rb_16, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_15, "fa"), gopurs_runtime.RecordGet(rb_16, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_15, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_16, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_15, "zArrayA"), gopurs_runtime.RecordGet(rb_16, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_10(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_16_loop gopurs_runtime.Value, rb_17_loop gopurs_runtime.Value) bool {
	var ra_16 gopurs_runtime.Value = ra_16_loop
	_ = ra_16
	var rb_17 gopurs_runtime.Value = rb_17_loop
	_ = rb_17
	return ((gopurs_runtime.RecordGet(ra_16, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_17, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_16, "arrayIgnore"), gopurs_runtime.RecordGet(rb_17, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_16, "fIgnore"), gopurs_runtime.RecordGet(rb_17, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_16, "fa"), gopurs_runtime.RecordGet(rb_17, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_16, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_17, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_16, "zArrayA"), gopurs_runtime.RecordGet(rb_17, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_11(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_17_loop gopurs_runtime.Value, rb_18_loop gopurs_runtime.Value) bool {
	var ra_17 gopurs_runtime.Value = ra_17_loop
	_ = ra_17
	var rb_18 gopurs_runtime.Value = rb_18_loop
	_ = rb_18
	return ((gopurs_runtime.RecordGet(ra_17, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_18, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_17, "arrayIgnore"), gopurs_runtime.RecordGet(rb_18, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_17, "fIgnore"), gopurs_runtime.RecordGet(rb_18, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_17, "fa"), gopurs_runtime.RecordGet(rb_18, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_17, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_18, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_17, "zArrayA"), gopurs_runtime.RecordGet(rb_18, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_12(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_18_loop gopurs_runtime.Value, rb_19_loop gopurs_runtime.Value) bool {
	var ra_18 gopurs_runtime.Value = ra_18_loop
	_ = ra_18
	var rb_19 gopurs_runtime.Value = rb_19_loop
	_ = rb_19
	return ((gopurs_runtime.RecordGet(ra_18, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_19, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_18, "arrayIgnore"), gopurs_runtime.RecordGet(rb_19, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_18, "fIgnore"), gopurs_runtime.RecordGet(rb_19, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_18, "fa"), gopurs_runtime.RecordGet(rb_19, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_18, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_19, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_18, "zArrayA"), gopurs_runtime.RecordGet(rb_19, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_13(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_19_loop gopurs_runtime.Value, rb_20_loop gopurs_runtime.Value) bool {
	var ra_19 gopurs_runtime.Value = ra_19_loop
	_ = ra_19
	var rb_20 gopurs_runtime.Value = rb_20_loop
	_ = rb_20
	return ((gopurs_runtime.RecordGet(ra_19, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_20, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_19, "arrayIgnore"), gopurs_runtime.RecordGet(rb_20, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_19, "fIgnore"), gopurs_runtime.RecordGet(rb_20, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_19, "fa"), gopurs_runtime.RecordGet(rb_20, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_19, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_20, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_19, "zArrayA"), gopurs_runtime.RecordGet(rb_20, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_14(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_20_loop gopurs_runtime.Value, rb_21_loop gopurs_runtime.Value) bool {
	var ra_20 gopurs_runtime.Value = ra_20_loop
	_ = ra_20
	var rb_21 gopurs_runtime.Value = rb_21_loop
	_ = rb_21
	return ((gopurs_runtime.RecordGet(ra_20, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_21, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_20, "arrayIgnore"), gopurs_runtime.RecordGet(rb_21, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_20, "fIgnore"), gopurs_runtime.RecordGet(rb_21, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_20, "fa"), gopurs_runtime.RecordGet(rb_21, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_20, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_21, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_20, "zArrayA"), gopurs_runtime.RecordGet(rb_21, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_15(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_21_loop gopurs_runtime.Value, rb_22_loop gopurs_runtime.Value) bool {
	var ra_21 gopurs_runtime.Value = ra_21_loop
	_ = ra_21
	var rb_22 gopurs_runtime.Value = rb_22_loop
	_ = rb_22
	return ((gopurs_runtime.RecordGet(ra_21, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_22, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_21, "arrayIgnore"), gopurs_runtime.RecordGet(rb_22, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_21, "fIgnore"), gopurs_runtime.RecordGet(rb_22, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_21, "fa"), gopurs_runtime.RecordGet(rb_22, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_21, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_22, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_21, "zArrayA"), gopurs_runtime.RecordGet(rb_22, "zArrayA")).IntVal) != (0))))))
}

var cache_Main_recordValue_prime____nat GRec_Main_2023679871
var once_Main_recordValue_prime____nat sync.Once

func Get_Main_recordValue_prime____nat() GRec_Main_2023679871 {
	once_Main_recordValue_prime____nat.Do(func() {
		cache_Main_recordValue_prime____nat = GRec_Main_2023679871{[]string{"a"}, []int64{int64(2), int64(3)}, []int64{int64(4)}, [][]string{[]string{"b"}}, int64(1), [][]string{[]string{"c"}}}
	})
	return cache_Main_recordValue_prime____nat
}

func Rebox_Main_1431860450_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_419578083]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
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

func Rebox_Main_3790796878_1939691112(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_3698422306(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[][]GRec_Main_419578083] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[][]struct {
		P_nested struct {
			P_a           string
			P_arrayIgnore []int64
			P_fIgnore     []int64
			P_fa          []string
			P_ignore      int64
			P_zArrayA     []string
		}
	}])(unsafe.Pointer(in))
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

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("nested")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("a", "arrayIgnore", "fIgnore", "fa", "ignore", "zArrayA")
