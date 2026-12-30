package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	slices "slices"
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

//go:noinline
func Get_Main_M0() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0, gopurs_runtime.ArrayValues(value1)}))}
		})
	})
}

func Get_Main_M1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal}))}
	})
}

func Get_Main_M2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_M3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, UnboxRec_Main_2333658174(value0)}))}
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

var cache_Main_m0L gopurs_runtime.Value
var once_Main_m0L sync.Once

func Get_Main_m0L() gopurs_runtime.Value {
	once_Main_m0L.Do(func() {
		cache_Main_m0L = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(0)), func(_ca_src []int64) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.Int(_ca_v)
			}
			return _ca_out
		}([]int64{int64(1), int64(2)})}))}
	})
	return cache_Main_m0L
}

var cache_Main_m0R gopurs_runtime.Value
var once_Main_m0R sync.Once

func Get_Main_m0R() gopurs_runtime.Value {
	once_Main_m0R.Do(func() {
		cache_Main_m0R = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("0", 1), func(_ca_src []string) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
			}
			return _ca_out
		}([]string{"1", "2"})}))}
	})
	return cache_Main_m0R
}

var cache_Main_m2L gopurs_runtime.Value
var once_Main_m2L sync.Once

func Get_Main_m2L() gopurs_runtime.Value {
	once_Main_m2L.Do(func() {
		cache_Main_m2L = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.IntArray([]int64{int64(0), int64(1)})}))}
	})
	return cache_Main_m2L
}

var cache_Main_m2R gopurs_runtime.Value
var once_Main_m2R sync.Once

func Get_Main_m2R() gopurs_runtime.Value {
	once_Main_m2R.Do(func() {
		cache_Main_m2R = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray([]string{"0", "1"})}))}
	})
	return cache_Main_m2R
}

var cache_Main_recordValueL gopurs_runtime.Value
var once_Main_recordValueL sync.Once

func Get_Main_recordValueL() gopurs_runtime.Value {
	once_Main_recordValueL.Do(func() {
		cache_Main_recordValueL = BoxRec_Main_2937441285(Get_Main_recordValueL___nat())
	})
	return cache_Main_recordValueL
}

var cache_Main_recordValueR gopurs_runtime.Value
var once_Main_recordValueR sync.Once

func Get_Main_recordValueR() gopurs_runtime.Value {
	once_Main_recordValueR.Do(func() {
		cache_Main_recordValueR = BoxRec_Main_2033327781(Get_Main_recordValueR___nat())
	})
	return cache_Main_recordValueR
}

var cache_Main_m4L gopurs_runtime.Value
var once_Main_m4L sync.Once

func Get_Main_m4L() gopurs_runtime.Value {
	once_Main_m4L.Do(func() {
		cache_Main_m4L = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, func(_ca_src []*Constructor_Data_Tuple_Tuple[int64, []int64]) []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
				_ca_out := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = Rebox_Main_690815662_749979413(_ca_v)
				}
				return _ca_out
			}(record.P_recursiveA), func(_ca_src []int64) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.Int(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(Get_Main_recordValueL___nat())}}))}
	})
	return cache_Main_m4L
}

var cache_Main_m4R gopurs_runtime.Value
var once_Main_m4R sync.Once

func Get_Main_m4R() gopurs_runtime.Value {
	once_Main_m4R.Do(func() {
		cache_Main_m4R = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, func(_ca_src []*Constructor_Data_Tuple_Tuple[int64, []string]) []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
				_ca_out := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = Rebox_Main_1200068938_749979413(_ca_v)
				}
				return _ca_out
			}(record.P_recursiveA), func(_ca_src []string) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(Get_Main_recordValueR___nat())}}))}
	})
	return cache_Main_m4R
}

var cache_Main_m5L gopurs_runtime.Value
var once_Main_m5L sync.Once

func Get_Main_m5L() gopurs_runtime.Value {
	once_Main_m5L.Do(func() {
		cache_Main_m5L = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.Int(int64(1)), []int64{int64(2), int64(3)}, func(_ca_src []int64) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.Int(_ca_v)
			}
			return _ca_out
		}([]int64{int64(3), int64(4)}), gopurs_runtime.IntArray([]int64{int64(5), int64(6)}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, func(_ca_src []*Constructor_Data_Tuple_Tuple[int64, []int64]) []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
				_ca_out := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = Rebox_Main_690815662_749979413(_ca_v)
				}
				return _ca_out
			}(record.P_recursiveA), func(_ca_src []int64) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.Int(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(Get_Main_recordValueL___nat()), GRec_Main_1615181700{func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, func(_ca_src []*Constructor_Data_Tuple_Tuple[int64, []int64]) []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
				_ca_out := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = Rebox_Main_690815662_749979413(_ca_v)
				}
				return _ca_out
			}(record.P_recursiveA), func(_ca_src []int64) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.Int(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(Get_Main_recordValueL___nat())}}))}
	})
	return cache_Main_m5L
}

var cache_Main_m5R gopurs_runtime.Value
var once_Main_m5R sync.Once

func Get_Main_m5R() gopurs_runtime.Value {
	once_Main_m5R.Do(func() {
		cache_Main_m5R = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.StrWithCodeUnits("1", 1), []int64{int64(2), int64(3)}, func(_ca_src []string) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
			}
			return _ca_out
		}([]string{"3", "4"}), gopurs_runtime.StringArray([]string{"5", "6"}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, func(_ca_src []*Constructor_Data_Tuple_Tuple[int64, []string]) []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
				_ca_out := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = Rebox_Main_1200068938_749979413(_ca_v)
				}
				return _ca_out
			}(record.P_recursiveA), func(_ca_src []string) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(Get_Main_recordValueR___nat()), GRec_Main_1615181700{func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, func(_ca_src []*Constructor_Data_Tuple_Tuple[int64, []string]) []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
				_ca_out := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = Rebox_Main_1200068938_749979413(_ca_v)
				}
				return _ca_out
			}(record.P_recursiveA), func(_ca_src []string) []gopurs_runtime.Value {
				_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
				}
				return _ca_out
			}(record.P_zArrayA)}
		}(Get_Main_recordValueR___nat())}}))}
	})
	return cache_Main_m5R
}

var cache_Main_m6L gopurs_runtime.Value
var once_Main_m6L sync.Once

func Get_Main_m6L() gopurs_runtime.Value {
	once_Main_m6L.Do(func() {
		cache_Main_m6L = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(_ca_src [][][]int64) [][][]gopurs_runtime.Value {
			_ca_out := make([][][]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = func(_ca_src [][]int64) [][]gopurs_runtime.Value {
					_ca_out := make([][]gopurs_runtime.Value, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = func(_ca_src []int64) []gopurs_runtime.Value {
							_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = gopurs_runtime.Int(_ca_v)
							}
							return _ca_out
						}(_ca_v)
					}
					return _ca_out
				}(_ca_v)
			}
			return _ca_out
		}([][][]int64{[][]int64{[]int64{int64(1), int64(2)}}})}))}
	})
	return cache_Main_m6L
}

var cache_Main_m6R gopurs_runtime.Value
var once_Main_m6R sync.Once

func Get_Main_m6R() gopurs_runtime.Value {
	once_Main_m6R.Do(func() {
		cache_Main_m6R = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(_ca_src [][][]string) [][][]gopurs_runtime.Value {
			_ca_out := make([][][]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = func(_ca_src [][]string) [][]gopurs_runtime.Value {
					_ca_out := make([][]gopurs_runtime.Value, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = func(_ca_src []string) []gopurs_runtime.Value {
							_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
							}
							return _ca_out
						}(_ca_v)
					}
					return _ca_out
				}(_ca_v)
			}
			return _ca_out
		}([][][]string{[][]string{[]string{"1", "2"}}})}))}
	})
	return cache_Main_m6R
}

//go:noinline
func Get_Main_maTests() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "map - M0"
		_ = __ffi_effect_arg_1
		var _dollar_cse_3_0_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
		_ = _dollar_cse_3_0_2
		__local_var_1_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_1 gopurs_runtime.Value, _dollar_y_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_0_2.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V1).IntVal) != (0)))
		})})))})
		_ = __local_var_1_3
		__local_var_2_4 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_2_4
		__local_var_3_5 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_3_5
		var __local_var_4_6 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
		_ = __local_var_4_6
		var _dollar_cse_46_6_8 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_0_2))}))))
		_ = _dollar_cse_46_6_8
		var __t90 bool
		{
			var __t_tag_9 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_9
			if __t_tag_9.Type == 9 && __t_tag_9.IntVal == 3852365315 {
				var __t_tag_10 gopurs_runtime.Value = Get_Main_m0R()
				_ = __t_tag_10
				var __t_and_14 bool = false
				if __t_tag_10.Type == 9 && __t_tag_10.IntVal == 3852365315 {
					var __t_and_13 bool = false
					if (Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.IntVal)) == ((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0.StrVal()) {
						arrayIntrinsic_arg_11 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_11
						arrayIntrinsic_arg_12 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V1)
						_ = arrayIntrinsic_arg_12
						__t_and_13 = (gopurs_runtime.Apply2(_dollar_cse_3_0_2.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap12 := arrayIntrinsic_arg_12
							_ = arr_val_arrayMap12
							arr_go_arrayMap12 := arr_val_arrayMap12
							_ = arr_go_arrayMap12
							res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
							for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
								res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12)
							}
							return res_go_arrayMap12
						}()), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V1)).IntVal) != (0)
					}
					__t_and_14 = __t_and_13
				}
				__t90 = __t_and_14
				goto end_branch_90
			}
		}
		{
			var __t_tag_15 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_15
			if __t_tag_15.Type == 9 && __t_tag_15.IntVal == 769986722 {
				var __t_tag_16 gopurs_runtime.Value = Get_Main_m0R()
				_ = __t_tag_16
				__t90 = (__t_tag_16.Type == 9 && __t_tag_16.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0))
				goto end_branch_90
			}
		}
		{
			var __t_tag_17 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_17
			if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 2727978561 {
				var __t_tag_18 gopurs_runtime.Value = Get_Main_m0R()
				_ = __t_tag_18
				var __t_and_23 bool = false
				if __t_tag_18.Type == 9 && __t_tag_18.IntVal == 2727978561 {
					arrayIntrinsic_arg_19 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_19
					arrayIntrinsic_arg_20 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0
					_ = arrayIntrinsic_arg_20
					arrayEq_arg_21 := func() []string {
						arr_val_arrayMap11 := arrayIntrinsic_arg_20
						_ = arr_val_arrayMap11
						arr_go_arrayMap11 := gopurs_runtime.ArrayValues(arr_val_arrayMap11)
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11.IntVal)
						}
						return res_go_arrayMap11
					}()
					_ = arrayEq_arg_21
					arrayEq_arg_22 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0
					_ = arrayEq_arg_22
					__t_and_23 = func() bool {
						arrayEq_leftValue := arrayEq_arg_21
						arrayEq_rightValue := arrayEq_arg_22
						return gopurs_runtime.EqualStrArrayWithValue(arrayEq_leftValue, arrayEq_rightValue)
						return true
					}()
				}
				__t90 = __t_and_23
				goto end_branch_90
			}
		}
		{
			var __t_tag_24 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_24
			if __t_tag_24.Type == 9 && __t_tag_24.IntVal == 1830062304 {
				var __t_tag_25 gopurs_runtime.Value = Get_Main_m0R()
				_ = __t_tag_25
				var __t_and_35 bool = false
				if __t_tag_25.Type == 9 && __t_tag_25.IntVal == 1830062304 {
					arrayIntrinsic_arg_26 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_26
					arrayIntrinsic_arg_27 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_fa
					_ = arrayIntrinsic_arg_27
					arrayIntrinsic_arg_33 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_33
					arrayIntrinsic_arg_34 := func(_ca_src []gopurs_runtime.Value) []int64 {
						_ca_out := make([]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = _ca_v.IntVal
						}
						return _ca_out
					}((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_zArrayA)
					_ = arrayIntrinsic_arg_34
					__t_and_35 = Call_Main___gopurs_lifted_0(__local_var_1_3, __local_var_2_4, __local_var_3_5, __local_var_4_6, _dollar_cse_3_0_2, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_arrayIgnore), func() gopurs_runtime.Value {
						orig := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_empty
						_ = orig
						return gopurs_runtime.RecordDict0()
					}(), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap12 := arrayIntrinsic_arg_27
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := gopurs_runtime.ArrayValues(arr_val_arrayMap12)
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
						}
						return res_go_arrayMap12
					}()), gopurs_runtime.Int((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap12 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_recursiveA
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := arr_val_arrayMap12
						res_go_arrayMap12 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap12))
						if (len(arr_go_arrayMap12)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap12), 2985, "map", func(__par_lo_28 int64, __par_hi_28 int64) int64 {
								for i_arrayMap12 := __par_lo_28; i_arrayMap12 < __par_hi_28; i_arrayMap12++ {
									v_arrayMap12 := (arr_go_arrayMap12)[i_arrayMap12]
									_ = v_arrayMap12
									_ = v_arrayMap12
									arrayIntrinsic_arg_31 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_31
									arrayIntrinsic_arg_32 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap12).V1)
									_ = arrayIntrinsic_arg_32
									res_go_arrayMap12[i_arrayMap12] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap12).V0, func() []string {
										arr_val_arrayMap14 := arrayIntrinsic_arg_32
										_ = arr_val_arrayMap14
										arr_go_arrayMap14 := arr_val_arrayMap14
										_ = arr_go_arrayMap14
										res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
										for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
											res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
										}
										return res_go_arrayMap14
									}()})
								}
								return 0
							})
						} else {
							for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
								_ = v_arrayMap12
								arrayIntrinsic_arg_29 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_29
								arrayIntrinsic_arg_30 := func(_ca_src []gopurs_runtime.Value) []int64 {
									_ca_out := make([]int64, len(_ca_src))
									for _ca_i, _ca_v := range _ca_src {
										_ca_out[_ca_i] = _ca_v.IntVal
									}
									return _ca_out
								}((v_arrayMap12).V1)
								_ = arrayIntrinsic_arg_30
								res_go_arrayMap12[i_arrayMap12] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap12).V0, func() []string {
									arr_val_arrayMap14 := arrayIntrinsic_arg_30
									_ = arr_val_arrayMap14
									arr_go_arrayMap14 := arr_val_arrayMap14
									_ = arr_go_arrayMap14
									res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
									for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
										res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
									}
									return res_go_arrayMap14
								}()})
							}
						}
						return res_go_arrayMap12
					}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap12 := arrayIntrinsic_arg_34
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := arr_val_arrayMap12
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12)
						}
						return res_go_arrayMap12
					}())}), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0))
				}
				__t90 = __t_and_35
				goto end_branch_90
			}
		}
		{
			var __t_tag_36 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_36
			if __t_tag_36.Type == 9 && __t_tag_36.IntVal == 3190619783 {
				var __t_tag_37 gopurs_runtime.Value = Get_Main_m0R()
				_ = __t_tag_37
				var __t_and_47 bool = false
				if __t_tag_37.Type == 9 && __t_tag_37.IntVal == 3190619783 {
					arrayIntrinsic_arg_38 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_38
					arrayIntrinsic_arg_39 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_fa
					_ = arrayIntrinsic_arg_39
					arrayIntrinsic_arg_45 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_45
					arrayIntrinsic_arg_46 := func(_ca_src []gopurs_runtime.Value) []int64 {
						_ca_out := make([]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = _ca_v.IntVal
						}
						return _ca_out
					}((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_zArrayA)
					_ = arrayIntrinsic_arg_46
					__t_and_47 = Call_Main___gopurs_lifted_0(__local_var_1_3, __local_var_2_4, __local_var_3_5, __local_var_4_6, _dollar_cse_3_0_2, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_arrayIgnore), func() gopurs_runtime.Value {
						orig := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_empty
						_ = orig
						return gopurs_runtime.RecordDict0()
					}(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap12 := arrayIntrinsic_arg_39
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := gopurs_runtime.ArrayValues(arr_val_arrayMap12)
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12.IntVal)
						}
						return res_go_arrayMap12
					}()), gopurs_runtime.Int((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap12 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0.P_nested.P_recursiveA
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := arr_val_arrayMap12
						res_go_arrayMap12 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap12))
						if (len(arr_go_arrayMap12)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap12), 2985, "map", func(__par_lo_40 int64, __par_hi_40 int64) int64 {
								for i_arrayMap12 := __par_lo_40; i_arrayMap12 < __par_hi_40; i_arrayMap12++ {
									v_arrayMap12 := (arr_go_arrayMap12)[i_arrayMap12]
									_ = v_arrayMap12
									_ = v_arrayMap12
									arrayIntrinsic_arg_43 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_43
									arrayIntrinsic_arg_44 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap12).V1)
									_ = arrayIntrinsic_arg_44
									res_go_arrayMap12[i_arrayMap12] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap12).V0, func() []string {
										arr_val_arrayMap14 := arrayIntrinsic_arg_44
										_ = arr_val_arrayMap14
										arr_go_arrayMap14 := arr_val_arrayMap14
										_ = arr_go_arrayMap14
										res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
										for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
											res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
										}
										return res_go_arrayMap14
									}()})
								}
								return 0
							})
						} else {
							for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
								_ = v_arrayMap12
								arrayIntrinsic_arg_41 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_41
								arrayIntrinsic_arg_42 := func(_ca_src []gopurs_runtime.Value) []int64 {
									_ca_out := make([]int64, len(_ca_src))
									for _ca_i, _ca_v := range _ca_src {
										_ca_out[_ca_i] = _ca_v.IntVal
									}
									return _ca_out
								}((v_arrayMap12).V1)
								_ = arrayIntrinsic_arg_42
								res_go_arrayMap12[i_arrayMap12] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap12).V0, func() []string {
									arr_val_arrayMap14 := arrayIntrinsic_arg_42
									_ = arr_val_arrayMap14
									arr_go_arrayMap14 := arr_val_arrayMap14
									_ = arr_go_arrayMap14
									res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
									for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
										res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
									}
									return res_go_arrayMap14
								}()})
							}
						}
						return res_go_arrayMap12
					}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap12 := arrayIntrinsic_arg_46
						_ = arr_val_arrayMap12
						arr_go_arrayMap12 := arr_val_arrayMap12
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]string, len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = Data_Show_ShowIntImpl(v_arrayMap12)
						}
						return res_go_arrayMap12
					}())}), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0.P_nested))
				}
				__t90 = __t_and_47
				goto end_branch_90
			}
		}
		{
			var __t_tag_48 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_48
			if __t_tag_48.Type == 9 && __t_tag_48.IntVal == 108241190 {
				var __t_tag_49 gopurs_runtime.Value = Get_Main_m0R()
				_ = __t_tag_49
				var __t_and_84 bool = false
				if __t_tag_49.Type == 9 && __t_tag_49.IntVal == 108241190 {
					var __t_and_52 bool = false
					if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0)) && ((Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V1.IntVal)) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V1.StrVal())) {
						arrayEq_arg_50 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V2
						_ = arrayEq_arg_50
						arrayEq_arg_51 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V2
						_ = arrayEq_arg_51
						__t_and_52 = func() bool {
							arrayEq_leftValue := arrayEq_arg_50
							arrayEq_rightValue := arrayEq_arg_51
							arrayEq_left_52 := arrayEq_leftValue
							_ = arrayEq_left_52
							arrayEq_right_52 := arrayEq_rightValue
							_ = arrayEq_right_52
							return gopurs_runtime.EqualIntArray(arrayEq_left_52, arrayEq_right_52)
							return true
						}()
					}
					var __t_and_55 bool = false
					if __t_and_52 {
						arrayIntrinsic_arg_53 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_53
						arrayIntrinsic_arg_54 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V3)
						_ = arrayIntrinsic_arg_54
						__t_and_55 = (gopurs_runtime.Apply2(_dollar_cse_3_0_2.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap16 := arrayIntrinsic_arg_54
							_ = arr_val_arrayMap16
							arr_go_arrayMap16 := arr_val_arrayMap16
							_ = arr_go_arrayMap16
							res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
							for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
								res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16)
							}
							return res_go_arrayMap16
						}()), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V3)).IntVal) != (0)
					}
					var __t_and_60 bool = false
					if __t_and_55 {
						arrayIntrinsic_arg_56 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_56
						arrayIntrinsic_arg_57 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V4
						_ = arrayIntrinsic_arg_57
						arrayEq_arg_58 := func() []string {
							arr_val_arrayMap15 := arrayIntrinsic_arg_57
							_ = arr_val_arrayMap15
							arr_go_arrayMap15 := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
							_ = arr_go_arrayMap15
							res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
							for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
								res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15.IntVal)
							}
							return res_go_arrayMap15
						}()
						_ = arrayEq_arg_58
						arrayEq_arg_59 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V4
						_ = arrayEq_arg_59
						__t_and_60 = func() bool {
							arrayEq_leftValue := arrayEq_arg_58
							arrayEq_rightValue := arrayEq_arg_59
							return gopurs_runtime.EqualStrArrayWithValue(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					var __t_and_63 bool = false
					if __t_and_60 {
						arrayEq_arg_61 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V5
						_ = arrayEq_arg_61
						arrayEq_arg_62 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V5
						_ = arrayEq_arg_62
						__t_and_63 = func() bool {
							arrayEq_leftValue := arrayEq_arg_61
							arrayEq_rightValue := arrayEq_arg_62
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
					var __t_and_73 bool = false
					if __t_and_63 {
						arrayIntrinsic_arg_64 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_64
						arrayIntrinsic_arg_65 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_fa
						_ = arrayIntrinsic_arg_65
						arrayIntrinsic_arg_71 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_71
						arrayIntrinsic_arg_72 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_zArrayA)
						_ = arrayIntrinsic_arg_72
						__t_and_73 = Call_Main___gopurs_lifted_0(__local_var_1_3, __local_var_2_4, __local_var_3_5, __local_var_4_6, _dollar_cse_3_0_2, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_arrayIgnore), func() gopurs_runtime.Value {
							orig := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_empty
							_ = orig
							return gopurs_runtime.RecordDict0()
						}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap14 := arrayIntrinsic_arg_65
							_ = arr_val_arrayMap14
							arr_go_arrayMap14 := gopurs_runtime.ArrayValues(arr_val_arrayMap14)
							_ = arr_go_arrayMap14
							res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
							for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
								res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14.IntVal)
							}
							return res_go_arrayMap14
						}()), gopurs_runtime.Int((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
							arr_val_arrayMap14 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V6.P_recursiveA
							_ = arr_val_arrayMap14
							arr_go_arrayMap14 := arr_val_arrayMap14
							res_go_arrayMap14 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap14))
							if (len(arr_go_arrayMap14)) >= (2985) {
								gopurs_runtime.ParForRanges(len(arr_go_arrayMap14), 2985, "map", func(__par_lo_66 int64, __par_hi_66 int64) int64 {
									for i_arrayMap14 := __par_lo_66; i_arrayMap14 < __par_hi_66; i_arrayMap14++ {
										v_arrayMap14 := (arr_go_arrayMap14)[i_arrayMap14]
										_ = v_arrayMap14
										_ = v_arrayMap14
										arrayIntrinsic_arg_69 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_69
										arrayIntrinsic_arg_70 := func(_ca_src []gopurs_runtime.Value) []int64 {
											_ca_out := make([]int64, len(_ca_src))
											for _ca_i, _ca_v := range _ca_src {
												_ca_out[_ca_i] = _ca_v.IntVal
											}
											return _ca_out
										}((v_arrayMap14).V1)
										_ = arrayIntrinsic_arg_70
										res_go_arrayMap14[i_arrayMap14] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap14).V0, func() []string {
											arr_val_arrayMap16 := arrayIntrinsic_arg_70
											_ = arr_val_arrayMap16
											arr_go_arrayMap16 := arr_val_arrayMap16
											_ = arr_go_arrayMap16
											res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
											for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
												res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16)
											}
											return res_go_arrayMap16
										}()})
									}
									return 0
								})
							} else {
								for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
									_ = v_arrayMap14
									arrayIntrinsic_arg_67 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_67
									arrayIntrinsic_arg_68 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap14).V1)
									_ = arrayIntrinsic_arg_68
									res_go_arrayMap14[i_arrayMap14] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap14).V0, func() []string {
										arr_val_arrayMap16 := arrayIntrinsic_arg_68
										_ = arr_val_arrayMap16
										arr_go_arrayMap16 := arr_val_arrayMap16
										_ = arr_go_arrayMap16
										res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
										for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
											res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16)
										}
										return res_go_arrayMap16
									}()})
								}
							}
							return res_go_arrayMap14
						}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap14 := arrayIntrinsic_arg_72
							_ = arr_val_arrayMap14
							arr_go_arrayMap14 := arr_val_arrayMap14
							_ = arr_go_arrayMap14
							res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
							for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
								res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
							}
							return res_go_arrayMap14
						}())}), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V6))
					}
					var __t_and_83 bool = false
					if __t_and_73 {
						arrayIntrinsic_arg_74 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_74
						arrayIntrinsic_arg_75 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_fa
						_ = arrayIntrinsic_arg_75
						arrayIntrinsic_arg_81 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_81
						arrayIntrinsic_arg_82 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_zArrayA)
						_ = arrayIntrinsic_arg_82
						__t_and_83 = Call_Main___gopurs_lifted_0(__local_var_1_3, __local_var_2_4, __local_var_3_5, __local_var_4_6, _dollar_cse_3_0_2, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_arrayIgnore), func() gopurs_runtime.Value {
							orig := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_empty
							_ = orig
							return gopurs_runtime.RecordDict0()
						}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap13 := arrayIntrinsic_arg_75
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := gopurs_runtime.ArrayValues(arr_val_arrayMap13)
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
							}
							return res_go_arrayMap13
						}()), gopurs_runtime.Int((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
							arr_val_arrayMap13 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V7.P_nested.P_recursiveA
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := arr_val_arrayMap13
							res_go_arrayMap13 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap13))
							if (len(arr_go_arrayMap13)) >= (2985) {
								gopurs_runtime.ParForRanges(len(arr_go_arrayMap13), 2985, "map", func(__par_lo_76 int64, __par_hi_76 int64) int64 {
									for i_arrayMap13 := __par_lo_76; i_arrayMap13 < __par_hi_76; i_arrayMap13++ {
										v_arrayMap13 := (arr_go_arrayMap13)[i_arrayMap13]
										_ = v_arrayMap13
										_ = v_arrayMap13
										arrayIntrinsic_arg_79 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_79
										arrayIntrinsic_arg_80 := func(_ca_src []gopurs_runtime.Value) []int64 {
											_ca_out := make([]int64, len(_ca_src))
											for _ca_i, _ca_v := range _ca_src {
												_ca_out[_ca_i] = _ca_v.IntVal
											}
											return _ca_out
										}((v_arrayMap13).V1)
										_ = arrayIntrinsic_arg_80
										res_go_arrayMap13[i_arrayMap13] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap13).V0, func() []string {
											arr_val_arrayMap15 := arrayIntrinsic_arg_80
											_ = arr_val_arrayMap15
											arr_go_arrayMap15 := arr_val_arrayMap15
											_ = arr_go_arrayMap15
											res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
											for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
												res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15)
											}
											return res_go_arrayMap15
										}()})
									}
									return 0
								})
							} else {
								for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
									_ = v_arrayMap13
									arrayIntrinsic_arg_77 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_77
									arrayIntrinsic_arg_78 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap13).V1)
									_ = arrayIntrinsic_arg_78
									res_go_arrayMap13[i_arrayMap13] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap13).V0, func() []string {
										arr_val_arrayMap15 := arrayIntrinsic_arg_78
										_ = arr_val_arrayMap15
										arr_go_arrayMap15 := arr_val_arrayMap15
										_ = arr_go_arrayMap15
										res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
										for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
											res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15)
										}
										return res_go_arrayMap15
									}()})
								}
							}
							return res_go_arrayMap13
						}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap13 := arrayIntrinsic_arg_82
							_ = arr_val_arrayMap13
							arr_go_arrayMap13 := arr_val_arrayMap13
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13)
							}
							return res_go_arrayMap13
						}())}), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V7.P_nested))
					}
					__t_and_84 = __t_and_83
				}
				__t90 = __t_and_84
				goto end_branch_90
			}
		}
		{
			var __t_tag_85 gopurs_runtime.Value = Get_Main_m0L()
			_ = __t_tag_85
			if __t_tag_85.Type == 9 && __t_tag_85.IntVal == 2066233029 {
				var __t_tag_86 gopurs_runtime.Value = Get_Main_m0R()
				_ = __t_tag_86
				var __t_and_89 bool = false
				if __t_tag_86.Type == 9 && __t_tag_86.IntVal == 2066233029 {
					arrayIntrinsic_arg_87 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
					_ = arrayIntrinsic_arg_87
					arrayIntrinsic_arg_88 := func(_ca_src [][][]gopurs_runtime.Value) [][][]int64 {
						_ca_out := make([][][]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = func(_ca_src [][]gopurs_runtime.Value) [][]int64 {
								_ca_out := make([][]int64, len(_ca_src))
								for _ca_i, _ca_v := range _ca_src {
									_ca_out[_ca_i] = func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}(_ca_v)
								}
								return _ca_out
							}(_ca_v)
						}
						return _ca_out
					}((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0L().UnsafePtr).V0)
					_ = arrayIntrinsic_arg_88
					__t_and_89 = (gopurs_runtime.Apply2(_dollar_cse_46_6_8.V0, func() gopurs_runtime.Value {
						arr := func(_ca_src []gopurs_runtime.Value) [][][]gopurs_runtime.Value {
							_ca_out := make([][][]gopurs_runtime.Value, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = func() [][]gopurs_runtime.Value {
									arr := gopurs_runtime.ArrayValues(_ca_v)
									unboxed := make([][]gopurs_runtime.Value, len(arr))
									for i, v := range arr {
										unboxed[i] = gopurs_runtime.ArrayValues(v)
									}
									return unboxed
								}()
							}
							return _ca_out
						}(func() []gopurs_runtime.Value {
							arr_val_arrayMap11 := arrayIntrinsic_arg_88
							_ = arr_val_arrayMap11
							arrayIntrinsic_callback_89 := arrayIntrinsic_arg_87
							arr_go_arrayMap11 := arr_val_arrayMap11
							_ = arr_go_arrayMap11
							res_go_arrayMap11 := make([]gopurs_runtime.Value, len(arr_go_arrayMap11))
							for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
								res_go_arrayMap11[i_arrayMap11] = gopurs_runtime.Apply(arrayIntrinsic_callback_89, func() gopurs_runtime.Value {
									arr := v_arrayMap11
									boxed := make([]gopurs_runtime.Value, len(arr))
									for i, v := range arr {
										boxed[i] = gopurs_runtime.IntArray(v)
									}
									return gopurs_runtime.Array(boxed)
								}())
							}
							return res_go_arrayMap11
						}())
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
						arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0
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
					}()).IntVal) != (0)
				}
				__t90 = __t_and_89
				goto end_branch_90
			}
		}
		{
			__t90 = gopurs_runtime.Fail[bool]("Failed pattern match")
		}
	end_branch_90:
		__ffi_effect_arg_91 := __t90
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_91)
		__ffi_effect_arg_93 := "map - M1"
		__ffi_effect_arg_94 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_93, __ffi_effect_arg_94)
		__ffi_effect_arg_96 := "map - M2"
		_ = __ffi_effect_arg_96
		var _dollar_cse_3_3_97 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = _dollar_cse_3_3_97
		__local_var_4_98 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_4 gopurs_runtime.Value, _dollar_y_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_4.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_5.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_3_97.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_4.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_5.UnsafePtr).V1).IntVal) != (0)))
		})})))})
		_ = __local_var_4_98
		__local_var_5_99 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_5_99
		__local_var_6_100 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_6_100
		var __local_var_7_101 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
		_ = __local_var_7_101
		var _dollar_cse_46_9_103 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_3_97))}))))
		_ = _dollar_cse_46_9_103
		var __t185 bool
		{
			var __t_tag_104 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_104
			if __t_tag_104.Type == 9 && __t_tag_104.IntVal == 3852365315 {
				var __t_tag_105 gopurs_runtime.Value = Get_Main_m2R()
				_ = __t_tag_105
				var __t_and_109 bool = false
				if __t_tag_105.Type == 9 && __t_tag_105.IntVal == 3852365315 {
					var __t_and_108 bool = false
					if (Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.IntVal)) == ((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0.StrVal()) {
						arrayIntrinsic_arg_106 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_106
						arrayIntrinsic_arg_107 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V1)
						_ = arrayIntrinsic_arg_107
						__t_and_108 = (gopurs_runtime.Apply2(_dollar_cse_3_3_97.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap14 := arrayIntrinsic_arg_107
							_ = arr_val_arrayMap14
							arr_go_arrayMap14 := arr_val_arrayMap14
							_ = arr_go_arrayMap14
							res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
							for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
								res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
							}
							return res_go_arrayMap14
						}()), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V1)).IntVal) != (0)
					}
					__t_and_109 = __t_and_108
				}
				__t185 = __t_and_109
				goto end_branch_185
			}
		}
		{
			var __t_tag_110 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_110
			if __t_tag_110.Type == 9 && __t_tag_110.IntVal == 769986722 {
				var __t_tag_111 gopurs_runtime.Value = Get_Main_m2R()
				_ = __t_tag_111
				__t185 = (__t_tag_111.Type == 9 && __t_tag_111.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0))
				goto end_branch_185
			}
		}
		{
			var __t_tag_112 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_112
			if __t_tag_112.Type == 9 && __t_tag_112.IntVal == 2727978561 {
				var __t_tag_113 gopurs_runtime.Value = Get_Main_m2R()
				_ = __t_tag_113
				var __t_and_118 bool = false
				if __t_tag_113.Type == 9 && __t_tag_113.IntVal == 2727978561 {
					arrayIntrinsic_arg_114 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_114
					arrayIntrinsic_arg_115 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0
					_ = arrayIntrinsic_arg_115
					arrayEq_arg_116 := func() []string {
						arr_val_arrayMap13 := arrayIntrinsic_arg_115
						_ = arr_val_arrayMap13
						arr_go_arrayMap13 := gopurs_runtime.ArrayValues(arr_val_arrayMap13)
						_ = arr_go_arrayMap13
						res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
						for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
							res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
						}
						return res_go_arrayMap13
					}()
					_ = arrayEq_arg_116
					arrayEq_arg_117 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0
					_ = arrayEq_arg_117
					__t_and_118 = func() bool {
						arrayEq_leftValue := arrayEq_arg_116
						arrayEq_rightValue := arrayEq_arg_117
						return gopurs_runtime.EqualStrArrayWithValue(arrayEq_leftValue, arrayEq_rightValue)
						return true
					}()
				}
				__t185 = __t_and_118
				goto end_branch_185
			}
		}
		{
			var __t_tag_119 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_119
			if __t_tag_119.Type == 9 && __t_tag_119.IntVal == 1830062304 {
				var __t_tag_120 gopurs_runtime.Value = Get_Main_m2R()
				_ = __t_tag_120
				var __t_and_130 bool = false
				if __t_tag_120.Type == 9 && __t_tag_120.IntVal == 1830062304 {
					arrayIntrinsic_arg_121 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_121
					arrayIntrinsic_arg_122 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_fa
					_ = arrayIntrinsic_arg_122
					arrayIntrinsic_arg_128 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_128
					arrayIntrinsic_arg_129 := func(_ca_src []gopurs_runtime.Value) []int64 {
						_ca_out := make([]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = _ca_v.IntVal
						}
						return _ca_out
					}((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_zArrayA)
					_ = arrayIntrinsic_arg_129
					__t_and_130 = Call_Main___gopurs_lifted_1(__local_var_4_98, __local_var_5_99, __local_var_6_100, __local_var_7_101, _dollar_cse_3_3_97, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_arrayIgnore), func() gopurs_runtime.Value {
						orig := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_empty
						_ = orig
						return gopurs_runtime.RecordDict0()
					}(), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_122
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := gopurs_runtime.ArrayValues(arr_val_arrayMap14)
						_ = arr_go_arrayMap14
						res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
						for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
							res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14.IntVal)
						}
						return res_go_arrayMap14
					}()), gopurs_runtime.Int((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap14 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_recursiveA
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := arr_val_arrayMap14
						res_go_arrayMap14 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap14))
						if (len(arr_go_arrayMap14)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap14), 2985, "map", func(__par_lo_123 int64, __par_hi_123 int64) int64 {
								for i_arrayMap14 := __par_lo_123; i_arrayMap14 < __par_hi_123; i_arrayMap14++ {
									v_arrayMap14 := (arr_go_arrayMap14)[i_arrayMap14]
									_ = v_arrayMap14
									_ = v_arrayMap14
									arrayIntrinsic_arg_126 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_126
									arrayIntrinsic_arg_127 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap14).V1)
									_ = arrayIntrinsic_arg_127
									res_go_arrayMap14[i_arrayMap14] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap14).V0, func() []string {
										arr_val_arrayMap16 := arrayIntrinsic_arg_127
										_ = arr_val_arrayMap16
										arr_go_arrayMap16 := arr_val_arrayMap16
										_ = arr_go_arrayMap16
										res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
										for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
											res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16)
										}
										return res_go_arrayMap16
									}()})
								}
								return 0
							})
						} else {
							for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
								_ = v_arrayMap14
								arrayIntrinsic_arg_124 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_124
								arrayIntrinsic_arg_125 := func(_ca_src []gopurs_runtime.Value) []int64 {
									_ca_out := make([]int64, len(_ca_src))
									for _ca_i, _ca_v := range _ca_src {
										_ca_out[_ca_i] = _ca_v.IntVal
									}
									return _ca_out
								}((v_arrayMap14).V1)
								_ = arrayIntrinsic_arg_125
								res_go_arrayMap14[i_arrayMap14] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap14).V0, func() []string {
									arr_val_arrayMap16 := arrayIntrinsic_arg_125
									_ = arr_val_arrayMap16
									arr_go_arrayMap16 := arr_val_arrayMap16
									_ = arr_go_arrayMap16
									res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
									for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
										res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16)
									}
									return res_go_arrayMap16
								}()})
							}
						}
						return res_go_arrayMap14
					}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_129
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := arr_val_arrayMap14
						_ = arr_go_arrayMap14
						res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
						for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
							res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
						}
						return res_go_arrayMap14
					}())}), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0))
				}
				__t185 = __t_and_130
				goto end_branch_185
			}
		}
		{
			var __t_tag_131 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_131
			if __t_tag_131.Type == 9 && __t_tag_131.IntVal == 3190619783 {
				var __t_tag_132 gopurs_runtime.Value = Get_Main_m2R()
				_ = __t_tag_132
				var __t_and_142 bool = false
				if __t_tag_132.Type == 9 && __t_tag_132.IntVal == 3190619783 {
					arrayIntrinsic_arg_133 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_133
					arrayIntrinsic_arg_134 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_fa
					_ = arrayIntrinsic_arg_134
					arrayIntrinsic_arg_140 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_140
					arrayIntrinsic_arg_141 := func(_ca_src []gopurs_runtime.Value) []int64 {
						_ca_out := make([]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = _ca_v.IntVal
						}
						return _ca_out
					}((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_zArrayA)
					_ = arrayIntrinsic_arg_141
					__t_and_142 = Call_Main___gopurs_lifted_1(__local_var_4_98, __local_var_5_99, __local_var_6_100, __local_var_7_101, _dollar_cse_3_3_97, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_arrayIgnore), func() gopurs_runtime.Value {
						orig := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_empty
						_ = orig
						return gopurs_runtime.RecordDict0()
					}(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_134
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := gopurs_runtime.ArrayValues(arr_val_arrayMap14)
						_ = arr_go_arrayMap14
						res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
						for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
							res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14.IntVal)
						}
						return res_go_arrayMap14
					}()), gopurs_runtime.Int((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap14 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0.P_nested.P_recursiveA
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := arr_val_arrayMap14
						res_go_arrayMap14 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap14))
						if (len(arr_go_arrayMap14)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap14), 2985, "map", func(__par_lo_135 int64, __par_hi_135 int64) int64 {
								for i_arrayMap14 := __par_lo_135; i_arrayMap14 < __par_hi_135; i_arrayMap14++ {
									v_arrayMap14 := (arr_go_arrayMap14)[i_arrayMap14]
									_ = v_arrayMap14
									_ = v_arrayMap14
									arrayIntrinsic_arg_138 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_138
									arrayIntrinsic_arg_139 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap14).V1)
									_ = arrayIntrinsic_arg_139
									res_go_arrayMap14[i_arrayMap14] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap14).V0, func() []string {
										arr_val_arrayMap16 := arrayIntrinsic_arg_139
										_ = arr_val_arrayMap16
										arr_go_arrayMap16 := arr_val_arrayMap16
										_ = arr_go_arrayMap16
										res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
										for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
											res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16)
										}
										return res_go_arrayMap16
									}()})
								}
								return 0
							})
						} else {
							for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
								_ = v_arrayMap14
								arrayIntrinsic_arg_136 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_136
								arrayIntrinsic_arg_137 := func(_ca_src []gopurs_runtime.Value) []int64 {
									_ca_out := make([]int64, len(_ca_src))
									for _ca_i, _ca_v := range _ca_src {
										_ca_out[_ca_i] = _ca_v.IntVal
									}
									return _ca_out
								}((v_arrayMap14).V1)
								_ = arrayIntrinsic_arg_137
								res_go_arrayMap14[i_arrayMap14] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap14).V0, func() []string {
									arr_val_arrayMap16 := arrayIntrinsic_arg_137
									_ = arr_val_arrayMap16
									arr_go_arrayMap16 := arr_val_arrayMap16
									_ = arr_go_arrayMap16
									res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
									for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
										res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16)
									}
									return res_go_arrayMap16
								}()})
							}
						}
						return res_go_arrayMap14
					}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_141
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := arr_val_arrayMap14
						_ = arr_go_arrayMap14
						res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
						for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
							res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
						}
						return res_go_arrayMap14
					}())}), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0.P_nested))
				}
				__t185 = __t_and_142
				goto end_branch_185
			}
		}
		{
			var __t_tag_143 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_143
			if __t_tag_143.Type == 9 && __t_tag_143.IntVal == 108241190 {
				var __t_tag_144 gopurs_runtime.Value = Get_Main_m2R()
				_ = __t_tag_144
				var __t_and_179 bool = false
				if __t_tag_144.Type == 9 && __t_tag_144.IntVal == 108241190 {
					var __t_and_147 bool = false
					if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0)) && ((Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V1.IntVal)) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V1.StrVal())) {
						arrayEq_arg_145 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V2
						_ = arrayEq_arg_145
						arrayEq_arg_146 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V2
						_ = arrayEq_arg_146
						__t_and_147 = func() bool {
							arrayEq_leftValue := arrayEq_arg_145
							arrayEq_rightValue := arrayEq_arg_146
							arrayEq_left_147 := arrayEq_leftValue
							_ = arrayEq_left_147
							arrayEq_right_147 := arrayEq_rightValue
							_ = arrayEq_right_147
							return gopurs_runtime.EqualIntArray(arrayEq_left_147, arrayEq_right_147)
							return true
						}()
					}
					var __t_and_150 bool = false
					if __t_and_147 {
						arrayIntrinsic_arg_148 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_148
						arrayIntrinsic_arg_149 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V3)
						_ = arrayIntrinsic_arg_149
						__t_and_150 = (gopurs_runtime.Apply2(_dollar_cse_3_3_97.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap18 := arrayIntrinsic_arg_149
							_ = arr_val_arrayMap18
							arr_go_arrayMap18 := arr_val_arrayMap18
							_ = arr_go_arrayMap18
							res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
							for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
								res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18)
							}
							return res_go_arrayMap18
						}()), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V3)).IntVal) != (0)
					}
					var __t_and_155 bool = false
					if __t_and_150 {
						arrayIntrinsic_arg_151 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_151
						arrayIntrinsic_arg_152 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V4
						_ = arrayIntrinsic_arg_152
						arrayEq_arg_153 := func() []string {
							arr_val_arrayMap17 := arrayIntrinsic_arg_152
							_ = arr_val_arrayMap17
							arr_go_arrayMap17 := gopurs_runtime.ArrayValues(arr_val_arrayMap17)
							_ = arr_go_arrayMap17
							res_go_arrayMap17 := make([]string, len(arr_go_arrayMap17))
							for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
								res_go_arrayMap17[i_arrayMap17] = Data_Show_ShowIntImpl(v_arrayMap17.IntVal)
							}
							return res_go_arrayMap17
						}()
						_ = arrayEq_arg_153
						arrayEq_arg_154 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V4
						_ = arrayEq_arg_154
						__t_and_155 = func() bool {
							arrayEq_leftValue := arrayEq_arg_153
							arrayEq_rightValue := arrayEq_arg_154
							return gopurs_runtime.EqualStrArrayWithValue(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					var __t_and_158 bool = false
					if __t_and_155 {
						arrayEq_arg_156 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V5
						_ = arrayEq_arg_156
						arrayEq_arg_157 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V5
						_ = arrayEq_arg_157
						__t_and_158 = func() bool {
							arrayEq_leftValue := arrayEq_arg_156
							arrayEq_rightValue := arrayEq_arg_157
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
					var __t_and_168 bool = false
					if __t_and_158 {
						arrayIntrinsic_arg_159 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_159
						arrayIntrinsic_arg_160 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_fa
						_ = arrayIntrinsic_arg_160
						arrayIntrinsic_arg_166 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_166
						arrayIntrinsic_arg_167 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_zArrayA)
						_ = arrayIntrinsic_arg_167
						__t_and_168 = Call_Main___gopurs_lifted_1(__local_var_4_98, __local_var_5_99, __local_var_6_100, __local_var_7_101, _dollar_cse_3_3_97, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_arrayIgnore), func() gopurs_runtime.Value {
							orig := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_empty
							_ = orig
							return gopurs_runtime.RecordDict0()
						}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap16 := arrayIntrinsic_arg_160
							_ = arr_val_arrayMap16
							arr_go_arrayMap16 := gopurs_runtime.ArrayValues(arr_val_arrayMap16)
							_ = arr_go_arrayMap16
							res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
							for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
								res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16.IntVal)
							}
							return res_go_arrayMap16
						}()), gopurs_runtime.Int((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
							arr_val_arrayMap16 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V6.P_recursiveA
							_ = arr_val_arrayMap16
							arr_go_arrayMap16 := arr_val_arrayMap16
							res_go_arrayMap16 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap16))
							if (len(arr_go_arrayMap16)) >= (2985) {
								gopurs_runtime.ParForRanges(len(arr_go_arrayMap16), 2985, "map", func(__par_lo_161 int64, __par_hi_161 int64) int64 {
									for i_arrayMap16 := __par_lo_161; i_arrayMap16 < __par_hi_161; i_arrayMap16++ {
										v_arrayMap16 := (arr_go_arrayMap16)[i_arrayMap16]
										_ = v_arrayMap16
										_ = v_arrayMap16
										arrayIntrinsic_arg_164 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_164
										arrayIntrinsic_arg_165 := func(_ca_src []gopurs_runtime.Value) []int64 {
											_ca_out := make([]int64, len(_ca_src))
											for _ca_i, _ca_v := range _ca_src {
												_ca_out[_ca_i] = _ca_v.IntVal
											}
											return _ca_out
										}((v_arrayMap16).V1)
										_ = arrayIntrinsic_arg_165
										res_go_arrayMap16[i_arrayMap16] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap16).V0, func() []string {
											arr_val_arrayMap18 := arrayIntrinsic_arg_165
											_ = arr_val_arrayMap18
											arr_go_arrayMap18 := arr_val_arrayMap18
											_ = arr_go_arrayMap18
											res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
											for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
												res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18)
											}
											return res_go_arrayMap18
										}()})
									}
									return 0
								})
							} else {
								for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
									_ = v_arrayMap16
									arrayIntrinsic_arg_162 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_162
									arrayIntrinsic_arg_163 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap16).V1)
									_ = arrayIntrinsic_arg_163
									res_go_arrayMap16[i_arrayMap16] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap16).V0, func() []string {
										arr_val_arrayMap18 := arrayIntrinsic_arg_163
										_ = arr_val_arrayMap18
										arr_go_arrayMap18 := arr_val_arrayMap18
										_ = arr_go_arrayMap18
										res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
										for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
											res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18)
										}
										return res_go_arrayMap18
									}()})
								}
							}
							return res_go_arrayMap16
						}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap16 := arrayIntrinsic_arg_167
							_ = arr_val_arrayMap16
							arr_go_arrayMap16 := arr_val_arrayMap16
							_ = arr_go_arrayMap16
							res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
							for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
								res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16)
							}
							return res_go_arrayMap16
						}())}), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V6))
					}
					var __t_and_178 bool = false
					if __t_and_168 {
						arrayIntrinsic_arg_169 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_169
						arrayIntrinsic_arg_170 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_fa
						_ = arrayIntrinsic_arg_170
						arrayIntrinsic_arg_176 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_176
						arrayIntrinsic_arg_177 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_zArrayA)
						_ = arrayIntrinsic_arg_177
						__t_and_178 = Call_Main___gopurs_lifted_1(__local_var_4_98, __local_var_5_99, __local_var_6_100, __local_var_7_101, _dollar_cse_3_3_97, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_arrayIgnore), func() gopurs_runtime.Value {
							orig := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_empty
							_ = orig
							return gopurs_runtime.RecordDict0()
						}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap15 := arrayIntrinsic_arg_170
							_ = arr_val_arrayMap15
							arr_go_arrayMap15 := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
							_ = arr_go_arrayMap15
							res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
							for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
								res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15.IntVal)
							}
							return res_go_arrayMap15
						}()), gopurs_runtime.Int((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
							arr_val_arrayMap15 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V7.P_nested.P_recursiveA
							_ = arr_val_arrayMap15
							arr_go_arrayMap15 := arr_val_arrayMap15
							res_go_arrayMap15 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap15))
							if (len(arr_go_arrayMap15)) >= (2985) {
								gopurs_runtime.ParForRanges(len(arr_go_arrayMap15), 2985, "map", func(__par_lo_171 int64, __par_hi_171 int64) int64 {
									for i_arrayMap15 := __par_lo_171; i_arrayMap15 < __par_hi_171; i_arrayMap15++ {
										v_arrayMap15 := (arr_go_arrayMap15)[i_arrayMap15]
										_ = v_arrayMap15
										_ = v_arrayMap15
										arrayIntrinsic_arg_174 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_174
										arrayIntrinsic_arg_175 := func(_ca_src []gopurs_runtime.Value) []int64 {
											_ca_out := make([]int64, len(_ca_src))
											for _ca_i, _ca_v := range _ca_src {
												_ca_out[_ca_i] = _ca_v.IntVal
											}
											return _ca_out
										}((v_arrayMap15).V1)
										_ = arrayIntrinsic_arg_175
										res_go_arrayMap15[i_arrayMap15] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap15).V0, func() []string {
											arr_val_arrayMap17 := arrayIntrinsic_arg_175
											_ = arr_val_arrayMap17
											arr_go_arrayMap17 := arr_val_arrayMap17
											_ = arr_go_arrayMap17
											res_go_arrayMap17 := make([]string, len(arr_go_arrayMap17))
											for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
												res_go_arrayMap17[i_arrayMap17] = Data_Show_ShowIntImpl(v_arrayMap17)
											}
											return res_go_arrayMap17
										}()})
									}
									return 0
								})
							} else {
								for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
									_ = v_arrayMap15
									arrayIntrinsic_arg_172 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_172
									arrayIntrinsic_arg_173 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap15).V1)
									_ = arrayIntrinsic_arg_173
									res_go_arrayMap15[i_arrayMap15] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap15).V0, func() []string {
										arr_val_arrayMap17 := arrayIntrinsic_arg_173
										_ = arr_val_arrayMap17
										arr_go_arrayMap17 := arr_val_arrayMap17
										_ = arr_go_arrayMap17
										res_go_arrayMap17 := make([]string, len(arr_go_arrayMap17))
										for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
											res_go_arrayMap17[i_arrayMap17] = Data_Show_ShowIntImpl(v_arrayMap17)
										}
										return res_go_arrayMap17
									}()})
								}
							}
							return res_go_arrayMap15
						}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap15 := arrayIntrinsic_arg_177
							_ = arr_val_arrayMap15
							arr_go_arrayMap15 := arr_val_arrayMap15
							_ = arr_go_arrayMap15
							res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
							for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
								res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15)
							}
							return res_go_arrayMap15
						}())}), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V7.P_nested))
					}
					__t_and_179 = __t_and_178
				}
				__t185 = __t_and_179
				goto end_branch_185
			}
		}
		{
			var __t_tag_180 gopurs_runtime.Value = Get_Main_m2L()
			_ = __t_tag_180
			if __t_tag_180.Type == 9 && __t_tag_180.IntVal == 2066233029 {
				var __t_tag_181 gopurs_runtime.Value = Get_Main_m2R()
				_ = __t_tag_181
				var __t_and_184 bool = false
				if __t_tag_181.Type == 9 && __t_tag_181.IntVal == 2066233029 {
					arrayIntrinsic_arg_182 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
					_ = arrayIntrinsic_arg_182
					arrayIntrinsic_arg_183 := func(_ca_src [][][]gopurs_runtime.Value) [][][]int64 {
						_ca_out := make([][][]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = func(_ca_src [][]gopurs_runtime.Value) [][]int64 {
								_ca_out := make([][]int64, len(_ca_src))
								for _ca_i, _ca_v := range _ca_src {
									_ca_out[_ca_i] = func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}(_ca_v)
								}
								return _ca_out
							}(_ca_v)
						}
						return _ca_out
					}((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2L().UnsafePtr).V0)
					_ = arrayIntrinsic_arg_183
					__t_and_184 = (gopurs_runtime.Apply2(_dollar_cse_46_9_103.V0, func() gopurs_runtime.Value {
						arr := func(_ca_src []gopurs_runtime.Value) [][][]gopurs_runtime.Value {
							_ca_out := make([][][]gopurs_runtime.Value, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = func() [][]gopurs_runtime.Value {
									arr := gopurs_runtime.ArrayValues(_ca_v)
									unboxed := make([][]gopurs_runtime.Value, len(arr))
									for i, v := range arr {
										unboxed[i] = gopurs_runtime.ArrayValues(v)
									}
									return unboxed
								}()
							}
							return _ca_out
						}(func() []gopurs_runtime.Value {
							arr_val_arrayMap13 := arrayIntrinsic_arg_183
							_ = arr_val_arrayMap13
							arrayIntrinsic_callback_184 := arrayIntrinsic_arg_182
							arr_go_arrayMap13 := arr_val_arrayMap13
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]gopurs_runtime.Value, len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = gopurs_runtime.Apply(arrayIntrinsic_callback_184, func() gopurs_runtime.Value {
									arr := v_arrayMap13
									boxed := make([]gopurs_runtime.Value, len(arr))
									for i, v := range arr {
										boxed[i] = gopurs_runtime.IntArray(v)
									}
									return gopurs_runtime.Array(boxed)
								}())
							}
							return res_go_arrayMap13
						}())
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
						arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0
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
					}()).IntVal) != (0)
				}
				__t185 = __t_and_184
				goto end_branch_185
			}
		}
		{
			__t185 = gopurs_runtime.Fail[bool]("Failed pattern match")
		}
	end_branch_185:
		__ffi_effect_arg_186 := __t185
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_96, __ffi_effect_arg_186)
		__ffi_effect_arg_188 := "map - M3"
		_ = __ffi_effect_arg_188
		var _dollar_cse_3_4_189 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
		_ = _dollar_cse_3_4_189
		var __t_and_209 bool = false
		if (Data_Show_ShowIntImpl(int64(71))) == ("71") {
			arrayEq_arg_190 := []int64{int64(92), int64(93)}
			_ = arrayEq_arg_190
			arrayEq_arg_191 := []int64{int64(92), int64(93)}
			_ = arrayEq_arg_191
			var __t_and_208 bool = false
			if func() bool {
				arrayEq_leftValue := arrayEq_arg_190
				arrayEq_rightValue := arrayEq_arg_191
				arrayEq_left_192 := arrayEq_leftValue
				_ = arrayEq_left_192
				arrayEq_right_192 := arrayEq_rightValue
				_ = arrayEq_right_192
				return gopurs_runtime.EqualIntArray(arrayEq_left_192, arrayEq_right_192)
				return true
			}() {
				arrayEq_arg_192 := []int64{int64(94)}
				_ = arrayEq_arg_192
				arrayEq_arg_193 := []int64{int64(94)}
				_ = arrayEq_arg_193
				var __t_and_207 bool = false
				if func() bool {
					arrayEq_leftValue := arrayEq_arg_192
					arrayEq_rightValue := arrayEq_arg_193
					arrayEq_left_194 := arrayEq_leftValue
					_ = arrayEq_left_194
					arrayEq_right_194 := arrayEq_rightValue
					_ = arrayEq_right_194
					return gopurs_runtime.EqualIntArray(arrayEq_left_194, arrayEq_right_194)
					return true
				}() {
					arrayIntrinsic_arg_194 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_194
					arrayIntrinsic_arg_195 := []int64{int64(73)}
					_ = arrayIntrinsic_arg_195
					arrayEq_arg_196 := func() []string {
						arr_val_arrayMap10 := arrayIntrinsic_arg_195
						_ = arr_val_arrayMap10
						arr_go_arrayMap10 := arr_val_arrayMap10
						_ = arr_go_arrayMap10
						res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
						for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
							res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10)
						}
						return res_go_arrayMap10
					}()
					_ = arrayEq_arg_196
					arrayEq_arg_197 := []string{"73"}
					_ = arrayEq_arg_197
					var __t_and_206 bool = false
					if func() bool {
						arrayEq_leftValue := arrayEq_arg_196
						arrayEq_rightValue := arrayEq_arg_197
						arrayEq_left_198 := arrayEq_leftValue
						_ = arrayEq_left_198
						arrayEq_right_198 := arrayEq_rightValue
						_ = arrayEq_right_198
						return slices.Equal(arrayEq_left_198, arrayEq_right_198)
						return true
					}() {
						var __t_and_205 bool = false
						if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_5 gopurs_runtime.Value, _dollar_y_6 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_5.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_6.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_4_189.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_5.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_6.UnsafePtr).V1).IntVal) != (0)))
						})})))}), "eq"), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
							arr_val_arrayMap11 := Get_Main_recordValueL___nat().P_recursiveA
							_ = arr_val_arrayMap11
							arr_go_arrayMap11 := arr_val_arrayMap11
							res_go_arrayMap11 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap11))
							if (len(arr_go_arrayMap11)) >= (2985) {
								gopurs_runtime.ParForRanges(len(arr_go_arrayMap11), 2985, "map", func(__par_lo_198 int64, __par_hi_198 int64) int64 {
									for i_arrayMap11 := __par_lo_198; i_arrayMap11 < __par_hi_198; i_arrayMap11++ {
										v_arrayMap11 := (arr_go_arrayMap11)[i_arrayMap11]
										_ = v_arrayMap11
										_ = v_arrayMap11
										arrayIntrinsic_arg_201 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_201
										arrayIntrinsic_arg_202 := (v_arrayMap11).V1
										_ = arrayIntrinsic_arg_202
										res_go_arrayMap11[i_arrayMap11] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap11).V0, func() []string {
											arr_val_arrayMap13 := arrayIntrinsic_arg_202
											_ = arr_val_arrayMap13
											arr_go_arrayMap13 := arr_val_arrayMap13
											_ = arr_go_arrayMap13
											res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
											for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
												res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13)
											}
											return res_go_arrayMap13
										}()})
									}
									return 0
								})
							} else {
								for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
									_ = v_arrayMap11
									arrayIntrinsic_arg_199 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_199
									arrayIntrinsic_arg_200 := (v_arrayMap11).V1
									_ = arrayIntrinsic_arg_200
									res_go_arrayMap11[i_arrayMap11] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap11).V0, func() []string {
										arr_val_arrayMap13 := arrayIntrinsic_arg_200
										_ = arr_val_arrayMap13
										arr_go_arrayMap13 := arr_val_arrayMap13
										_ = arr_go_arrayMap13
										res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
										for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
											res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13)
										}
										return res_go_arrayMap13
									}()})
								}
							}
							return res_go_arrayMap11
						}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.BoxReboxedStructPtrSlice(Get_Main_recordValueR___nat().P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832)).IntVal) != (0) {
							arrayIntrinsic_arg_203 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_203
							arrayIntrinsic_arg_204 := []int64{int64(72)}
							_ = arrayIntrinsic_arg_204
							__t_and_205 = (gopurs_runtime.Apply2(_dollar_cse_3_4_189.V0, gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap11 := arrayIntrinsic_arg_204
								_ = arr_val_arrayMap11
								arr_go_arrayMap11 := arr_val_arrayMap11
								_ = arr_go_arrayMap11
								res_go_arrayMap11 := make([]string, len(arr_go_arrayMap11))
								for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
									res_go_arrayMap11[i_arrayMap11] = Data_Show_ShowIntImpl(v_arrayMap11)
								}
								return res_go_arrayMap11
							}()), gopurs_runtime.StringArray([]string{"72"})).IntVal) != (0)
						}
						__t_and_206 = __t_and_205
					}
					__t_and_207 = __t_and_206
				}
				__t_and_208 = __t_and_207
			}
			__t_and_209 = __t_and_208
		}
		__ffi_effect_arg_210 := __t_and_209
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_188, __ffi_effect_arg_210)
		__ffi_effect_arg_212 := "map - M4"
		_ = __ffi_effect_arg_212
		var _dollar_cse_3_5_213 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_5()))
		_ = _dollar_cse_3_5_213
		__local_var_6_214 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_6 gopurs_runtime.Value, _dollar_y_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_5_213.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V1).IntVal) != (0)))
		})})))})
		_ = __local_var_6_214
		__local_var_7_215 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_7_215
		__local_var_8_216 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_8_216
		var __local_var_9_217 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_6()))
		_ = __local_var_9_217
		var _dollar_cse_46_11_219 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_5_213))}))))
		_ = _dollar_cse_46_11_219
		var __t301 bool
		{
			var __t_tag_220 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_220
			if __t_tag_220.Type == 9 && __t_tag_220.IntVal == 3852365315 {
				var __t_tag_221 gopurs_runtime.Value = Get_Main_m4R()
				_ = __t_tag_221
				var __t_and_225 bool = false
				if __t_tag_221.Type == 9 && __t_tag_221.IntVal == 3852365315 {
					var __t_and_224 bool = false
					if (Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.IntVal)) == ((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0.StrVal()) {
						arrayIntrinsic_arg_222 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_222
						arrayIntrinsic_arg_223 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V1)
						_ = arrayIntrinsic_arg_223
						__t_and_224 = (gopurs_runtime.Apply2(_dollar_cse_3_5_213.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap16 := arrayIntrinsic_arg_223
							_ = arr_val_arrayMap16
							arr_go_arrayMap16 := arr_val_arrayMap16
							_ = arr_go_arrayMap16
							res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
							for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
								res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16)
							}
							return res_go_arrayMap16
						}()), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V1)).IntVal) != (0)
					}
					__t_and_225 = __t_and_224
				}
				__t301 = __t_and_225
				goto end_branch_301
			}
		}
		{
			var __t_tag_226 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_226
			if __t_tag_226.Type == 9 && __t_tag_226.IntVal == 769986722 {
				var __t_tag_227 gopurs_runtime.Value = Get_Main_m4R()
				_ = __t_tag_227
				__t301 = (__t_tag_227.Type == 9 && __t_tag_227.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0))
				goto end_branch_301
			}
		}
		{
			var __t_tag_228 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_228
			if __t_tag_228.Type == 9 && __t_tag_228.IntVal == 2727978561 {
				var __t_tag_229 gopurs_runtime.Value = Get_Main_m4R()
				_ = __t_tag_229
				var __t_and_234 bool = false
				if __t_tag_229.Type == 9 && __t_tag_229.IntVal == 2727978561 {
					arrayIntrinsic_arg_230 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_230
					arrayIntrinsic_arg_231 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0
					_ = arrayIntrinsic_arg_231
					arrayEq_arg_232 := func() []string {
						arr_val_arrayMap15 := arrayIntrinsic_arg_231
						_ = arr_val_arrayMap15
						arr_go_arrayMap15 := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
						_ = arr_go_arrayMap15
						res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
						for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
							res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15.IntVal)
						}
						return res_go_arrayMap15
					}()
					_ = arrayEq_arg_232
					arrayEq_arg_233 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0
					_ = arrayEq_arg_233
					__t_and_234 = func() bool {
						arrayEq_leftValue := arrayEq_arg_232
						arrayEq_rightValue := arrayEq_arg_233
						return gopurs_runtime.EqualStrArrayWithValue(arrayEq_leftValue, arrayEq_rightValue)
						return true
					}()
				}
				__t301 = __t_and_234
				goto end_branch_301
			}
		}
		{
			var __t_tag_235 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_235
			if __t_tag_235.Type == 9 && __t_tag_235.IntVal == 1830062304 {
				var __t_tag_236 gopurs_runtime.Value = Get_Main_m4R()
				_ = __t_tag_236
				var __t_and_246 bool = false
				if __t_tag_236.Type == 9 && __t_tag_236.IntVal == 1830062304 {
					arrayIntrinsic_arg_237 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_237
					arrayIntrinsic_arg_238 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_fa
					_ = arrayIntrinsic_arg_238
					arrayIntrinsic_arg_244 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_244
					arrayIntrinsic_arg_245 := func(_ca_src []gopurs_runtime.Value) []int64 {
						_ca_out := make([]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = _ca_v.IntVal
						}
						return _ca_out
					}((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_zArrayA)
					_ = arrayIntrinsic_arg_245
					__t_and_246 = Call_Main___gopurs_lifted_2(__local_var_6_214, __local_var_7_215, __local_var_8_216, __local_var_9_217, _dollar_cse_3_5_213, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_arrayIgnore), func() gopurs_runtime.Value {
						orig := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_empty
						_ = orig
						return gopurs_runtime.RecordDict0()
					}(), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap16 := arrayIntrinsic_arg_238
						_ = arr_val_arrayMap16
						arr_go_arrayMap16 := gopurs_runtime.ArrayValues(arr_val_arrayMap16)
						_ = arr_go_arrayMap16
						res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
						for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
							res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16.IntVal)
						}
						return res_go_arrayMap16
					}()), gopurs_runtime.Int((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap16 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_recursiveA
						_ = arr_val_arrayMap16
						arr_go_arrayMap16 := arr_val_arrayMap16
						res_go_arrayMap16 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap16))
						if (len(arr_go_arrayMap16)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap16), 2985, "map", func(__par_lo_239 int64, __par_hi_239 int64) int64 {
								for i_arrayMap16 := __par_lo_239; i_arrayMap16 < __par_hi_239; i_arrayMap16++ {
									v_arrayMap16 := (arr_go_arrayMap16)[i_arrayMap16]
									_ = v_arrayMap16
									_ = v_arrayMap16
									arrayIntrinsic_arg_242 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_242
									arrayIntrinsic_arg_243 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap16).V1)
									_ = arrayIntrinsic_arg_243
									res_go_arrayMap16[i_arrayMap16] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap16).V0, func() []string {
										arr_val_arrayMap18 := arrayIntrinsic_arg_243
										_ = arr_val_arrayMap18
										arr_go_arrayMap18 := arr_val_arrayMap18
										_ = arr_go_arrayMap18
										res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
										for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
											res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18)
										}
										return res_go_arrayMap18
									}()})
								}
								return 0
							})
						} else {
							for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
								_ = v_arrayMap16
								arrayIntrinsic_arg_240 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_240
								arrayIntrinsic_arg_241 := func(_ca_src []gopurs_runtime.Value) []int64 {
									_ca_out := make([]int64, len(_ca_src))
									for _ca_i, _ca_v := range _ca_src {
										_ca_out[_ca_i] = _ca_v.IntVal
									}
									return _ca_out
								}((v_arrayMap16).V1)
								_ = arrayIntrinsic_arg_241
								res_go_arrayMap16[i_arrayMap16] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap16).V0, func() []string {
									arr_val_arrayMap18 := arrayIntrinsic_arg_241
									_ = arr_val_arrayMap18
									arr_go_arrayMap18 := arr_val_arrayMap18
									_ = arr_go_arrayMap18
									res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
									for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
										res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18)
									}
									return res_go_arrayMap18
								}()})
							}
						}
						return res_go_arrayMap16
					}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap16 := arrayIntrinsic_arg_245
						_ = arr_val_arrayMap16
						arr_go_arrayMap16 := arr_val_arrayMap16
						_ = arr_go_arrayMap16
						res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
						for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
							res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16)
						}
						return res_go_arrayMap16
					}())}), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0))
				}
				__t301 = __t_and_246
				goto end_branch_301
			}
		}
		{
			var __t_tag_247 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_247
			if __t_tag_247.Type == 9 && __t_tag_247.IntVal == 3190619783 {
				var __t_tag_248 gopurs_runtime.Value = Get_Main_m4R()
				_ = __t_tag_248
				var __t_and_258 bool = false
				if __t_tag_248.Type == 9 && __t_tag_248.IntVal == 3190619783 {
					arrayIntrinsic_arg_249 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_249
					arrayIntrinsic_arg_250 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_fa
					_ = arrayIntrinsic_arg_250
					arrayIntrinsic_arg_256 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_256
					arrayIntrinsic_arg_257 := func(_ca_src []gopurs_runtime.Value) []int64 {
						_ca_out := make([]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = _ca_v.IntVal
						}
						return _ca_out
					}((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_zArrayA)
					_ = arrayIntrinsic_arg_257
					__t_and_258 = Call_Main___gopurs_lifted_2(__local_var_6_214, __local_var_7_215, __local_var_8_216, __local_var_9_217, _dollar_cse_3_5_213, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_arrayIgnore), func() gopurs_runtime.Value {
						orig := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_empty
						_ = orig
						return gopurs_runtime.RecordDict0()
					}(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap16 := arrayIntrinsic_arg_250
						_ = arr_val_arrayMap16
						arr_go_arrayMap16 := gopurs_runtime.ArrayValues(arr_val_arrayMap16)
						_ = arr_go_arrayMap16
						res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
						for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
							res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16.IntVal)
						}
						return res_go_arrayMap16
					}()), gopurs_runtime.Int((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap16 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0.P_nested.P_recursiveA
						_ = arr_val_arrayMap16
						arr_go_arrayMap16 := arr_val_arrayMap16
						res_go_arrayMap16 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap16))
						if (len(arr_go_arrayMap16)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap16), 2985, "map", func(__par_lo_251 int64, __par_hi_251 int64) int64 {
								for i_arrayMap16 := __par_lo_251; i_arrayMap16 < __par_hi_251; i_arrayMap16++ {
									v_arrayMap16 := (arr_go_arrayMap16)[i_arrayMap16]
									_ = v_arrayMap16
									_ = v_arrayMap16
									arrayIntrinsic_arg_254 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_254
									arrayIntrinsic_arg_255 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap16).V1)
									_ = arrayIntrinsic_arg_255
									res_go_arrayMap16[i_arrayMap16] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap16).V0, func() []string {
										arr_val_arrayMap18 := arrayIntrinsic_arg_255
										_ = arr_val_arrayMap18
										arr_go_arrayMap18 := arr_val_arrayMap18
										_ = arr_go_arrayMap18
										res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
										for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
											res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18)
										}
										return res_go_arrayMap18
									}()})
								}
								return 0
							})
						} else {
							for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
								_ = v_arrayMap16
								arrayIntrinsic_arg_252 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_252
								arrayIntrinsic_arg_253 := func(_ca_src []gopurs_runtime.Value) []int64 {
									_ca_out := make([]int64, len(_ca_src))
									for _ca_i, _ca_v := range _ca_src {
										_ca_out[_ca_i] = _ca_v.IntVal
									}
									return _ca_out
								}((v_arrayMap16).V1)
								_ = arrayIntrinsic_arg_253
								res_go_arrayMap16[i_arrayMap16] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap16).V0, func() []string {
									arr_val_arrayMap18 := arrayIntrinsic_arg_253
									_ = arr_val_arrayMap18
									arr_go_arrayMap18 := arr_val_arrayMap18
									_ = arr_go_arrayMap18
									res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
									for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
										res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18)
									}
									return res_go_arrayMap18
								}()})
							}
						}
						return res_go_arrayMap16
					}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap16 := arrayIntrinsic_arg_257
						_ = arr_val_arrayMap16
						arr_go_arrayMap16 := arr_val_arrayMap16
						_ = arr_go_arrayMap16
						res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
						for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
							res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16)
						}
						return res_go_arrayMap16
					}())}), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0.P_nested))
				}
				__t301 = __t_and_258
				goto end_branch_301
			}
		}
		{
			var __t_tag_259 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_259
			if __t_tag_259.Type == 9 && __t_tag_259.IntVal == 108241190 {
				var __t_tag_260 gopurs_runtime.Value = Get_Main_m4R()
				_ = __t_tag_260
				var __t_and_295 bool = false
				if __t_tag_260.Type == 9 && __t_tag_260.IntVal == 108241190 {
					var __t_and_263 bool = false
					if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0)) && ((Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V1.IntVal)) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V1.StrVal())) {
						arrayEq_arg_261 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V2
						_ = arrayEq_arg_261
						arrayEq_arg_262 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V2
						_ = arrayEq_arg_262
						__t_and_263 = func() bool {
							arrayEq_leftValue := arrayEq_arg_261
							arrayEq_rightValue := arrayEq_arg_262
							arrayEq_left_263 := arrayEq_leftValue
							_ = arrayEq_left_263
							arrayEq_right_263 := arrayEq_rightValue
							_ = arrayEq_right_263
							return gopurs_runtime.EqualIntArray(arrayEq_left_263, arrayEq_right_263)
							return true
						}()
					}
					var __t_and_266 bool = false
					if __t_and_263 {
						arrayIntrinsic_arg_264 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_264
						arrayIntrinsic_arg_265 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V3)
						_ = arrayIntrinsic_arg_265
						__t_and_266 = (gopurs_runtime.Apply2(_dollar_cse_3_5_213.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap20 := arrayIntrinsic_arg_265
							_ = arr_val_arrayMap20
							arr_go_arrayMap20 := arr_val_arrayMap20
							_ = arr_go_arrayMap20
							res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
							for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
								res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
							}
							return res_go_arrayMap20
						}()), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V3)).IntVal) != (0)
					}
					var __t_and_271 bool = false
					if __t_and_266 {
						arrayIntrinsic_arg_267 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_267
						arrayIntrinsic_arg_268 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V4
						_ = arrayIntrinsic_arg_268
						arrayEq_arg_269 := func() []string {
							arr_val_arrayMap19 := arrayIntrinsic_arg_268
							_ = arr_val_arrayMap19
							arr_go_arrayMap19 := gopurs_runtime.ArrayValues(arr_val_arrayMap19)
							_ = arr_go_arrayMap19
							res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
							for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
								res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19.IntVal)
							}
							return res_go_arrayMap19
						}()
						_ = arrayEq_arg_269
						arrayEq_arg_270 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V4
						_ = arrayEq_arg_270
						__t_and_271 = func() bool {
							arrayEq_leftValue := arrayEq_arg_269
							arrayEq_rightValue := arrayEq_arg_270
							return gopurs_runtime.EqualStrArrayWithValue(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					var __t_and_274 bool = false
					if __t_and_271 {
						arrayEq_arg_272 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V5
						_ = arrayEq_arg_272
						arrayEq_arg_273 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V5
						_ = arrayEq_arg_273
						__t_and_274 = func() bool {
							arrayEq_leftValue := arrayEq_arg_272
							arrayEq_rightValue := arrayEq_arg_273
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
					var __t_and_284 bool = false
					if __t_and_274 {
						arrayIntrinsic_arg_275 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_275
						arrayIntrinsic_arg_276 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_fa
						_ = arrayIntrinsic_arg_276
						arrayIntrinsic_arg_282 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_282
						arrayIntrinsic_arg_283 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_zArrayA)
						_ = arrayIntrinsic_arg_283
						__t_and_284 = Call_Main___gopurs_lifted_2(__local_var_6_214, __local_var_7_215, __local_var_8_216, __local_var_9_217, _dollar_cse_3_5_213, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_arrayIgnore), func() gopurs_runtime.Value {
							orig := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_empty
							_ = orig
							return gopurs_runtime.RecordDict0()
						}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap18 := arrayIntrinsic_arg_276
							_ = arr_val_arrayMap18
							arr_go_arrayMap18 := gopurs_runtime.ArrayValues(arr_val_arrayMap18)
							_ = arr_go_arrayMap18
							res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
							for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
								res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18.IntVal)
							}
							return res_go_arrayMap18
						}()), gopurs_runtime.Int((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
							arr_val_arrayMap18 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V6.P_recursiveA
							_ = arr_val_arrayMap18
							arr_go_arrayMap18 := arr_val_arrayMap18
							res_go_arrayMap18 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap18))
							if (len(arr_go_arrayMap18)) >= (2985) {
								gopurs_runtime.ParForRanges(len(arr_go_arrayMap18), 2985, "map", func(__par_lo_277 int64, __par_hi_277 int64) int64 {
									for i_arrayMap18 := __par_lo_277; i_arrayMap18 < __par_hi_277; i_arrayMap18++ {
										v_arrayMap18 := (arr_go_arrayMap18)[i_arrayMap18]
										_ = v_arrayMap18
										_ = v_arrayMap18
										arrayIntrinsic_arg_280 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_280
										arrayIntrinsic_arg_281 := func(_ca_src []gopurs_runtime.Value) []int64 {
											_ca_out := make([]int64, len(_ca_src))
											for _ca_i, _ca_v := range _ca_src {
												_ca_out[_ca_i] = _ca_v.IntVal
											}
											return _ca_out
										}((v_arrayMap18).V1)
										_ = arrayIntrinsic_arg_281
										res_go_arrayMap18[i_arrayMap18] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap18).V0, func() []string {
											arr_val_arrayMap20 := arrayIntrinsic_arg_281
											_ = arr_val_arrayMap20
											arr_go_arrayMap20 := arr_val_arrayMap20
											_ = arr_go_arrayMap20
											res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
											for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
												res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
											}
											return res_go_arrayMap20
										}()})
									}
									return 0
								})
							} else {
								for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
									_ = v_arrayMap18
									arrayIntrinsic_arg_278 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_278
									arrayIntrinsic_arg_279 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap18).V1)
									_ = arrayIntrinsic_arg_279
									res_go_arrayMap18[i_arrayMap18] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap18).V0, func() []string {
										arr_val_arrayMap20 := arrayIntrinsic_arg_279
										_ = arr_val_arrayMap20
										arr_go_arrayMap20 := arr_val_arrayMap20
										_ = arr_go_arrayMap20
										res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
										for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
											res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
										}
										return res_go_arrayMap20
									}()})
								}
							}
							return res_go_arrayMap18
						}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap18 := arrayIntrinsic_arg_283
							_ = arr_val_arrayMap18
							arr_go_arrayMap18 := arr_val_arrayMap18
							_ = arr_go_arrayMap18
							res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
							for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
								res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18)
							}
							return res_go_arrayMap18
						}())}), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V6))
					}
					var __t_and_294 bool = false
					if __t_and_284 {
						arrayIntrinsic_arg_285 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_285
						arrayIntrinsic_arg_286 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_fa
						_ = arrayIntrinsic_arg_286
						arrayIntrinsic_arg_292 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_292
						arrayIntrinsic_arg_293 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_zArrayA)
						_ = arrayIntrinsic_arg_293
						__t_and_294 = Call_Main___gopurs_lifted_2(__local_var_6_214, __local_var_7_215, __local_var_8_216, __local_var_9_217, _dollar_cse_3_5_213, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_arrayIgnore), func() gopurs_runtime.Value {
							orig := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_empty
							_ = orig
							return gopurs_runtime.RecordDict0()
						}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap17 := arrayIntrinsic_arg_286
							_ = arr_val_arrayMap17
							arr_go_arrayMap17 := gopurs_runtime.ArrayValues(arr_val_arrayMap17)
							_ = arr_go_arrayMap17
							res_go_arrayMap17 := make([]string, len(arr_go_arrayMap17))
							for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
								res_go_arrayMap17[i_arrayMap17] = Data_Show_ShowIntImpl(v_arrayMap17.IntVal)
							}
							return res_go_arrayMap17
						}()), gopurs_runtime.Int((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
							arr_val_arrayMap17 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V7.P_nested.P_recursiveA
							_ = arr_val_arrayMap17
							arr_go_arrayMap17 := arr_val_arrayMap17
							res_go_arrayMap17 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap17))
							if (len(arr_go_arrayMap17)) >= (2985) {
								gopurs_runtime.ParForRanges(len(arr_go_arrayMap17), 2985, "map", func(__par_lo_287 int64, __par_hi_287 int64) int64 {
									for i_arrayMap17 := __par_lo_287; i_arrayMap17 < __par_hi_287; i_arrayMap17++ {
										v_arrayMap17 := (arr_go_arrayMap17)[i_arrayMap17]
										_ = v_arrayMap17
										_ = v_arrayMap17
										arrayIntrinsic_arg_290 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_290
										arrayIntrinsic_arg_291 := func(_ca_src []gopurs_runtime.Value) []int64 {
											_ca_out := make([]int64, len(_ca_src))
											for _ca_i, _ca_v := range _ca_src {
												_ca_out[_ca_i] = _ca_v.IntVal
											}
											return _ca_out
										}((v_arrayMap17).V1)
										_ = arrayIntrinsic_arg_291
										res_go_arrayMap17[i_arrayMap17] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap17).V0, func() []string {
											arr_val_arrayMap19 := arrayIntrinsic_arg_291
											_ = arr_val_arrayMap19
											arr_go_arrayMap19 := arr_val_arrayMap19
											_ = arr_go_arrayMap19
											res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
											for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
												res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
											}
											return res_go_arrayMap19
										}()})
									}
									return 0
								})
							} else {
								for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
									_ = v_arrayMap17
									arrayIntrinsic_arg_288 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_288
									arrayIntrinsic_arg_289 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap17).V1)
									_ = arrayIntrinsic_arg_289
									res_go_arrayMap17[i_arrayMap17] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap17).V0, func() []string {
										arr_val_arrayMap19 := arrayIntrinsic_arg_289
										_ = arr_val_arrayMap19
										arr_go_arrayMap19 := arr_val_arrayMap19
										_ = arr_go_arrayMap19
										res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
										for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
											res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
										}
										return res_go_arrayMap19
									}()})
								}
							}
							return res_go_arrayMap17
						}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap17 := arrayIntrinsic_arg_293
							_ = arr_val_arrayMap17
							arr_go_arrayMap17 := arr_val_arrayMap17
							_ = arr_go_arrayMap17
							res_go_arrayMap17 := make([]string, len(arr_go_arrayMap17))
							for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
								res_go_arrayMap17[i_arrayMap17] = Data_Show_ShowIntImpl(v_arrayMap17)
							}
							return res_go_arrayMap17
						}())}), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V7.P_nested))
					}
					__t_and_295 = __t_and_294
				}
				__t301 = __t_and_295
				goto end_branch_301
			}
		}
		{
			var __t_tag_296 gopurs_runtime.Value = Get_Main_m4L()
			_ = __t_tag_296
			if __t_tag_296.Type == 9 && __t_tag_296.IntVal == 2066233029 {
				var __t_tag_297 gopurs_runtime.Value = Get_Main_m4R()
				_ = __t_tag_297
				var __t_and_300 bool = false
				if __t_tag_297.Type == 9 && __t_tag_297.IntVal == 2066233029 {
					arrayIntrinsic_arg_298 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
					_ = arrayIntrinsic_arg_298
					arrayIntrinsic_arg_299 := func(_ca_src [][][]gopurs_runtime.Value) [][][]int64 {
						_ca_out := make([][][]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = func(_ca_src [][]gopurs_runtime.Value) [][]int64 {
								_ca_out := make([][]int64, len(_ca_src))
								for _ca_i, _ca_v := range _ca_src {
									_ca_out[_ca_i] = func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}(_ca_v)
								}
								return _ca_out
							}(_ca_v)
						}
						return _ca_out
					}((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4L().UnsafePtr).V0)
					_ = arrayIntrinsic_arg_299
					__t_and_300 = (gopurs_runtime.Apply2(_dollar_cse_46_11_219.V0, func() gopurs_runtime.Value {
						arr := func(_ca_src []gopurs_runtime.Value) [][][]gopurs_runtime.Value {
							_ca_out := make([][][]gopurs_runtime.Value, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = func() [][]gopurs_runtime.Value {
									arr := gopurs_runtime.ArrayValues(_ca_v)
									unboxed := make([][]gopurs_runtime.Value, len(arr))
									for i, v := range arr {
										unboxed[i] = gopurs_runtime.ArrayValues(v)
									}
									return unboxed
								}()
							}
							return _ca_out
						}(func() []gopurs_runtime.Value {
							arr_val_arrayMap15 := arrayIntrinsic_arg_299
							_ = arr_val_arrayMap15
							arrayIntrinsic_callback_300 := arrayIntrinsic_arg_298
							arr_go_arrayMap15 := arr_val_arrayMap15
							_ = arr_go_arrayMap15
							res_go_arrayMap15 := make([]gopurs_runtime.Value, len(arr_go_arrayMap15))
							for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
								res_go_arrayMap15[i_arrayMap15] = gopurs_runtime.Apply(arrayIntrinsic_callback_300, func() gopurs_runtime.Value {
									arr := v_arrayMap15
									boxed := make([]gopurs_runtime.Value, len(arr))
									for i, v := range arr {
										boxed[i] = gopurs_runtime.IntArray(v)
									}
									return gopurs_runtime.Array(boxed)
								}())
							}
							return res_go_arrayMap15
						}())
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
						arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0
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
					}()).IntVal) != (0)
				}
				__t301 = __t_and_300
				goto end_branch_301
			}
		}
		{
			__t301 = gopurs_runtime.Fail[bool]("Failed pattern match")
		}
	end_branch_301:
		__ffi_effect_arg_302 := __t301
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_212, __ffi_effect_arg_302)
		__ffi_effect_arg_304 := "map - M5"
		_ = __ffi_effect_arg_304
		var _dollar_cse_3_6_305 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_7()))
		_ = _dollar_cse_3_6_305
		__local_var_7_306 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_7 gopurs_runtime.Value, _dollar_y_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_7.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_8.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_6_305.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_7.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_8.UnsafePtr).V1).IntVal) != (0)))
		})})))})
		_ = __local_var_7_306
		__local_var_8_307 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_8_307
		__local_var_9_308 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_9_308
		var __local_var_10_309 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_8()))
		_ = __local_var_10_309
		var _dollar_cse_46_12_311 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_6_305))}))))
		_ = _dollar_cse_46_12_311
		var __t393 bool
		{
			var __t_tag_312 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_312
			if __t_tag_312.Type == 9 && __t_tag_312.IntVal == 3852365315 {
				var __t_tag_313 gopurs_runtime.Value = Get_Main_m5R()
				_ = __t_tag_313
				var __t_and_317 bool = false
				if __t_tag_313.Type == 9 && __t_tag_313.IntVal == 3852365315 {
					var __t_and_316 bool = false
					if (Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.IntVal)) == ((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0.StrVal()) {
						arrayIntrinsic_arg_314 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_314
						arrayIntrinsic_arg_315 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V1)
						_ = arrayIntrinsic_arg_315
						__t_and_316 = (gopurs_runtime.Apply2(_dollar_cse_3_6_305.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap17 := arrayIntrinsic_arg_315
							_ = arr_val_arrayMap17
							arr_go_arrayMap17 := arr_val_arrayMap17
							_ = arr_go_arrayMap17
							res_go_arrayMap17 := make([]string, len(arr_go_arrayMap17))
							for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
								res_go_arrayMap17[i_arrayMap17] = Data_Show_ShowIntImpl(v_arrayMap17)
							}
							return res_go_arrayMap17
						}()), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V1)).IntVal) != (0)
					}
					__t_and_317 = __t_and_316
				}
				__t393 = __t_and_317
				goto end_branch_393
			}
		}
		{
			var __t_tag_318 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_318
			if __t_tag_318.Type == 9 && __t_tag_318.IntVal == 769986722 {
				var __t_tag_319 gopurs_runtime.Value = Get_Main_m5R()
				_ = __t_tag_319
				__t393 = (__t_tag_319.Type == 9 && __t_tag_319.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0))
				goto end_branch_393
			}
		}
		{
			var __t_tag_320 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_320
			if __t_tag_320.Type == 9 && __t_tag_320.IntVal == 2727978561 {
				var __t_tag_321 gopurs_runtime.Value = Get_Main_m5R()
				_ = __t_tag_321
				var __t_and_326 bool = false
				if __t_tag_321.Type == 9 && __t_tag_321.IntVal == 2727978561 {
					arrayIntrinsic_arg_322 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_322
					arrayIntrinsic_arg_323 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0
					_ = arrayIntrinsic_arg_323
					arrayEq_arg_324 := func() []string {
						arr_val_arrayMap16 := arrayIntrinsic_arg_323
						_ = arr_val_arrayMap16
						arr_go_arrayMap16 := gopurs_runtime.ArrayValues(arr_val_arrayMap16)
						_ = arr_go_arrayMap16
						res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
						for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
							res_go_arrayMap16[i_arrayMap16] = Data_Show_ShowIntImpl(v_arrayMap16.IntVal)
						}
						return res_go_arrayMap16
					}()
					_ = arrayEq_arg_324
					arrayEq_arg_325 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0
					_ = arrayEq_arg_325
					__t_and_326 = func() bool {
						arrayEq_leftValue := arrayEq_arg_324
						arrayEq_rightValue := arrayEq_arg_325
						return gopurs_runtime.EqualStrArrayWithValue(arrayEq_leftValue, arrayEq_rightValue)
						return true
					}()
				}
				__t393 = __t_and_326
				goto end_branch_393
			}
		}
		{
			var __t_tag_327 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_327
			if __t_tag_327.Type == 9 && __t_tag_327.IntVal == 1830062304 {
				var __t_tag_328 gopurs_runtime.Value = Get_Main_m5R()
				_ = __t_tag_328
				var __t_and_338 bool = false
				if __t_tag_328.Type == 9 && __t_tag_328.IntVal == 1830062304 {
					arrayIntrinsic_arg_329 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_329
					arrayIntrinsic_arg_330 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_fa
					_ = arrayIntrinsic_arg_330
					arrayIntrinsic_arg_336 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_336
					arrayIntrinsic_arg_337 := func(_ca_src []gopurs_runtime.Value) []int64 {
						_ca_out := make([]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = _ca_v.IntVal
						}
						return _ca_out
					}((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_zArrayA)
					_ = arrayIntrinsic_arg_337
					__t_and_338 = Call_Main___gopurs_lifted_3(__local_var_10_309, __local_var_7_306, __local_var_8_307, __local_var_9_308, _dollar_cse_3_6_305, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_arrayIgnore), func() gopurs_runtime.Value {
						orig := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_empty
						_ = orig
						return gopurs_runtime.RecordDict0()
					}(), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap17 := arrayIntrinsic_arg_330
						_ = arr_val_arrayMap17
						arr_go_arrayMap17 := gopurs_runtime.ArrayValues(arr_val_arrayMap17)
						_ = arr_go_arrayMap17
						res_go_arrayMap17 := make([]string, len(arr_go_arrayMap17))
						for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
							res_go_arrayMap17[i_arrayMap17] = Data_Show_ShowIntImpl(v_arrayMap17.IntVal)
						}
						return res_go_arrayMap17
					}()), gopurs_runtime.Int((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap17 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_recursiveA
						_ = arr_val_arrayMap17
						arr_go_arrayMap17 := arr_val_arrayMap17
						res_go_arrayMap17 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap17))
						if (len(arr_go_arrayMap17)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap17), 2985, "map", func(__par_lo_331 int64, __par_hi_331 int64) int64 {
								for i_arrayMap17 := __par_lo_331; i_arrayMap17 < __par_hi_331; i_arrayMap17++ {
									v_arrayMap17 := (arr_go_arrayMap17)[i_arrayMap17]
									_ = v_arrayMap17
									_ = v_arrayMap17
									arrayIntrinsic_arg_334 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_334
									arrayIntrinsic_arg_335 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap17).V1)
									_ = arrayIntrinsic_arg_335
									res_go_arrayMap17[i_arrayMap17] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap17).V0, func() []string {
										arr_val_arrayMap19 := arrayIntrinsic_arg_335
										_ = arr_val_arrayMap19
										arr_go_arrayMap19 := arr_val_arrayMap19
										_ = arr_go_arrayMap19
										res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
										for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
											res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
										}
										return res_go_arrayMap19
									}()})
								}
								return 0
							})
						} else {
							for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
								_ = v_arrayMap17
								arrayIntrinsic_arg_332 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_332
								arrayIntrinsic_arg_333 := func(_ca_src []gopurs_runtime.Value) []int64 {
									_ca_out := make([]int64, len(_ca_src))
									for _ca_i, _ca_v := range _ca_src {
										_ca_out[_ca_i] = _ca_v.IntVal
									}
									return _ca_out
								}((v_arrayMap17).V1)
								_ = arrayIntrinsic_arg_333
								res_go_arrayMap17[i_arrayMap17] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap17).V0, func() []string {
									arr_val_arrayMap19 := arrayIntrinsic_arg_333
									_ = arr_val_arrayMap19
									arr_go_arrayMap19 := arr_val_arrayMap19
									_ = arr_go_arrayMap19
									res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
									for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
										res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
									}
									return res_go_arrayMap19
								}()})
							}
						}
						return res_go_arrayMap17
					}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap17 := arrayIntrinsic_arg_337
						_ = arr_val_arrayMap17
						arr_go_arrayMap17 := arr_val_arrayMap17
						_ = arr_go_arrayMap17
						res_go_arrayMap17 := make([]string, len(arr_go_arrayMap17))
						for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
							res_go_arrayMap17[i_arrayMap17] = Data_Show_ShowIntImpl(v_arrayMap17)
						}
						return res_go_arrayMap17
					}())}), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0))
				}
				__t393 = __t_and_338
				goto end_branch_393
			}
		}
		{
			var __t_tag_339 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_339
			if __t_tag_339.Type == 9 && __t_tag_339.IntVal == 3190619783 {
				var __t_tag_340 gopurs_runtime.Value = Get_Main_m5R()
				_ = __t_tag_340
				var __t_and_350 bool = false
				if __t_tag_340.Type == 9 && __t_tag_340.IntVal == 3190619783 {
					arrayIntrinsic_arg_341 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_341
					arrayIntrinsic_arg_342 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_fa
					_ = arrayIntrinsic_arg_342
					arrayIntrinsic_arg_348 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_348
					arrayIntrinsic_arg_349 := func(_ca_src []gopurs_runtime.Value) []int64 {
						_ca_out := make([]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = _ca_v.IntVal
						}
						return _ca_out
					}((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_zArrayA)
					_ = arrayIntrinsic_arg_349
					__t_and_350 = Call_Main___gopurs_lifted_3(__local_var_10_309, __local_var_7_306, __local_var_8_307, __local_var_9_308, _dollar_cse_3_6_305, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_arrayIgnore), func() gopurs_runtime.Value {
						orig := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_empty
						_ = orig
						return gopurs_runtime.RecordDict0()
					}(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap17 := arrayIntrinsic_arg_342
						_ = arr_val_arrayMap17
						arr_go_arrayMap17 := gopurs_runtime.ArrayValues(arr_val_arrayMap17)
						_ = arr_go_arrayMap17
						res_go_arrayMap17 := make([]string, len(arr_go_arrayMap17))
						for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
							res_go_arrayMap17[i_arrayMap17] = Data_Show_ShowIntImpl(v_arrayMap17.IntVal)
						}
						return res_go_arrayMap17
					}()), gopurs_runtime.Int((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap17 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0.P_nested.P_recursiveA
						_ = arr_val_arrayMap17
						arr_go_arrayMap17 := arr_val_arrayMap17
						res_go_arrayMap17 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap17))
						if (len(arr_go_arrayMap17)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap17), 2985, "map", func(__par_lo_343 int64, __par_hi_343 int64) int64 {
								for i_arrayMap17 := __par_lo_343; i_arrayMap17 < __par_hi_343; i_arrayMap17++ {
									v_arrayMap17 := (arr_go_arrayMap17)[i_arrayMap17]
									_ = v_arrayMap17
									_ = v_arrayMap17
									arrayIntrinsic_arg_346 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_346
									arrayIntrinsic_arg_347 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap17).V1)
									_ = arrayIntrinsic_arg_347
									res_go_arrayMap17[i_arrayMap17] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap17).V0, func() []string {
										arr_val_arrayMap19 := arrayIntrinsic_arg_347
										_ = arr_val_arrayMap19
										arr_go_arrayMap19 := arr_val_arrayMap19
										_ = arr_go_arrayMap19
										res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
										for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
											res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
										}
										return res_go_arrayMap19
									}()})
								}
								return 0
							})
						} else {
							for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
								_ = v_arrayMap17
								arrayIntrinsic_arg_344 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_344
								arrayIntrinsic_arg_345 := func(_ca_src []gopurs_runtime.Value) []int64 {
									_ca_out := make([]int64, len(_ca_src))
									for _ca_i, _ca_v := range _ca_src {
										_ca_out[_ca_i] = _ca_v.IntVal
									}
									return _ca_out
								}((v_arrayMap17).V1)
								_ = arrayIntrinsic_arg_345
								res_go_arrayMap17[i_arrayMap17] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap17).V0, func() []string {
									arr_val_arrayMap19 := arrayIntrinsic_arg_345
									_ = arr_val_arrayMap19
									arr_go_arrayMap19 := arr_val_arrayMap19
									_ = arr_go_arrayMap19
									res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
									for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
										res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
									}
									return res_go_arrayMap19
								}()})
							}
						}
						return res_go_arrayMap17
					}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap17 := arrayIntrinsic_arg_349
						_ = arr_val_arrayMap17
						arr_go_arrayMap17 := arr_val_arrayMap17
						_ = arr_go_arrayMap17
						res_go_arrayMap17 := make([]string, len(arr_go_arrayMap17))
						for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
							res_go_arrayMap17[i_arrayMap17] = Data_Show_ShowIntImpl(v_arrayMap17)
						}
						return res_go_arrayMap17
					}())}), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0.P_nested))
				}
				__t393 = __t_and_350
				goto end_branch_393
			}
		}
		{
			var __t_tag_351 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_351
			if __t_tag_351.Type == 9 && __t_tag_351.IntVal == 108241190 {
				var __t_tag_352 gopurs_runtime.Value = Get_Main_m5R()
				_ = __t_tag_352
				var __t_and_387 bool = false
				if __t_tag_352.Type == 9 && __t_tag_352.IntVal == 108241190 {
					var __t_and_355 bool = false
					if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0)) && ((Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V1.IntVal)) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V1.StrVal())) {
						arrayEq_arg_353 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V2
						_ = arrayEq_arg_353
						arrayEq_arg_354 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V2
						_ = arrayEq_arg_354
						__t_and_355 = func() bool {
							arrayEq_leftValue := arrayEq_arg_353
							arrayEq_rightValue := arrayEq_arg_354
							arrayEq_left_355 := arrayEq_leftValue
							_ = arrayEq_left_355
							arrayEq_right_355 := arrayEq_rightValue
							_ = arrayEq_right_355
							return gopurs_runtime.EqualIntArray(arrayEq_left_355, arrayEq_right_355)
							return true
						}()
					}
					var __t_and_358 bool = false
					if __t_and_355 {
						arrayIntrinsic_arg_356 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_356
						arrayIntrinsic_arg_357 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V3)
						_ = arrayIntrinsic_arg_357
						__t_and_358 = (gopurs_runtime.Apply2(_dollar_cse_3_6_305.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap21 := arrayIntrinsic_arg_357
							_ = arr_val_arrayMap21
							arr_go_arrayMap21 := arr_val_arrayMap21
							_ = arr_go_arrayMap21
							res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
							for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
								res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21)
							}
							return res_go_arrayMap21
						}()), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V3)).IntVal) != (0)
					}
					var __t_and_363 bool = false
					if __t_and_358 {
						arrayIntrinsic_arg_359 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_359
						arrayIntrinsic_arg_360 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V4
						_ = arrayIntrinsic_arg_360
						arrayEq_arg_361 := func() []string {
							arr_val_arrayMap20 := arrayIntrinsic_arg_360
							_ = arr_val_arrayMap20
							arr_go_arrayMap20 := gopurs_runtime.ArrayValues(arr_val_arrayMap20)
							_ = arr_go_arrayMap20
							res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
							for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
								res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20.IntVal)
							}
							return res_go_arrayMap20
						}()
						_ = arrayEq_arg_361
						arrayEq_arg_362 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V4
						_ = arrayEq_arg_362
						__t_and_363 = func() bool {
							arrayEq_leftValue := arrayEq_arg_361
							arrayEq_rightValue := arrayEq_arg_362
							return gopurs_runtime.EqualStrArrayWithValue(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					var __t_and_366 bool = false
					if __t_and_363 {
						arrayEq_arg_364 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V5
						_ = arrayEq_arg_364
						arrayEq_arg_365 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V5
						_ = arrayEq_arg_365
						__t_and_366 = func() bool {
							arrayEq_leftValue := arrayEq_arg_364
							arrayEq_rightValue := arrayEq_arg_365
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
					var __t_and_376 bool = false
					if __t_and_366 {
						arrayIntrinsic_arg_367 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_367
						arrayIntrinsic_arg_368 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_fa
						_ = arrayIntrinsic_arg_368
						arrayIntrinsic_arg_374 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_374
						arrayIntrinsic_arg_375 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_zArrayA)
						_ = arrayIntrinsic_arg_375
						__t_and_376 = Call_Main___gopurs_lifted_3(__local_var_10_309, __local_var_7_306, __local_var_8_307, __local_var_9_308, _dollar_cse_3_6_305, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_arrayIgnore), func() gopurs_runtime.Value {
							orig := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_empty
							_ = orig
							return gopurs_runtime.RecordDict0()
						}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap19 := arrayIntrinsic_arg_368
							_ = arr_val_arrayMap19
							arr_go_arrayMap19 := gopurs_runtime.ArrayValues(arr_val_arrayMap19)
							_ = arr_go_arrayMap19
							res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
							for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
								res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19.IntVal)
							}
							return res_go_arrayMap19
						}()), gopurs_runtime.Int((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
							arr_val_arrayMap19 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V6.P_recursiveA
							_ = arr_val_arrayMap19
							arr_go_arrayMap19 := arr_val_arrayMap19
							res_go_arrayMap19 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap19))
							if (len(arr_go_arrayMap19)) >= (2985) {
								gopurs_runtime.ParForRanges(len(arr_go_arrayMap19), 2985, "map", func(__par_lo_369 int64, __par_hi_369 int64) int64 {
									for i_arrayMap19 := __par_lo_369; i_arrayMap19 < __par_hi_369; i_arrayMap19++ {
										v_arrayMap19 := (arr_go_arrayMap19)[i_arrayMap19]
										_ = v_arrayMap19
										_ = v_arrayMap19
										arrayIntrinsic_arg_372 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_372
										arrayIntrinsic_arg_373 := func(_ca_src []gopurs_runtime.Value) []int64 {
											_ca_out := make([]int64, len(_ca_src))
											for _ca_i, _ca_v := range _ca_src {
												_ca_out[_ca_i] = _ca_v.IntVal
											}
											return _ca_out
										}((v_arrayMap19).V1)
										_ = arrayIntrinsic_arg_373
										res_go_arrayMap19[i_arrayMap19] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap19).V0, func() []string {
											arr_val_arrayMap21 := arrayIntrinsic_arg_373
											_ = arr_val_arrayMap21
											arr_go_arrayMap21 := arr_val_arrayMap21
											_ = arr_go_arrayMap21
											res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
											for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
												res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21)
											}
											return res_go_arrayMap21
										}()})
									}
									return 0
								})
							} else {
								for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
									_ = v_arrayMap19
									arrayIntrinsic_arg_370 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_370
									arrayIntrinsic_arg_371 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap19).V1)
									_ = arrayIntrinsic_arg_371
									res_go_arrayMap19[i_arrayMap19] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap19).V0, func() []string {
										arr_val_arrayMap21 := arrayIntrinsic_arg_371
										_ = arr_val_arrayMap21
										arr_go_arrayMap21 := arr_val_arrayMap21
										_ = arr_go_arrayMap21
										res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
										for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
											res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21)
										}
										return res_go_arrayMap21
									}()})
								}
							}
							return res_go_arrayMap19
						}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap19 := arrayIntrinsic_arg_375
							_ = arr_val_arrayMap19
							arr_go_arrayMap19 := arr_val_arrayMap19
							_ = arr_go_arrayMap19
							res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
							for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
								res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
							}
							return res_go_arrayMap19
						}())}), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V6))
					}
					var __t_and_386 bool = false
					if __t_and_376 {
						arrayIntrinsic_arg_377 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_377
						arrayIntrinsic_arg_378 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_fa
						_ = arrayIntrinsic_arg_378
						arrayIntrinsic_arg_384 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_384
						arrayIntrinsic_arg_385 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_zArrayA)
						_ = arrayIntrinsic_arg_385
						__t_and_386 = Call_Main___gopurs_lifted_3(__local_var_10_309, __local_var_7_306, __local_var_8_307, __local_var_9_308, _dollar_cse_3_6_305, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_arrayIgnore), func() gopurs_runtime.Value {
							orig := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_empty
							_ = orig
							return gopurs_runtime.RecordDict0()
						}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap18 := arrayIntrinsic_arg_378
							_ = arr_val_arrayMap18
							arr_go_arrayMap18 := gopurs_runtime.ArrayValues(arr_val_arrayMap18)
							_ = arr_go_arrayMap18
							res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
							for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
								res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18.IntVal)
							}
							return res_go_arrayMap18
						}()), gopurs_runtime.Int((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
							arr_val_arrayMap18 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V7.P_nested.P_recursiveA
							_ = arr_val_arrayMap18
							arr_go_arrayMap18 := arr_val_arrayMap18
							res_go_arrayMap18 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap18))
							if (len(arr_go_arrayMap18)) >= (2985) {
								gopurs_runtime.ParForRanges(len(arr_go_arrayMap18), 2985, "map", func(__par_lo_379 int64, __par_hi_379 int64) int64 {
									for i_arrayMap18 := __par_lo_379; i_arrayMap18 < __par_hi_379; i_arrayMap18++ {
										v_arrayMap18 := (arr_go_arrayMap18)[i_arrayMap18]
										_ = v_arrayMap18
										_ = v_arrayMap18
										arrayIntrinsic_arg_382 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_382
										arrayIntrinsic_arg_383 := func(_ca_src []gopurs_runtime.Value) []int64 {
											_ca_out := make([]int64, len(_ca_src))
											for _ca_i, _ca_v := range _ca_src {
												_ca_out[_ca_i] = _ca_v.IntVal
											}
											return _ca_out
										}((v_arrayMap18).V1)
										_ = arrayIntrinsic_arg_383
										res_go_arrayMap18[i_arrayMap18] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap18).V0, func() []string {
											arr_val_arrayMap20 := arrayIntrinsic_arg_383
											_ = arr_val_arrayMap20
											arr_go_arrayMap20 := arr_val_arrayMap20
											_ = arr_go_arrayMap20
											res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
											for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
												res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
											}
											return res_go_arrayMap20
										}()})
									}
									return 0
								})
							} else {
								for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
									_ = v_arrayMap18
									arrayIntrinsic_arg_380 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_380
									arrayIntrinsic_arg_381 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap18).V1)
									_ = arrayIntrinsic_arg_381
									res_go_arrayMap18[i_arrayMap18] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap18).V0, func() []string {
										arr_val_arrayMap20 := arrayIntrinsic_arg_381
										_ = arr_val_arrayMap20
										arr_go_arrayMap20 := arr_val_arrayMap20
										_ = arr_go_arrayMap20
										res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
										for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
											res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
										}
										return res_go_arrayMap20
									}()})
								}
							}
							return res_go_arrayMap18
						}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap18 := arrayIntrinsic_arg_385
							_ = arr_val_arrayMap18
							arr_go_arrayMap18 := arr_val_arrayMap18
							_ = arr_go_arrayMap18
							res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
							for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
								res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18)
							}
							return res_go_arrayMap18
						}())}), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V7.P_nested))
					}
					__t_and_387 = __t_and_386
				}
				__t393 = __t_and_387
				goto end_branch_393
			}
		}
		{
			var __t_tag_388 gopurs_runtime.Value = Get_Main_m5L()
			_ = __t_tag_388
			if __t_tag_388.Type == 9 && __t_tag_388.IntVal == 2066233029 {
				var __t_tag_389 gopurs_runtime.Value = Get_Main_m5R()
				_ = __t_tag_389
				var __t_and_392 bool = false
				if __t_tag_389.Type == 9 && __t_tag_389.IntVal == 2066233029 {
					arrayIntrinsic_arg_390 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
					_ = arrayIntrinsic_arg_390
					arrayIntrinsic_arg_391 := func(_ca_src [][][]gopurs_runtime.Value) [][][]int64 {
						_ca_out := make([][][]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = func(_ca_src [][]gopurs_runtime.Value) [][]int64 {
								_ca_out := make([][]int64, len(_ca_src))
								for _ca_i, _ca_v := range _ca_src {
									_ca_out[_ca_i] = func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}(_ca_v)
								}
								return _ca_out
							}(_ca_v)
						}
						return _ca_out
					}((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5L().UnsafePtr).V0)
					_ = arrayIntrinsic_arg_391
					__t_and_392 = (gopurs_runtime.Apply2(_dollar_cse_46_12_311.V0, func() gopurs_runtime.Value {
						arr := func(_ca_src []gopurs_runtime.Value) [][][]gopurs_runtime.Value {
							_ca_out := make([][][]gopurs_runtime.Value, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = func() [][]gopurs_runtime.Value {
									arr := gopurs_runtime.ArrayValues(_ca_v)
									unboxed := make([][]gopurs_runtime.Value, len(arr))
									for i, v := range arr {
										unboxed[i] = gopurs_runtime.ArrayValues(v)
									}
									return unboxed
								}()
							}
							return _ca_out
						}(func() []gopurs_runtime.Value {
							arr_val_arrayMap16 := arrayIntrinsic_arg_391
							_ = arr_val_arrayMap16
							arrayIntrinsic_callback_392 := arrayIntrinsic_arg_390
							arr_go_arrayMap16 := arr_val_arrayMap16
							_ = arr_go_arrayMap16
							res_go_arrayMap16 := make([]gopurs_runtime.Value, len(arr_go_arrayMap16))
							for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
								res_go_arrayMap16[i_arrayMap16] = gopurs_runtime.Apply(arrayIntrinsic_callback_392, func() gopurs_runtime.Value {
									arr := v_arrayMap16
									boxed := make([]gopurs_runtime.Value, len(arr))
									for i, v := range arr {
										boxed[i] = gopurs_runtime.IntArray(v)
									}
									return gopurs_runtime.Array(boxed)
								}())
							}
							return res_go_arrayMap16
						}())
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
						arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0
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
					}()).IntVal) != (0)
				}
				__t393 = __t_and_392
				goto end_branch_393
			}
		}
		{
			__t393 = gopurs_runtime.Fail[bool]("Failed pattern match")
		}
	end_branch_393:
		__ffi_effect_arg_394 := __t393
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_304, __ffi_effect_arg_394)
		__ffi_effect_arg_396 := "map - M6"
		_ = __ffi_effect_arg_396
		var _dollar_cse_3_7_397 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_9()))
		_ = _dollar_cse_3_7_397
		__local_var_8_398 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_8 gopurs_runtime.Value, _dollar_y_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_7_397.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V1).IntVal) != (0)))
		})})))})
		_ = __local_var_8_398
		__local_var_9_399 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
		_ = __local_var_9_399
		__local_var_10_400 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
		_ = __local_var_10_400
		var __local_var_11_401 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_10()))
		_ = __local_var_11_401
		var _dollar_cse_46_13_403 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_7_397))}))))
		_ = _dollar_cse_46_13_403
		var __t485 bool
		{
			var __t_tag_404 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_404
			if __t_tag_404.Type == 9 && __t_tag_404.IntVal == 3852365315 {
				var __t_tag_405 gopurs_runtime.Value = Get_Main_m6R()
				_ = __t_tag_405
				var __t_and_409 bool = false
				if __t_tag_405.Type == 9 && __t_tag_405.IntVal == 3852365315 {
					var __t_and_408 bool = false
					if (Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.IntVal)) == ((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0.StrVal()) {
						arrayIntrinsic_arg_406 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_406
						arrayIntrinsic_arg_407 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V1)
						_ = arrayIntrinsic_arg_407
						__t_and_408 = (gopurs_runtime.Apply2(_dollar_cse_3_7_397.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap18 := arrayIntrinsic_arg_407
							_ = arr_val_arrayMap18
							arr_go_arrayMap18 := arr_val_arrayMap18
							_ = arr_go_arrayMap18
							res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
							for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
								res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18)
							}
							return res_go_arrayMap18
						}()), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V1)).IntVal) != (0)
					}
					__t_and_409 = __t_and_408
				}
				__t485 = __t_and_409
				goto end_branch_485
			}
		}
		{
			var __t_tag_410 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_410
			if __t_tag_410.Type == 9 && __t_tag_410.IntVal == 769986722 {
				var __t_tag_411 gopurs_runtime.Value = Get_Main_m6R()
				_ = __t_tag_411
				__t485 = (__t_tag_411.Type == 9 && __t_tag_411.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0))
				goto end_branch_485
			}
		}
		{
			var __t_tag_412 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_412
			if __t_tag_412.Type == 9 && __t_tag_412.IntVal == 2727978561 {
				var __t_tag_413 gopurs_runtime.Value = Get_Main_m6R()
				_ = __t_tag_413
				var __t_and_418 bool = false
				if __t_tag_413.Type == 9 && __t_tag_413.IntVal == 2727978561 {
					arrayIntrinsic_arg_414 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_414
					arrayIntrinsic_arg_415 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0
					_ = arrayIntrinsic_arg_415
					arrayEq_arg_416 := func() []string {
						arr_val_arrayMap17 := arrayIntrinsic_arg_415
						_ = arr_val_arrayMap17
						arr_go_arrayMap17 := gopurs_runtime.ArrayValues(arr_val_arrayMap17)
						_ = arr_go_arrayMap17
						res_go_arrayMap17 := make([]string, len(arr_go_arrayMap17))
						for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
							res_go_arrayMap17[i_arrayMap17] = Data_Show_ShowIntImpl(v_arrayMap17.IntVal)
						}
						return res_go_arrayMap17
					}()
					_ = arrayEq_arg_416
					arrayEq_arg_417 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0
					_ = arrayEq_arg_417
					__t_and_418 = func() bool {
						arrayEq_leftValue := arrayEq_arg_416
						arrayEq_rightValue := arrayEq_arg_417
						return gopurs_runtime.EqualStrArrayWithValue(arrayEq_leftValue, arrayEq_rightValue)
						return true
					}()
				}
				__t485 = __t_and_418
				goto end_branch_485
			}
		}
		{
			var __t_tag_419 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_419
			if __t_tag_419.Type == 9 && __t_tag_419.IntVal == 1830062304 {
				var __t_tag_420 gopurs_runtime.Value = Get_Main_m6R()
				_ = __t_tag_420
				var __t_and_430 bool = false
				if __t_tag_420.Type == 9 && __t_tag_420.IntVal == 1830062304 {
					arrayIntrinsic_arg_421 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_421
					arrayIntrinsic_arg_422 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_fa
					_ = arrayIntrinsic_arg_422
					arrayIntrinsic_arg_428 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_428
					arrayIntrinsic_arg_429 := func(_ca_src []gopurs_runtime.Value) []int64 {
						_ca_out := make([]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = _ca_v.IntVal
						}
						return _ca_out
					}((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_zArrayA)
					_ = arrayIntrinsic_arg_429
					__t_and_430 = Call_Main___gopurs_lifted_4(__local_var_10_400, __local_var_11_401, __local_var_8_398, __local_var_9_399, _dollar_cse_3_7_397, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_arrayIgnore), func() gopurs_runtime.Value {
						orig := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_empty
						_ = orig
						return gopurs_runtime.RecordDict0()
					}(), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap18 := arrayIntrinsic_arg_422
						_ = arr_val_arrayMap18
						arr_go_arrayMap18 := gopurs_runtime.ArrayValues(arr_val_arrayMap18)
						_ = arr_go_arrayMap18
						res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
						for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
							res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18.IntVal)
						}
						return res_go_arrayMap18
					}()), gopurs_runtime.Int((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap18 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_recursiveA
						_ = arr_val_arrayMap18
						arr_go_arrayMap18 := arr_val_arrayMap18
						res_go_arrayMap18 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap18))
						if (len(arr_go_arrayMap18)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap18), 2985, "map", func(__par_lo_423 int64, __par_hi_423 int64) int64 {
								for i_arrayMap18 := __par_lo_423; i_arrayMap18 < __par_hi_423; i_arrayMap18++ {
									v_arrayMap18 := (arr_go_arrayMap18)[i_arrayMap18]
									_ = v_arrayMap18
									_ = v_arrayMap18
									arrayIntrinsic_arg_426 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_426
									arrayIntrinsic_arg_427 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap18).V1)
									_ = arrayIntrinsic_arg_427
									res_go_arrayMap18[i_arrayMap18] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap18).V0, func() []string {
										arr_val_arrayMap20 := arrayIntrinsic_arg_427
										_ = arr_val_arrayMap20
										arr_go_arrayMap20 := arr_val_arrayMap20
										_ = arr_go_arrayMap20
										res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
										for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
											res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
										}
										return res_go_arrayMap20
									}()})
								}
								return 0
							})
						} else {
							for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
								_ = v_arrayMap18
								arrayIntrinsic_arg_424 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_424
								arrayIntrinsic_arg_425 := func(_ca_src []gopurs_runtime.Value) []int64 {
									_ca_out := make([]int64, len(_ca_src))
									for _ca_i, _ca_v := range _ca_src {
										_ca_out[_ca_i] = _ca_v.IntVal
									}
									return _ca_out
								}((v_arrayMap18).V1)
								_ = arrayIntrinsic_arg_425
								res_go_arrayMap18[i_arrayMap18] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap18).V0, func() []string {
									arr_val_arrayMap20 := arrayIntrinsic_arg_425
									_ = arr_val_arrayMap20
									arr_go_arrayMap20 := arr_val_arrayMap20
									_ = arr_go_arrayMap20
									res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
									for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
										res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
									}
									return res_go_arrayMap20
								}()})
							}
						}
						return res_go_arrayMap18
					}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap18 := arrayIntrinsic_arg_429
						_ = arr_val_arrayMap18
						arr_go_arrayMap18 := arr_val_arrayMap18
						_ = arr_go_arrayMap18
						res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
						for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
							res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18)
						}
						return res_go_arrayMap18
					}())}), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0))
				}
				__t485 = __t_and_430
				goto end_branch_485
			}
		}
		{
			var __t_tag_431 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_431
			if __t_tag_431.Type == 9 && __t_tag_431.IntVal == 3190619783 {
				var __t_tag_432 gopurs_runtime.Value = Get_Main_m6R()
				_ = __t_tag_432
				var __t_and_442 bool = false
				if __t_tag_432.Type == 9 && __t_tag_432.IntVal == 3190619783 {
					arrayIntrinsic_arg_433 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_433
					arrayIntrinsic_arg_434 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_fa
					_ = arrayIntrinsic_arg_434
					arrayIntrinsic_arg_440 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_440
					arrayIntrinsic_arg_441 := func(_ca_src []gopurs_runtime.Value) []int64 {
						_ca_out := make([]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = _ca_v.IntVal
						}
						return _ca_out
					}((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_zArrayA)
					_ = arrayIntrinsic_arg_441
					__t_and_442 = Call_Main___gopurs_lifted_4(__local_var_10_400, __local_var_11_401, __local_var_8_398, __local_var_9_399, _dollar_cse_3_7_397, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_arrayIgnore), func() gopurs_runtime.Value {
						orig := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_empty
						_ = orig
						return gopurs_runtime.RecordDict0()
					}(), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap18 := arrayIntrinsic_arg_434
						_ = arr_val_arrayMap18
						arr_go_arrayMap18 := gopurs_runtime.ArrayValues(arr_val_arrayMap18)
						_ = arr_go_arrayMap18
						res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
						for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
							res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18.IntVal)
						}
						return res_go_arrayMap18
					}()), gopurs_runtime.Int((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap18 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0.P_nested.P_recursiveA
						_ = arr_val_arrayMap18
						arr_go_arrayMap18 := arr_val_arrayMap18
						res_go_arrayMap18 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap18))
						if (len(arr_go_arrayMap18)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap18), 2985, "map", func(__par_lo_435 int64, __par_hi_435 int64) int64 {
								for i_arrayMap18 := __par_lo_435; i_arrayMap18 < __par_hi_435; i_arrayMap18++ {
									v_arrayMap18 := (arr_go_arrayMap18)[i_arrayMap18]
									_ = v_arrayMap18
									_ = v_arrayMap18
									arrayIntrinsic_arg_438 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_438
									arrayIntrinsic_arg_439 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap18).V1)
									_ = arrayIntrinsic_arg_439
									res_go_arrayMap18[i_arrayMap18] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap18).V0, func() []string {
										arr_val_arrayMap20 := arrayIntrinsic_arg_439
										_ = arr_val_arrayMap20
										arr_go_arrayMap20 := arr_val_arrayMap20
										_ = arr_go_arrayMap20
										res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
										for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
											res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
										}
										return res_go_arrayMap20
									}()})
								}
								return 0
							})
						} else {
							for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
								_ = v_arrayMap18
								arrayIntrinsic_arg_436 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_436
								arrayIntrinsic_arg_437 := func(_ca_src []gopurs_runtime.Value) []int64 {
									_ca_out := make([]int64, len(_ca_src))
									for _ca_i, _ca_v := range _ca_src {
										_ca_out[_ca_i] = _ca_v.IntVal
									}
									return _ca_out
								}((v_arrayMap18).V1)
								_ = arrayIntrinsic_arg_437
								res_go_arrayMap18[i_arrayMap18] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap18).V0, func() []string {
									arr_val_arrayMap20 := arrayIntrinsic_arg_437
									_ = arr_val_arrayMap20
									arr_go_arrayMap20 := arr_val_arrayMap20
									_ = arr_go_arrayMap20
									res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
									for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
										res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
									}
									return res_go_arrayMap20
								}()})
							}
						}
						return res_go_arrayMap18
					}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap18 := arrayIntrinsic_arg_441
						_ = arr_val_arrayMap18
						arr_go_arrayMap18 := arr_val_arrayMap18
						_ = arr_go_arrayMap18
						res_go_arrayMap18 := make([]string, len(arr_go_arrayMap18))
						for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
							res_go_arrayMap18[i_arrayMap18] = Data_Show_ShowIntImpl(v_arrayMap18)
						}
						return res_go_arrayMap18
					}())}), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0.P_nested))
				}
				__t485 = __t_and_442
				goto end_branch_485
			}
		}
		{
			var __t_tag_443 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_443
			if __t_tag_443.Type == 9 && __t_tag_443.IntVal == 108241190 {
				var __t_tag_444 gopurs_runtime.Value = Get_Main_m6R()
				_ = __t_tag_444
				var __t_and_479 bool = false
				if __t_tag_444.Type == 9 && __t_tag_444.IntVal == 108241190 {
					var __t_and_447 bool = false
					if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0)) && ((Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V1.IntVal)) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V1.StrVal())) {
						arrayEq_arg_445 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V2
						_ = arrayEq_arg_445
						arrayEq_arg_446 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V2
						_ = arrayEq_arg_446
						__t_and_447 = func() bool {
							arrayEq_leftValue := arrayEq_arg_445
							arrayEq_rightValue := arrayEq_arg_446
							arrayEq_left_447 := arrayEq_leftValue
							_ = arrayEq_left_447
							arrayEq_right_447 := arrayEq_rightValue
							_ = arrayEq_right_447
							return gopurs_runtime.EqualIntArray(arrayEq_left_447, arrayEq_right_447)
							return true
						}()
					}
					var __t_and_450 bool = false
					if __t_and_447 {
						arrayIntrinsic_arg_448 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_448
						arrayIntrinsic_arg_449 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V3)
						_ = arrayIntrinsic_arg_449
						__t_and_450 = (gopurs_runtime.Apply2(_dollar_cse_3_7_397.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap22 := arrayIntrinsic_arg_449
							_ = arr_val_arrayMap22
							arr_go_arrayMap22 := arr_val_arrayMap22
							_ = arr_go_arrayMap22
							res_go_arrayMap22 := make([]string, len(arr_go_arrayMap22))
							for i_arrayMap22, v_arrayMap22 := range arr_go_arrayMap22 {
								res_go_arrayMap22[i_arrayMap22] = Data_Show_ShowIntImpl(v_arrayMap22)
							}
							return res_go_arrayMap22
						}()), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V3)).IntVal) != (0)
					}
					var __t_and_455 bool = false
					if __t_and_450 {
						arrayIntrinsic_arg_451 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_451
						arrayIntrinsic_arg_452 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V4
						_ = arrayIntrinsic_arg_452
						arrayEq_arg_453 := func() []string {
							arr_val_arrayMap21 := arrayIntrinsic_arg_452
							_ = arr_val_arrayMap21
							arr_go_arrayMap21 := gopurs_runtime.ArrayValues(arr_val_arrayMap21)
							_ = arr_go_arrayMap21
							res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
							for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
								res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21.IntVal)
							}
							return res_go_arrayMap21
						}()
						_ = arrayEq_arg_453
						arrayEq_arg_454 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V4
						_ = arrayEq_arg_454
						__t_and_455 = func() bool {
							arrayEq_leftValue := arrayEq_arg_453
							arrayEq_rightValue := arrayEq_arg_454
							return gopurs_runtime.EqualStrArrayWithValue(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					var __t_and_458 bool = false
					if __t_and_455 {
						arrayEq_arg_456 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V5
						_ = arrayEq_arg_456
						arrayEq_arg_457 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V5
						_ = arrayEq_arg_457
						__t_and_458 = func() bool {
							arrayEq_leftValue := arrayEq_arg_456
							arrayEq_rightValue := arrayEq_arg_457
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
					var __t_and_468 bool = false
					if __t_and_458 {
						arrayIntrinsic_arg_459 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_459
						arrayIntrinsic_arg_460 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_fa
						_ = arrayIntrinsic_arg_460
						arrayIntrinsic_arg_466 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_466
						arrayIntrinsic_arg_467 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_zArrayA)
						_ = arrayIntrinsic_arg_467
						__t_and_468 = Call_Main___gopurs_lifted_4(__local_var_10_400, __local_var_11_401, __local_var_8_398, __local_var_9_399, _dollar_cse_3_7_397, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_arrayIgnore), func() gopurs_runtime.Value {
							orig := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_empty
							_ = orig
							return gopurs_runtime.RecordDict0()
						}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap20 := arrayIntrinsic_arg_460
							_ = arr_val_arrayMap20
							arr_go_arrayMap20 := gopurs_runtime.ArrayValues(arr_val_arrayMap20)
							_ = arr_go_arrayMap20
							res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
							for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
								res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20.IntVal)
							}
							return res_go_arrayMap20
						}()), gopurs_runtime.Int((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
							arr_val_arrayMap20 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V6.P_recursiveA
							_ = arr_val_arrayMap20
							arr_go_arrayMap20 := arr_val_arrayMap20
							res_go_arrayMap20 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap20))
							if (len(arr_go_arrayMap20)) >= (2985) {
								gopurs_runtime.ParForRanges(len(arr_go_arrayMap20), 2985, "map", func(__par_lo_461 int64, __par_hi_461 int64) int64 {
									for i_arrayMap20 := __par_lo_461; i_arrayMap20 < __par_hi_461; i_arrayMap20++ {
										v_arrayMap20 := (arr_go_arrayMap20)[i_arrayMap20]
										_ = v_arrayMap20
										_ = v_arrayMap20
										arrayIntrinsic_arg_464 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_464
										arrayIntrinsic_arg_465 := func(_ca_src []gopurs_runtime.Value) []int64 {
											_ca_out := make([]int64, len(_ca_src))
											for _ca_i, _ca_v := range _ca_src {
												_ca_out[_ca_i] = _ca_v.IntVal
											}
											return _ca_out
										}((v_arrayMap20).V1)
										_ = arrayIntrinsic_arg_465
										res_go_arrayMap20[i_arrayMap20] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap20).V0, func() []string {
											arr_val_arrayMap22 := arrayIntrinsic_arg_465
											_ = arr_val_arrayMap22
											arr_go_arrayMap22 := arr_val_arrayMap22
											_ = arr_go_arrayMap22
											res_go_arrayMap22 := make([]string, len(arr_go_arrayMap22))
											for i_arrayMap22, v_arrayMap22 := range arr_go_arrayMap22 {
												res_go_arrayMap22[i_arrayMap22] = Data_Show_ShowIntImpl(v_arrayMap22)
											}
											return res_go_arrayMap22
										}()})
									}
									return 0
								})
							} else {
								for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
									_ = v_arrayMap20
									arrayIntrinsic_arg_462 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_462
									arrayIntrinsic_arg_463 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap20).V1)
									_ = arrayIntrinsic_arg_463
									res_go_arrayMap20[i_arrayMap20] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap20).V0, func() []string {
										arr_val_arrayMap22 := arrayIntrinsic_arg_463
										_ = arr_val_arrayMap22
										arr_go_arrayMap22 := arr_val_arrayMap22
										_ = arr_go_arrayMap22
										res_go_arrayMap22 := make([]string, len(arr_go_arrayMap22))
										for i_arrayMap22, v_arrayMap22 := range arr_go_arrayMap22 {
											res_go_arrayMap22[i_arrayMap22] = Data_Show_ShowIntImpl(v_arrayMap22)
										}
										return res_go_arrayMap22
									}()})
								}
							}
							return res_go_arrayMap20
						}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap20 := arrayIntrinsic_arg_467
							_ = arr_val_arrayMap20
							arr_go_arrayMap20 := arr_val_arrayMap20
							_ = arr_go_arrayMap20
							res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
							for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
								res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
							}
							return res_go_arrayMap20
						}())}), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V6))
					}
					var __t_and_478 bool = false
					if __t_and_468 {
						arrayIntrinsic_arg_469 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_469
						arrayIntrinsic_arg_470 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_fa
						_ = arrayIntrinsic_arg_470
						arrayIntrinsic_arg_476 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_476
						arrayIntrinsic_arg_477 := func(_ca_src []gopurs_runtime.Value) []int64 {
							_ca_out := make([]int64, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = _ca_v.IntVal
							}
							return _ca_out
						}((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_zArrayA)
						_ = arrayIntrinsic_arg_477
						__t_and_478 = Call_Main___gopurs_lifted_4(__local_var_10_400, __local_var_11_401, __local_var_8_398, __local_var_9_399, _dollar_cse_3_7_397, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_a.IntVal)), gopurs_runtime.IntArray((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_arrayIgnore), func() gopurs_runtime.Value {
							orig := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_empty
							_ = orig
							return gopurs_runtime.RecordDict0()
						}(), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap19 := arrayIntrinsic_arg_470
							_ = arr_val_arrayMap19
							arr_go_arrayMap19 := gopurs_runtime.ArrayValues(arr_val_arrayMap19)
							_ = arr_go_arrayMap19
							res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
							for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
								res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19.IntVal)
							}
							return res_go_arrayMap19
						}()), gopurs_runtime.Int((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
							arr_val_arrayMap19 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V7.P_nested.P_recursiveA
							_ = arr_val_arrayMap19
							arr_go_arrayMap19 := arr_val_arrayMap19
							res_go_arrayMap19 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap19))
							if (len(arr_go_arrayMap19)) >= (2985) {
								gopurs_runtime.ParForRanges(len(arr_go_arrayMap19), 2985, "map", func(__par_lo_471 int64, __par_hi_471 int64) int64 {
									for i_arrayMap19 := __par_lo_471; i_arrayMap19 < __par_hi_471; i_arrayMap19++ {
										v_arrayMap19 := (arr_go_arrayMap19)[i_arrayMap19]
										_ = v_arrayMap19
										_ = v_arrayMap19
										arrayIntrinsic_arg_474 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_474
										arrayIntrinsic_arg_475 := func(_ca_src []gopurs_runtime.Value) []int64 {
											_ca_out := make([]int64, len(_ca_src))
											for _ca_i, _ca_v := range _ca_src {
												_ca_out[_ca_i] = _ca_v.IntVal
											}
											return _ca_out
										}((v_arrayMap19).V1)
										_ = arrayIntrinsic_arg_475
										res_go_arrayMap19[i_arrayMap19] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap19).V0, func() []string {
											arr_val_arrayMap21 := arrayIntrinsic_arg_475
											_ = arr_val_arrayMap21
											arr_go_arrayMap21 := arr_val_arrayMap21
											_ = arr_go_arrayMap21
											res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
											for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
												res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21)
											}
											return res_go_arrayMap21
										}()})
									}
									return 0
								})
							} else {
								for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
									_ = v_arrayMap19
									arrayIntrinsic_arg_472 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_472
									arrayIntrinsic_arg_473 := func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}((v_arrayMap19).V1)
									_ = arrayIntrinsic_arg_473
									res_go_arrayMap19[i_arrayMap19] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap19).V0, func() []string {
										arr_val_arrayMap21 := arrayIntrinsic_arg_473
										_ = arr_val_arrayMap21
										arr_go_arrayMap21 := arr_val_arrayMap21
										_ = arr_go_arrayMap21
										res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
										for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
											res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21)
										}
										return res_go_arrayMap21
									}()})
								}
							}
							return res_go_arrayMap19
						}(), 2339352186, Rebox_Main_1200068938_138441832), gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap19 := arrayIntrinsic_arg_477
							_ = arr_val_arrayMap19
							arr_go_arrayMap19 := arr_val_arrayMap19
							_ = arr_go_arrayMap19
							res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
							for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
								res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
							}
							return res_go_arrayMap19
						}())}), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V7.P_nested))
					}
					__t_and_479 = __t_and_478
				}
				__t485 = __t_and_479
				goto end_branch_485
			}
		}
		{
			var __t_tag_480 gopurs_runtime.Value = Get_Main_m6L()
			_ = __t_tag_480
			if __t_tag_480.Type == 9 && __t_tag_480.IntVal == 2066233029 {
				var __t_tag_481 gopurs_runtime.Value = Get_Main_m6R()
				_ = __t_tag_481
				var __t_and_484 bool = false
				if __t_tag_481.Type == 9 && __t_tag_481.IntVal == 2066233029 {
					arrayIntrinsic_arg_482 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
					_ = arrayIntrinsic_arg_482
					arrayIntrinsic_arg_483 := func(_ca_src [][][]gopurs_runtime.Value) [][][]int64 {
						_ca_out := make([][][]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = func(_ca_src [][]gopurs_runtime.Value) [][]int64 {
								_ca_out := make([][]int64, len(_ca_src))
								for _ca_i, _ca_v := range _ca_src {
									_ca_out[_ca_i] = func(_ca_src []gopurs_runtime.Value) []int64 {
										_ca_out := make([]int64, len(_ca_src))
										for _ca_i, _ca_v := range _ca_src {
											_ca_out[_ca_i] = _ca_v.IntVal
										}
										return _ca_out
									}(_ca_v)
								}
								return _ca_out
							}(_ca_v)
						}
						return _ca_out
					}((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6L().UnsafePtr).V0)
					_ = arrayIntrinsic_arg_483
					__t_and_484 = (gopurs_runtime.Apply2(_dollar_cse_46_13_403.V0, func() gopurs_runtime.Value {
						arr := func(_ca_src []gopurs_runtime.Value) [][][]gopurs_runtime.Value {
							_ca_out := make([][][]gopurs_runtime.Value, len(_ca_src))
							for _ca_i, _ca_v := range _ca_src {
								_ca_out[_ca_i] = func() [][]gopurs_runtime.Value {
									arr := gopurs_runtime.ArrayValues(_ca_v)
									unboxed := make([][]gopurs_runtime.Value, len(arr))
									for i, v := range arr {
										unboxed[i] = gopurs_runtime.ArrayValues(v)
									}
									return unboxed
								}()
							}
							return _ca_out
						}(func() []gopurs_runtime.Value {
							arr_val_arrayMap17 := arrayIntrinsic_arg_483
							_ = arr_val_arrayMap17
							arrayIntrinsic_callback_484 := arrayIntrinsic_arg_482
							arr_go_arrayMap17 := arr_val_arrayMap17
							_ = arr_go_arrayMap17
							res_go_arrayMap17 := make([]gopurs_runtime.Value, len(arr_go_arrayMap17))
							for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
								res_go_arrayMap17[i_arrayMap17] = gopurs_runtime.Apply(arrayIntrinsic_callback_484, func() gopurs_runtime.Value {
									arr := v_arrayMap17
									boxed := make([]gopurs_runtime.Value, len(arr))
									for i, v := range arr {
										boxed[i] = gopurs_runtime.IntArray(v)
									}
									return gopurs_runtime.Array(boxed)
								}())
							}
							return res_go_arrayMap17
						}())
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
						arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0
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
					}()).IntVal) != (0)
				}
				__t485 = __t_and_484
				goto end_branch_485
			}
		}
		{
			__t485 = gopurs_runtime.Fail[bool]("Failed pattern match")
		}
	end_branch_485:
		__ffi_effect_arg_486 := __t485
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_396, __ffi_effect_arg_486)
	})
}

var cache_Main_f1Test gopurs_runtime.Value
var once_Main_f1Test sync.Once

func Get_Main_f1Test() gopurs_runtime.Value {
	once_Main_f1Test.Do(func() {
		cache_Main_f1Test = gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - Fun1", 10), gopurs_runtime.Bool((Data_Show_ShowIntImpl(int64(3))) == (Data_Show_ShowIntImpl(int64(3)))))
	})
	return cache_Main_f1Test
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
			return gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - Fun2", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_11()).V0, func() gopurs_runtime.Value {
				arr := func(_ca_src []gopurs_runtime.Value) [][]string {
					_ca_out := make([][]string, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = gopurs_runtime.BorrowStringArray(_ca_v)
					}
					return _ca_out
				}(func() []gopurs_runtime.Value {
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
				}())
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}(), func() gopurs_runtime.Value {
				arr := func(_ca_src []gopurs_runtime.Value) [][]string {
					_ca_out := make([][]string, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = gopurs_runtime.BorrowStringArray(_ca_v)
					}
					return _ca_out
				}(func() []gopurs_runtime.Value {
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
				}())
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

var cache_Main_f3Test gopurs_runtime.Value
var once_Main_f3Test sync.Once

func Get_Main_f3Test() gopurs_runtime.Value {
	once_Main_f3Test.Do(func() {
		cache_Main_f3Test = func() gopurs_runtime.Value {
			__unboxed_fn_9 := func(_dollar_v4_0 GRec_Main_1615181700) GRec_Main_1615181700 {
				arrayIntrinsic_arg_0 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := _dollar_v4_0.P_nested.P_fa
				_ = arrayIntrinsic_arg_1
				arrayIntrinsic_arg_7 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_7
				arrayIntrinsic_arg_8 := _dollar_v4_0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_8
				return GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl(_dollar_v4_0.P_nested.P_a.IntVal)), _dollar_v4_0.P_nested.P_arrayIgnore, _dollar_v4_0.P_nested.P_empty, _dollar_v4_0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_1
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
				}()), _dollar_v4_0.P_nested.P_ignore, func() []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arr_val_arrayMap8 := _dollar_v4_0.P_nested.P_recursiveA
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := arr_val_arrayMap8
					res_go_arrayMap8 := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(arr_go_arrayMap8))
					if (len(arr_go_arrayMap8)) >= (2985) {
						gopurs_runtime.ParForRanges(len(arr_go_arrayMap8), 2985, "map", func(__par_lo_2 int64, __par_hi_2 int64) int64 {
							for i_arrayMap8 := __par_lo_2; i_arrayMap8 < __par_hi_2; i_arrayMap8++ {
								v_arrayMap8 := (arr_go_arrayMap8)[i_arrayMap8]
								_ = v_arrayMap8
								_ = v_arrayMap8
								arrayIntrinsic_arg_5 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_5
								arrayIntrinsic_arg_6 := (v_arrayMap8).V1
								_ = arrayIntrinsic_arg_6
								res_go_arrayMap8[i_arrayMap8] = (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (v_arrayMap8).V0, func(_ca_src []string) []gopurs_runtime.Value {
									_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
									for _ca_i, _ca_v := range _ca_src {
										_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
									}
									return _ca_out
								}(func() []string {
									arr_val_arrayMap10 := arrayIntrinsic_arg_6
									_ = arr_val_arrayMap10
									arr_go_arrayMap10 := arr_val_arrayMap10
									_ = arr_go_arrayMap10
									res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
									for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
										res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
									}
									return res_go_arrayMap10
								}())})
							}
							return 0
						})
					} else {
						for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
							_ = v_arrayMap8
							arrayIntrinsic_arg_3 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_3
							arrayIntrinsic_arg_4 := (v_arrayMap8).V1
							_ = arrayIntrinsic_arg_4
							res_go_arrayMap8[i_arrayMap8] = (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (v_arrayMap8).V0, func(_ca_src []string) []gopurs_runtime.Value {
								_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
								for _ca_i, _ca_v := range _ca_src {
									_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
								}
								return _ca_out
							}(func() []string {
								arr_val_arrayMap10 := arrayIntrinsic_arg_4
								_ = arr_val_arrayMap10
								arr_go_arrayMap10 := arr_val_arrayMap10
								_ = arr_go_arrayMap10
								res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
								for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
									res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
								}
								return res_go_arrayMap10
							}())})
						}
					}
					return res_go_arrayMap8
				}(), func(_ca_src []string) []gopurs_runtime.Value {
					_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
					}
					return _ca_out
				}(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_8
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := arr_val_arrayMap8
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
				}())}}
			}
			__native_fn_10 := func(_dollar_v4_0 GRec_Main_1615181700) gopurs_runtime.Value {
				return func() gopurs_runtime.Value {
					orig := __unboxed_fn_9(_dollar_v4_0)
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2333658174(orig.P_nested))
				}()
			}
			arrayIntrinsic_arg_11 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.WithFunctionDataPair(gopurs_runtime.Func(func(_dollar_v4_0 gopurs_runtime.Value) gopurs_runtime.Value {
				return __native_fn_10(func() struct {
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
					orig := _dollar_v4_0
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
				}())
			}), __native_fn_10, __unboxed_fn_9)))
			_ = arrayIntrinsic_arg_11
			arrayIntrinsic_arg_12 := [][][]struct {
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
			_ = arrayIntrinsic_arg_12
			return gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - Fun3", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Get_Main___cached_dict_12()), "eq"), func() gopurs_runtime.Value {
				arr := func(_ca_src []gopurs_runtime.Value) [][][]struct {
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
				} {
					_ca_out := make([][][]struct {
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
					}, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = func() [][]struct {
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
							arr := gopurs_runtime.ArrayValues(_ca_v)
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
					return _ca_out
				}(func() []gopurs_runtime.Value {
					arr_val_arrayMap2 := arrayIntrinsic_arg_12
					_ = arr_val_arrayMap2
					arrayIntrinsic_callback_13 := arrayIntrinsic_arg_11
					arr_go_arrayMap2 := arr_val_arrayMap2
					_ = arr_go_arrayMap2
					res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
					for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
						res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_13, func() gopurs_runtime.Value {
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
				}())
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

var cache_Main_taTests gopurs_runtime.Value
var once_Main_taTests sync.Once

func Get_Main_taTests() gopurs_runtime.Value {
	once_Main_taTests.Do(func() {
		cache_Main_taTests = gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map show T", 10), gopurs_runtime.Bool((Data_Show_ShowIntImpl(int64(42))) == ("42")))
	})
	return cache_Main_taTests
}

func Get_Main_funTests() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused4_0_0 := gopurs_runtime.Apply(Get_Main_f1Test(), gopurs_runtime.Value{})
		_ = _unused4_0_0
		_unused8_1_1 := gopurs_runtime.Apply(Get_Main_f2Test(), gopurs_runtime.Value{})
		_ = _unused8_1_1
		_unused12_2_2 := gopurs_runtime.Apply(Get_Main_f3Test(), gopurs_runtime.Value{})
		_ = _unused12_2_2
		return gopurs_runtime.Apply(Get_Main_taTests(), gopurs_runtime.Value{})
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused4_0_0 := gopurs_runtime.Apply(Get_Main_maTests(), gopurs_runtime.Value{})
		_ = _unused4_0_0
		_unused8_1_1 := gopurs_runtime.Apply(Get_Main_funTests(), gopurs_runtime.Value{})
		_ = _unused8_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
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
		cache_Main___cached_dict_2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_6
}

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_7
}

var cache_Main___cached_dict_8 gopurs_runtime.Value
var once_Main___cached_dict_8 sync.Once

func Get_Main___cached_dict_8() gopurs_runtime.Value {
	once_Main___cached_dict_8.Do(func() {
		cache_Main___cached_dict_8 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_8
}

var cache_Main___cached_dict_9 gopurs_runtime.Value
var once_Main___cached_dict_9 sync.Once

func Get_Main___cached_dict_9() gopurs_runtime.Value {
	once_Main___cached_dict_9.Do(func() {
		cache_Main___cached_dict_9 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_9
}

var cache_Main___cached_dict_10 gopurs_runtime.Value
var once_Main___cached_dict_10 sync.Once

func Get_Main___cached_dict_10() gopurs_runtime.Value {
	once_Main___cached_dict_10.Do(func() {
		cache_Main___cached_dict_10 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_10
}

var cache_Main___cached_dict_11 gopurs_runtime.Value
var once_Main___cached_dict_11 sync.Once

func Get_Main___cached_dict_11() gopurs_runtime.Value {
	once_Main___cached_dict_11.Do(func() {
		cache_Main___cached_dict_11 = Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}))
	})
	return cache_Main___cached_dict_11
}

var cache_Main___cached_dict_12 gopurs_runtime.Value
var once_Main___cached_dict_12 sync.Once

func Get_Main___cached_dict_12() gopurs_runtime.Value {
	once_Main___cached_dict_12.Do(func() {
		cache_Main___cached_dict_12 = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			_ = __local_var_0_0
			var __local_var_1_2 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})))
			_ = __local_var_1_2
			__local_var_1_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1607111105_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []string]]{1, gopurs_runtime.Func2(func(_dollar_x_2 gopurs_runtime.Value, _dollar_y_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_2.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_3.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(__local_var_1_2.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_2.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_3.UnsafePtr).V1).IntVal) != (0)))
			})})))})
			__local_var_2_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_3_4 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_4_5 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3783488606_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_2919827839]{1, gopurs_runtime.Func2(func(ra_5 gopurs_runtime.Value, rb_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_4_5, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_4, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "recursiveA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_0_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_5, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_6, "nested"), "zArrayA")).IntVal) != (0))))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_12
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

type Constructor_Main_Fun1[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Fun2[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Fun3[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_T[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

func Call_Main___gopurs_lifted_0(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 gopurs_runtime.Value, __cap_3 *Constructor_Data_Eq_Eq[[]int64], __cap_4 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_5_loop gopurs_runtime.Value, rb_6_loop gopurs_runtime.Value) bool {
	var ra_5 gopurs_runtime.Value = ra_5_loop
	_ = ra_5
	var rb_6 gopurs_runtime.Value = rb_6_loop
	_ = rb_6
	return ((gopurs_runtime.RecordGet(ra_5, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_6, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_5, "arrayIgnore"), gopurs_runtime.RecordGet(rb_6, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_2, gopurs_runtime.RecordGet(ra_5, "fIgnore"), gopurs_runtime.RecordGet(rb_6, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_5, "fa"), gopurs_runtime.RecordGet(rb_6, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_5, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_6, "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_0, "eq"), gopurs_runtime.RecordGet(ra_5, "recursiveA"), gopurs_runtime.RecordGet(rb_6, "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__cap_4.V0, gopurs_runtime.RecordGet(ra_5, "zArrayA"), gopurs_runtime.RecordGet(rb_6, "zArrayA")).IntVal) != (0)))))))
}

func Call_Main___gopurs_lifted_1(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 gopurs_runtime.Value, __cap_3 *Constructor_Data_Eq_Eq[[]int64], __cap_4 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_8_loop gopurs_runtime.Value, rb_9_loop gopurs_runtime.Value) bool {
	var ra_8 gopurs_runtime.Value = ra_8_loop
	_ = ra_8
	var rb_9 gopurs_runtime.Value = rb_9_loop
	_ = rb_9
	return ((gopurs_runtime.RecordGet(ra_8, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_9, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_8, "arrayIgnore"), gopurs_runtime.RecordGet(rb_9, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_2, gopurs_runtime.RecordGet(ra_8, "fIgnore"), gopurs_runtime.RecordGet(rb_9, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_8, "fa"), gopurs_runtime.RecordGet(rb_9, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_8, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_9, "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_0, "eq"), gopurs_runtime.RecordGet(ra_8, "recursiveA"), gopurs_runtime.RecordGet(rb_9, "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__cap_4.V0, gopurs_runtime.RecordGet(ra_8, "zArrayA"), gopurs_runtime.RecordGet(rb_9, "zArrayA")).IntVal) != (0)))))))
}

func Call_Main___gopurs_lifted_2(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 gopurs_runtime.Value, __cap_3 *Constructor_Data_Eq_Eq[[]int64], __cap_4 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_10_loop gopurs_runtime.Value, rb_11_loop gopurs_runtime.Value) bool {
	var ra_10 gopurs_runtime.Value = ra_10_loop
	_ = ra_10
	var rb_11 gopurs_runtime.Value = rb_11_loop
	_ = rb_11
	return ((gopurs_runtime.RecordGet(ra_10, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_11, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_10, "arrayIgnore"), gopurs_runtime.RecordGet(rb_11, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_2, gopurs_runtime.RecordGet(ra_10, "fIgnore"), gopurs_runtime.RecordGet(rb_11, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_10, "fa"), gopurs_runtime.RecordGet(rb_11, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_10, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_11, "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_0, "eq"), gopurs_runtime.RecordGet(ra_10, "recursiveA"), gopurs_runtime.RecordGet(rb_11, "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__cap_4.V0, gopurs_runtime.RecordGet(ra_10, "zArrayA"), gopurs_runtime.RecordGet(rb_11, "zArrayA")).IntVal) != (0)))))))
}

func Call_Main___gopurs_lifted_3(__cap_0 *Constructor_Data_Eq_Eq[[]int64], __cap_1 gopurs_runtime.Value, __cap_2 gopurs_runtime.Value, __cap_3 gopurs_runtime.Value, __cap_4 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_11_loop gopurs_runtime.Value, rb_12_loop gopurs_runtime.Value) bool {
	var ra_11 gopurs_runtime.Value = ra_11_loop
	_ = ra_11
	var rb_12 gopurs_runtime.Value = rb_12_loop
	_ = rb_12
	return ((gopurs_runtime.RecordGet(ra_11, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_12, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_0.V0, gopurs_runtime.RecordGet(ra_11, "arrayIgnore"), gopurs_runtime.RecordGet(rb_12, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_3, gopurs_runtime.RecordGet(ra_11, "fIgnore"), gopurs_runtime.RecordGet(rb_12, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_2, gopurs_runtime.RecordGet(ra_11, "fa"), gopurs_runtime.RecordGet(rb_12, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_11, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_12, "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_1, "eq"), gopurs_runtime.RecordGet(ra_11, "recursiveA"), gopurs_runtime.RecordGet(rb_12, "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__cap_4.V0, gopurs_runtime.RecordGet(ra_11, "zArrayA"), gopurs_runtime.RecordGet(rb_12, "zArrayA")).IntVal) != (0)))))))
}

func Call_Main___gopurs_lifted_4(__cap_0 gopurs_runtime.Value, __cap_1 *Constructor_Data_Eq_Eq[[]int64], __cap_2 gopurs_runtime.Value, __cap_3 gopurs_runtime.Value, __cap_4 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_12_loop gopurs_runtime.Value, rb_13_loop gopurs_runtime.Value) bool {
	var ra_12 gopurs_runtime.Value = ra_12_loop
	_ = ra_12
	var rb_13 gopurs_runtime.Value = rb_13_loop
	_ = rb_13
	return ((gopurs_runtime.RecordGet(ra_12, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_13, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_1.V0, gopurs_runtime.RecordGet(ra_12, "arrayIgnore"), gopurs_runtime.RecordGet(rb_13, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_12, "fIgnore"), gopurs_runtime.RecordGet(rb_13, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_3, gopurs_runtime.RecordGet(ra_12, "fa"), gopurs_runtime.RecordGet(rb_13, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_12, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_13, "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_2, "eq"), gopurs_runtime.RecordGet(ra_12, "recursiveA"), gopurs_runtime.RecordGet(rb_13, "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__cap_4.V0, gopurs_runtime.RecordGet(ra_12, "zArrayA"), gopurs_runtime.RecordGet(rb_13, "zArrayA")).IntVal) != (0)))))))
}

var cache_Main_recordValueL___nat GRec_Main_2937441285
var once_Main_recordValueL___nat sync.Once

func Get_Main_recordValueL___nat() GRec_Main_2937441285 {
	once_Main_recordValueL___nat.Do(func() {
		cache_Main_recordValueL___nat = GRec_Main_2937441285{int64(71), []int64{int64(92), int64(93)}, struct{}{}, []int64{int64(94)}, []int64{int64(73)}, int64(91), []*Constructor_Data_Tuple_Tuple[int64, []int64]{(&Constructor_Data_Tuple_Tuple[int64, []int64]{1, int64(1), []int64{int64(1)}}), (&Constructor_Data_Tuple_Tuple[int64, []int64]{1, int64(2), []int64{int64(2)}})}, []int64{int64(72)}}
	})
	return cache_Main_recordValueL___nat
}

var cache_Main_recordValueR___nat GRec_Main_2033327781
var once_Main_recordValueR___nat sync.Once

func Get_Main_recordValueR___nat() GRec_Main_2033327781 {
	once_Main_recordValueR___nat.Do(func() {
		cache_Main_recordValueR___nat = GRec_Main_2033327781{"71", []int64{int64(92), int64(93)}, struct{}{}, []int64{int64(94)}, []string{"73"}, int64(91), []*Constructor_Data_Tuple_Tuple[int64, []string]{(&Constructor_Data_Tuple_Tuple[int64, []string]{1, int64(1), []string{"1"}}), (&Constructor_Data_Tuple_Tuple[int64, []string]{1, int64(2), []string{"2"}})}, []string{"72"}}
	})
	return cache_Main_recordValueR___nat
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

func Rebox_Main_1200068938_749979413(in *Constructor_Data_Tuple_Tuple[int64, []string]) *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{}
	out.V0 = in.V0
	out.V1 = func(_ca_src []string) []gopurs_runtime.Value {
		_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
		for _ca_i, _ca_v := range _ca_src {
			_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
		}
		return _ca_out
	}(in.V1)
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

func Rebox_Main_1607111105_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []string]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1939691112_3790796878(in *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3488646686_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3783488606_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_2919827839]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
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

func Rebox_Main_690815662_138441832(in *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = gopurs_runtime.IntArray(in.V1)
	return out
}

func Rebox_Main_690815662_749979413(in *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{}
	out.V0 = in.V0
	out.V1 = func(_ca_src []int64) []gopurs_runtime.Value {
		_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
		for _ca_i, _ca_v := range _ca_src {
			_ca_out[_ca_i] = gopurs_runtime.Int(_ca_v)
		}
		return _ca_out
	}(in.V1)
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

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA")

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("nested")
