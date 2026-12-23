package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1554996257 = struct {
	P_a           string
	P_arrayIgnore []int64
	P_empty       struct{}
	P_fIgnore     gopurs_runtime.Value
	P_fa          gopurs_runtime.Value
	P_ignore      int64
	P_recursiveA  []*Constructor_Data_Tuple_Tuple[int64, []string]
	P_zArrayA     []string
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

var cache_Main__dollar_cse_1 gopurs_runtime.Value
var once_Main__dollar_cse_1 sync.Once

func Get_Main__dollar_cse_1() gopurs_runtime.Value {
	once_Main__dollar_cse_1.Do(func() {
		cache_Main__dollar_cse_1 = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_1
}

func Get_Main__dollar_cse_11() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main__dollar_cse_11)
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

func Get_Main_Fun1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_Fun2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_Fun3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_T() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

var cache_Main__dollar_dict_12 gopurs_runtime.Value
var once_Main__dollar_dict_12 sync.Once

func Get_Main__dollar_dict_12() gopurs_runtime.Value {
	once_Main__dollar_dict_12.Do(func() {
		cache_Main__dollar_dict_12 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("ignore", 6)
		})}))}
	})
	return cache_Main__dollar_dict_12
}

var cache_Main__dollar_dict_14 gopurs_runtime.Value
var once_Main__dollar_dict_14 sync.Once

func Get_Main__dollar_dict_14() gopurs_runtime.Value {
	once_Main__dollar_dict_14.Do(func() {
		cache_Main__dollar_dict_14 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("fa", 2)
		})}))}
	})
	return cache_Main__dollar_dict_14
}

var cache_Main__dollar_dict_16 gopurs_runtime.Value
var once_Main__dollar_dict_16 sync.Once

func Get_Main__dollar_dict_16() gopurs_runtime.Value {
	once_Main__dollar_dict_16.Do(func() {
		cache_Main__dollar_dict_16 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("fIgnore", 7)
		})}))}
	})
	return cache_Main__dollar_dict_16
}

var cache_Main__dollar_dict_17 gopurs_runtime.Value
var once_Main__dollar_dict_17 sync.Once

func Get_Main__dollar_dict_17() gopurs_runtime.Value {
	once_Main__dollar_dict_17.Do(func() {
		cache_Main__dollar_dict_17 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main__dollar_dict_17
}

var cache_Main__dollar_dict_19 gopurs_runtime.Value
var once_Main__dollar_dict_19 sync.Once

func Get_Main__dollar_dict_19() gopurs_runtime.Value {
	once_Main__dollar_dict_19.Do(func() {
		cache_Main__dollar_dict_19 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("empty", 5)
		})}))}
	})
	return cache_Main__dollar_dict_19
}

func Call_Main__dollar_dict_20___eq(_unused1_0 gopurs_runtime.Value, _unused2_1 gopurs_runtime.Value) bool {
	return true
}

var cache_Main__dollar_dict_20 gopurs_runtime.Value
var once_Main__dollar_dict_20 sync.Once

func Get_Main__dollar_dict_20() gopurs_runtime.Value {
	once_Main__dollar_dict_20.Do(func() {
		cache_Main__dollar_dict_20 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_dict_20___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_dict_20
}

var cache_Main__dollar_dict_22 gopurs_runtime.Value
var once_Main__dollar_dict_22 sync.Once

func Get_Main__dollar_dict_22() gopurs_runtime.Value {
	once_Main__dollar_dict_22.Do(func() {
		cache_Main__dollar_dict_22 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("arrayIgnore", 11)
		})}))}
	})
	return cache_Main__dollar_dict_22
}

var cache_Main__dollar_dict_24 gopurs_runtime.Value
var once_Main__dollar_dict_24 sync.Once

func Get_Main__dollar_dict_24() gopurs_runtime.Value {
	once_Main__dollar_dict_24.Do(func() {
		cache_Main__dollar_dict_24 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		})}))}
	})
	return cache_Main__dollar_dict_24
}

var cache_Main__dollar_dict_5 gopurs_runtime.Value
var once_Main__dollar_dict_5 sync.Once

func Get_Main__dollar_dict_5() gopurs_runtime.Value {
	once_Main__dollar_dict_5.Do(func() {
		cache_Main__dollar_dict_5 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("nested", 6)
		})}))}
	})
	return cache_Main__dollar_dict_5
}

var cache_Main__dollar_cse_42 gopurs_runtime.Value
var once_Main__dollar_cse_42 sync.Once

func Get_Main__dollar_cse_42() gopurs_runtime.Value {
	once_Main__dollar_cse_42.Do(func() {
		cache_Main__dollar_cse_42 = gopurs_runtime.Apply3(Get_Data_Eq_eqRowCons(), Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))})
	})
	return cache_Main__dollar_cse_42
}

var cache_Main__dollar_dict_6 gopurs_runtime.Value
var once_Main__dollar_dict_6 sync.Once

func Get_Main__dollar_dict_6() gopurs_runtime.Value {
	once_Main__dollar_dict_6.Do(func() {
		cache_Main__dollar_dict_6 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("zArrayA", 7)
		})}))}
	})
	return cache_Main__dollar_dict_6
}

var cache_Main__dollar_cse_6 gopurs_runtime.Value
var once_Main__dollar_cse_6 sync.Once

func Get_Main__dollar_cse_6() gopurs_runtime.Value {
	once_Main__dollar_cse_6.Do(func() {
		cache_Main__dollar_cse_6 = gopurs_runtime.Apply3(Get_Data_Eq_eqRowCons(), Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))})
	})
	return cache_Main__dollar_cse_6
}

var cache_Main__dollar_dict_8 gopurs_runtime.Value
var once_Main__dollar_dict_8 sync.Once

func Get_Main__dollar_dict_8() gopurs_runtime.Value {
	once_Main__dollar_dict_8.Do(func() {
		cache_Main__dollar_dict_8 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("recursiveA", 10)
		})}))}
	})
	return cache_Main__dollar_dict_8
}

func Get_Main_eqM() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_eqM)
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = Call_Main_eqM(gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq1[gopurs_runtime.Value]](Get_Data_Eq_eq1Array()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main__dollar_dict_0
}

func Get_Main_functorM() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_functorM)
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = Call_Main_functorM(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))})
	})
	return cache_Main__dollar_dict_1
}

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main__dollar_dict_2
}

func Get_Main_derived_Functor_98() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Functor_98)
}

var cache_Main_derived_Functor_74 gopurs_runtime.Value
var once_Main_derived_Functor_74 sync.Once

func Get_Main_derived_Functor_74() gopurs_runtime.Value {
	once_Main_derived_Functor_74.Do(func() {
		cache_Main_derived_Functor_74 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func2(func(_dollar_arg0_2 gopurs_runtime.Value, _dollar_arg1_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(_dollar_f_0, gopurs_runtime.Apply2(_dollar_m_1, gopurs_runtime.Int(_dollar_arg0_2.IntVal), gopurs_runtime.Int(_dollar_arg1_3.IntVal)))
			})
		})}))}
	})
	return cache_Main_derived_Functor_74
}

var cache_Main_derived_Functor_86 gopurs_runtime.Value
var once_Main_derived_Functor_86 sync.Once

func Get_Main_derived_Functor_86() gopurs_runtime.Value {
	once_Main_derived_Functor_86.Do(func() {
		cache_Main_derived_Functor_86 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func2(func(_dollar_arg0_2 gopurs_runtime.Value, _dollar_arg1_3 gopurs_runtime.Value) gopurs_runtime.Value {
				arrayIntrinsic_arg_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), _dollar_f_0)
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := gopurs_runtime.Apply2(_dollar_m_1, gopurs_runtime.Int(_dollar_arg0_2.IntVal), gopurs_runtime.Int(_dollar_arg1_3.IntVal))
				_ = arrayIntrinsic_arg_1
				return gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap4 := arrayIntrinsic_arg_1
					_ = arr_val_arrayMap4
					arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
					arr_go_arrayMap4 := gopurs_runtime.ArrayValues(arr_val_arrayMap4)
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, v_arrayMap4)
					}
					return res_go_arrayMap4
				}())
			})
		})}))}
	})
	return cache_Main_derived_Functor_86
}

var cache_Main_functorT gopurs_runtime.Value
var once_Main_functorT sync.Once

func Get_Main_functorT() gopurs_runtime.Value {
	once_Main_functorT.Do(func() {
		cache_Main_functorT = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func2(func(_dollar_rdict_0_0_2 gopurs_runtime.Value, _dollar_arg0_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(_dollar_f_0, gopurs_runtime.Apply2(_dollar_m_1, _dollar_rdict_0_0_2, _dollar_arg0_3))
			})
		})}))}
	})
	return cache_Main_functorT
}

var cache_Main_m0L gopurs_runtime.Value
var once_Main_m0L sync.Once

func Get_Main_m0L() gopurs_runtime.Value {
	once_Main_m0L.Do(func() {
		cache_Main_m0L = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(0)), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{int64(1), int64(2)}))}))}
	})
	return cache_Main_m0L
}

var cache_Main_m0R gopurs_runtime.Value
var once_Main_m0R sync.Once

func Get_Main_m0R() gopurs_runtime.Value {
	once_Main_m0R.Do(func() {
		cache_Main_m0R = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("0", 1), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"1", "2"}))}))}
	})
	return cache_Main_m0R
}

var cache_Main_m1L gopurs_runtime.Value
var once_Main_m1L sync.Once

func Get_Main_m1L() gopurs_runtime.Value {
	once_Main_m1L.Do(func() {
		cache_Main_m1L = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}
	})
	return cache_Main_m1L
}

var cache_Main_m1R gopurs_runtime.Value
var once_Main_m1R sync.Once

func Get_Main_m1R() gopurs_runtime.Value {
	once_Main_m1R.Do(func() {
		cache_Main_m1R = gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}
	})
	return cache_Main_m1R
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

var cache_Main_m3L gopurs_runtime.Value
var once_Main_m3L sync.Once

func Get_Main_m3L() gopurs_runtime.Value {
	once_Main_m3L.Do(func() {
		cache_Main_m3L = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(Get_Main_recordValueL___nat())}))}
	})
	return cache_Main_m3L
}

var cache_Main_recordValueR gopurs_runtime.Value
var once_Main_recordValueR sync.Once

func Get_Main_recordValueR() gopurs_runtime.Value {
	once_Main_recordValueR.Do(func() {
		cache_Main_recordValueR = BoxRec_Main_2033327781(Get_Main_recordValueR___nat())
	})
	return cache_Main_recordValueR
}

var cache_Main_m3R gopurs_runtime.Value
var once_Main_m3R sync.Once

func Get_Main_m3R() gopurs_runtime.Value {
	once_Main_m3R.Do(func() {
		cache_Main_m3R = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(Get_Main_recordValueR___nat())}))}
	})
	return cache_Main_m3R
}

var cache_Main_m4L gopurs_runtime.Value
var once_Main_m4L sync.Once

func Get_Main_m4L() gopurs_runtime.Value {
	once_Main_m4L.Do(func() {
		cache_Main_m4L = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(Get_Main_recordValueL___nat())}}))}
	})
	return cache_Main_m4L
}

var cache_Main_m4R gopurs_runtime.Value
var once_Main_m4R sync.Once

func Get_Main_m4R() gopurs_runtime.Value {
	once_Main_m4R.Do(func() {
		cache_Main_m4R = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(Get_Main_recordValueR___nat())}}))}
	})
	return cache_Main_m4R
}

var cache_Main_m5L gopurs_runtime.Value
var once_Main_m5L sync.Once

func Get_Main_m5L() gopurs_runtime.Value {
	once_Main_m5L.Do(func() {
		cache_Main_m5L = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.Int(int64(1)), []int64{int64(2), int64(3)}, gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{int64(3), int64(4)})), gopurs_runtime.IntArray([]int64{int64(5), int64(6)}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(Get_Main_recordValueL___nat()), GRec_Main_1615181700{func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(Get_Main_recordValueL___nat())}}))}
	})
	return cache_Main_m5L
}

var cache_Main_m5R gopurs_runtime.Value
var once_Main_m5R sync.Once

func Get_Main_m5R() gopurs_runtime.Value {
	once_Main_m5R.Do(func() {
		cache_Main_m5R = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.StrWithCodeUnits("1", 1), []int64{int64(2), int64(3)}, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"3", "4"})), gopurs_runtime.StringArray([]string{"5", "6"}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(Get_Main_recordValueR___nat()), GRec_Main_1615181700{func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(Get_Main_recordValueR___nat())}}))}
	})
	return cache_Main_m5R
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

var cache_Main_maTests gopurs_runtime.Value
var once_Main_maTests sync.Once

func Get_Main_maTests() gopurs_runtime.Value {
	once_Main_maTests.Do(func() {
		cache_Main_maTests = func() gopurs_runtime.Value {
			var _dollar_cse_3_0_1 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
			_ = _dollar_cse_3_0_1
			__local_var_1_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_1 gopurs_runtime.Value, _dollar_y_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_0_1.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V1).IntVal) != (0)))
			})})))})
			_ = __local_var_1_2
			__local_var_2_3 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
			_ = __local_var_2_3
			__local_var_3_4 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
			_ = __local_var_3_4
			var __local_var_4_5 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
			_ = __local_var_4_5
			var _dollar_cse_46_6_7 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_0_1))}))))
			_ = _dollar_cse_46_6_7
			__local_var_7_8 := Get_Main_m0L()
			_ = __local_var_7_8
			var __t56 gopurs_runtime.Value
			if __local_var_7_8.Type == 9 {
				switch __local_var_7_8.IntVal {
				case 3852365315:
					arrayIntrinsic_arg_10 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_10
					arrayIntrinsic_arg_11 := gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V1)
					_ = arrayIntrinsic_arg_11
					__t56 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap13 := arrayIntrinsic_arg_11
						_ = arr_val_arrayMap13
						var res_go_arrayMap13 []string
						if arr_go_arrayMap13_i32, arr_go_arrayMap13_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap13); arr_go_arrayMap13_ok32 {
							res_go_arrayMap13 = make([]string, len(arr_go_arrayMap13_i32))
							for i_arrayMap13, v_arrayMap13_i32 := range arr_go_arrayMap13_i32 {
								v_arrayMap13 := int64(v_arrayMap13_i32)
								res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13)
							}
						} else {
							if arr_go_arrayMap13_i64, arr_go_arrayMap13_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap13); arr_go_arrayMap13_ok64 {
								res_go_arrayMap13 = make([]string, len(arr_go_arrayMap13_i64))
								for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13_i64 {
									res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13)
								}
							} else {
								arr_go_arrayMap13_box := gopurs_runtime.ArrayValues(arr_val_arrayMap13)
								_ = arr_go_arrayMap13_box
								res_go_arrayMap13 = make([]string, len(arr_go_arrayMap13_box))
								for i_arrayMap13, v_arrayMap13_box := range arr_go_arrayMap13_box {
									v_arrayMap13 := v_arrayMap13_box.IntVal
									res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13)
								}
							}
						}
						return res_go_arrayMap13
					}()))}))}
					goto end_branch_56
				case 769986722:
					__t56 = __local_var_7_8
					goto end_branch_56
				case 2727978561:
					arrayIntrinsic_arg_12 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_12
					arrayIntrinsic_arg_13 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0
					_ = arrayIntrinsic_arg_13
					__t56 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap13 := arrayIntrinsic_arg_13
						_ = arr_val_arrayMap13
						arr_go_arrayMap13 := gopurs_runtime.ArrayValues(arr_val_arrayMap13)
						_ = arr_go_arrayMap13
						res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
						for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
							res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
						}
						return res_go_arrayMap13
					}())}))}
					goto end_branch_56
				case 1830062304:
					arrayIntrinsic_arg_14 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_14
					arrayIntrinsic_arg_15 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_fa
					_ = arrayIntrinsic_arg_15
					arrayIntrinsic_arg_21 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_21
					arrayIntrinsic_arg_22 := gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_zArrayA)
					_ = arrayIntrinsic_arg_22
					__t56 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_a.IntVal)), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_arrayIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_empty, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_15
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := gopurs_runtime.ArrayValues(arr_val_arrayMap14)
						_ = arr_go_arrayMap14
						res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
						for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
							res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14.IntVal)
						}
						return res_go_arrayMap14
					}()), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap14 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := arr_val_arrayMap14
						res_go_arrayMap14 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap14))
						if (len(arr_go_arrayMap14)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap14), 2985, "map", func(__par_lo_16 int64, __par_hi_16 int64) int64 {
								for i_arrayMap14 := __par_lo_16; i_arrayMap14 < __par_hi_16; i_arrayMap14++ {
									v_arrayMap14 := (arr_go_arrayMap14)[i_arrayMap14]
									_ = v_arrayMap14
									_ = v_arrayMap14
									arrayIntrinsic_arg_19 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_19
									arrayIntrinsic_arg_20 := (v_arrayMap14).V1
									_ = arrayIntrinsic_arg_20
									res_go_arrayMap14[i_arrayMap14] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap14).V0, func() []string {
										arr_val_arrayMap16 := arrayIntrinsic_arg_20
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
								arrayIntrinsic_arg_17 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_17
								arrayIntrinsic_arg_18 := (v_arrayMap14).V1
								_ = arrayIntrinsic_arg_18
								res_go_arrayMap14[i_arrayMap14] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap14).V0, func() []string {
									arr_val_arrayMap16 := arrayIntrinsic_arg_18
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
					}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_22
						_ = arr_val_arrayMap14
						var res_go_arrayMap14 []string
						if arr_go_arrayMap14_i32, arr_go_arrayMap14_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap14); arr_go_arrayMap14_ok32 {
							res_go_arrayMap14 = make([]string, len(arr_go_arrayMap14_i32))
							for i_arrayMap14, v_arrayMap14_i32 := range arr_go_arrayMap14_i32 {
								v_arrayMap14 := int64(v_arrayMap14_i32)
								res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
							}
						} else {
							if arr_go_arrayMap14_i64, arr_go_arrayMap14_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap14); arr_go_arrayMap14_ok64 {
								res_go_arrayMap14 = make([]string, len(arr_go_arrayMap14_i64))
								for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14_i64 {
									res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
								}
							} else {
								arr_go_arrayMap14_box := gopurs_runtime.ArrayValues(arr_val_arrayMap14)
								_ = arr_go_arrayMap14_box
								res_go_arrayMap14 = make([]string, len(arr_go_arrayMap14_box))
								for i_arrayMap14, v_arrayMap14_box := range arr_go_arrayMap14_box {
									v_arrayMap14 := v_arrayMap14_box.IntVal
									res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
								}
							}
						}
						return res_go_arrayMap14
					}()))}}))}
					goto end_branch_56
				case 3190619783:
					arrayIntrinsic_arg_23 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_23
					arrayIntrinsic_arg_24 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_fa
					_ = arrayIntrinsic_arg_24
					arrayIntrinsic_arg_30 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_30
					arrayIntrinsic_arg_31 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_zArrayA)
					_ = arrayIntrinsic_arg_31
					__t56 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_a.IntVal)), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_arrayIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_empty, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap15 := arrayIntrinsic_arg_24
						_ = arr_val_arrayMap15
						arr_go_arrayMap15 := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
						_ = arr_go_arrayMap15
						res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
						for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
							res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15.IntVal)
						}
						return res_go_arrayMap15
					}()), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap15 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
						_ = arr_val_arrayMap15
						arr_go_arrayMap15 := arr_val_arrayMap15
						res_go_arrayMap15 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap15))
						if (len(arr_go_arrayMap15)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap15), 2985, "map", func(__par_lo_25 int64, __par_hi_25 int64) int64 {
								for i_arrayMap15 := __par_lo_25; i_arrayMap15 < __par_hi_25; i_arrayMap15++ {
									v_arrayMap15 := (arr_go_arrayMap15)[i_arrayMap15]
									_ = v_arrayMap15
									_ = v_arrayMap15
									arrayIntrinsic_arg_28 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_28
									arrayIntrinsic_arg_29 := (v_arrayMap15).V1
									_ = arrayIntrinsic_arg_29
									res_go_arrayMap15[i_arrayMap15] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap15).V0, func() []string {
										arr_val_arrayMap17 := arrayIntrinsic_arg_29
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
								arrayIntrinsic_arg_26 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_26
								arrayIntrinsic_arg_27 := (v_arrayMap15).V1
								_ = arrayIntrinsic_arg_27
								res_go_arrayMap15[i_arrayMap15] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap15).V0, func() []string {
									arr_val_arrayMap17 := arrayIntrinsic_arg_27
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
					}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap15 := arrayIntrinsic_arg_31
						_ = arr_val_arrayMap15
						var res_go_arrayMap15 []string
						if arr_go_arrayMap15_i32, arr_go_arrayMap15_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap15); arr_go_arrayMap15_ok32 {
							res_go_arrayMap15 = make([]string, len(arr_go_arrayMap15_i32))
							for i_arrayMap15, v_arrayMap15_i32 := range arr_go_arrayMap15_i32 {
								v_arrayMap15 := int64(v_arrayMap15_i32)
								res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15)
							}
						} else {
							if arr_go_arrayMap15_i64, arr_go_arrayMap15_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap15); arr_go_arrayMap15_ok64 {
								res_go_arrayMap15 = make([]string, len(arr_go_arrayMap15_i64))
								for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15_i64 {
									res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15)
								}
							} else {
								arr_go_arrayMap15_box := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
								_ = arr_go_arrayMap15_box
								res_go_arrayMap15 = make([]string, len(arr_go_arrayMap15_box))
								for i_arrayMap15, v_arrayMap15_box := range arr_go_arrayMap15_box {
									v_arrayMap15 := v_arrayMap15_box.IntVal
									res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15)
								}
							}
						}
						return res_go_arrayMap15
					}()))}}}))}
					goto end_branch_56
				case 108241190:
					arrayIntrinsic_arg_32 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_32
					arrayIntrinsic_arg_33 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V3)
					_ = arrayIntrinsic_arg_33
					arrayIntrinsic_arg_34 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_34
					arrayIntrinsic_arg_35 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V4
					_ = arrayIntrinsic_arg_35
					arrayIntrinsic_arg_36 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_36
					arrayIntrinsic_arg_37 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_fa
					_ = arrayIntrinsic_arg_37
					arrayIntrinsic_arg_43 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_43
					arrayIntrinsic_arg_44 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_zArrayA)
					_ = arrayIntrinsic_arg_44
					arrayIntrinsic_arg_45 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_45
					arrayIntrinsic_arg_46 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V7.P_nested.P_fa
					_ = arrayIntrinsic_arg_46
					arrayIntrinsic_arg_52 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_52
					arrayIntrinsic_arg_53 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V7.P_nested.P_zArrayA)
					_ = arrayIntrinsic_arg_53
					__t56 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap13 := arrayIntrinsic_arg_33
						_ = arr_val_arrayMap13
						var res_go_arrayMap13 []string
						if arr_go_arrayMap13_i32, arr_go_arrayMap13_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap13); arr_go_arrayMap13_ok32 {
							res_go_arrayMap13 = make([]string, len(arr_go_arrayMap13_i32))
							for i_arrayMap13, v_arrayMap13_i32 := range arr_go_arrayMap13_i32 {
								v_arrayMap13 := int64(v_arrayMap13_i32)
								res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13)
							}
						} else {
							if arr_go_arrayMap13_i64, arr_go_arrayMap13_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap13); arr_go_arrayMap13_ok64 {
								res_go_arrayMap13 = make([]string, len(arr_go_arrayMap13_i64))
								for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13_i64 {
									res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13)
								}
							} else {
								arr_go_arrayMap13_box := gopurs_runtime.ArrayValues(arr_val_arrayMap13)
								_ = arr_go_arrayMap13_box
								res_go_arrayMap13 = make([]string, len(arr_go_arrayMap13_box))
								for i_arrayMap13, v_arrayMap13_box := range arr_go_arrayMap13_box {
									v_arrayMap13 := v_arrayMap13_box.IntVal
									res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13)
								}
							}
						}
						return res_go_arrayMap13
					}())), gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap13 := arrayIntrinsic_arg_35
						_ = arr_val_arrayMap13
						arr_go_arrayMap13 := gopurs_runtime.ArrayValues(arr_val_arrayMap13)
						_ = arr_go_arrayMap13
						res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
						for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
							res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
						}
						return res_go_arrayMap13
					}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V5, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_37
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := gopurs_runtime.ArrayValues(arr_val_arrayMap14)
						_ = arr_go_arrayMap14
						res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
						for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
							res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14.IntVal)
						}
						return res_go_arrayMap14
					}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap14 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := arr_val_arrayMap14
						res_go_arrayMap14 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap14))
						if (len(arr_go_arrayMap14)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap14), 2985, "map", func(__par_lo_38 int64, __par_hi_38 int64) int64 {
								for i_arrayMap14 := __par_lo_38; i_arrayMap14 < __par_hi_38; i_arrayMap14++ {
									v_arrayMap14 := (arr_go_arrayMap14)[i_arrayMap14]
									_ = v_arrayMap14
									_ = v_arrayMap14
									arrayIntrinsic_arg_41 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_41
									arrayIntrinsic_arg_42 := (v_arrayMap14).V1
									_ = arrayIntrinsic_arg_42
									res_go_arrayMap14[i_arrayMap14] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap14).V0, func() []string {
										arr_val_arrayMap16 := arrayIntrinsic_arg_42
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
								arrayIntrinsic_arg_39 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_39
								arrayIntrinsic_arg_40 := (v_arrayMap14).V1
								_ = arrayIntrinsic_arg_40
								res_go_arrayMap14[i_arrayMap14] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap14).V0, func() []string {
									arr_val_arrayMap16 := arrayIntrinsic_arg_40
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
					}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_44
						_ = arr_val_arrayMap14
						var res_go_arrayMap14 []string
						if arr_go_arrayMap14_i32, arr_go_arrayMap14_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap14); arr_go_arrayMap14_ok32 {
							res_go_arrayMap14 = make([]string, len(arr_go_arrayMap14_i32))
							for i_arrayMap14, v_arrayMap14_i32 := range arr_go_arrayMap14_i32 {
								v_arrayMap14 := int64(v_arrayMap14_i32)
								res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
							}
						} else {
							if arr_go_arrayMap14_i64, arr_go_arrayMap14_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap14); arr_go_arrayMap14_ok64 {
								res_go_arrayMap14 = make([]string, len(arr_go_arrayMap14_i64))
								for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14_i64 {
									res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
								}
							} else {
								arr_go_arrayMap14_box := gopurs_runtime.ArrayValues(arr_val_arrayMap14)
								_ = arr_go_arrayMap14_box
								res_go_arrayMap14 = make([]string, len(arr_go_arrayMap14_box))
								for i_arrayMap14, v_arrayMap14_box := range arr_go_arrayMap14_box {
									v_arrayMap14 := v_arrayMap14_box.IntVal
									res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14)
								}
							}
						}
						return res_go_arrayMap14
					}()))}, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V7.P_nested.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V7.P_nested.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V7.P_nested.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap15 := arrayIntrinsic_arg_46
						_ = arr_val_arrayMap15
						arr_go_arrayMap15 := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
						_ = arr_go_arrayMap15
						res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
						for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
							res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15.IntVal)
						}
						return res_go_arrayMap15
					}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V7.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap15 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
						_ = arr_val_arrayMap15
						arr_go_arrayMap15 := arr_val_arrayMap15
						res_go_arrayMap15 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap15))
						if (len(arr_go_arrayMap15)) >= (2985) {
							gopurs_runtime.ParForRanges(len(arr_go_arrayMap15), 2985, "map", func(__par_lo_47 int64, __par_hi_47 int64) int64 {
								for i_arrayMap15 := __par_lo_47; i_arrayMap15 < __par_hi_47; i_arrayMap15++ {
									v_arrayMap15 := (arr_go_arrayMap15)[i_arrayMap15]
									_ = v_arrayMap15
									_ = v_arrayMap15
									arrayIntrinsic_arg_50 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_50
									arrayIntrinsic_arg_51 := (v_arrayMap15).V1
									_ = arrayIntrinsic_arg_51
									res_go_arrayMap15[i_arrayMap15] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap15).V0, func() []string {
										arr_val_arrayMap17 := arrayIntrinsic_arg_51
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
								arrayIntrinsic_arg_48 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_48
								arrayIntrinsic_arg_49 := (v_arrayMap15).V1
								_ = arrayIntrinsic_arg_49
								res_go_arrayMap15[i_arrayMap15] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap15).V0, func() []string {
									arr_val_arrayMap17 := arrayIntrinsic_arg_49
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
					}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap15 := arrayIntrinsic_arg_53
						_ = arr_val_arrayMap15
						var res_go_arrayMap15 []string
						if arr_go_arrayMap15_i32, arr_go_arrayMap15_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap15); arr_go_arrayMap15_ok32 {
							res_go_arrayMap15 = make([]string, len(arr_go_arrayMap15_i32))
							for i_arrayMap15, v_arrayMap15_i32 := range arr_go_arrayMap15_i32 {
								v_arrayMap15 := int64(v_arrayMap15_i32)
								res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15)
							}
						} else {
							if arr_go_arrayMap15_i64, arr_go_arrayMap15_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap15); arr_go_arrayMap15_ok64 {
								res_go_arrayMap15 = make([]string, len(arr_go_arrayMap15_i64))
								for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15_i64 {
									res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15)
								}
							} else {
								arr_go_arrayMap15_box := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
								_ = arr_go_arrayMap15_box
								res_go_arrayMap15 = make([]string, len(arr_go_arrayMap15_box))
								for i_arrayMap15, v_arrayMap15_box := range arr_go_arrayMap15_box {
									v_arrayMap15 := v_arrayMap15_box.IntVal
									res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15)
								}
							}
						}
						return res_go_arrayMap15
					}()))}}}))}
					goto end_branch_56
				case 2066233029:
					arrayIntrinsic_arg_54 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
					_ = arrayIntrinsic_arg_54
					arrayIntrinsic_arg_55 := func() [][][]int64 {
						arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
							arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0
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
						}())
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
					}()
					_ = arrayIntrinsic_arg_55
					__t56 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
						arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
							arr_val_arrayMap13 := arrayIntrinsic_arg_55
							_ = arr_val_arrayMap13
							arrayIntrinsic_callback_56 := arrayIntrinsic_arg_54
							arr_go_arrayMap13 := arr_val_arrayMap13
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]gopurs_runtime.Value, len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = gopurs_runtime.Apply(arrayIntrinsic_callback_56, func() gopurs_runtime.Value {
									arr := v_arrayMap13
									boxed := make([]gopurs_runtime.Value, len(arr))
									for i, v := range arr {
										boxed[i] = gopurs_runtime.IntArray(v)
									}
									return gopurs_runtime.Array(boxed)
								}())
							}
							return res_go_arrayMap13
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
					goto end_branch_56
				}
			}
			{
				__t56 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_56:
			__local_var_8_9 := __t56
			_ = __local_var_8_9
			var __t84 bool
			if __local_var_8_9.Type == 9 {
				switch __local_var_8_9.IntVal {
				case 3852365315:
					var __t_tag_57 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_57
					var __t_and_60 bool = false
					if __t_tag_57.Type == 9 && __t_tag_57.IntVal == 3852365315 {
						__local_var_25_58 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0
						__local_var_26_59 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0
						__t_and_60 = ((__local_var_25_58.StrVal()) == (__local_var_26_59.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_3_0_1.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V1)).IntVal) != (0))
					}
					__t84 = __t_and_60
					goto end_branch_84
				case 769986722:
					var __t_tag_61 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_61
					__t84 = (__t_tag_61.Type == 9 && __t_tag_61.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0))
					goto end_branch_84
				case 2727978561:
					var __t_tag_62 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_62
					var __t_and_65 bool = false
					if __t_tag_62.Type == 9 && __t_tag_62.IntVal == 2727978561 {
						arrayEq_arg_63 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0
						_ = arrayEq_arg_63
						arrayEq_arg_64 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0
						_ = arrayEq_arg_64
						__t_and_65 = func() bool {
							arrayEq_leftValue := arrayEq_arg_63
							arrayEq_rightValue := arrayEq_arg_64
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t84 = __t_and_65
					goto end_branch_84
				case 1830062304:
					var __t_tag_66 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_66
					__t84 = (__t_tag_66.Type == 9 && __t_tag_66.IntVal == 1830062304) && (Call_Main___gopurs_lifted_1(__local_var_1_2, __local_var_2_3, __local_var_3_4, __local_var_4_5, _dollar_cse_3_0_1, BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0)))
					goto end_branch_84
				case 3190619783:
					var __t_tag_67 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_67
					__t84 = (__t_tag_67.Type == 9 && __t_tag_67.IntVal == 3190619783) && (Call_Main___gopurs_lifted_1(__local_var_1_2, __local_var_2_3, __local_var_3_4, __local_var_4_5, _dollar_cse_3_0_1, BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0.P_nested)))
					goto end_branch_84
				case 108241190:
					var __t_tag_68 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_68
					var __t_and_81 bool = false
					if __t_tag_68.Type == 9 && __t_tag_68.IntVal == 108241190 {
						var __t_and_71 bool = false
						if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0) {
							__local_var_27_69 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V1
							__local_var_28_70 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V1
							__t_and_71 = (__local_var_27_69.StrVal()) == (__local_var_28_70.StrVal())
						}
						var __t_and_74 bool = false
						if __t_and_71 {
							arrayEq_arg_72 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V2
							_ = arrayEq_arg_72
							arrayEq_arg_73 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V2
							_ = arrayEq_arg_73
							__t_and_74 = func() bool {
								arrayEq_leftValue := arrayEq_arg_72
								arrayEq_rightValue := arrayEq_arg_73
								arrayEq_left_74 := arrayEq_leftValue
								_ = arrayEq_left_74
								arrayEq_right_74 := arrayEq_rightValue
								_ = arrayEq_right_74
								return gopurs_runtime.EqualIntArray(arrayEq_left_74, arrayEq_right_74)
								return true
							}()
						}
						var __t_and_77 bool = false
						if (__t_and_74) && ((gopurs_runtime.Apply2(_dollar_cse_3_0_1.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_75 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V4
							_ = arrayEq_arg_75
							arrayEq_arg_76 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V4
							_ = arrayEq_arg_76
							__t_and_77 = func() bool {
								arrayEq_leftValue := arrayEq_arg_75
								arrayEq_rightValue := arrayEq_arg_76
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_80 bool = false
						if __t_and_77 {
							arrayEq_arg_78 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V5
							_ = arrayEq_arg_78
							arrayEq_arg_79 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V5
							_ = arrayEq_arg_79
							__t_and_80 = func() bool {
								arrayEq_leftValue := arrayEq_arg_78
								arrayEq_rightValue := arrayEq_arg_79
								if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
									return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
								} else {
									return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								}
								return true
							}()
						}
						__t_and_81 = ((__t_and_80) && (Call_Main___gopurs_lifted_1(__local_var_1_2, __local_var_2_3, __local_var_3_4, __local_var_4_5, _dollar_cse_3_0_1, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V6), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_1(__local_var_1_2, __local_var_2_3, __local_var_3_4, __local_var_4_5, _dollar_cse_3_0_1, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V7.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V7.P_nested)))
					}
					__t84 = __t_and_81
					goto end_branch_84
				}
			}
			{
				var __t_and_83 bool = false
				if __local_var_8_9.Type == 9 && __local_var_8_9.IntVal == 2066233029 {
					var __t_tag_82 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_82
					__t_and_83 = (__t_tag_82.Type == 9 && __t_tag_82.IntVal == 2066233029) && ((gopurs_runtime.Apply2(_dollar_cse_46_6_7.V0, func() gopurs_runtime.Value {
						arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0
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
					}()).IntVal) != (0))
				}
				__t84 = __t_and_83
			}
		end_branch_84:
			__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M0", 8), gopurs_runtime.Bool(__t84))
			__local_var_1_85 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				_unused11_1_86 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
				_ = _unused11_1_86
				var _dollar_cse_3_2_88 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
				_ = _dollar_cse_3_2_88
				__local_var_3_89 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_3 gopurs_runtime.Value, _dollar_y_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_3.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_4.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_2_88.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_3.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_4.UnsafePtr).V1).IntVal) != (0)))
				})})))})
				_ = __local_var_3_89
				__local_var_4_90 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
				_ = __local_var_4_90
				__local_var_5_91 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
				_ = __local_var_5_91
				var __local_var_6_92 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
				_ = __local_var_6_92
				__local_var_7_93 := gopurs_runtime.Value{}
				_ = __local_var_7_93
				var _dollar_cse_46_8_94 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_2_88))}))))
				_ = _dollar_cse_46_8_94
				__local_var_31_95 := int64(0)
				__local_var_2_87 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M1", 8), gopurs_runtime.Bool((true) && ((__local_var_31_95) == (int64(0)))))
				__local_var_3_96 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					_unused22_3_97 := gopurs_runtime.Apply(__local_var_2_87, gopurs_runtime.Value{})
					_ = _unused22_3_97
					var _dollar_cse_3_4_99 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_5()))
					_ = _dollar_cse_3_4_99
					__local_var_5_100 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_5 gopurs_runtime.Value, _dollar_y_6 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_5.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_6.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_4_99.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_5.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_6.UnsafePtr).V1).IntVal) != (0)))
					})})))})
					_ = __local_var_5_100
					__local_var_6_101 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
					_ = __local_var_6_101
					__local_var_7_102 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
					_ = __local_var_7_102
					var __local_var_8_103 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_6()))
					_ = __local_var_8_103
					var _dollar_cse_46_10_105 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_4_99))}))))
					_ = _dollar_cse_46_10_105
					__local_var_11_106 := Get_Main_m2L()
					_ = __local_var_11_106
					var __t154 gopurs_runtime.Value
					if __local_var_11_106.Type == 9 {
						switch __local_var_11_106.IntVal {
						case 3852365315:
							arrayIntrinsic_arg_108 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_108
							arrayIntrinsic_arg_109 := gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V1)
							_ = arrayIntrinsic_arg_109
							__t154 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap19 := arrayIntrinsic_arg_109
								_ = arr_val_arrayMap19
								var res_go_arrayMap19 []string
								if arr_go_arrayMap19_i32, arr_go_arrayMap19_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap19); arr_go_arrayMap19_ok32 {
									res_go_arrayMap19 = make([]string, len(arr_go_arrayMap19_i32))
									for i_arrayMap19, v_arrayMap19_i32 := range arr_go_arrayMap19_i32 {
										v_arrayMap19 := int64(v_arrayMap19_i32)
										res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
									}
								} else {
									if arr_go_arrayMap19_i64, arr_go_arrayMap19_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap19); arr_go_arrayMap19_ok64 {
										res_go_arrayMap19 = make([]string, len(arr_go_arrayMap19_i64))
										for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19_i64 {
											res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
										}
									} else {
										arr_go_arrayMap19_box := gopurs_runtime.ArrayValues(arr_val_arrayMap19)
										_ = arr_go_arrayMap19_box
										res_go_arrayMap19 = make([]string, len(arr_go_arrayMap19_box))
										for i_arrayMap19, v_arrayMap19_box := range arr_go_arrayMap19_box {
											v_arrayMap19 := v_arrayMap19_box.IntVal
											res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
										}
									}
								}
								return res_go_arrayMap19
							}()))}))}
							goto end_branch_154
						case 769986722:
							__t154 = __local_var_11_106
							goto end_branch_154
						case 2727978561:
							arrayIntrinsic_arg_110 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_110
							arrayIntrinsic_arg_111 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0
							_ = arrayIntrinsic_arg_111
							__t154 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap19 := arrayIntrinsic_arg_111
								_ = arr_val_arrayMap19
								arr_go_arrayMap19 := gopurs_runtime.ArrayValues(arr_val_arrayMap19)
								_ = arr_go_arrayMap19
								res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
								for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
									res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19.IntVal)
								}
								return res_go_arrayMap19
							}())}))}
							goto end_branch_154
						case 1830062304:
							arrayIntrinsic_arg_112 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_112
							arrayIntrinsic_arg_113 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_fa
							_ = arrayIntrinsic_arg_113
							arrayIntrinsic_arg_119 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_119
							arrayIntrinsic_arg_120 := gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_zArrayA)
							_ = arrayIntrinsic_arg_120
							__t154 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_a.IntVal)), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_arrayIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_empty, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap20 := arrayIntrinsic_arg_113
								_ = arr_val_arrayMap20
								arr_go_arrayMap20 := gopurs_runtime.ArrayValues(arr_val_arrayMap20)
								_ = arr_go_arrayMap20
								res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
								for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
									res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20.IntVal)
								}
								return res_go_arrayMap20
							}()), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
								arr_val_arrayMap20 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
								_ = arr_val_arrayMap20
								arr_go_arrayMap20 := arr_val_arrayMap20
								res_go_arrayMap20 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap20))
								if (len(arr_go_arrayMap20)) >= (2985) {
									gopurs_runtime.ParForRanges(len(arr_go_arrayMap20), 2985, "map", func(__par_lo_114 int64, __par_hi_114 int64) int64 {
										for i_arrayMap20 := __par_lo_114; i_arrayMap20 < __par_hi_114; i_arrayMap20++ {
											v_arrayMap20 := (arr_go_arrayMap20)[i_arrayMap20]
											_ = v_arrayMap20
											_ = v_arrayMap20
											arrayIntrinsic_arg_117 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_117
											arrayIntrinsic_arg_118 := (v_arrayMap20).V1
											_ = arrayIntrinsic_arg_118
											res_go_arrayMap20[i_arrayMap20] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap20).V0, func() []string {
												arr_val_arrayMap22 := arrayIntrinsic_arg_118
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
										arrayIntrinsic_arg_115 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_115
										arrayIntrinsic_arg_116 := (v_arrayMap20).V1
										_ = arrayIntrinsic_arg_116
										res_go_arrayMap20[i_arrayMap20] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap20).V0, func() []string {
											arr_val_arrayMap22 := arrayIntrinsic_arg_116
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
							}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap20 := arrayIntrinsic_arg_120
								_ = arr_val_arrayMap20
								var res_go_arrayMap20 []string
								if arr_go_arrayMap20_i32, arr_go_arrayMap20_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap20); arr_go_arrayMap20_ok32 {
									res_go_arrayMap20 = make([]string, len(arr_go_arrayMap20_i32))
									for i_arrayMap20, v_arrayMap20_i32 := range arr_go_arrayMap20_i32 {
										v_arrayMap20 := int64(v_arrayMap20_i32)
										res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
									}
								} else {
									if arr_go_arrayMap20_i64, arr_go_arrayMap20_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap20); arr_go_arrayMap20_ok64 {
										res_go_arrayMap20 = make([]string, len(arr_go_arrayMap20_i64))
										for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20_i64 {
											res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
										}
									} else {
										arr_go_arrayMap20_box := gopurs_runtime.ArrayValues(arr_val_arrayMap20)
										_ = arr_go_arrayMap20_box
										res_go_arrayMap20 = make([]string, len(arr_go_arrayMap20_box))
										for i_arrayMap20, v_arrayMap20_box := range arr_go_arrayMap20_box {
											v_arrayMap20 := v_arrayMap20_box.IntVal
											res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
										}
									}
								}
								return res_go_arrayMap20
							}()))}}))}
							goto end_branch_154
						case 3190619783:
							arrayIntrinsic_arg_121 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_121
							arrayIntrinsic_arg_122 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_nested.P_fa
							_ = arrayIntrinsic_arg_122
							arrayIntrinsic_arg_128 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_128
							arrayIntrinsic_arg_129 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_nested.P_zArrayA)
							_ = arrayIntrinsic_arg_129
							__t154 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_nested.P_a.IntVal)), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_nested.P_arrayIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_nested.P_empty, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap21 := arrayIntrinsic_arg_122
								_ = arr_val_arrayMap21
								arr_go_arrayMap21 := gopurs_runtime.ArrayValues(arr_val_arrayMap21)
								_ = arr_go_arrayMap21
								res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
								for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
									res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21.IntVal)
								}
								return res_go_arrayMap21
							}()), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
								arr_val_arrayMap21 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
								_ = arr_val_arrayMap21
								arr_go_arrayMap21 := arr_val_arrayMap21
								res_go_arrayMap21 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap21))
								if (len(arr_go_arrayMap21)) >= (2985) {
									gopurs_runtime.ParForRanges(len(arr_go_arrayMap21), 2985, "map", func(__par_lo_123 int64, __par_hi_123 int64) int64 {
										for i_arrayMap21 := __par_lo_123; i_arrayMap21 < __par_hi_123; i_arrayMap21++ {
											v_arrayMap21 := (arr_go_arrayMap21)[i_arrayMap21]
											_ = v_arrayMap21
											_ = v_arrayMap21
											arrayIntrinsic_arg_126 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_126
											arrayIntrinsic_arg_127 := (v_arrayMap21).V1
											_ = arrayIntrinsic_arg_127
											res_go_arrayMap21[i_arrayMap21] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap21).V0, func() []string {
												arr_val_arrayMap23 := arrayIntrinsic_arg_127
												_ = arr_val_arrayMap23
												arr_go_arrayMap23 := arr_val_arrayMap23
												_ = arr_go_arrayMap23
												res_go_arrayMap23 := make([]string, len(arr_go_arrayMap23))
												for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
													res_go_arrayMap23[i_arrayMap23] = Data_Show_ShowIntImpl(v_arrayMap23)
												}
												return res_go_arrayMap23
											}()})
										}
										return 0
									})
								} else {
									for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
										_ = v_arrayMap21
										arrayIntrinsic_arg_124 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_124
										arrayIntrinsic_arg_125 := (v_arrayMap21).V1
										_ = arrayIntrinsic_arg_125
										res_go_arrayMap21[i_arrayMap21] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap21).V0, func() []string {
											arr_val_arrayMap23 := arrayIntrinsic_arg_125
											_ = arr_val_arrayMap23
											arr_go_arrayMap23 := arr_val_arrayMap23
											_ = arr_go_arrayMap23
											res_go_arrayMap23 := make([]string, len(arr_go_arrayMap23))
											for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
												res_go_arrayMap23[i_arrayMap23] = Data_Show_ShowIntImpl(v_arrayMap23)
											}
											return res_go_arrayMap23
										}()})
									}
								}
								return res_go_arrayMap21
							}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap21 := arrayIntrinsic_arg_129
								_ = arr_val_arrayMap21
								var res_go_arrayMap21 []string
								if arr_go_arrayMap21_i32, arr_go_arrayMap21_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap21); arr_go_arrayMap21_ok32 {
									res_go_arrayMap21 = make([]string, len(arr_go_arrayMap21_i32))
									for i_arrayMap21, v_arrayMap21_i32 := range arr_go_arrayMap21_i32 {
										v_arrayMap21 := int64(v_arrayMap21_i32)
										res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21)
									}
								} else {
									if arr_go_arrayMap21_i64, arr_go_arrayMap21_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap21); arr_go_arrayMap21_ok64 {
										res_go_arrayMap21 = make([]string, len(arr_go_arrayMap21_i64))
										for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21_i64 {
											res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21)
										}
									} else {
										arr_go_arrayMap21_box := gopurs_runtime.ArrayValues(arr_val_arrayMap21)
										_ = arr_go_arrayMap21_box
										res_go_arrayMap21 = make([]string, len(arr_go_arrayMap21_box))
										for i_arrayMap21, v_arrayMap21_box := range arr_go_arrayMap21_box {
											v_arrayMap21 := v_arrayMap21_box.IntVal
											res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21)
										}
									}
								}
								return res_go_arrayMap21
							}()))}}}))}
							goto end_branch_154
						case 108241190:
							arrayIntrinsic_arg_130 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_130
							arrayIntrinsic_arg_131 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V3)
							_ = arrayIntrinsic_arg_131
							arrayIntrinsic_arg_132 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_132
							arrayIntrinsic_arg_133 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V4
							_ = arrayIntrinsic_arg_133
							arrayIntrinsic_arg_134 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_134
							arrayIntrinsic_arg_135 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V6.P_fa
							_ = arrayIntrinsic_arg_135
							arrayIntrinsic_arg_141 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_141
							arrayIntrinsic_arg_142 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V6.P_zArrayA)
							_ = arrayIntrinsic_arg_142
							arrayIntrinsic_arg_143 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_143
							arrayIntrinsic_arg_144 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V7.P_nested.P_fa
							_ = arrayIntrinsic_arg_144
							arrayIntrinsic_arg_150 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_150
							arrayIntrinsic_arg_151 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V7.P_nested.P_zArrayA)
							_ = arrayIntrinsic_arg_151
							__t154 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap19 := arrayIntrinsic_arg_131
								_ = arr_val_arrayMap19
								var res_go_arrayMap19 []string
								if arr_go_arrayMap19_i32, arr_go_arrayMap19_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap19); arr_go_arrayMap19_ok32 {
									res_go_arrayMap19 = make([]string, len(arr_go_arrayMap19_i32))
									for i_arrayMap19, v_arrayMap19_i32 := range arr_go_arrayMap19_i32 {
										v_arrayMap19 := int64(v_arrayMap19_i32)
										res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
									}
								} else {
									if arr_go_arrayMap19_i64, arr_go_arrayMap19_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap19); arr_go_arrayMap19_ok64 {
										res_go_arrayMap19 = make([]string, len(arr_go_arrayMap19_i64))
										for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19_i64 {
											res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
										}
									} else {
										arr_go_arrayMap19_box := gopurs_runtime.ArrayValues(arr_val_arrayMap19)
										_ = arr_go_arrayMap19_box
										res_go_arrayMap19 = make([]string, len(arr_go_arrayMap19_box))
										for i_arrayMap19, v_arrayMap19_box := range arr_go_arrayMap19_box {
											v_arrayMap19 := v_arrayMap19_box.IntVal
											res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19)
										}
									}
								}
								return res_go_arrayMap19
							}())), gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap19 := arrayIntrinsic_arg_133
								_ = arr_val_arrayMap19
								arr_go_arrayMap19 := gopurs_runtime.ArrayValues(arr_val_arrayMap19)
								_ = arr_go_arrayMap19
								res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
								for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
									res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19.IntVal)
								}
								return res_go_arrayMap19
							}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V5, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V6.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V6.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V6.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap20 := arrayIntrinsic_arg_135
								_ = arr_val_arrayMap20
								arr_go_arrayMap20 := gopurs_runtime.ArrayValues(arr_val_arrayMap20)
								_ = arr_go_arrayMap20
								res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
								for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
									res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20.IntVal)
								}
								return res_go_arrayMap20
							}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V6.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
								arr_val_arrayMap20 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
								_ = arr_val_arrayMap20
								arr_go_arrayMap20 := arr_val_arrayMap20
								res_go_arrayMap20 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap20))
								if (len(arr_go_arrayMap20)) >= (2985) {
									gopurs_runtime.ParForRanges(len(arr_go_arrayMap20), 2985, "map", func(__par_lo_136 int64, __par_hi_136 int64) int64 {
										for i_arrayMap20 := __par_lo_136; i_arrayMap20 < __par_hi_136; i_arrayMap20++ {
											v_arrayMap20 := (arr_go_arrayMap20)[i_arrayMap20]
											_ = v_arrayMap20
											_ = v_arrayMap20
											arrayIntrinsic_arg_139 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_139
											arrayIntrinsic_arg_140 := (v_arrayMap20).V1
											_ = arrayIntrinsic_arg_140
											res_go_arrayMap20[i_arrayMap20] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap20).V0, func() []string {
												arr_val_arrayMap22 := arrayIntrinsic_arg_140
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
										arrayIntrinsic_arg_137 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_137
										arrayIntrinsic_arg_138 := (v_arrayMap20).V1
										_ = arrayIntrinsic_arg_138
										res_go_arrayMap20[i_arrayMap20] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap20).V0, func() []string {
											arr_val_arrayMap22 := arrayIntrinsic_arg_138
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
							}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap20 := arrayIntrinsic_arg_142
								_ = arr_val_arrayMap20
								var res_go_arrayMap20 []string
								if arr_go_arrayMap20_i32, arr_go_arrayMap20_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap20); arr_go_arrayMap20_ok32 {
									res_go_arrayMap20 = make([]string, len(arr_go_arrayMap20_i32))
									for i_arrayMap20, v_arrayMap20_i32 := range arr_go_arrayMap20_i32 {
										v_arrayMap20 := int64(v_arrayMap20_i32)
										res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
									}
								} else {
									if arr_go_arrayMap20_i64, arr_go_arrayMap20_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap20); arr_go_arrayMap20_ok64 {
										res_go_arrayMap20 = make([]string, len(arr_go_arrayMap20_i64))
										for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20_i64 {
											res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
										}
									} else {
										arr_go_arrayMap20_box := gopurs_runtime.ArrayValues(arr_val_arrayMap20)
										_ = arr_go_arrayMap20_box
										res_go_arrayMap20 = make([]string, len(arr_go_arrayMap20_box))
										for i_arrayMap20, v_arrayMap20_box := range arr_go_arrayMap20_box {
											v_arrayMap20 := v_arrayMap20_box.IntVal
											res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
										}
									}
								}
								return res_go_arrayMap20
							}()))}, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V7.P_nested.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V7.P_nested.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V7.P_nested.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap21 := arrayIntrinsic_arg_144
								_ = arr_val_arrayMap21
								arr_go_arrayMap21 := gopurs_runtime.ArrayValues(arr_val_arrayMap21)
								_ = arr_go_arrayMap21
								res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
								for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
									res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21.IntVal)
								}
								return res_go_arrayMap21
							}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V7.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
								arr_val_arrayMap21 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
								_ = arr_val_arrayMap21
								arr_go_arrayMap21 := arr_val_arrayMap21
								res_go_arrayMap21 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap21))
								if (len(arr_go_arrayMap21)) >= (2985) {
									gopurs_runtime.ParForRanges(len(arr_go_arrayMap21), 2985, "map", func(__par_lo_145 int64, __par_hi_145 int64) int64 {
										for i_arrayMap21 := __par_lo_145; i_arrayMap21 < __par_hi_145; i_arrayMap21++ {
											v_arrayMap21 := (arr_go_arrayMap21)[i_arrayMap21]
											_ = v_arrayMap21
											_ = v_arrayMap21
											arrayIntrinsic_arg_148 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_148
											arrayIntrinsic_arg_149 := (v_arrayMap21).V1
											_ = arrayIntrinsic_arg_149
											res_go_arrayMap21[i_arrayMap21] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap21).V0, func() []string {
												arr_val_arrayMap23 := arrayIntrinsic_arg_149
												_ = arr_val_arrayMap23
												arr_go_arrayMap23 := arr_val_arrayMap23
												_ = arr_go_arrayMap23
												res_go_arrayMap23 := make([]string, len(arr_go_arrayMap23))
												for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
													res_go_arrayMap23[i_arrayMap23] = Data_Show_ShowIntImpl(v_arrayMap23)
												}
												return res_go_arrayMap23
											}()})
										}
										return 0
									})
								} else {
									for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
										_ = v_arrayMap21
										arrayIntrinsic_arg_146 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_146
										arrayIntrinsic_arg_147 := (v_arrayMap21).V1
										_ = arrayIntrinsic_arg_147
										res_go_arrayMap21[i_arrayMap21] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap21).V0, func() []string {
											arr_val_arrayMap23 := arrayIntrinsic_arg_147
											_ = arr_val_arrayMap23
											arr_go_arrayMap23 := arr_val_arrayMap23
											_ = arr_go_arrayMap23
											res_go_arrayMap23 := make([]string, len(arr_go_arrayMap23))
											for i_arrayMap23, v_arrayMap23 := range arr_go_arrayMap23 {
												res_go_arrayMap23[i_arrayMap23] = Data_Show_ShowIntImpl(v_arrayMap23)
											}
											return res_go_arrayMap23
										}()})
									}
								}
								return res_go_arrayMap21
							}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap21 := arrayIntrinsic_arg_151
								_ = arr_val_arrayMap21
								var res_go_arrayMap21 []string
								if arr_go_arrayMap21_i32, arr_go_arrayMap21_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap21); arr_go_arrayMap21_ok32 {
									res_go_arrayMap21 = make([]string, len(arr_go_arrayMap21_i32))
									for i_arrayMap21, v_arrayMap21_i32 := range arr_go_arrayMap21_i32 {
										v_arrayMap21 := int64(v_arrayMap21_i32)
										res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21)
									}
								} else {
									if arr_go_arrayMap21_i64, arr_go_arrayMap21_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap21); arr_go_arrayMap21_ok64 {
										res_go_arrayMap21 = make([]string, len(arr_go_arrayMap21_i64))
										for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21_i64 {
											res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21)
										}
									} else {
										arr_go_arrayMap21_box := gopurs_runtime.ArrayValues(arr_val_arrayMap21)
										_ = arr_go_arrayMap21_box
										res_go_arrayMap21 = make([]string, len(arr_go_arrayMap21_box))
										for i_arrayMap21, v_arrayMap21_box := range arr_go_arrayMap21_box {
											v_arrayMap21 := v_arrayMap21_box.IntVal
											res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21)
										}
									}
								}
								return res_go_arrayMap21
							}()))}}}))}
							goto end_branch_154
						case 2066233029:
							arrayIntrinsic_arg_152 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
							_ = arrayIntrinsic_arg_152
							arrayIntrinsic_arg_153 := func() [][][]int64 {
								arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
									arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_106.UnsafePtr).V0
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
								}())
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
							}()
							_ = arrayIntrinsic_arg_153
							__t154 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
								arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
									arr_val_arrayMap19 := arrayIntrinsic_arg_153
									_ = arr_val_arrayMap19
									arrayIntrinsic_callback_154 := arrayIntrinsic_arg_152
									arr_go_arrayMap19 := arr_val_arrayMap19
									_ = arr_go_arrayMap19
									res_go_arrayMap19 := make([]gopurs_runtime.Value, len(arr_go_arrayMap19))
									for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
										res_go_arrayMap19[i_arrayMap19] = gopurs_runtime.Apply(arrayIntrinsic_callback_154, func() gopurs_runtime.Value {
											arr := v_arrayMap19
											boxed := make([]gopurs_runtime.Value, len(arr))
											for i, v := range arr {
												boxed[i] = gopurs_runtime.IntArray(v)
											}
											return gopurs_runtime.Array(boxed)
										}())
									}
									return res_go_arrayMap19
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
							goto end_branch_154
						}
					}
					{
						__t154 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
					}
				end_branch_154:
					__local_var_12_107 := __t154
					_ = __local_var_12_107
					var __t182 bool
					if __local_var_12_107.Type == 9 {
						switch __local_var_12_107.IntVal {
						case 3852365315:
							var __t_tag_155 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_155
							var __t_and_158 bool = false
							if __t_tag_155.Type == 9 && __t_tag_155.IntVal == 3852365315 {
								__local_var_33_156 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V0
								__local_var_34_157 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0
								__t_and_158 = ((__local_var_33_156.StrVal()) == (__local_var_34_157.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_3_4_99.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V1)).IntVal) != (0))
							}
							__t182 = __t_and_158
							goto end_branch_182
						case 769986722:
							var __t_tag_159 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_159
							__t182 = (__t_tag_159.Type == 9 && __t_tag_159.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0))
							goto end_branch_182
						case 2727978561:
							var __t_tag_160 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_160
							var __t_and_163 bool = false
							if __t_tag_160.Type == 9 && __t_tag_160.IntVal == 2727978561 {
								arrayEq_arg_161 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V0
								_ = arrayEq_arg_161
								arrayEq_arg_162 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0
								_ = arrayEq_arg_162
								__t_and_163 = func() bool {
									arrayEq_leftValue := arrayEq_arg_161
									arrayEq_rightValue := arrayEq_arg_162
									return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									return true
								}()
							}
							__t182 = __t_and_163
							goto end_branch_182
						case 1830062304:
							var __t_tag_164 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_164
							__t182 = (__t_tag_164.Type == 9 && __t_tag_164.IntVal == 1830062304) && (Call_Main___gopurs_lifted_2(__local_var_5_100, __local_var_6_101, __local_var_7_102, __local_var_8_103, _dollar_cse_3_4_99, BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V0), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0)))
							goto end_branch_182
						case 3190619783:
							var __t_tag_165 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_165
							__t182 = (__t_tag_165.Type == 9 && __t_tag_165.IntVal == 3190619783) && (Call_Main___gopurs_lifted_2(__local_var_5_100, __local_var_6_101, __local_var_7_102, __local_var_8_103, _dollar_cse_3_4_99, BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V0.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0.P_nested)))
							goto end_branch_182
						case 108241190:
							var __t_tag_166 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_166
							var __t_and_179 bool = false
							if __t_tag_166.Type == 9 && __t_tag_166.IntVal == 108241190 {
								var __t_and_169 bool = false
								if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0) {
									__local_var_35_167 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V1
									__local_var_36_168 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V1
									__t_and_169 = (__local_var_35_167.StrVal()) == (__local_var_36_168.StrVal())
								}
								var __t_and_172 bool = false
								if __t_and_169 {
									arrayEq_arg_170 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V2
									_ = arrayEq_arg_170
									arrayEq_arg_171 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V2
									_ = arrayEq_arg_171
									__t_and_172 = func() bool {
										arrayEq_leftValue := arrayEq_arg_170
										arrayEq_rightValue := arrayEq_arg_171
										arrayEq_left_172 := arrayEq_leftValue
										_ = arrayEq_left_172
										arrayEq_right_172 := arrayEq_rightValue
										_ = arrayEq_right_172
										return gopurs_runtime.EqualIntArray(arrayEq_left_172, arrayEq_right_172)
										return true
									}()
								}
								var __t_and_175 bool = false
								if (__t_and_172) && ((gopurs_runtime.Apply2(_dollar_cse_3_4_99.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V3)).IntVal) != (0)) {
									arrayEq_arg_173 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V4
									_ = arrayEq_arg_173
									arrayEq_arg_174 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V4
									_ = arrayEq_arg_174
									__t_and_175 = func() bool {
										arrayEq_leftValue := arrayEq_arg_173
										arrayEq_rightValue := arrayEq_arg_174
										return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
										return true
									}()
								}
								var __t_and_178 bool = false
								if __t_and_175 {
									arrayEq_arg_176 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V5
									_ = arrayEq_arg_176
									arrayEq_arg_177 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V5
									_ = arrayEq_arg_177
									__t_and_178 = func() bool {
										arrayEq_leftValue := arrayEq_arg_176
										arrayEq_rightValue := arrayEq_arg_177
										if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
											return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
										} else {
											return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
										}
										return true
									}()
								}
								__t_and_179 = ((__t_and_178) && (Call_Main___gopurs_lifted_2(__local_var_5_100, __local_var_6_101, __local_var_7_102, __local_var_8_103, _dollar_cse_3_4_99, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V6), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_2(__local_var_5_100, __local_var_6_101, __local_var_7_102, __local_var_8_103, _dollar_cse_3_4_99, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V7.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V7.P_nested)))
							}
							__t182 = __t_and_179
							goto end_branch_182
						}
					}
					{
						var __t_and_181 bool = false
						if __local_var_12_107.Type == 9 && __local_var_12_107.IntVal == 2066233029 {
							var __t_tag_180 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_180
							__t_and_181 = (__t_tag_180.Type == 9 && __t_tag_180.IntVal == 2066233029) && ((gopurs_runtime.Apply2(_dollar_cse_46_10_105.V0, func() gopurs_runtime.Value {
								arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_107.UnsafePtr).V0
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
							}()).IntVal) != (0))
						}
						__t182 = __t_and_181
					}
				end_branch_182:
					__local_var_4_98 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M2", 8), gopurs_runtime.Bool(__t182))
					__local_var_5_183 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						_unused33_5_184 := gopurs_runtime.Apply(__local_var_4_98, gopurs_runtime.Value{})
						_ = _unused33_5_184
						var _dollar_cse_3_6_186 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_7()))
						_ = _dollar_cse_3_6_186
						__local_var_7_187 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_7 gopurs_runtime.Value, _dollar_y_8 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_7.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_8.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_6_186.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_7.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_8.UnsafePtr).V1).IntVal) != (0)))
						})})))})
						_ = __local_var_7_187
						__local_var_8_188 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
						_ = __local_var_8_188
						__local_var_9_189 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
						_ = __local_var_9_189
						var __local_var_10_190 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_8()))
						_ = __local_var_10_190
						var _dollar_cse_46_12_191 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_6_186))}))))
						_ = _dollar_cse_46_12_191
						__local_var_40_192 := Get_Main_recordValueL___nat()
						arrayIntrinsic_arg_194 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_194
						arrayIntrinsic_arg_195 := __local_var_40_192.P_fa
						_ = arrayIntrinsic_arg_195
						arrayIntrinsic_arg_201 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_201
						arrayIntrinsic_arg_202 := __local_var_40_192.P_zArrayA
						_ = arrayIntrinsic_arg_202
						__local_var_39_193 := GRec_Main_1554996257{Data_Show_ShowIntImpl(__local_var_40_192.P_a), __local_var_40_192.P_arrayIgnore, __local_var_40_192.P_empty, gopurs_runtime.IntArray(__local_var_40_192.P_fIgnore), gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap20 := arrayIntrinsic_arg_195
							_ = arr_val_arrayMap20
							arr_go_arrayMap20 := arr_val_arrayMap20
							_ = arr_go_arrayMap20
							res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
							for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
								res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
							}
							return res_go_arrayMap20
						}()), __local_var_40_192.P_ignore, func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
							arr_val_arrayMap20 := __local_var_40_192.P_recursiveA
							_ = arr_val_arrayMap20
							arr_go_arrayMap20 := arr_val_arrayMap20
							res_go_arrayMap20 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap20))
							if (len(arr_go_arrayMap20)) >= (2985) {
								gopurs_runtime.ParForRanges(len(arr_go_arrayMap20), 2985, "map", func(__par_lo_196 int64, __par_hi_196 int64) int64 {
									for i_arrayMap20 := __par_lo_196; i_arrayMap20 < __par_hi_196; i_arrayMap20++ {
										v_arrayMap20 := (arr_go_arrayMap20)[i_arrayMap20]
										_ = v_arrayMap20
										_ = v_arrayMap20
										arrayIntrinsic_arg_199 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_199
										arrayIntrinsic_arg_200 := (v_arrayMap20).V1
										_ = arrayIntrinsic_arg_200
										res_go_arrayMap20[i_arrayMap20] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap20).V0, func() []string {
											arr_val_arrayMap22 := arrayIntrinsic_arg_200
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
									arrayIntrinsic_arg_197 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_197
									arrayIntrinsic_arg_198 := (v_arrayMap20).V1
									_ = arrayIntrinsic_arg_198
									res_go_arrayMap20[i_arrayMap20] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap20).V0, func() []string {
										arr_val_arrayMap22 := arrayIntrinsic_arg_198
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
						}(), func() []string {
							arr_val_arrayMap20 := arrayIntrinsic_arg_202
							_ = arr_val_arrayMap20
							arr_go_arrayMap20 := arr_val_arrayMap20
							_ = arr_go_arrayMap20
							res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
							for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
								res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
							}
							return res_go_arrayMap20
						}()}
						_ = __local_var_39_193
						var __t_and_205 bool = false
						if true {
							__local_var_43_203 := func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_193).P_a
							__local_var_44_204 := func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(Get_Main_recordValueR___nat()).P_a
							__t_and_205 = ((__local_var_43_203.StrVal()) == (__local_var_44_204.StrVal())) && (((gopurs_runtime.Apply2(__local_var_10_190.V0, gopurs_runtime.IntArray(func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_193).P_arrayIgnore), gopurs_runtime.IntArray(func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(Get_Main_recordValueR___nat()).P_arrayIgnore)).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_9_189, func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_193).P_fIgnore, func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(Get_Main_recordValueR___nat()).P_fIgnore).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_8_188, func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_193).P_fa, func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(Get_Main_recordValueR___nat()).P_fa).IntVal) != (0)) && (((func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_193).P_ignore) == (func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(Get_Main_recordValueR___nat()).P_ignore)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_187, "eq"), gopurs_runtime.BoxReboxedStructPtrSlice(func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_193).P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice(func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(Get_Main_recordValueR___nat()).P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0)) && ((gopurs_runtime.Apply2(_dollar_cse_3_6_186.V0, gopurs_runtime.Array(func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_193).P_zArrayA), gopurs_runtime.Array(func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(Get_Main_recordValueR___nat()).P_zArrayA)).IntVal) != (0)))))))
						}
						__local_var_6_185 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M3", 8), gopurs_runtime.Bool(__t_and_205))
						__local_var_7_206 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							_unused44_7_207 := gopurs_runtime.Apply(__local_var_6_185, gopurs_runtime.Value{})
							_ = _unused44_7_207
							var _dollar_cse_3_8_209 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_9()))
							_ = _dollar_cse_3_8_209
							__local_var_9_210 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_9 gopurs_runtime.Value, _dollar_y_10 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_8_209.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V1).IntVal) != (0)))
							})})))})
							_ = __local_var_9_210
							__local_var_10_211 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
							_ = __local_var_10_211
							__local_var_11_212 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
							_ = __local_var_11_212
							var __local_var_12_213 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_10()))
							_ = __local_var_12_213
							var _dollar_cse_46_14_215 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_8_209))}))))
							_ = _dollar_cse_46_14_215
							__local_var_15_216 := Get_Main_m4L()
							_ = __local_var_15_216
							var __t264 gopurs_runtime.Value
							if __local_var_15_216.Type == 9 {
								switch __local_var_15_216.IntVal {
								case 3852365315:
									arrayIntrinsic_arg_218 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_218
									arrayIntrinsic_arg_219 := gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V1)
									_ = arrayIntrinsic_arg_219
									__t264 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap25 := arrayIntrinsic_arg_219
										_ = arr_val_arrayMap25
										var res_go_arrayMap25 []string
										if arr_go_arrayMap25_i32, arr_go_arrayMap25_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap25); arr_go_arrayMap25_ok32 {
											res_go_arrayMap25 = make([]string, len(arr_go_arrayMap25_i32))
											for i_arrayMap25, v_arrayMap25_i32 := range arr_go_arrayMap25_i32 {
												v_arrayMap25 := int64(v_arrayMap25_i32)
												res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25)
											}
										} else {
											if arr_go_arrayMap25_i64, arr_go_arrayMap25_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap25); arr_go_arrayMap25_ok64 {
												res_go_arrayMap25 = make([]string, len(arr_go_arrayMap25_i64))
												for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25_i64 {
													res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25)
												}
											} else {
												arr_go_arrayMap25_box := gopurs_runtime.ArrayValues(arr_val_arrayMap25)
												_ = arr_go_arrayMap25_box
												res_go_arrayMap25 = make([]string, len(arr_go_arrayMap25_box))
												for i_arrayMap25, v_arrayMap25_box := range arr_go_arrayMap25_box {
													v_arrayMap25 := v_arrayMap25_box.IntVal
													res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25)
												}
											}
										}
										return res_go_arrayMap25
									}()))}))}
									goto end_branch_264
								case 769986722:
									__t264 = __local_var_15_216
									goto end_branch_264
								case 2727978561:
									arrayIntrinsic_arg_220 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_220
									arrayIntrinsic_arg_221 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0
									_ = arrayIntrinsic_arg_221
									__t264 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap25 := arrayIntrinsic_arg_221
										_ = arr_val_arrayMap25
										arr_go_arrayMap25 := gopurs_runtime.ArrayValues(arr_val_arrayMap25)
										_ = arr_go_arrayMap25
										res_go_arrayMap25 := make([]string, len(arr_go_arrayMap25))
										for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25 {
											res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25.IntVal)
										}
										return res_go_arrayMap25
									}())}))}
									goto end_branch_264
								case 1830062304:
									arrayIntrinsic_arg_222 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_222
									arrayIntrinsic_arg_223 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_fa
									_ = arrayIntrinsic_arg_223
									arrayIntrinsic_arg_229 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_229
									arrayIntrinsic_arg_230 := gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_zArrayA)
									_ = arrayIntrinsic_arg_230
									__t264 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_a.IntVal)), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_arrayIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_empty, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap26 := arrayIntrinsic_arg_223
										_ = arr_val_arrayMap26
										arr_go_arrayMap26 := gopurs_runtime.ArrayValues(arr_val_arrayMap26)
										_ = arr_go_arrayMap26
										res_go_arrayMap26 := make([]string, len(arr_go_arrayMap26))
										for i_arrayMap26, v_arrayMap26 := range arr_go_arrayMap26 {
											res_go_arrayMap26[i_arrayMap26] = Data_Show_ShowIntImpl(v_arrayMap26.IntVal)
										}
										return res_go_arrayMap26
									}()), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
										arr_val_arrayMap26 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
										_ = arr_val_arrayMap26
										arr_go_arrayMap26 := arr_val_arrayMap26
										res_go_arrayMap26 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap26))
										if (len(arr_go_arrayMap26)) >= (2985) {
											gopurs_runtime.ParForRanges(len(arr_go_arrayMap26), 2985, "map", func(__par_lo_224 int64, __par_hi_224 int64) int64 {
												for i_arrayMap26 := __par_lo_224; i_arrayMap26 < __par_hi_224; i_arrayMap26++ {
													v_arrayMap26 := (arr_go_arrayMap26)[i_arrayMap26]
													_ = v_arrayMap26
													_ = v_arrayMap26
													arrayIntrinsic_arg_227 := Get_Data_Show_showIntImpl()
													_ = arrayIntrinsic_arg_227
													arrayIntrinsic_arg_228 := (v_arrayMap26).V1
													_ = arrayIntrinsic_arg_228
													res_go_arrayMap26[i_arrayMap26] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap26).V0, func() []string {
														arr_val_arrayMap28 := arrayIntrinsic_arg_228
														_ = arr_val_arrayMap28
														arr_go_arrayMap28 := arr_val_arrayMap28
														_ = arr_go_arrayMap28
														res_go_arrayMap28 := make([]string, len(arr_go_arrayMap28))
														for i_arrayMap28, v_arrayMap28 := range arr_go_arrayMap28 {
															res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28)
														}
														return res_go_arrayMap28
													}()})
												}
												return 0
											})
										} else {
											for i_arrayMap26, v_arrayMap26 := range arr_go_arrayMap26 {
												_ = v_arrayMap26
												arrayIntrinsic_arg_225 := Get_Data_Show_showIntImpl()
												_ = arrayIntrinsic_arg_225
												arrayIntrinsic_arg_226 := (v_arrayMap26).V1
												_ = arrayIntrinsic_arg_226
												res_go_arrayMap26[i_arrayMap26] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap26).V0, func() []string {
													arr_val_arrayMap28 := arrayIntrinsic_arg_226
													_ = arr_val_arrayMap28
													arr_go_arrayMap28 := arr_val_arrayMap28
													_ = arr_go_arrayMap28
													res_go_arrayMap28 := make([]string, len(arr_go_arrayMap28))
													for i_arrayMap28, v_arrayMap28 := range arr_go_arrayMap28 {
														res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28)
													}
													return res_go_arrayMap28
												}()})
											}
										}
										return res_go_arrayMap26
									}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap26 := arrayIntrinsic_arg_230
										_ = arr_val_arrayMap26
										var res_go_arrayMap26 []string
										if arr_go_arrayMap26_i32, arr_go_arrayMap26_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap26); arr_go_arrayMap26_ok32 {
											res_go_arrayMap26 = make([]string, len(arr_go_arrayMap26_i32))
											for i_arrayMap26, v_arrayMap26_i32 := range arr_go_arrayMap26_i32 {
												v_arrayMap26 := int64(v_arrayMap26_i32)
												res_go_arrayMap26[i_arrayMap26] = Data_Show_ShowIntImpl(v_arrayMap26)
											}
										} else {
											if arr_go_arrayMap26_i64, arr_go_arrayMap26_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap26); arr_go_arrayMap26_ok64 {
												res_go_arrayMap26 = make([]string, len(arr_go_arrayMap26_i64))
												for i_arrayMap26, v_arrayMap26 := range arr_go_arrayMap26_i64 {
													res_go_arrayMap26[i_arrayMap26] = Data_Show_ShowIntImpl(v_arrayMap26)
												}
											} else {
												arr_go_arrayMap26_box := gopurs_runtime.ArrayValues(arr_val_arrayMap26)
												_ = arr_go_arrayMap26_box
												res_go_arrayMap26 = make([]string, len(arr_go_arrayMap26_box))
												for i_arrayMap26, v_arrayMap26_box := range arr_go_arrayMap26_box {
													v_arrayMap26 := v_arrayMap26_box.IntVal
													res_go_arrayMap26[i_arrayMap26] = Data_Show_ShowIntImpl(v_arrayMap26)
												}
											}
										}
										return res_go_arrayMap26
									}()))}}))}
									goto end_branch_264
								case 3190619783:
									arrayIntrinsic_arg_231 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_231
									arrayIntrinsic_arg_232 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_nested.P_fa
									_ = arrayIntrinsic_arg_232
									arrayIntrinsic_arg_238 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_238
									arrayIntrinsic_arg_239 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_nested.P_zArrayA)
									_ = arrayIntrinsic_arg_239
									__t264 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_nested.P_a.IntVal)), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_nested.P_arrayIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_nested.P_empty, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap27 := arrayIntrinsic_arg_232
										_ = arr_val_arrayMap27
										arr_go_arrayMap27 := gopurs_runtime.ArrayValues(arr_val_arrayMap27)
										_ = arr_go_arrayMap27
										res_go_arrayMap27 := make([]string, len(arr_go_arrayMap27))
										for i_arrayMap27, v_arrayMap27 := range arr_go_arrayMap27 {
											res_go_arrayMap27[i_arrayMap27] = Data_Show_ShowIntImpl(v_arrayMap27.IntVal)
										}
										return res_go_arrayMap27
									}()), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
										arr_val_arrayMap27 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
										_ = arr_val_arrayMap27
										arr_go_arrayMap27 := arr_val_arrayMap27
										res_go_arrayMap27 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap27))
										if (len(arr_go_arrayMap27)) >= (2985) {
											gopurs_runtime.ParForRanges(len(arr_go_arrayMap27), 2985, "map", func(__par_lo_233 int64, __par_hi_233 int64) int64 {
												for i_arrayMap27 := __par_lo_233; i_arrayMap27 < __par_hi_233; i_arrayMap27++ {
													v_arrayMap27 := (arr_go_arrayMap27)[i_arrayMap27]
													_ = v_arrayMap27
													_ = v_arrayMap27
													arrayIntrinsic_arg_236 := Get_Data_Show_showIntImpl()
													_ = arrayIntrinsic_arg_236
													arrayIntrinsic_arg_237 := (v_arrayMap27).V1
													_ = arrayIntrinsic_arg_237
													res_go_arrayMap27[i_arrayMap27] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap27).V0, func() []string {
														arr_val_arrayMap29 := arrayIntrinsic_arg_237
														_ = arr_val_arrayMap29
														arr_go_arrayMap29 := arr_val_arrayMap29
														_ = arr_go_arrayMap29
														res_go_arrayMap29 := make([]string, len(arr_go_arrayMap29))
														for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29 {
															res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29)
														}
														return res_go_arrayMap29
													}()})
												}
												return 0
											})
										} else {
											for i_arrayMap27, v_arrayMap27 := range arr_go_arrayMap27 {
												_ = v_arrayMap27
												arrayIntrinsic_arg_234 := Get_Data_Show_showIntImpl()
												_ = arrayIntrinsic_arg_234
												arrayIntrinsic_arg_235 := (v_arrayMap27).V1
												_ = arrayIntrinsic_arg_235
												res_go_arrayMap27[i_arrayMap27] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap27).V0, func() []string {
													arr_val_arrayMap29 := arrayIntrinsic_arg_235
													_ = arr_val_arrayMap29
													arr_go_arrayMap29 := arr_val_arrayMap29
													_ = arr_go_arrayMap29
													res_go_arrayMap29 := make([]string, len(arr_go_arrayMap29))
													for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29 {
														res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29)
													}
													return res_go_arrayMap29
												}()})
											}
										}
										return res_go_arrayMap27
									}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap27 := arrayIntrinsic_arg_239
										_ = arr_val_arrayMap27
										var res_go_arrayMap27 []string
										if arr_go_arrayMap27_i32, arr_go_arrayMap27_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap27); arr_go_arrayMap27_ok32 {
											res_go_arrayMap27 = make([]string, len(arr_go_arrayMap27_i32))
											for i_arrayMap27, v_arrayMap27_i32 := range arr_go_arrayMap27_i32 {
												v_arrayMap27 := int64(v_arrayMap27_i32)
												res_go_arrayMap27[i_arrayMap27] = Data_Show_ShowIntImpl(v_arrayMap27)
											}
										} else {
											if arr_go_arrayMap27_i64, arr_go_arrayMap27_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap27); arr_go_arrayMap27_ok64 {
												res_go_arrayMap27 = make([]string, len(arr_go_arrayMap27_i64))
												for i_arrayMap27, v_arrayMap27 := range arr_go_arrayMap27_i64 {
													res_go_arrayMap27[i_arrayMap27] = Data_Show_ShowIntImpl(v_arrayMap27)
												}
											} else {
												arr_go_arrayMap27_box := gopurs_runtime.ArrayValues(arr_val_arrayMap27)
												_ = arr_go_arrayMap27_box
												res_go_arrayMap27 = make([]string, len(arr_go_arrayMap27_box))
												for i_arrayMap27, v_arrayMap27_box := range arr_go_arrayMap27_box {
													v_arrayMap27 := v_arrayMap27_box.IntVal
													res_go_arrayMap27[i_arrayMap27] = Data_Show_ShowIntImpl(v_arrayMap27)
												}
											}
										}
										return res_go_arrayMap27
									}()))}}}))}
									goto end_branch_264
								case 108241190:
									arrayIntrinsic_arg_240 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_240
									arrayIntrinsic_arg_241 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V3)
									_ = arrayIntrinsic_arg_241
									arrayIntrinsic_arg_242 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_242
									arrayIntrinsic_arg_243 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V4
									_ = arrayIntrinsic_arg_243
									arrayIntrinsic_arg_244 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_244
									arrayIntrinsic_arg_245 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V6.P_fa
									_ = arrayIntrinsic_arg_245
									arrayIntrinsic_arg_251 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_251
									arrayIntrinsic_arg_252 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V6.P_zArrayA)
									_ = arrayIntrinsic_arg_252
									arrayIntrinsic_arg_253 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_253
									arrayIntrinsic_arg_254 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V7.P_nested.P_fa
									_ = arrayIntrinsic_arg_254
									arrayIntrinsic_arg_260 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_260
									arrayIntrinsic_arg_261 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V7.P_nested.P_zArrayA)
									_ = arrayIntrinsic_arg_261
									__t264 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap25 := arrayIntrinsic_arg_241
										_ = arr_val_arrayMap25
										var res_go_arrayMap25 []string
										if arr_go_arrayMap25_i32, arr_go_arrayMap25_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap25); arr_go_arrayMap25_ok32 {
											res_go_arrayMap25 = make([]string, len(arr_go_arrayMap25_i32))
											for i_arrayMap25, v_arrayMap25_i32 := range arr_go_arrayMap25_i32 {
												v_arrayMap25 := int64(v_arrayMap25_i32)
												res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25)
											}
										} else {
											if arr_go_arrayMap25_i64, arr_go_arrayMap25_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap25); arr_go_arrayMap25_ok64 {
												res_go_arrayMap25 = make([]string, len(arr_go_arrayMap25_i64))
												for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25_i64 {
													res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25)
												}
											} else {
												arr_go_arrayMap25_box := gopurs_runtime.ArrayValues(arr_val_arrayMap25)
												_ = arr_go_arrayMap25_box
												res_go_arrayMap25 = make([]string, len(arr_go_arrayMap25_box))
												for i_arrayMap25, v_arrayMap25_box := range arr_go_arrayMap25_box {
													v_arrayMap25 := v_arrayMap25_box.IntVal
													res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25)
												}
											}
										}
										return res_go_arrayMap25
									}())), gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap25 := arrayIntrinsic_arg_243
										_ = arr_val_arrayMap25
										arr_go_arrayMap25 := gopurs_runtime.ArrayValues(arr_val_arrayMap25)
										_ = arr_go_arrayMap25
										res_go_arrayMap25 := make([]string, len(arr_go_arrayMap25))
										for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25 {
											res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25.IntVal)
										}
										return res_go_arrayMap25
									}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V5, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V6.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V6.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V6.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap26 := arrayIntrinsic_arg_245
										_ = arr_val_arrayMap26
										arr_go_arrayMap26 := gopurs_runtime.ArrayValues(arr_val_arrayMap26)
										_ = arr_go_arrayMap26
										res_go_arrayMap26 := make([]string, len(arr_go_arrayMap26))
										for i_arrayMap26, v_arrayMap26 := range arr_go_arrayMap26 {
											res_go_arrayMap26[i_arrayMap26] = Data_Show_ShowIntImpl(v_arrayMap26.IntVal)
										}
										return res_go_arrayMap26
									}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V6.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
										arr_val_arrayMap26 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
										_ = arr_val_arrayMap26
										arr_go_arrayMap26 := arr_val_arrayMap26
										res_go_arrayMap26 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap26))
										if (len(arr_go_arrayMap26)) >= (2985) {
											gopurs_runtime.ParForRanges(len(arr_go_arrayMap26), 2985, "map", func(__par_lo_246 int64, __par_hi_246 int64) int64 {
												for i_arrayMap26 := __par_lo_246; i_arrayMap26 < __par_hi_246; i_arrayMap26++ {
													v_arrayMap26 := (arr_go_arrayMap26)[i_arrayMap26]
													_ = v_arrayMap26
													_ = v_arrayMap26
													arrayIntrinsic_arg_249 := Get_Data_Show_showIntImpl()
													_ = arrayIntrinsic_arg_249
													arrayIntrinsic_arg_250 := (v_arrayMap26).V1
													_ = arrayIntrinsic_arg_250
													res_go_arrayMap26[i_arrayMap26] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap26).V0, func() []string {
														arr_val_arrayMap28 := arrayIntrinsic_arg_250
														_ = arr_val_arrayMap28
														arr_go_arrayMap28 := arr_val_arrayMap28
														_ = arr_go_arrayMap28
														res_go_arrayMap28 := make([]string, len(arr_go_arrayMap28))
														for i_arrayMap28, v_arrayMap28 := range arr_go_arrayMap28 {
															res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28)
														}
														return res_go_arrayMap28
													}()})
												}
												return 0
											})
										} else {
											for i_arrayMap26, v_arrayMap26 := range arr_go_arrayMap26 {
												_ = v_arrayMap26
												arrayIntrinsic_arg_247 := Get_Data_Show_showIntImpl()
												_ = arrayIntrinsic_arg_247
												arrayIntrinsic_arg_248 := (v_arrayMap26).V1
												_ = arrayIntrinsic_arg_248
												res_go_arrayMap26[i_arrayMap26] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap26).V0, func() []string {
													arr_val_arrayMap28 := arrayIntrinsic_arg_248
													_ = arr_val_arrayMap28
													arr_go_arrayMap28 := arr_val_arrayMap28
													_ = arr_go_arrayMap28
													res_go_arrayMap28 := make([]string, len(arr_go_arrayMap28))
													for i_arrayMap28, v_arrayMap28 := range arr_go_arrayMap28 {
														res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28)
													}
													return res_go_arrayMap28
												}()})
											}
										}
										return res_go_arrayMap26
									}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap26 := arrayIntrinsic_arg_252
										_ = arr_val_arrayMap26
										var res_go_arrayMap26 []string
										if arr_go_arrayMap26_i32, arr_go_arrayMap26_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap26); arr_go_arrayMap26_ok32 {
											res_go_arrayMap26 = make([]string, len(arr_go_arrayMap26_i32))
											for i_arrayMap26, v_arrayMap26_i32 := range arr_go_arrayMap26_i32 {
												v_arrayMap26 := int64(v_arrayMap26_i32)
												res_go_arrayMap26[i_arrayMap26] = Data_Show_ShowIntImpl(v_arrayMap26)
											}
										} else {
											if arr_go_arrayMap26_i64, arr_go_arrayMap26_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap26); arr_go_arrayMap26_ok64 {
												res_go_arrayMap26 = make([]string, len(arr_go_arrayMap26_i64))
												for i_arrayMap26, v_arrayMap26 := range arr_go_arrayMap26_i64 {
													res_go_arrayMap26[i_arrayMap26] = Data_Show_ShowIntImpl(v_arrayMap26)
												}
											} else {
												arr_go_arrayMap26_box := gopurs_runtime.ArrayValues(arr_val_arrayMap26)
												_ = arr_go_arrayMap26_box
												res_go_arrayMap26 = make([]string, len(arr_go_arrayMap26_box))
												for i_arrayMap26, v_arrayMap26_box := range arr_go_arrayMap26_box {
													v_arrayMap26 := v_arrayMap26_box.IntVal
													res_go_arrayMap26[i_arrayMap26] = Data_Show_ShowIntImpl(v_arrayMap26)
												}
											}
										}
										return res_go_arrayMap26
									}()))}, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V7.P_nested.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V7.P_nested.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V7.P_nested.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap27 := arrayIntrinsic_arg_254
										_ = arr_val_arrayMap27
										arr_go_arrayMap27 := gopurs_runtime.ArrayValues(arr_val_arrayMap27)
										_ = arr_go_arrayMap27
										res_go_arrayMap27 := make([]string, len(arr_go_arrayMap27))
										for i_arrayMap27, v_arrayMap27 := range arr_go_arrayMap27 {
											res_go_arrayMap27[i_arrayMap27] = Data_Show_ShowIntImpl(v_arrayMap27.IntVal)
										}
										return res_go_arrayMap27
									}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V7.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
										arr_val_arrayMap27 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
										_ = arr_val_arrayMap27
										arr_go_arrayMap27 := arr_val_arrayMap27
										res_go_arrayMap27 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap27))
										if (len(arr_go_arrayMap27)) >= (2985) {
											gopurs_runtime.ParForRanges(len(arr_go_arrayMap27), 2985, "map", func(__par_lo_255 int64, __par_hi_255 int64) int64 {
												for i_arrayMap27 := __par_lo_255; i_arrayMap27 < __par_hi_255; i_arrayMap27++ {
													v_arrayMap27 := (arr_go_arrayMap27)[i_arrayMap27]
													_ = v_arrayMap27
													_ = v_arrayMap27
													arrayIntrinsic_arg_258 := Get_Data_Show_showIntImpl()
													_ = arrayIntrinsic_arg_258
													arrayIntrinsic_arg_259 := (v_arrayMap27).V1
													_ = arrayIntrinsic_arg_259
													res_go_arrayMap27[i_arrayMap27] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap27).V0, func() []string {
														arr_val_arrayMap29 := arrayIntrinsic_arg_259
														_ = arr_val_arrayMap29
														arr_go_arrayMap29 := arr_val_arrayMap29
														_ = arr_go_arrayMap29
														res_go_arrayMap29 := make([]string, len(arr_go_arrayMap29))
														for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29 {
															res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29)
														}
														return res_go_arrayMap29
													}()})
												}
												return 0
											})
										} else {
											for i_arrayMap27, v_arrayMap27 := range arr_go_arrayMap27 {
												_ = v_arrayMap27
												arrayIntrinsic_arg_256 := Get_Data_Show_showIntImpl()
												_ = arrayIntrinsic_arg_256
												arrayIntrinsic_arg_257 := (v_arrayMap27).V1
												_ = arrayIntrinsic_arg_257
												res_go_arrayMap27[i_arrayMap27] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap27).V0, func() []string {
													arr_val_arrayMap29 := arrayIntrinsic_arg_257
													_ = arr_val_arrayMap29
													arr_go_arrayMap29 := arr_val_arrayMap29
													_ = arr_go_arrayMap29
													res_go_arrayMap29 := make([]string, len(arr_go_arrayMap29))
													for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29 {
														res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29)
													}
													return res_go_arrayMap29
												}()})
											}
										}
										return res_go_arrayMap27
									}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap27 := arrayIntrinsic_arg_261
										_ = arr_val_arrayMap27
										var res_go_arrayMap27 []string
										if arr_go_arrayMap27_i32, arr_go_arrayMap27_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap27); arr_go_arrayMap27_ok32 {
											res_go_arrayMap27 = make([]string, len(arr_go_arrayMap27_i32))
											for i_arrayMap27, v_arrayMap27_i32 := range arr_go_arrayMap27_i32 {
												v_arrayMap27 := int64(v_arrayMap27_i32)
												res_go_arrayMap27[i_arrayMap27] = Data_Show_ShowIntImpl(v_arrayMap27)
											}
										} else {
											if arr_go_arrayMap27_i64, arr_go_arrayMap27_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap27); arr_go_arrayMap27_ok64 {
												res_go_arrayMap27 = make([]string, len(arr_go_arrayMap27_i64))
												for i_arrayMap27, v_arrayMap27 := range arr_go_arrayMap27_i64 {
													res_go_arrayMap27[i_arrayMap27] = Data_Show_ShowIntImpl(v_arrayMap27)
												}
											} else {
												arr_go_arrayMap27_box := gopurs_runtime.ArrayValues(arr_val_arrayMap27)
												_ = arr_go_arrayMap27_box
												res_go_arrayMap27 = make([]string, len(arr_go_arrayMap27_box))
												for i_arrayMap27, v_arrayMap27_box := range arr_go_arrayMap27_box {
													v_arrayMap27 := v_arrayMap27_box.IntVal
													res_go_arrayMap27[i_arrayMap27] = Data_Show_ShowIntImpl(v_arrayMap27)
												}
											}
										}
										return res_go_arrayMap27
									}()))}}}))}
									goto end_branch_264
								case 2066233029:
									arrayIntrinsic_arg_262 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
									_ = arrayIntrinsic_arg_262
									arrayIntrinsic_arg_263 := func() [][][]int64 {
										arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
											arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_216.UnsafePtr).V0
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
										}())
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
									}()
									_ = arrayIntrinsic_arg_263
									__t264 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
										arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
											arr_val_arrayMap25 := arrayIntrinsic_arg_263
											_ = arr_val_arrayMap25
											arrayIntrinsic_callback_264 := arrayIntrinsic_arg_262
											arr_go_arrayMap25 := arr_val_arrayMap25
											_ = arr_go_arrayMap25
											res_go_arrayMap25 := make([]gopurs_runtime.Value, len(arr_go_arrayMap25))
											for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25 {
												res_go_arrayMap25[i_arrayMap25] = gopurs_runtime.Apply(arrayIntrinsic_callback_264, func() gopurs_runtime.Value {
													arr := v_arrayMap25
													boxed := make([]gopurs_runtime.Value, len(arr))
													for i, v := range arr {
														boxed[i] = gopurs_runtime.IntArray(v)
													}
													return gopurs_runtime.Array(boxed)
												}())
											}
											return res_go_arrayMap25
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
									goto end_branch_264
								}
							}
							{
								__t264 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
							}
						end_branch_264:
							__local_var_16_217 := __t264
							_ = __local_var_16_217
							var __t292 bool
							if __local_var_16_217.Type == 9 {
								switch __local_var_16_217.IntVal {
								case 3852365315:
									var __t_tag_265 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_265
									var __t_and_268 bool = false
									if __t_tag_265.Type == 9 && __t_tag_265.IntVal == 3852365315 {
										__local_var_46_266 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V0
										__local_var_47_267 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0
										__t_and_268 = ((__local_var_46_266.StrVal()) == (__local_var_47_267.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_3_8_209.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V1)).IntVal) != (0))
									}
									__t292 = __t_and_268
									goto end_branch_292
								case 769986722:
									var __t_tag_269 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_269
									__t292 = (__t_tag_269.Type == 9 && __t_tag_269.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0))
									goto end_branch_292
								case 2727978561:
									var __t_tag_270 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_270
									var __t_and_273 bool = false
									if __t_tag_270.Type == 9 && __t_tag_270.IntVal == 2727978561 {
										arrayEq_arg_271 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V0
										_ = arrayEq_arg_271
										arrayEq_arg_272 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0
										_ = arrayEq_arg_272
										__t_and_273 = func() bool {
											arrayEq_leftValue := arrayEq_arg_271
											arrayEq_rightValue := arrayEq_arg_272
											return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
											return true
										}()
									}
									__t292 = __t_and_273
									goto end_branch_292
								case 1830062304:
									var __t_tag_274 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_274
									__t292 = (__t_tag_274.Type == 9 && __t_tag_274.IntVal == 1830062304) && (Call_Main___gopurs_lifted_3(__local_var_10_211, __local_var_11_212, __local_var_12_213, __local_var_9_210, _dollar_cse_3_8_209, BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V0), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0)))
									goto end_branch_292
								case 3190619783:
									var __t_tag_275 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_275
									__t292 = (__t_tag_275.Type == 9 && __t_tag_275.IntVal == 3190619783) && (Call_Main___gopurs_lifted_3(__local_var_10_211, __local_var_11_212, __local_var_12_213, __local_var_9_210, _dollar_cse_3_8_209, BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V0.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0.P_nested)))
									goto end_branch_292
								case 108241190:
									var __t_tag_276 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_276
									var __t_and_289 bool = false
									if __t_tag_276.Type == 9 && __t_tag_276.IntVal == 108241190 {
										var __t_and_279 bool = false
										if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0) {
											__local_var_48_277 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V1
											__local_var_49_278 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V1
											__t_and_279 = (__local_var_48_277.StrVal()) == (__local_var_49_278.StrVal())
										}
										var __t_and_282 bool = false
										if __t_and_279 {
											arrayEq_arg_280 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V2
											_ = arrayEq_arg_280
											arrayEq_arg_281 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V2
											_ = arrayEq_arg_281
											__t_and_282 = func() bool {
												arrayEq_leftValue := arrayEq_arg_280
												arrayEq_rightValue := arrayEq_arg_281
												arrayEq_left_282 := arrayEq_leftValue
												_ = arrayEq_left_282
												arrayEq_right_282 := arrayEq_rightValue
												_ = arrayEq_right_282
												return gopurs_runtime.EqualIntArray(arrayEq_left_282, arrayEq_right_282)
												return true
											}()
										}
										var __t_and_285 bool = false
										if (__t_and_282) && ((gopurs_runtime.Apply2(_dollar_cse_3_8_209.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V3)).IntVal) != (0)) {
											arrayEq_arg_283 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V4
											_ = arrayEq_arg_283
											arrayEq_arg_284 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V4
											_ = arrayEq_arg_284
											__t_and_285 = func() bool {
												arrayEq_leftValue := arrayEq_arg_283
												arrayEq_rightValue := arrayEq_arg_284
												return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
												return true
											}()
										}
										var __t_and_288 bool = false
										if __t_and_285 {
											arrayEq_arg_286 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V5
											_ = arrayEq_arg_286
											arrayEq_arg_287 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V5
											_ = arrayEq_arg_287
											__t_and_288 = func() bool {
												arrayEq_leftValue := arrayEq_arg_286
												arrayEq_rightValue := arrayEq_arg_287
												if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
													return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
												} else {
													return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
												}
												return true
											}()
										}
										__t_and_289 = ((__t_and_288) && (Call_Main___gopurs_lifted_3(__local_var_10_211, __local_var_11_212, __local_var_12_213, __local_var_9_210, _dollar_cse_3_8_209, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V6), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_3(__local_var_10_211, __local_var_11_212, __local_var_12_213, __local_var_9_210, _dollar_cse_3_8_209, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V7.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V7.P_nested)))
									}
									__t292 = __t_and_289
									goto end_branch_292
								}
							}
							{
								var __t_and_291 bool = false
								if __local_var_16_217.Type == 9 && __local_var_16_217.IntVal == 2066233029 {
									var __t_tag_290 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_290
									__t_and_291 = (__t_tag_290.Type == 9 && __t_tag_290.IntVal == 2066233029) && ((gopurs_runtime.Apply2(_dollar_cse_46_14_215.V0, func() gopurs_runtime.Value {
										arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_217.UnsafePtr).V0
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
									}()).IntVal) != (0))
								}
								__t292 = __t_and_291
							}
						end_branch_292:
							__local_var_8_208 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M4", 8), gopurs_runtime.Bool(__t292))
							__local_var_9_293 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								_unused55_9_294 := gopurs_runtime.Apply(__local_var_8_208, gopurs_runtime.Value{})
								_ = _unused55_9_294
								var _dollar_cse_3_10_296 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_11()))
								_ = _dollar_cse_3_10_296
								__local_var_11_297 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_11 gopurs_runtime.Value, _dollar_y_12 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_10_296.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V1).IntVal) != (0)))
								})})))})
								_ = __local_var_11_297
								__local_var_12_298 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
								_ = __local_var_12_298
								__local_var_13_299 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
								_ = __local_var_13_299
								var __local_var_14_300 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_12()))
								_ = __local_var_14_300
								var _dollar_cse_46_16_302 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_10_296))}))))
								_ = _dollar_cse_46_16_302
								__local_var_17_303 := Get_Main_m5L()
								_ = __local_var_17_303
								var __t351 gopurs_runtime.Value
								if __local_var_17_303.Type == 9 {
									switch __local_var_17_303.IntVal {
									case 3852365315:
										arrayIntrinsic_arg_305 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_305
										arrayIntrinsic_arg_306 := gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V1)
										_ = arrayIntrinsic_arg_306
										__t351 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap28 := arrayIntrinsic_arg_306
											_ = arr_val_arrayMap28
											var res_go_arrayMap28 []string
											if arr_go_arrayMap28_i32, arr_go_arrayMap28_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap28); arr_go_arrayMap28_ok32 {
												res_go_arrayMap28 = make([]string, len(arr_go_arrayMap28_i32))
												for i_arrayMap28, v_arrayMap28_i32 := range arr_go_arrayMap28_i32 {
													v_arrayMap28 := int64(v_arrayMap28_i32)
													res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28)
												}
											} else {
												if arr_go_arrayMap28_i64, arr_go_arrayMap28_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap28); arr_go_arrayMap28_ok64 {
													res_go_arrayMap28 = make([]string, len(arr_go_arrayMap28_i64))
													for i_arrayMap28, v_arrayMap28 := range arr_go_arrayMap28_i64 {
														res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28)
													}
												} else {
													arr_go_arrayMap28_box := gopurs_runtime.ArrayValues(arr_val_arrayMap28)
													_ = arr_go_arrayMap28_box
													res_go_arrayMap28 = make([]string, len(arr_go_arrayMap28_box))
													for i_arrayMap28, v_arrayMap28_box := range arr_go_arrayMap28_box {
														v_arrayMap28 := v_arrayMap28_box.IntVal
														res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28)
													}
												}
											}
											return res_go_arrayMap28
										}()))}))}
										goto end_branch_351
									case 769986722:
										__t351 = __local_var_17_303
										goto end_branch_351
									case 2727978561:
										arrayIntrinsic_arg_307 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_307
										arrayIntrinsic_arg_308 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0
										_ = arrayIntrinsic_arg_308
										__t351 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap28 := arrayIntrinsic_arg_308
											_ = arr_val_arrayMap28
											arr_go_arrayMap28 := gopurs_runtime.ArrayValues(arr_val_arrayMap28)
											_ = arr_go_arrayMap28
											res_go_arrayMap28 := make([]string, len(arr_go_arrayMap28))
											for i_arrayMap28, v_arrayMap28 := range arr_go_arrayMap28 {
												res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28.IntVal)
											}
											return res_go_arrayMap28
										}())}))}
										goto end_branch_351
									case 1830062304:
										arrayIntrinsic_arg_309 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_309
										arrayIntrinsic_arg_310 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_fa
										_ = arrayIntrinsic_arg_310
										arrayIntrinsic_arg_316 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_316
										arrayIntrinsic_arg_317 := gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_zArrayA)
										_ = arrayIntrinsic_arg_317
										__t351 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_a.IntVal)), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_arrayIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_empty, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap29 := arrayIntrinsic_arg_310
											_ = arr_val_arrayMap29
											arr_go_arrayMap29 := gopurs_runtime.ArrayValues(arr_val_arrayMap29)
											_ = arr_go_arrayMap29
											res_go_arrayMap29 := make([]string, len(arr_go_arrayMap29))
											for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29 {
												res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29.IntVal)
											}
											return res_go_arrayMap29
										}()), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
											arr_val_arrayMap29 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
											_ = arr_val_arrayMap29
											arr_go_arrayMap29 := arr_val_arrayMap29
											res_go_arrayMap29 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap29))
											if (len(arr_go_arrayMap29)) >= (2985) {
												gopurs_runtime.ParForRanges(len(arr_go_arrayMap29), 2985, "map", func(__par_lo_311 int64, __par_hi_311 int64) int64 {
													for i_arrayMap29 := __par_lo_311; i_arrayMap29 < __par_hi_311; i_arrayMap29++ {
														v_arrayMap29 := (arr_go_arrayMap29)[i_arrayMap29]
														_ = v_arrayMap29
														_ = v_arrayMap29
														arrayIntrinsic_arg_314 := Get_Data_Show_showIntImpl()
														_ = arrayIntrinsic_arg_314
														arrayIntrinsic_arg_315 := (v_arrayMap29).V1
														_ = arrayIntrinsic_arg_315
														res_go_arrayMap29[i_arrayMap29] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap29).V0, func() []string {
															arr_val_arrayMap31 := arrayIntrinsic_arg_315
															_ = arr_val_arrayMap31
															arr_go_arrayMap31 := arr_val_arrayMap31
															_ = arr_go_arrayMap31
															res_go_arrayMap31 := make([]string, len(arr_go_arrayMap31))
															for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31 {
																res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31)
															}
															return res_go_arrayMap31
														}()})
													}
													return 0
												})
											} else {
												for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29 {
													_ = v_arrayMap29
													arrayIntrinsic_arg_312 := Get_Data_Show_showIntImpl()
													_ = arrayIntrinsic_arg_312
													arrayIntrinsic_arg_313 := (v_arrayMap29).V1
													_ = arrayIntrinsic_arg_313
													res_go_arrayMap29[i_arrayMap29] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap29).V0, func() []string {
														arr_val_arrayMap31 := arrayIntrinsic_arg_313
														_ = arr_val_arrayMap31
														arr_go_arrayMap31 := arr_val_arrayMap31
														_ = arr_go_arrayMap31
														res_go_arrayMap31 := make([]string, len(arr_go_arrayMap31))
														for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31 {
															res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31)
														}
														return res_go_arrayMap31
													}()})
												}
											}
											return res_go_arrayMap29
										}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap29 := arrayIntrinsic_arg_317
											_ = arr_val_arrayMap29
											var res_go_arrayMap29 []string
											if arr_go_arrayMap29_i32, arr_go_arrayMap29_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap29); arr_go_arrayMap29_ok32 {
												res_go_arrayMap29 = make([]string, len(arr_go_arrayMap29_i32))
												for i_arrayMap29, v_arrayMap29_i32 := range arr_go_arrayMap29_i32 {
													v_arrayMap29 := int64(v_arrayMap29_i32)
													res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29)
												}
											} else {
												if arr_go_arrayMap29_i64, arr_go_arrayMap29_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap29); arr_go_arrayMap29_ok64 {
													res_go_arrayMap29 = make([]string, len(arr_go_arrayMap29_i64))
													for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29_i64 {
														res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29)
													}
												} else {
													arr_go_arrayMap29_box := gopurs_runtime.ArrayValues(arr_val_arrayMap29)
													_ = arr_go_arrayMap29_box
													res_go_arrayMap29 = make([]string, len(arr_go_arrayMap29_box))
													for i_arrayMap29, v_arrayMap29_box := range arr_go_arrayMap29_box {
														v_arrayMap29 := v_arrayMap29_box.IntVal
														res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29)
													}
												}
											}
											return res_go_arrayMap29
										}()))}}))}
										goto end_branch_351
									case 3190619783:
										arrayIntrinsic_arg_318 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_318
										arrayIntrinsic_arg_319 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_nested.P_fa
										_ = arrayIntrinsic_arg_319
										arrayIntrinsic_arg_325 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_325
										arrayIntrinsic_arg_326 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_nested.P_zArrayA)
										_ = arrayIntrinsic_arg_326
										__t351 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_nested.P_a.IntVal)), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_nested.P_arrayIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_nested.P_empty, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap30 := arrayIntrinsic_arg_319
											_ = arr_val_arrayMap30
											arr_go_arrayMap30 := gopurs_runtime.ArrayValues(arr_val_arrayMap30)
											_ = arr_go_arrayMap30
											res_go_arrayMap30 := make([]string, len(arr_go_arrayMap30))
											for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
												res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30.IntVal)
											}
											return res_go_arrayMap30
										}()), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
											arr_val_arrayMap30 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
											_ = arr_val_arrayMap30
											arr_go_arrayMap30 := arr_val_arrayMap30
											res_go_arrayMap30 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap30))
											if (len(arr_go_arrayMap30)) >= (2985) {
												gopurs_runtime.ParForRanges(len(arr_go_arrayMap30), 2985, "map", func(__par_lo_320 int64, __par_hi_320 int64) int64 {
													for i_arrayMap30 := __par_lo_320; i_arrayMap30 < __par_hi_320; i_arrayMap30++ {
														v_arrayMap30 := (arr_go_arrayMap30)[i_arrayMap30]
														_ = v_arrayMap30
														_ = v_arrayMap30
														arrayIntrinsic_arg_323 := Get_Data_Show_showIntImpl()
														_ = arrayIntrinsic_arg_323
														arrayIntrinsic_arg_324 := (v_arrayMap30).V1
														_ = arrayIntrinsic_arg_324
														res_go_arrayMap30[i_arrayMap30] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap30).V0, func() []string {
															arr_val_arrayMap32 := arrayIntrinsic_arg_324
															_ = arr_val_arrayMap32
															arr_go_arrayMap32 := arr_val_arrayMap32
															_ = arr_go_arrayMap32
															res_go_arrayMap32 := make([]string, len(arr_go_arrayMap32))
															for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32 {
																res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32)
															}
															return res_go_arrayMap32
														}()})
													}
													return 0
												})
											} else {
												for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
													_ = v_arrayMap30
													arrayIntrinsic_arg_321 := Get_Data_Show_showIntImpl()
													_ = arrayIntrinsic_arg_321
													arrayIntrinsic_arg_322 := (v_arrayMap30).V1
													_ = arrayIntrinsic_arg_322
													res_go_arrayMap30[i_arrayMap30] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap30).V0, func() []string {
														arr_val_arrayMap32 := arrayIntrinsic_arg_322
														_ = arr_val_arrayMap32
														arr_go_arrayMap32 := arr_val_arrayMap32
														_ = arr_go_arrayMap32
														res_go_arrayMap32 := make([]string, len(arr_go_arrayMap32))
														for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32 {
															res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32)
														}
														return res_go_arrayMap32
													}()})
												}
											}
											return res_go_arrayMap30
										}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap30 := arrayIntrinsic_arg_326
											_ = arr_val_arrayMap30
											var res_go_arrayMap30 []string
											if arr_go_arrayMap30_i32, arr_go_arrayMap30_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap30); arr_go_arrayMap30_ok32 {
												res_go_arrayMap30 = make([]string, len(arr_go_arrayMap30_i32))
												for i_arrayMap30, v_arrayMap30_i32 := range arr_go_arrayMap30_i32 {
													v_arrayMap30 := int64(v_arrayMap30_i32)
													res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30)
												}
											} else {
												if arr_go_arrayMap30_i64, arr_go_arrayMap30_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap30); arr_go_arrayMap30_ok64 {
													res_go_arrayMap30 = make([]string, len(arr_go_arrayMap30_i64))
													for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30_i64 {
														res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30)
													}
												} else {
													arr_go_arrayMap30_box := gopurs_runtime.ArrayValues(arr_val_arrayMap30)
													_ = arr_go_arrayMap30_box
													res_go_arrayMap30 = make([]string, len(arr_go_arrayMap30_box))
													for i_arrayMap30, v_arrayMap30_box := range arr_go_arrayMap30_box {
														v_arrayMap30 := v_arrayMap30_box.IntVal
														res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30)
													}
												}
											}
											return res_go_arrayMap30
										}()))}}}))}
										goto end_branch_351
									case 108241190:
										arrayIntrinsic_arg_327 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_327
										arrayIntrinsic_arg_328 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V3)
										_ = arrayIntrinsic_arg_328
										arrayIntrinsic_arg_329 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_329
										arrayIntrinsic_arg_330 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V4
										_ = arrayIntrinsic_arg_330
										arrayIntrinsic_arg_331 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_331
										arrayIntrinsic_arg_332 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V6.P_fa
										_ = arrayIntrinsic_arg_332
										arrayIntrinsic_arg_338 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_338
										arrayIntrinsic_arg_339 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V6.P_zArrayA)
										_ = arrayIntrinsic_arg_339
										arrayIntrinsic_arg_340 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_340
										arrayIntrinsic_arg_341 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V7.P_nested.P_fa
										_ = arrayIntrinsic_arg_341
										arrayIntrinsic_arg_347 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_347
										arrayIntrinsic_arg_348 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V7.P_nested.P_zArrayA)
										_ = arrayIntrinsic_arg_348
										__t351 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap28 := arrayIntrinsic_arg_328
											_ = arr_val_arrayMap28
											var res_go_arrayMap28 []string
											if arr_go_arrayMap28_i32, arr_go_arrayMap28_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap28); arr_go_arrayMap28_ok32 {
												res_go_arrayMap28 = make([]string, len(arr_go_arrayMap28_i32))
												for i_arrayMap28, v_arrayMap28_i32 := range arr_go_arrayMap28_i32 {
													v_arrayMap28 := int64(v_arrayMap28_i32)
													res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28)
												}
											} else {
												if arr_go_arrayMap28_i64, arr_go_arrayMap28_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap28); arr_go_arrayMap28_ok64 {
													res_go_arrayMap28 = make([]string, len(arr_go_arrayMap28_i64))
													for i_arrayMap28, v_arrayMap28 := range arr_go_arrayMap28_i64 {
														res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28)
													}
												} else {
													arr_go_arrayMap28_box := gopurs_runtime.ArrayValues(arr_val_arrayMap28)
													_ = arr_go_arrayMap28_box
													res_go_arrayMap28 = make([]string, len(arr_go_arrayMap28_box))
													for i_arrayMap28, v_arrayMap28_box := range arr_go_arrayMap28_box {
														v_arrayMap28 := v_arrayMap28_box.IntVal
														res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28)
													}
												}
											}
											return res_go_arrayMap28
										}())), gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap28 := arrayIntrinsic_arg_330
											_ = arr_val_arrayMap28
											arr_go_arrayMap28 := gopurs_runtime.ArrayValues(arr_val_arrayMap28)
											_ = arr_go_arrayMap28
											res_go_arrayMap28 := make([]string, len(arr_go_arrayMap28))
											for i_arrayMap28, v_arrayMap28 := range arr_go_arrayMap28 {
												res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28.IntVal)
											}
											return res_go_arrayMap28
										}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V5, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V6.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V6.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V6.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap29 := arrayIntrinsic_arg_332
											_ = arr_val_arrayMap29
											arr_go_arrayMap29 := gopurs_runtime.ArrayValues(arr_val_arrayMap29)
											_ = arr_go_arrayMap29
											res_go_arrayMap29 := make([]string, len(arr_go_arrayMap29))
											for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29 {
												res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29.IntVal)
											}
											return res_go_arrayMap29
										}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V6.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
											arr_val_arrayMap29 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
											_ = arr_val_arrayMap29
											arr_go_arrayMap29 := arr_val_arrayMap29
											res_go_arrayMap29 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap29))
											if (len(arr_go_arrayMap29)) >= (2985) {
												gopurs_runtime.ParForRanges(len(arr_go_arrayMap29), 2985, "map", func(__par_lo_333 int64, __par_hi_333 int64) int64 {
													for i_arrayMap29 := __par_lo_333; i_arrayMap29 < __par_hi_333; i_arrayMap29++ {
														v_arrayMap29 := (arr_go_arrayMap29)[i_arrayMap29]
														_ = v_arrayMap29
														_ = v_arrayMap29
														arrayIntrinsic_arg_336 := Get_Data_Show_showIntImpl()
														_ = arrayIntrinsic_arg_336
														arrayIntrinsic_arg_337 := (v_arrayMap29).V1
														_ = arrayIntrinsic_arg_337
														res_go_arrayMap29[i_arrayMap29] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap29).V0, func() []string {
															arr_val_arrayMap31 := arrayIntrinsic_arg_337
															_ = arr_val_arrayMap31
															arr_go_arrayMap31 := arr_val_arrayMap31
															_ = arr_go_arrayMap31
															res_go_arrayMap31 := make([]string, len(arr_go_arrayMap31))
															for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31 {
																res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31)
															}
															return res_go_arrayMap31
														}()})
													}
													return 0
												})
											} else {
												for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29 {
													_ = v_arrayMap29
													arrayIntrinsic_arg_334 := Get_Data_Show_showIntImpl()
													_ = arrayIntrinsic_arg_334
													arrayIntrinsic_arg_335 := (v_arrayMap29).V1
													_ = arrayIntrinsic_arg_335
													res_go_arrayMap29[i_arrayMap29] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap29).V0, func() []string {
														arr_val_arrayMap31 := arrayIntrinsic_arg_335
														_ = arr_val_arrayMap31
														arr_go_arrayMap31 := arr_val_arrayMap31
														_ = arr_go_arrayMap31
														res_go_arrayMap31 := make([]string, len(arr_go_arrayMap31))
														for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31 {
															res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31)
														}
														return res_go_arrayMap31
													}()})
												}
											}
											return res_go_arrayMap29
										}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap29 := arrayIntrinsic_arg_339
											_ = arr_val_arrayMap29
											var res_go_arrayMap29 []string
											if arr_go_arrayMap29_i32, arr_go_arrayMap29_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap29); arr_go_arrayMap29_ok32 {
												res_go_arrayMap29 = make([]string, len(arr_go_arrayMap29_i32))
												for i_arrayMap29, v_arrayMap29_i32 := range arr_go_arrayMap29_i32 {
													v_arrayMap29 := int64(v_arrayMap29_i32)
													res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29)
												}
											} else {
												if arr_go_arrayMap29_i64, arr_go_arrayMap29_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap29); arr_go_arrayMap29_ok64 {
													res_go_arrayMap29 = make([]string, len(arr_go_arrayMap29_i64))
													for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29_i64 {
														res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29)
													}
												} else {
													arr_go_arrayMap29_box := gopurs_runtime.ArrayValues(arr_val_arrayMap29)
													_ = arr_go_arrayMap29_box
													res_go_arrayMap29 = make([]string, len(arr_go_arrayMap29_box))
													for i_arrayMap29, v_arrayMap29_box := range arr_go_arrayMap29_box {
														v_arrayMap29 := v_arrayMap29_box.IntVal
														res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29)
													}
												}
											}
											return res_go_arrayMap29
										}()))}, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V7.P_nested.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V7.P_nested.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V7.P_nested.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap30 := arrayIntrinsic_arg_341
											_ = arr_val_arrayMap30
											arr_go_arrayMap30 := gopurs_runtime.ArrayValues(arr_val_arrayMap30)
											_ = arr_go_arrayMap30
											res_go_arrayMap30 := make([]string, len(arr_go_arrayMap30))
											for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
												res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30.IntVal)
											}
											return res_go_arrayMap30
										}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V7.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
											arr_val_arrayMap30 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
											_ = arr_val_arrayMap30
											arr_go_arrayMap30 := arr_val_arrayMap30
											res_go_arrayMap30 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap30))
											if (len(arr_go_arrayMap30)) >= (2985) {
												gopurs_runtime.ParForRanges(len(arr_go_arrayMap30), 2985, "map", func(__par_lo_342 int64, __par_hi_342 int64) int64 {
													for i_arrayMap30 := __par_lo_342; i_arrayMap30 < __par_hi_342; i_arrayMap30++ {
														v_arrayMap30 := (arr_go_arrayMap30)[i_arrayMap30]
														_ = v_arrayMap30
														_ = v_arrayMap30
														arrayIntrinsic_arg_345 := Get_Data_Show_showIntImpl()
														_ = arrayIntrinsic_arg_345
														arrayIntrinsic_arg_346 := (v_arrayMap30).V1
														_ = arrayIntrinsic_arg_346
														res_go_arrayMap30[i_arrayMap30] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap30).V0, func() []string {
															arr_val_arrayMap32 := arrayIntrinsic_arg_346
															_ = arr_val_arrayMap32
															arr_go_arrayMap32 := arr_val_arrayMap32
															_ = arr_go_arrayMap32
															res_go_arrayMap32 := make([]string, len(arr_go_arrayMap32))
															for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32 {
																res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32)
															}
															return res_go_arrayMap32
														}()})
													}
													return 0
												})
											} else {
												for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
													_ = v_arrayMap30
													arrayIntrinsic_arg_343 := Get_Data_Show_showIntImpl()
													_ = arrayIntrinsic_arg_343
													arrayIntrinsic_arg_344 := (v_arrayMap30).V1
													_ = arrayIntrinsic_arg_344
													res_go_arrayMap30[i_arrayMap30] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap30).V0, func() []string {
														arr_val_arrayMap32 := arrayIntrinsic_arg_344
														_ = arr_val_arrayMap32
														arr_go_arrayMap32 := arr_val_arrayMap32
														_ = arr_go_arrayMap32
														res_go_arrayMap32 := make([]string, len(arr_go_arrayMap32))
														for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32 {
															res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32)
														}
														return res_go_arrayMap32
													}()})
												}
											}
											return res_go_arrayMap30
										}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap30 := arrayIntrinsic_arg_348
											_ = arr_val_arrayMap30
											var res_go_arrayMap30 []string
											if arr_go_arrayMap30_i32, arr_go_arrayMap30_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap30); arr_go_arrayMap30_ok32 {
												res_go_arrayMap30 = make([]string, len(arr_go_arrayMap30_i32))
												for i_arrayMap30, v_arrayMap30_i32 := range arr_go_arrayMap30_i32 {
													v_arrayMap30 := int64(v_arrayMap30_i32)
													res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30)
												}
											} else {
												if arr_go_arrayMap30_i64, arr_go_arrayMap30_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap30); arr_go_arrayMap30_ok64 {
													res_go_arrayMap30 = make([]string, len(arr_go_arrayMap30_i64))
													for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30_i64 {
														res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30)
													}
												} else {
													arr_go_arrayMap30_box := gopurs_runtime.ArrayValues(arr_val_arrayMap30)
													_ = arr_go_arrayMap30_box
													res_go_arrayMap30 = make([]string, len(arr_go_arrayMap30_box))
													for i_arrayMap30, v_arrayMap30_box := range arr_go_arrayMap30_box {
														v_arrayMap30 := v_arrayMap30_box.IntVal
														res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30)
													}
												}
											}
											return res_go_arrayMap30
										}()))}}}))}
										goto end_branch_351
									case 2066233029:
										arrayIntrinsic_arg_349 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
										_ = arrayIntrinsic_arg_349
										arrayIntrinsic_arg_350 := func() [][][]int64 {
											arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
												arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_303.UnsafePtr).V0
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
											}())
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
										}()
										_ = arrayIntrinsic_arg_350
										__t351 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
											arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
												arr_val_arrayMap28 := arrayIntrinsic_arg_350
												_ = arr_val_arrayMap28
												arrayIntrinsic_callback_351 := arrayIntrinsic_arg_349
												arr_go_arrayMap28 := arr_val_arrayMap28
												_ = arr_go_arrayMap28
												res_go_arrayMap28 := make([]gopurs_runtime.Value, len(arr_go_arrayMap28))
												for i_arrayMap28, v_arrayMap28 := range arr_go_arrayMap28 {
													res_go_arrayMap28[i_arrayMap28] = gopurs_runtime.Apply(arrayIntrinsic_callback_351, func() gopurs_runtime.Value {
														arr := v_arrayMap28
														boxed := make([]gopurs_runtime.Value, len(arr))
														for i, v := range arr {
															boxed[i] = gopurs_runtime.IntArray(v)
														}
														return gopurs_runtime.Array(boxed)
													}())
												}
												return res_go_arrayMap28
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
										goto end_branch_351
									}
								}
								{
									__t351 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
								}
							end_branch_351:
								__local_var_18_304 := __t351
								_ = __local_var_18_304
								var __t379 bool
								if __local_var_18_304.Type == 9 {
									switch __local_var_18_304.IntVal {
									case 3852365315:
										var __t_tag_352 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_352
										var __t_and_355 bool = false
										if __t_tag_352.Type == 9 && __t_tag_352.IntVal == 3852365315 {
											__local_var_51_353 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V0
											__local_var_52_354 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0
											__t_and_355 = ((__local_var_51_353.StrVal()) == (__local_var_52_354.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_3_10_296.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V1)).IntVal) != (0))
										}
										__t379 = __t_and_355
										goto end_branch_379
									case 769986722:
										var __t_tag_356 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_356
										__t379 = (__t_tag_356.Type == 9 && __t_tag_356.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0))
										goto end_branch_379
									case 2727978561:
										var __t_tag_357 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_357
										var __t_and_360 bool = false
										if __t_tag_357.Type == 9 && __t_tag_357.IntVal == 2727978561 {
											arrayEq_arg_358 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V0
											_ = arrayEq_arg_358
											arrayEq_arg_359 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0
											_ = arrayEq_arg_359
											__t_and_360 = func() bool {
												arrayEq_leftValue := arrayEq_arg_358
												arrayEq_rightValue := arrayEq_arg_359
												return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
												return true
											}()
										}
										__t379 = __t_and_360
										goto end_branch_379
									case 1830062304:
										var __t_tag_361 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_361
										__t379 = (__t_tag_361.Type == 9 && __t_tag_361.IntVal == 1830062304) && (Call_Main___gopurs_lifted_4(__local_var_11_297, __local_var_12_298, __local_var_13_299, __local_var_14_300, _dollar_cse_3_10_296, BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V0), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0)))
										goto end_branch_379
									case 3190619783:
										var __t_tag_362 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_362
										__t379 = (__t_tag_362.Type == 9 && __t_tag_362.IntVal == 3190619783) && (Call_Main___gopurs_lifted_4(__local_var_11_297, __local_var_12_298, __local_var_13_299, __local_var_14_300, _dollar_cse_3_10_296, BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V0.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0.P_nested)))
										goto end_branch_379
									case 108241190:
										var __t_tag_363 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_363
										var __t_and_376 bool = false
										if __t_tag_363.Type == 9 && __t_tag_363.IntVal == 108241190 {
											var __t_and_366 bool = false
											if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0) {
												__local_var_53_364 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V1
												__local_var_54_365 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V1
												__t_and_366 = (__local_var_53_364.StrVal()) == (__local_var_54_365.StrVal())
											}
											var __t_and_369 bool = false
											if __t_and_366 {
												arrayEq_arg_367 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V2
												_ = arrayEq_arg_367
												arrayEq_arg_368 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V2
												_ = arrayEq_arg_368
												__t_and_369 = func() bool {
													arrayEq_leftValue := arrayEq_arg_367
													arrayEq_rightValue := arrayEq_arg_368
													arrayEq_left_369 := arrayEq_leftValue
													_ = arrayEq_left_369
													arrayEq_right_369 := arrayEq_rightValue
													_ = arrayEq_right_369
													return gopurs_runtime.EqualIntArray(arrayEq_left_369, arrayEq_right_369)
													return true
												}()
											}
											var __t_and_372 bool = false
											if (__t_and_369) && ((gopurs_runtime.Apply2(_dollar_cse_3_10_296.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V3)).IntVal) != (0)) {
												arrayEq_arg_370 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V4
												_ = arrayEq_arg_370
												arrayEq_arg_371 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V4
												_ = arrayEq_arg_371
												__t_and_372 = func() bool {
													arrayEq_leftValue := arrayEq_arg_370
													arrayEq_rightValue := arrayEq_arg_371
													return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
													return true
												}()
											}
											var __t_and_375 bool = false
											if __t_and_372 {
												arrayEq_arg_373 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V5
												_ = arrayEq_arg_373
												arrayEq_arg_374 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V5
												_ = arrayEq_arg_374
												__t_and_375 = func() bool {
													arrayEq_leftValue := arrayEq_arg_373
													arrayEq_rightValue := arrayEq_arg_374
													if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
														return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
													} else {
														return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
													}
													return true
												}()
											}
											__t_and_376 = ((__t_and_375) && (Call_Main___gopurs_lifted_4(__local_var_11_297, __local_var_12_298, __local_var_13_299, __local_var_14_300, _dollar_cse_3_10_296, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V6), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_4(__local_var_11_297, __local_var_12_298, __local_var_13_299, __local_var_14_300, _dollar_cse_3_10_296, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V7.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V7.P_nested)))
										}
										__t379 = __t_and_376
										goto end_branch_379
									}
								}
								{
									var __t_and_378 bool = false
									if __local_var_18_304.Type == 9 && __local_var_18_304.IntVal == 2066233029 {
										var __t_tag_377 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_377
										__t_and_378 = (__t_tag_377.Type == 9 && __t_tag_377.IntVal == 2066233029) && ((gopurs_runtime.Apply2(_dollar_cse_46_16_302.V0, func() gopurs_runtime.Value {
											arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_304.UnsafePtr).V0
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
										}()).IntVal) != (0))
									}
									__t379 = __t_and_378
								}
							end_branch_379:
								__local_var_10_295 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M5", 8), gopurs_runtime.Bool(__t379))
								__local_var_11_380 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									_unused66_11_381 := gopurs_runtime.Apply(__local_var_10_295, gopurs_runtime.Value{})
									_ = _unused66_11_381
									__ffi_effect_arg_383 := "map - M6"
									_ = __ffi_effect_arg_383
									var _dollar_cse_3_12_384 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_13()))
									_ = _dollar_cse_3_12_384
									__local_var_13_385 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_13 gopurs_runtime.Value, _dollar_y_14 gopurs_runtime.Value) gopurs_runtime.Value {
										return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_12_384.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V1).IntVal) != (0)))
									})})))})
									_ = __local_var_13_385
									__local_var_14_386 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
									_ = __local_var_14_386
									__local_var_15_387 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
									_ = __local_var_15_387
									var __local_var_16_388 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_14()))
									_ = __local_var_16_388
									var _dollar_cse_46_18_390 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_12_384))}))))
									_ = _dollar_cse_46_18_390
									__local_var_19_391 := Get_Main_m6L()
									_ = __local_var_19_391
									var __t439 gopurs_runtime.Value
									if __local_var_19_391.Type == 9 {
										switch __local_var_19_391.IntVal {
										case 3852365315:
											arrayIntrinsic_arg_393 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_393
											arrayIntrinsic_arg_394 := gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V1)
											_ = arrayIntrinsic_arg_394
											__t439 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap30 := arrayIntrinsic_arg_394
												_ = arr_val_arrayMap30
												var res_go_arrayMap30 []string
												if arr_go_arrayMap30_i32, arr_go_arrayMap30_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap30); arr_go_arrayMap30_ok32 {
													res_go_arrayMap30 = make([]string, len(arr_go_arrayMap30_i32))
													for i_arrayMap30, v_arrayMap30_i32 := range arr_go_arrayMap30_i32 {
														v_arrayMap30 := int64(v_arrayMap30_i32)
														res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30)
													}
												} else {
													if arr_go_arrayMap30_i64, arr_go_arrayMap30_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap30); arr_go_arrayMap30_ok64 {
														res_go_arrayMap30 = make([]string, len(arr_go_arrayMap30_i64))
														for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30_i64 {
															res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30)
														}
													} else {
														arr_go_arrayMap30_box := gopurs_runtime.ArrayValues(arr_val_arrayMap30)
														_ = arr_go_arrayMap30_box
														res_go_arrayMap30 = make([]string, len(arr_go_arrayMap30_box))
														for i_arrayMap30, v_arrayMap30_box := range arr_go_arrayMap30_box {
															v_arrayMap30 := v_arrayMap30_box.IntVal
															res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30)
														}
													}
												}
												return res_go_arrayMap30
											}()))}))}
											goto end_branch_439
										case 769986722:
											__t439 = __local_var_19_391
											goto end_branch_439
										case 2727978561:
											arrayIntrinsic_arg_395 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_395
											arrayIntrinsic_arg_396 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0
											_ = arrayIntrinsic_arg_396
											__t439 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap30 := arrayIntrinsic_arg_396
												_ = arr_val_arrayMap30
												arr_go_arrayMap30 := gopurs_runtime.ArrayValues(arr_val_arrayMap30)
												_ = arr_go_arrayMap30
												res_go_arrayMap30 := make([]string, len(arr_go_arrayMap30))
												for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
													res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30.IntVal)
												}
												return res_go_arrayMap30
											}())}))}
											goto end_branch_439
										case 1830062304:
											arrayIntrinsic_arg_397 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_397
											arrayIntrinsic_arg_398 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_fa
											_ = arrayIntrinsic_arg_398
											arrayIntrinsic_arg_404 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_404
											arrayIntrinsic_arg_405 := gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_zArrayA)
											_ = arrayIntrinsic_arg_405
											__t439 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_a.IntVal)), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_arrayIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_empty, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap31 := arrayIntrinsic_arg_398
												_ = arr_val_arrayMap31
												arr_go_arrayMap31 := gopurs_runtime.ArrayValues(arr_val_arrayMap31)
												_ = arr_go_arrayMap31
												res_go_arrayMap31 := make([]string, len(arr_go_arrayMap31))
												for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31 {
													res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31.IntVal)
												}
												return res_go_arrayMap31
											}()), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
												arr_val_arrayMap31 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
												_ = arr_val_arrayMap31
												arr_go_arrayMap31 := arr_val_arrayMap31
												res_go_arrayMap31 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap31))
												if (len(arr_go_arrayMap31)) >= (2985) {
													gopurs_runtime.ParForRanges(len(arr_go_arrayMap31), 2985, "map", func(__par_lo_399 int64, __par_hi_399 int64) int64 {
														for i_arrayMap31 := __par_lo_399; i_arrayMap31 < __par_hi_399; i_arrayMap31++ {
															v_arrayMap31 := (arr_go_arrayMap31)[i_arrayMap31]
															_ = v_arrayMap31
															_ = v_arrayMap31
															arrayIntrinsic_arg_402 := Get_Data_Show_showIntImpl()
															_ = arrayIntrinsic_arg_402
															arrayIntrinsic_arg_403 := (v_arrayMap31).V1
															_ = arrayIntrinsic_arg_403
															res_go_arrayMap31[i_arrayMap31] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap31).V0, func() []string {
																arr_val_arrayMap33 := arrayIntrinsic_arg_403
																_ = arr_val_arrayMap33
																arr_go_arrayMap33 := arr_val_arrayMap33
																_ = arr_go_arrayMap33
																res_go_arrayMap33 := make([]string, len(arr_go_arrayMap33))
																for i_arrayMap33, v_arrayMap33 := range arr_go_arrayMap33 {
																	res_go_arrayMap33[i_arrayMap33] = Data_Show_ShowIntImpl(v_arrayMap33)
																}
																return res_go_arrayMap33
															}()})
														}
														return 0
													})
												} else {
													for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31 {
														_ = v_arrayMap31
														arrayIntrinsic_arg_400 := Get_Data_Show_showIntImpl()
														_ = arrayIntrinsic_arg_400
														arrayIntrinsic_arg_401 := (v_arrayMap31).V1
														_ = arrayIntrinsic_arg_401
														res_go_arrayMap31[i_arrayMap31] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap31).V0, func() []string {
															arr_val_arrayMap33 := arrayIntrinsic_arg_401
															_ = arr_val_arrayMap33
															arr_go_arrayMap33 := arr_val_arrayMap33
															_ = arr_go_arrayMap33
															res_go_arrayMap33 := make([]string, len(arr_go_arrayMap33))
															for i_arrayMap33, v_arrayMap33 := range arr_go_arrayMap33 {
																res_go_arrayMap33[i_arrayMap33] = Data_Show_ShowIntImpl(v_arrayMap33)
															}
															return res_go_arrayMap33
														}()})
													}
												}
												return res_go_arrayMap31
											}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap31 := arrayIntrinsic_arg_405
												_ = arr_val_arrayMap31
												var res_go_arrayMap31 []string
												if arr_go_arrayMap31_i32, arr_go_arrayMap31_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap31); arr_go_arrayMap31_ok32 {
													res_go_arrayMap31 = make([]string, len(arr_go_arrayMap31_i32))
													for i_arrayMap31, v_arrayMap31_i32 := range arr_go_arrayMap31_i32 {
														v_arrayMap31 := int64(v_arrayMap31_i32)
														res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31)
													}
												} else {
													if arr_go_arrayMap31_i64, arr_go_arrayMap31_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap31); arr_go_arrayMap31_ok64 {
														res_go_arrayMap31 = make([]string, len(arr_go_arrayMap31_i64))
														for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31_i64 {
															res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31)
														}
													} else {
														arr_go_arrayMap31_box := gopurs_runtime.ArrayValues(arr_val_arrayMap31)
														_ = arr_go_arrayMap31_box
														res_go_arrayMap31 = make([]string, len(arr_go_arrayMap31_box))
														for i_arrayMap31, v_arrayMap31_box := range arr_go_arrayMap31_box {
															v_arrayMap31 := v_arrayMap31_box.IntVal
															res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31)
														}
													}
												}
												return res_go_arrayMap31
											}()))}}))}
											goto end_branch_439
										case 3190619783:
											arrayIntrinsic_arg_406 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_406
											arrayIntrinsic_arg_407 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_nested.P_fa
											_ = arrayIntrinsic_arg_407
											arrayIntrinsic_arg_413 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_413
											arrayIntrinsic_arg_414 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_nested.P_zArrayA)
											_ = arrayIntrinsic_arg_414
											__t439 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_nested.P_a.IntVal)), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_nested.P_arrayIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_nested.P_empty, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap32 := arrayIntrinsic_arg_407
												_ = arr_val_arrayMap32
												arr_go_arrayMap32 := gopurs_runtime.ArrayValues(arr_val_arrayMap32)
												_ = arr_go_arrayMap32
												res_go_arrayMap32 := make([]string, len(arr_go_arrayMap32))
												for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32 {
													res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32.IntVal)
												}
												return res_go_arrayMap32
											}()), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
												arr_val_arrayMap32 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
												_ = arr_val_arrayMap32
												arr_go_arrayMap32 := arr_val_arrayMap32
												res_go_arrayMap32 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap32))
												if (len(arr_go_arrayMap32)) >= (2985) {
													gopurs_runtime.ParForRanges(len(arr_go_arrayMap32), 2985, "map", func(__par_lo_408 int64, __par_hi_408 int64) int64 {
														for i_arrayMap32 := __par_lo_408; i_arrayMap32 < __par_hi_408; i_arrayMap32++ {
															v_arrayMap32 := (arr_go_arrayMap32)[i_arrayMap32]
															_ = v_arrayMap32
															_ = v_arrayMap32
															arrayIntrinsic_arg_411 := Get_Data_Show_showIntImpl()
															_ = arrayIntrinsic_arg_411
															arrayIntrinsic_arg_412 := (v_arrayMap32).V1
															_ = arrayIntrinsic_arg_412
															res_go_arrayMap32[i_arrayMap32] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap32).V0, func() []string {
																arr_val_arrayMap34 := arrayIntrinsic_arg_412
																_ = arr_val_arrayMap34
																arr_go_arrayMap34 := arr_val_arrayMap34
																_ = arr_go_arrayMap34
																res_go_arrayMap34 := make([]string, len(arr_go_arrayMap34))
																for i_arrayMap34, v_arrayMap34 := range arr_go_arrayMap34 {
																	res_go_arrayMap34[i_arrayMap34] = Data_Show_ShowIntImpl(v_arrayMap34)
																}
																return res_go_arrayMap34
															}()})
														}
														return 0
													})
												} else {
													for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32 {
														_ = v_arrayMap32
														arrayIntrinsic_arg_409 := Get_Data_Show_showIntImpl()
														_ = arrayIntrinsic_arg_409
														arrayIntrinsic_arg_410 := (v_arrayMap32).V1
														_ = arrayIntrinsic_arg_410
														res_go_arrayMap32[i_arrayMap32] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap32).V0, func() []string {
															arr_val_arrayMap34 := arrayIntrinsic_arg_410
															_ = arr_val_arrayMap34
															arr_go_arrayMap34 := arr_val_arrayMap34
															_ = arr_go_arrayMap34
															res_go_arrayMap34 := make([]string, len(arr_go_arrayMap34))
															for i_arrayMap34, v_arrayMap34 := range arr_go_arrayMap34 {
																res_go_arrayMap34[i_arrayMap34] = Data_Show_ShowIntImpl(v_arrayMap34)
															}
															return res_go_arrayMap34
														}()})
													}
												}
												return res_go_arrayMap32
											}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap32 := arrayIntrinsic_arg_414
												_ = arr_val_arrayMap32
												var res_go_arrayMap32 []string
												if arr_go_arrayMap32_i32, arr_go_arrayMap32_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap32); arr_go_arrayMap32_ok32 {
													res_go_arrayMap32 = make([]string, len(arr_go_arrayMap32_i32))
													for i_arrayMap32, v_arrayMap32_i32 := range arr_go_arrayMap32_i32 {
														v_arrayMap32 := int64(v_arrayMap32_i32)
														res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32)
													}
												} else {
													if arr_go_arrayMap32_i64, arr_go_arrayMap32_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap32); arr_go_arrayMap32_ok64 {
														res_go_arrayMap32 = make([]string, len(arr_go_arrayMap32_i64))
														for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32_i64 {
															res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32)
														}
													} else {
														arr_go_arrayMap32_box := gopurs_runtime.ArrayValues(arr_val_arrayMap32)
														_ = arr_go_arrayMap32_box
														res_go_arrayMap32 = make([]string, len(arr_go_arrayMap32_box))
														for i_arrayMap32, v_arrayMap32_box := range arr_go_arrayMap32_box {
															v_arrayMap32 := v_arrayMap32_box.IntVal
															res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32)
														}
													}
												}
												return res_go_arrayMap32
											}()))}}}))}
											goto end_branch_439
										case 108241190:
											arrayIntrinsic_arg_415 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_415
											arrayIntrinsic_arg_416 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V3)
											_ = arrayIntrinsic_arg_416
											arrayIntrinsic_arg_417 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_417
											arrayIntrinsic_arg_418 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V4
											_ = arrayIntrinsic_arg_418
											arrayIntrinsic_arg_419 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_419
											arrayIntrinsic_arg_420 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V6.P_fa
											_ = arrayIntrinsic_arg_420
											arrayIntrinsic_arg_426 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_426
											arrayIntrinsic_arg_427 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V6.P_zArrayA)
											_ = arrayIntrinsic_arg_427
											arrayIntrinsic_arg_428 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_428
											arrayIntrinsic_arg_429 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V7.P_nested.P_fa
											_ = arrayIntrinsic_arg_429
											arrayIntrinsic_arg_435 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_435
											arrayIntrinsic_arg_436 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V7.P_nested.P_zArrayA)
											_ = arrayIntrinsic_arg_436
											__t439 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap30 := arrayIntrinsic_arg_416
												_ = arr_val_arrayMap30
												var res_go_arrayMap30 []string
												if arr_go_arrayMap30_i32, arr_go_arrayMap30_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap30); arr_go_arrayMap30_ok32 {
													res_go_arrayMap30 = make([]string, len(arr_go_arrayMap30_i32))
													for i_arrayMap30, v_arrayMap30_i32 := range arr_go_arrayMap30_i32 {
														v_arrayMap30 := int64(v_arrayMap30_i32)
														res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30)
													}
												} else {
													if arr_go_arrayMap30_i64, arr_go_arrayMap30_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap30); arr_go_arrayMap30_ok64 {
														res_go_arrayMap30 = make([]string, len(arr_go_arrayMap30_i64))
														for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30_i64 {
															res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30)
														}
													} else {
														arr_go_arrayMap30_box := gopurs_runtime.ArrayValues(arr_val_arrayMap30)
														_ = arr_go_arrayMap30_box
														res_go_arrayMap30 = make([]string, len(arr_go_arrayMap30_box))
														for i_arrayMap30, v_arrayMap30_box := range arr_go_arrayMap30_box {
															v_arrayMap30 := v_arrayMap30_box.IntVal
															res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30)
														}
													}
												}
												return res_go_arrayMap30
											}())), gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap30 := arrayIntrinsic_arg_418
												_ = arr_val_arrayMap30
												arr_go_arrayMap30 := gopurs_runtime.ArrayValues(arr_val_arrayMap30)
												_ = arr_go_arrayMap30
												res_go_arrayMap30 := make([]string, len(arr_go_arrayMap30))
												for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
													res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30.IntVal)
												}
												return res_go_arrayMap30
											}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V5, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V6.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V6.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V6.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap31 := arrayIntrinsic_arg_420
												_ = arr_val_arrayMap31
												arr_go_arrayMap31 := gopurs_runtime.ArrayValues(arr_val_arrayMap31)
												_ = arr_go_arrayMap31
												res_go_arrayMap31 := make([]string, len(arr_go_arrayMap31))
												for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31 {
													res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31.IntVal)
												}
												return res_go_arrayMap31
											}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V6.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
												arr_val_arrayMap31 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
												_ = arr_val_arrayMap31
												arr_go_arrayMap31 := arr_val_arrayMap31
												res_go_arrayMap31 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap31))
												if (len(arr_go_arrayMap31)) >= (2985) {
													gopurs_runtime.ParForRanges(len(arr_go_arrayMap31), 2985, "map", func(__par_lo_421 int64, __par_hi_421 int64) int64 {
														for i_arrayMap31 := __par_lo_421; i_arrayMap31 < __par_hi_421; i_arrayMap31++ {
															v_arrayMap31 := (arr_go_arrayMap31)[i_arrayMap31]
															_ = v_arrayMap31
															_ = v_arrayMap31
															arrayIntrinsic_arg_424 := Get_Data_Show_showIntImpl()
															_ = arrayIntrinsic_arg_424
															arrayIntrinsic_arg_425 := (v_arrayMap31).V1
															_ = arrayIntrinsic_arg_425
															res_go_arrayMap31[i_arrayMap31] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap31).V0, func() []string {
																arr_val_arrayMap33 := arrayIntrinsic_arg_425
																_ = arr_val_arrayMap33
																arr_go_arrayMap33 := arr_val_arrayMap33
																_ = arr_go_arrayMap33
																res_go_arrayMap33 := make([]string, len(arr_go_arrayMap33))
																for i_arrayMap33, v_arrayMap33 := range arr_go_arrayMap33 {
																	res_go_arrayMap33[i_arrayMap33] = Data_Show_ShowIntImpl(v_arrayMap33)
																}
																return res_go_arrayMap33
															}()})
														}
														return 0
													})
												} else {
													for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31 {
														_ = v_arrayMap31
														arrayIntrinsic_arg_422 := Get_Data_Show_showIntImpl()
														_ = arrayIntrinsic_arg_422
														arrayIntrinsic_arg_423 := (v_arrayMap31).V1
														_ = arrayIntrinsic_arg_423
														res_go_arrayMap31[i_arrayMap31] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap31).V0, func() []string {
															arr_val_arrayMap33 := arrayIntrinsic_arg_423
															_ = arr_val_arrayMap33
															arr_go_arrayMap33 := arr_val_arrayMap33
															_ = arr_go_arrayMap33
															res_go_arrayMap33 := make([]string, len(arr_go_arrayMap33))
															for i_arrayMap33, v_arrayMap33 := range arr_go_arrayMap33 {
																res_go_arrayMap33[i_arrayMap33] = Data_Show_ShowIntImpl(v_arrayMap33)
															}
															return res_go_arrayMap33
														}()})
													}
												}
												return res_go_arrayMap31
											}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap31 := arrayIntrinsic_arg_427
												_ = arr_val_arrayMap31
												var res_go_arrayMap31 []string
												if arr_go_arrayMap31_i32, arr_go_arrayMap31_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap31); arr_go_arrayMap31_ok32 {
													res_go_arrayMap31 = make([]string, len(arr_go_arrayMap31_i32))
													for i_arrayMap31, v_arrayMap31_i32 := range arr_go_arrayMap31_i32 {
														v_arrayMap31 := int64(v_arrayMap31_i32)
														res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31)
													}
												} else {
													if arr_go_arrayMap31_i64, arr_go_arrayMap31_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap31); arr_go_arrayMap31_ok64 {
														res_go_arrayMap31 = make([]string, len(arr_go_arrayMap31_i64))
														for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31_i64 {
															res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31)
														}
													} else {
														arr_go_arrayMap31_box := gopurs_runtime.ArrayValues(arr_val_arrayMap31)
														_ = arr_go_arrayMap31_box
														res_go_arrayMap31 = make([]string, len(arr_go_arrayMap31_box))
														for i_arrayMap31, v_arrayMap31_box := range arr_go_arrayMap31_box {
															v_arrayMap31 := v_arrayMap31_box.IntVal
															res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31)
														}
													}
												}
												return res_go_arrayMap31
											}()))}, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V7.P_nested.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V7.P_nested.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V7.P_nested.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap32 := arrayIntrinsic_arg_429
												_ = arr_val_arrayMap32
												arr_go_arrayMap32 := gopurs_runtime.ArrayValues(arr_val_arrayMap32)
												_ = arr_go_arrayMap32
												res_go_arrayMap32 := make([]string, len(arr_go_arrayMap32))
												for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32 {
													res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32.IntVal)
												}
												return res_go_arrayMap32
											}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V7.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
												arr_val_arrayMap32 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
												_ = arr_val_arrayMap32
												arr_go_arrayMap32 := arr_val_arrayMap32
												res_go_arrayMap32 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap32))
												if (len(arr_go_arrayMap32)) >= (2985) {
													gopurs_runtime.ParForRanges(len(arr_go_arrayMap32), 2985, "map", func(__par_lo_430 int64, __par_hi_430 int64) int64 {
														for i_arrayMap32 := __par_lo_430; i_arrayMap32 < __par_hi_430; i_arrayMap32++ {
															v_arrayMap32 := (arr_go_arrayMap32)[i_arrayMap32]
															_ = v_arrayMap32
															_ = v_arrayMap32
															arrayIntrinsic_arg_433 := Get_Data_Show_showIntImpl()
															_ = arrayIntrinsic_arg_433
															arrayIntrinsic_arg_434 := (v_arrayMap32).V1
															_ = arrayIntrinsic_arg_434
															res_go_arrayMap32[i_arrayMap32] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap32).V0, func() []string {
																arr_val_arrayMap34 := arrayIntrinsic_arg_434
																_ = arr_val_arrayMap34
																arr_go_arrayMap34 := arr_val_arrayMap34
																_ = arr_go_arrayMap34
																res_go_arrayMap34 := make([]string, len(arr_go_arrayMap34))
																for i_arrayMap34, v_arrayMap34 := range arr_go_arrayMap34 {
																	res_go_arrayMap34[i_arrayMap34] = Data_Show_ShowIntImpl(v_arrayMap34)
																}
																return res_go_arrayMap34
															}()})
														}
														return 0
													})
												} else {
													for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32 {
														_ = v_arrayMap32
														arrayIntrinsic_arg_431 := Get_Data_Show_showIntImpl()
														_ = arrayIntrinsic_arg_431
														arrayIntrinsic_arg_432 := (v_arrayMap32).V1
														_ = arrayIntrinsic_arg_432
														res_go_arrayMap32[i_arrayMap32] = (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (v_arrayMap32).V0, func() []string {
															arr_val_arrayMap34 := arrayIntrinsic_arg_432
															_ = arr_val_arrayMap34
															arr_go_arrayMap34 := arr_val_arrayMap34
															_ = arr_go_arrayMap34
															res_go_arrayMap34 := make([]string, len(arr_go_arrayMap34))
															for i_arrayMap34, v_arrayMap34 := range arr_go_arrayMap34 {
																res_go_arrayMap34[i_arrayMap34] = Data_Show_ShowIntImpl(v_arrayMap34)
															}
															return res_go_arrayMap34
														}()})
													}
												}
												return res_go_arrayMap32
											}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap32 := arrayIntrinsic_arg_436
												_ = arr_val_arrayMap32
												var res_go_arrayMap32 []string
												if arr_go_arrayMap32_i32, arr_go_arrayMap32_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap32); arr_go_arrayMap32_ok32 {
													res_go_arrayMap32 = make([]string, len(arr_go_arrayMap32_i32))
													for i_arrayMap32, v_arrayMap32_i32 := range arr_go_arrayMap32_i32 {
														v_arrayMap32 := int64(v_arrayMap32_i32)
														res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32)
													}
												} else {
													if arr_go_arrayMap32_i64, arr_go_arrayMap32_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap32); arr_go_arrayMap32_ok64 {
														res_go_arrayMap32 = make([]string, len(arr_go_arrayMap32_i64))
														for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32_i64 {
															res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32)
														}
													} else {
														arr_go_arrayMap32_box := gopurs_runtime.ArrayValues(arr_val_arrayMap32)
														_ = arr_go_arrayMap32_box
														res_go_arrayMap32 = make([]string, len(arr_go_arrayMap32_box))
														for i_arrayMap32, v_arrayMap32_box := range arr_go_arrayMap32_box {
															v_arrayMap32 := v_arrayMap32_box.IntVal
															res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32)
														}
													}
												}
												return res_go_arrayMap32
											}()))}}}))}
											goto end_branch_439
										case 2066233029:
											arrayIntrinsic_arg_437 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
											_ = arrayIntrinsic_arg_437
											arrayIntrinsic_arg_438 := func() [][][]int64 {
												arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
													arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_391.UnsafePtr).V0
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
												}())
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
											}()
											_ = arrayIntrinsic_arg_438
											__t439 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
												arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
													arr_val_arrayMap30 := arrayIntrinsic_arg_438
													_ = arr_val_arrayMap30
													arrayIntrinsic_callback_439 := arrayIntrinsic_arg_437
													arr_go_arrayMap30 := arr_val_arrayMap30
													_ = arr_go_arrayMap30
													res_go_arrayMap30 := make([]gopurs_runtime.Value, len(arr_go_arrayMap30))
													for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
														res_go_arrayMap30[i_arrayMap30] = gopurs_runtime.Apply(arrayIntrinsic_callback_439, func() gopurs_runtime.Value {
															arr := v_arrayMap30
															boxed := make([]gopurs_runtime.Value, len(arr))
															for i, v := range arr {
																boxed[i] = gopurs_runtime.IntArray(v)
															}
															return gopurs_runtime.Array(boxed)
														}())
													}
													return res_go_arrayMap30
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
											goto end_branch_439
										}
									}
									{
										__t439 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
									}
								end_branch_439:
									__local_var_20_392 := __t439
									_ = __local_var_20_392
									var __t467 bool
									if __local_var_20_392.Type == 9 {
										switch __local_var_20_392.IntVal {
										case 3852365315:
											var __t_tag_440 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_440
											var __t_and_443 bool = false
											if __t_tag_440.Type == 9 && __t_tag_440.IntVal == 3852365315 {
												__local_var_56_441 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V0
												__local_var_57_442 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0
												__t_and_443 = ((__local_var_56_441.StrVal()) == (__local_var_57_442.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_3_12_384.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V1)).IntVal) != (0))
											}
											__t467 = __t_and_443
											goto end_branch_467
										case 769986722:
											var __t_tag_444 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_444
											__t467 = (__t_tag_444.Type == 9 && __t_tag_444.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0))
											goto end_branch_467
										case 2727978561:
											var __t_tag_445 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_445
											var __t_and_448 bool = false
											if __t_tag_445.Type == 9 && __t_tag_445.IntVal == 2727978561 {
												arrayEq_arg_446 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V0
												_ = arrayEq_arg_446
												arrayEq_arg_447 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0
												_ = arrayEq_arg_447
												__t_and_448 = func() bool {
													arrayEq_leftValue := arrayEq_arg_446
													arrayEq_rightValue := arrayEq_arg_447
													return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
													return true
												}()
											}
											__t467 = __t_and_448
											goto end_branch_467
										case 1830062304:
											var __t_tag_449 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_449
											__t467 = (__t_tag_449.Type == 9 && __t_tag_449.IntVal == 1830062304) && (Call_Main___gopurs_lifted_5(__local_var_13_385, __local_var_14_386, __local_var_15_387, __local_var_16_388, _dollar_cse_3_12_384, BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V0), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0)))
											goto end_branch_467
										case 3190619783:
											var __t_tag_450 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_450
											__t467 = (__t_tag_450.Type == 9 && __t_tag_450.IntVal == 3190619783) && (Call_Main___gopurs_lifted_5(__local_var_13_385, __local_var_14_386, __local_var_15_387, __local_var_16_388, _dollar_cse_3_12_384, BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V0.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0.P_nested)))
											goto end_branch_467
										case 108241190:
											var __t_tag_451 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_451
											var __t_and_464 bool = false
											if __t_tag_451.Type == 9 && __t_tag_451.IntVal == 108241190 {
												var __t_and_454 bool = false
												if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0) {
													__local_var_58_452 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V1
													__local_var_59_453 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V1
													__t_and_454 = (__local_var_58_452.StrVal()) == (__local_var_59_453.StrVal())
												}
												var __t_and_457 bool = false
												if __t_and_454 {
													arrayEq_arg_455 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V2
													_ = arrayEq_arg_455
													arrayEq_arg_456 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V2
													_ = arrayEq_arg_456
													__t_and_457 = func() bool {
														arrayEq_leftValue := arrayEq_arg_455
														arrayEq_rightValue := arrayEq_arg_456
														arrayEq_left_457 := arrayEq_leftValue
														_ = arrayEq_left_457
														arrayEq_right_457 := arrayEq_rightValue
														_ = arrayEq_right_457
														return gopurs_runtime.EqualIntArray(arrayEq_left_457, arrayEq_right_457)
														return true
													}()
												}
												var __t_and_460 bool = false
												if (__t_and_457) && ((gopurs_runtime.Apply2(_dollar_cse_3_12_384.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V3)).IntVal) != (0)) {
													arrayEq_arg_458 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V4
													_ = arrayEq_arg_458
													arrayEq_arg_459 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V4
													_ = arrayEq_arg_459
													__t_and_460 = func() bool {
														arrayEq_leftValue := arrayEq_arg_458
														arrayEq_rightValue := arrayEq_arg_459
														return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
														return true
													}()
												}
												var __t_and_463 bool = false
												if __t_and_460 {
													arrayEq_arg_461 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V5
													_ = arrayEq_arg_461
													arrayEq_arg_462 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V5
													_ = arrayEq_arg_462
													__t_and_463 = func() bool {
														arrayEq_leftValue := arrayEq_arg_461
														arrayEq_rightValue := arrayEq_arg_462
														if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
															return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
														} else {
															return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
														}
														return true
													}()
												}
												__t_and_464 = ((__t_and_463) && (Call_Main___gopurs_lifted_5(__local_var_13_385, __local_var_14_386, __local_var_15_387, __local_var_16_388, _dollar_cse_3_12_384, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V6), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_5(__local_var_13_385, __local_var_14_386, __local_var_15_387, __local_var_16_388, _dollar_cse_3_12_384, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V7.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V7.P_nested)))
											}
											__t467 = __t_and_464
											goto end_branch_467
										}
									}
									{
										var __t_and_466 bool = false
										if __local_var_20_392.Type == 9 && __local_var_20_392.IntVal == 2066233029 {
											var __t_tag_465 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_465
											__t_and_466 = (__t_tag_465.Type == 9 && __t_tag_465.IntVal == 2066233029) && ((gopurs_runtime.Apply2(_dollar_cse_46_18_390.V0, func() gopurs_runtime.Value {
												arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_392.UnsafePtr).V0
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
											}()).IntVal) != (0))
										}
										__t467 = __t_and_466
									}
								end_branch_467:
									__ffi_effect_arg_468 := __t467
									return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_383, __ffi_effect_arg_468)
								})
								__local_var_12_469 := __local_var_11_380
								return gopurs_runtime.Apply(__local_var_12_469, gopurs_runtime.Value{})
							}
							__local_var_10_470 := __local_var_9_293
							return __local_var_10_470(gopurs_runtime.Value{})
						}
						__local_var_8_471 := __local_var_7_206
						return __local_var_8_471(gopurs_runtime.Value{})
					}
					__local_var_6_472 := __local_var_5_183
					return __local_var_6_472(gopurs_runtime.Value{})
				}
				__local_var_4_473 := __local_var_3_96
				return __local_var_4_473(gopurs_runtime.Value{})
			})
			__local_var_2_474 := __local_var_1_85
			return __local_var_2_474
		}()
	})
	return cache_Main_maTests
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
			return gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - Fun2", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_15()).V0, func() gopurs_runtime.Value {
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
			}(), func() gopurs_runtime.Value {
				arr := func() [][]string {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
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

var cache_Main_f3Test gopurs_runtime.Value
var once_Main_f3Test sync.Once

func Get_Main_f3Test() gopurs_runtime.Value {
	once_Main_f3Test.Do(func() {
		cache_Main_f3Test = func() gopurs_runtime.Value {
			__native_fn_9 := func(_dollar_v4_0 GRec_Main_1615181700) gopurs_runtime.Value {
				arrayIntrinsic_arg_0 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := _dollar_v4_0.P_nested.P_fa
				_ = arrayIntrinsic_arg_1
				arrayIntrinsic_arg_7 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_7
				arrayIntrinsic_arg_8 := _dollar_v4_0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_8
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Str(Data_Show_ShowIntImpl(_dollar_v4_0.P_nested.P_a.IntVal)), gopurs_runtime.IntArray(_dollar_v4_0.P_nested.P_arrayIgnore), func() gopurs_runtime.Value {
					orig := _dollar_v4_0.P_nested.P_empty
					_ = orig
					return gopurs_runtime.RecordDict0()
				}(), _dollar_v4_0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_1
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
				}()), gopurs_runtime.Int(_dollar_v4_0.P_nested.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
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
								res_go_arrayMap8[i_arrayMap8] = (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (v_arrayMap8).V0, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
									arr_val_arrayMap10 := arrayIntrinsic_arg_6
									_ = arr_val_arrayMap10
									arr_go_arrayMap10 := arr_val_arrayMap10
									_ = arr_go_arrayMap10
									res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
									for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
										res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
									}
									return res_go_arrayMap10
								}()))})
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
							res_go_arrayMap8[i_arrayMap8] = (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (v_arrayMap8).V0, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap10 := arrayIntrinsic_arg_4
								_ = arr_val_arrayMap10
								arr_go_arrayMap10 := arr_val_arrayMap10
								_ = arr_go_arrayMap10
								res_go_arrayMap10 := make([]string, len(arr_go_arrayMap10))
								for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
									res_go_arrayMap10[i_arrayMap10] = Data_Show_ShowIntImpl(v_arrayMap10.IntVal)
								}
								return res_go_arrayMap10
							}()))})
						}
					}
					return res_go_arrayMap8
				}(), 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_8
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := arr_val_arrayMap8
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
					}
					return res_go_arrayMap8
				}())}))
			}
			arrayIntrinsic_arg_10 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_v4_0 gopurs_runtime.Value) gopurs_runtime.Value {
				return __native_fn_9(func() struct {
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
			}), __native_fn_9)))
			_ = arrayIntrinsic_arg_10
			arrayIntrinsic_arg_11 := [][][]struct {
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
			_ = arrayIntrinsic_arg_11
			return gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - Fun3", 10), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Get_Main___cached_dict_16()), "eq"), func() gopurs_runtime.Value {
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
						arr_val_arrayMap2 := arrayIntrinsic_arg_11
						_ = arr_val_arrayMap2
						arrayIntrinsic_callback_12 := arrayIntrinsic_arg_10
						arr_go_arrayMap2 := arr_val_arrayMap2
						_ = arr_go_arrayMap2
						res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
						for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
							res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_12, func() gopurs_runtime.Value {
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
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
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
		cache_Main___cached_dict_3 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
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
		cache_Main___cached_dict_13 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_13
}

var cache_Main___cached_dict_14 gopurs_runtime.Value
var once_Main___cached_dict_14 sync.Once

func Get_Main___cached_dict_14() gopurs_runtime.Value {
	once_Main___cached_dict_14.Do(func() {
		cache_Main___cached_dict_14 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_14
}

var cache_Main___cached_dict_15 gopurs_runtime.Value
var once_Main___cached_dict_15 sync.Once

func Get_Main___cached_dict_15() gopurs_runtime.Value {
	once_Main___cached_dict_15.Do(func() {
		cache_Main___cached_dict_15 = Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}))
	})
	return cache_Main___cached_dict_15
}

var cache_Main___cached_dict_16 gopurs_runtime.Value
var once_Main___cached_dict_16 sync.Once

func Get_Main___cached_dict_16() gopurs_runtime.Value {
	once_Main___cached_dict_16.Do(func() {
		cache_Main___cached_dict_16 = func() gopurs_runtime.Value {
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
	return cache_Main___cached_dict_16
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

func Call_Main__dollar_cse_11(dict_1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2450374787_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_1 gopurs_runtime.Value, _dollar_y_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_1_0, "eq"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V1).IntVal) != (0)))
	})})))}
}

func Call_Main___gopurs_lifted_0(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 gopurs_runtime.Value, __cap_3 *Constructor_Data_Eq_Eq[[]int64], __cap_4 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], __cap_5 gopurs_runtime.Value, ra_7_loop gopurs_runtime.Value, rb_8_loop gopurs_runtime.Value) bool {
	var ra_7 gopurs_runtime.Value = ra_7_loop
	_ = ra_7
	var rb_8 gopurs_runtime.Value = rb_8_loop
	_ = rb_8
	return ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_5, "eq"), gopurs_runtime.RecordGet(ra_7, "a"), gopurs_runtime.RecordGet(rb_8, "a")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_7, "arrayIgnore"), gopurs_runtime.RecordGet(rb_8, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_2, gopurs_runtime.RecordGet(ra_7, "fIgnore"), gopurs_runtime.RecordGet(rb_8, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_7, "fa"), gopurs_runtime.RecordGet(rb_8, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_7, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_8, "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_0, "eq"), gopurs_runtime.RecordGet(ra_7, "recursiveA"), gopurs_runtime.RecordGet(rb_8, "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__cap_4.V0, gopurs_runtime.RecordGet(ra_7, "zArrayA"), gopurs_runtime.RecordGet(rb_8, "zArrayA")).IntVal) != (0)))))))
}

func Call_Main_eqM(dict_0_0 gopurs_runtime.Value, dict_1_1 gopurs_runtime.Value) gopurs_runtime.Value {
	var _dollar_cse_3_2_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(dict_1_1)))
	_ = _dollar_cse_3_2_0
	__local_var_3_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_3 gopurs_runtime.Value, _dollar_y_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_3.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_4.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_2_0.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_3.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_4.UnsafePtr).V1).IntVal) != (0)))
	})})))})
	_ = __local_var_3_1
	__local_var_4_2 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "eq1"), dict_1_1)
	_ = __local_var_4_2
	__local_var_5_3 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	_ = __local_var_5_3
	var __local_var_6_4 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
	_ = __local_var_6_4
	var _dollar_cse_46_8_6 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_2_0))}))))
	_ = _dollar_cse_46_8_6
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_9 gopurs_runtime.Value, _dollar_y_10 gopurs_runtime.Value) gopurs_runtime.Value {
		if _dollar_x_9.Type == 9 {
			switch _dollar_x_9.IntVal {
			case 3852365315:
				return gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 3852365315) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_1_1, "eq"), (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0, (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply2(_dollar_cse_3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V1)).IntVal) != (0))))
			case 769986722:
				return gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0)))
			case 2727978561:
				return gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 2727978561) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "eq1"), dict_1_1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0).IntVal) != (0)))
			case 1830062304:
				return gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 1830062304) && (Call_Main___gopurs_lifted_0(__local_var_3_1, __local_var_4_2, __local_var_5_3, __local_var_6_4, _dollar_cse_3_2_0, dict_1_1, BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0))))
			case 3190619783:
				return gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 3190619783) && (Call_Main___gopurs_lifted_0(__local_var_3_1, __local_var_4_2, __local_var_5_3, __local_var_6_4, _dollar_cse_3_2_0, dict_1_1, BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0.P_nested))))
			case 108241190:
				var __t_and_10 bool = false
				if _dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 108241190 {
					var __t_and_9 bool = false
					if (((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_1_1, "eq"), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V1).IntVal) != (0)) {
						arrayEq_arg_7 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V2
						_ = arrayEq_arg_7
						arrayEq_arg_8 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V2
						_ = arrayEq_arg_8
						__t_and_9 = func() bool {
							arrayEq_leftValue := arrayEq_arg_7
							arrayEq_rightValue := arrayEq_arg_8
							arrayEq_left_9 := arrayEq_leftValue
							_ = arrayEq_left_9
							arrayEq_right_9 := arrayEq_rightValue
							_ = arrayEq_right_9
							return gopurs_runtime.EqualIntArray(arrayEq_left_9, arrayEq_right_9)
							return true
						}()
					}
					__t_and_10 = (((((__t_and_9) && ((gopurs_runtime.Apply2(_dollar_cse_3_2_0.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "eq1"), dict_1_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V4, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V5, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V5).IntVal) != (0))) && (Call_Main___gopurs_lifted_0(__local_var_3_1, __local_var_4_2, __local_var_5_3, __local_var_6_4, _dollar_cse_3_2_0, dict_1_1, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V6), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_0(__local_var_3_1, __local_var_4_2, __local_var_5_3, __local_var_6_4, _dollar_cse_3_2_0, dict_1_1, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V7.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V7.P_nested)))
				}
				return gopurs_runtime.Bool(__t_and_10)
			}
		}
		{
			return gopurs_runtime.Bool((_dollar_x_9.Type == 9 && _dollar_x_9.IntVal == 2066233029) && ((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 2066233029) && ((gopurs_runtime.Apply2(_dollar_cse_46_8_6.V0, func() gopurs_runtime.Value {
				arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0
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
				arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0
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
}

func Call_Main_functorM(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		if _dollar_m_2.Type == 9 {
			switch _dollar_m_2.IntVal {
			case 3852365315:
				arrayIntrinsic_arg_0 := _dollar_f_1
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1
				_ = arrayIntrinsic_arg_1
				return gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0), func() []gopurs_runtime.Value {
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
			case 769986722:
				return _dollar_m_2
			case 2727978561:
				return gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0)}))}
			case 1830062304:
				arrayIntrinsic_arg_5 := _dollar_f_1
				_ = arrayIntrinsic_arg_5
				arrayIntrinsic_arg_6 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_6
				return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2333658174{gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_a), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_arrayIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_empty, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_fa), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_ignore, func() []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arr_val_arrayMap5 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_recursiveA
					_ = arr_val_arrayMap5
					arr_go_arrayMap5 := arr_val_arrayMap5
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						_ = v_arrayMap5
						arrayIntrinsic_arg_3 := _dollar_f_1
						_ = arrayIntrinsic_arg_3
						arrayIntrinsic_arg_4 := (v_arrayMap5).V1
						_ = arrayIntrinsic_arg_4
						res_go_arrayMap5[i_arrayMap5] = (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (v_arrayMap5).V0, func() []gopurs_runtime.Value {
							arr_val_arrayMap7 := arrayIntrinsic_arg_4
							_ = arr_val_arrayMap7
							arrayIntrinsic_callback_5 := arrayIntrinsic_arg_3
							arr_go_arrayMap7 := arr_val_arrayMap7
							_ = arr_go_arrayMap7
							res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
							for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
								res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_5, v_arrayMap7)
							}
							return res_go_arrayMap7
						}()})
					}
					return res_go_arrayMap5
				}(), func() []gopurs_runtime.Value {
					arr_val_arrayMap5 := arrayIntrinsic_arg_6
					_ = arr_val_arrayMap5
					arrayIntrinsic_callback_7 := arrayIntrinsic_arg_5
					arr_go_arrayMap5 := arr_val_arrayMap5
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_7, v_arrayMap5)
					}
					return res_go_arrayMap5
				}()}}))}
			case 3190619783:
				arrayIntrinsic_arg_10 := _dollar_f_1
				_ = arrayIntrinsic_arg_10
				arrayIntrinsic_arg_11 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_11
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_a), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_arrayIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_empty, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_fa), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_ignore, func() []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arr_val_arrayMap6 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_recursiveA
					_ = arr_val_arrayMap6
					arr_go_arrayMap6 := arr_val_arrayMap6
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						_ = v_arrayMap6
						arrayIntrinsic_arg_8 := _dollar_f_1
						_ = arrayIntrinsic_arg_8
						arrayIntrinsic_arg_9 := (v_arrayMap6).V1
						_ = arrayIntrinsic_arg_9
						res_go_arrayMap6[i_arrayMap6] = (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (v_arrayMap6).V0, func() []gopurs_runtime.Value {
							arr_val_arrayMap8 := arrayIntrinsic_arg_9
							_ = arr_val_arrayMap8
							arrayIntrinsic_callback_10 := arrayIntrinsic_arg_8
							arr_go_arrayMap8 := arr_val_arrayMap8
							_ = arr_go_arrayMap8
							res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
							for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
								res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_10, v_arrayMap8)
							}
							return res_go_arrayMap8
						}()})
					}
					return res_go_arrayMap6
				}(), func() []gopurs_runtime.Value {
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
			case 108241190:
				arrayIntrinsic_arg_12 := _dollar_f_1
				_ = arrayIntrinsic_arg_12
				arrayIntrinsic_arg_13 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V3
				_ = arrayIntrinsic_arg_13
				arrayIntrinsic_arg_17 := _dollar_f_1
				_ = arrayIntrinsic_arg_17
				arrayIntrinsic_arg_18 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_18
				arrayIntrinsic_arg_22 := _dollar_f_1
				_ = arrayIntrinsic_arg_22
				arrayIntrinsic_arg_23 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_23
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V2, func() []gopurs_runtime.Value {
					arr_val_arrayMap4 := arrayIntrinsic_arg_13
					_ = arr_val_arrayMap4
					arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
					arr_go_arrayMap4 := arr_val_arrayMap4
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap4)
					}
					return res_go_arrayMap4
				}(), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V5, GRec_Main_2333658174{gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_a), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_fa), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_ignore, func() []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arr_val_arrayMap5 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_recursiveA
					_ = arr_val_arrayMap5
					arr_go_arrayMap5 := arr_val_arrayMap5
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						_ = v_arrayMap5
						arrayIntrinsic_arg_15 := _dollar_f_1
						_ = arrayIntrinsic_arg_15
						arrayIntrinsic_arg_16 := (v_arrayMap5).V1
						_ = arrayIntrinsic_arg_16
						res_go_arrayMap5[i_arrayMap5] = (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (v_arrayMap5).V0, func() []gopurs_runtime.Value {
							arr_val_arrayMap7 := arrayIntrinsic_arg_16
							_ = arr_val_arrayMap7
							arrayIntrinsic_callback_17 := arrayIntrinsic_arg_15
							arr_go_arrayMap7 := arr_val_arrayMap7
							_ = arr_go_arrayMap7
							res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
							for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
								res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_17, v_arrayMap7)
							}
							return res_go_arrayMap7
						}()})
					}
					return res_go_arrayMap5
				}(), func() []gopurs_runtime.Value {
					arr_val_arrayMap5 := arrayIntrinsic_arg_18
					_ = arr_val_arrayMap5
					arrayIntrinsic_callback_19 := arrayIntrinsic_arg_17
					arr_go_arrayMap5 := arr_val_arrayMap5
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_19, v_arrayMap5)
					}
					return res_go_arrayMap5
				}()}, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_a), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_fa), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_ignore, func() []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arr_val_arrayMap6 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_recursiveA
					_ = arr_val_arrayMap6
					arr_go_arrayMap6 := arr_val_arrayMap6
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						_ = v_arrayMap6
						arrayIntrinsic_arg_20 := _dollar_f_1
						_ = arrayIntrinsic_arg_20
						arrayIntrinsic_arg_21 := (v_arrayMap6).V1
						_ = arrayIntrinsic_arg_21
						res_go_arrayMap6[i_arrayMap6] = (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (v_arrayMap6).V0, func() []gopurs_runtime.Value {
							arr_val_arrayMap8 := arrayIntrinsic_arg_21
							_ = arr_val_arrayMap8
							arrayIntrinsic_callback_22 := arrayIntrinsic_arg_20
							arr_go_arrayMap8 := arr_val_arrayMap8
							_ = arr_go_arrayMap8
							res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
							for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
								res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_22, v_arrayMap8)
							}
							return res_go_arrayMap8
						}()})
					}
					return res_go_arrayMap6
				}(), func() []gopurs_runtime.Value {
					arr_val_arrayMap6 := arrayIntrinsic_arg_23
					_ = arr_val_arrayMap6
					arrayIntrinsic_callback_24 := arrayIntrinsic_arg_22
					arr_go_arrayMap6 := arr_val_arrayMap6
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_24, v_arrayMap6)
					}
					return res_go_arrayMap6
				}()}}}))}
			case 2066233029:
				arrayIntrinsic_arg_24 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), _dollar_f_1))
				_ = arrayIntrinsic_arg_24
				arrayIntrinsic_arg_25 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0
				_ = arrayIntrinsic_arg_25
				return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap4 := arrayIntrinsic_arg_25
						_ = arr_val_arrayMap4
						arrayIntrinsic_callback_26 := arrayIntrinsic_arg_24
						arr_go_arrayMap4 := arr_val_arrayMap4
						_ = arr_go_arrayMap4
						res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
						for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
							res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_26, func() gopurs_runtime.Value {
								arr := v_arrayMap4
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = gopurs_runtime.Array(v)
								}
								return gopurs_runtime.Array(boxed)
							}())
						}
						return res_go_arrayMap4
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
	})}))}
}

func Call_Main_derived_Functor_98(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_dollar_arg0_3 gopurs_runtime.Value) gopurs_runtime.Value {
			__native_fn_5 := func(_dollar_v4_4 GRec_Main_1615181700) gopurs_runtime.Value {
				arrayIntrinsic_arg_3 := _dollar_f_1
				_ = arrayIntrinsic_arg_3
				arrayIntrinsic_arg_4 := _dollar_v4_4.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_4
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Apply(_dollar_f_1, _dollar_v4_4.P_nested.P_a), gopurs_runtime.IntArray(_dollar_v4_4.P_nested.P_arrayIgnore), func() gopurs_runtime.Value {
					orig := _dollar_v4_4.P_nested.P_empty
					_ = orig
					return gopurs_runtime.RecordDict0()
				}(), _dollar_v4_4.P_nested.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, _dollar_v4_4.P_nested.P_fa), gopurs_runtime.Int(_dollar_v4_4.P_nested.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arr_val_arrayMap10 := _dollar_v4_4.P_nested.P_recursiveA
					_ = arr_val_arrayMap10
					arr_go_arrayMap10 := arr_val_arrayMap10
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						_ = v_arrayMap10
						arrayIntrinsic_arg_1 := _dollar_f_1
						_ = arrayIntrinsic_arg_1
						arrayIntrinsic_arg_2 := (v_arrayMap10).V1
						_ = arrayIntrinsic_arg_2
						res_go_arrayMap10[i_arrayMap10] = (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (v_arrayMap10).V0, func() []gopurs_runtime.Value {
							arr_val_arrayMap12 := arrayIntrinsic_arg_2
							_ = arr_val_arrayMap12
							arrayIntrinsic_callback_3 := arrayIntrinsic_arg_1
							arr_go_arrayMap12 := arr_val_arrayMap12
							_ = arr_go_arrayMap12
							res_go_arrayMap12 := make([]gopurs_runtime.Value, len(arr_go_arrayMap12))
							for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
								res_go_arrayMap12[i_arrayMap12] = gopurs_runtime.Apply(arrayIntrinsic_callback_3, v_arrayMap12)
							}
							return res_go_arrayMap12
						}()})
					}
					return res_go_arrayMap10
				}(), 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap10 := arrayIntrinsic_arg_4
					_ = arr_val_arrayMap10
					arrayIntrinsic_callback_5 := arrayIntrinsic_arg_3
					arr_go_arrayMap10 := arr_val_arrayMap10
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]gopurs_runtime.Value, len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						res_go_arrayMap10[i_arrayMap10] = gopurs_runtime.Apply(arrayIntrinsic_callback_5, v_arrayMap10)
					}
					return res_go_arrayMap10
				}())}))
			}
			arrayIntrinsic_arg_6 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "map"), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return __native_fn_5(func() struct {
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
					orig := _dollar_v4_4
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
			}), __native_fn_5)))
			_ = arrayIntrinsic_arg_6
			arrayIntrinsic_arg_7 := gopurs_runtime.Apply(_dollar_m_2, _dollar_arg0_3)
			_ = arrayIntrinsic_arg_7
			return gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap4 := arrayIntrinsic_arg_7
				_ = arr_val_arrayMap4
				arrayIntrinsic_callback_8 := arrayIntrinsic_arg_6
				arr_go_arrayMap4 := gopurs_runtime.ArrayValues(arr_val_arrayMap4)
				_ = arr_go_arrayMap4
				res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
				for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
					res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_8, v_arrayMap4)
				}
				return res_go_arrayMap4
			}())
		})
	})}))}
}

func Call_Main___gopurs_lifted_1(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 gopurs_runtime.Value, __cap_3 *Constructor_Data_Eq_Eq[[]int64], __cap_4 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_5_loop gopurs_runtime.Value, rb_6_loop gopurs_runtime.Value) bool {
	var ra_5 gopurs_runtime.Value = ra_5_loop
	_ = ra_5
	var rb_6 gopurs_runtime.Value = rb_6_loop
	_ = rb_6
	__local_var_7_0 := gopurs_runtime.RecordGet(ra_5, "a")
	__local_var_8_1 := gopurs_runtime.RecordGet(rb_6, "a")
	return ((__local_var_7_0.StrVal()) == (__local_var_8_1.StrVal())) && (((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_5, "arrayIgnore"), gopurs_runtime.RecordGet(rb_6, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_2, gopurs_runtime.RecordGet(ra_5, "fIgnore"), gopurs_runtime.RecordGet(rb_6, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_5, "fa"), gopurs_runtime.RecordGet(rb_6, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_5, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_6, "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_0, "eq"), gopurs_runtime.RecordGet(ra_5, "recursiveA"), gopurs_runtime.RecordGet(rb_6, "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__cap_4.V0, gopurs_runtime.RecordGet(ra_5, "zArrayA"), gopurs_runtime.RecordGet(rb_6, "zArrayA")).IntVal) != (0)))))))
}

func Call_Main___gopurs_lifted_2(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 gopurs_runtime.Value, __cap_3 *Constructor_Data_Eq_Eq[[]int64], __cap_4 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_9_loop gopurs_runtime.Value, rb_10_loop gopurs_runtime.Value) bool {
	var ra_9 gopurs_runtime.Value = ra_9_loop
	_ = ra_9
	var rb_10 gopurs_runtime.Value = rb_10_loop
	_ = rb_10
	__local_var_11_0 := gopurs_runtime.RecordGet(ra_9, "a")
	__local_var_12_1 := gopurs_runtime.RecordGet(rb_10, "a")
	return ((__local_var_11_0.StrVal()) == (__local_var_12_1.StrVal())) && (((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_9, "arrayIgnore"), gopurs_runtime.RecordGet(rb_10, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_2, gopurs_runtime.RecordGet(ra_9, "fIgnore"), gopurs_runtime.RecordGet(rb_10, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_9, "fa"), gopurs_runtime.RecordGet(rb_10, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_9, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_10, "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_0, "eq"), gopurs_runtime.RecordGet(ra_9, "recursiveA"), gopurs_runtime.RecordGet(rb_10, "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__cap_4.V0, gopurs_runtime.RecordGet(ra_9, "zArrayA"), gopurs_runtime.RecordGet(rb_10, "zArrayA")).IntVal) != (0)))))))
}

func Call_Main___gopurs_lifted_3(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 gopurs_runtime.Value, __cap_4 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_13_loop gopurs_runtime.Value, rb_14_loop gopurs_runtime.Value) bool {
	var ra_13 gopurs_runtime.Value = ra_13_loop
	_ = ra_13
	var rb_14 gopurs_runtime.Value = rb_14_loop
	_ = rb_14
	__local_var_15_0 := gopurs_runtime.RecordGet(ra_13, "a")
	__local_var_16_1 := gopurs_runtime.RecordGet(rb_14, "a")
	return ((__local_var_15_0.StrVal()) == (__local_var_16_1.StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_13, "arrayIgnore"), gopurs_runtime.RecordGet(rb_14, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_13, "fIgnore"), gopurs_runtime.RecordGet(rb_14, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_13, "fa"), gopurs_runtime.RecordGet(rb_14, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_13, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_14, "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_3, "eq"), gopurs_runtime.RecordGet(ra_13, "recursiveA"), gopurs_runtime.RecordGet(rb_14, "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__cap_4.V0, gopurs_runtime.RecordGet(ra_13, "zArrayA"), gopurs_runtime.RecordGet(rb_14, "zArrayA")).IntVal) != (0)))))))
}

func Call_Main___gopurs_lifted_4(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 gopurs_runtime.Value, __cap_3 *Constructor_Data_Eq_Eq[[]int64], __cap_4 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_15_loop gopurs_runtime.Value, rb_16_loop gopurs_runtime.Value) bool {
	var ra_15 gopurs_runtime.Value = ra_15_loop
	_ = ra_15
	var rb_16 gopurs_runtime.Value = rb_16_loop
	_ = rb_16
	__local_var_17_0 := gopurs_runtime.RecordGet(ra_15, "a")
	__local_var_18_1 := gopurs_runtime.RecordGet(rb_16, "a")
	return ((__local_var_17_0.StrVal()) == (__local_var_18_1.StrVal())) && (((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_15, "arrayIgnore"), gopurs_runtime.RecordGet(rb_16, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_2, gopurs_runtime.RecordGet(ra_15, "fIgnore"), gopurs_runtime.RecordGet(rb_16, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_15, "fa"), gopurs_runtime.RecordGet(rb_16, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_15, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_16, "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_0, "eq"), gopurs_runtime.RecordGet(ra_15, "recursiveA"), gopurs_runtime.RecordGet(rb_16, "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__cap_4.V0, gopurs_runtime.RecordGet(ra_15, "zArrayA"), gopurs_runtime.RecordGet(rb_16, "zArrayA")).IntVal) != (0)))))))
}

func Call_Main___gopurs_lifted_5(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 gopurs_runtime.Value, __cap_3 *Constructor_Data_Eq_Eq[[]int64], __cap_4 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_17_loop gopurs_runtime.Value, rb_18_loop gopurs_runtime.Value) bool {
	var ra_17 gopurs_runtime.Value = ra_17_loop
	_ = ra_17
	var rb_18 gopurs_runtime.Value = rb_18_loop
	_ = rb_18
	__local_var_19_0 := gopurs_runtime.RecordGet(ra_17, "a")
	__local_var_20_1 := gopurs_runtime.RecordGet(rb_18, "a")
	return ((__local_var_19_0.StrVal()) == (__local_var_20_1.StrVal())) && (((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_17, "arrayIgnore"), gopurs_runtime.RecordGet(rb_18, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_2, gopurs_runtime.RecordGet(ra_17, "fIgnore"), gopurs_runtime.RecordGet(rb_18, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_17, "fa"), gopurs_runtime.RecordGet(rb_18, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_17, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_18, "ignore").IntVal)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_0, "eq"), gopurs_runtime.RecordGet(ra_17, "recursiveA"), gopurs_runtime.RecordGet(rb_18, "recursiveA")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__cap_4.V0, gopurs_runtime.RecordGet(ra_17, "zArrayA"), gopurs_runtime.RecordGet(rb_18, "zArrayA")).IntVal) != (0)))))))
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

func Rebox_Main_2450374787_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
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

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("a", "arrayIgnore", "empty", "fIgnore", "fa", "ignore", "recursiveA", "zArrayA")
