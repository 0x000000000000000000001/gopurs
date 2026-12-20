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
		cache_Main_recordValueL = BoxRec_Main_2937441285(GRec_Main_2937441285{int64(71), []int64{int64(92), int64(93)}, struct{}{}, []int64{int64(94)}, []int64{int64(73)}, int64(91), []*Constructor_Data_Tuple_Tuple[int64, []int64]{(&Constructor_Data_Tuple_Tuple[int64, []int64]{1, int64(1), []int64{int64(1)}}), (&Constructor_Data_Tuple_Tuple[int64, []int64]{1, int64(2), []int64{int64(2)}})}, []int64{int64(72)}})
	})
	return cache_Main_recordValueL
}

var cache_Main_m3L gopurs_runtime.Value
var once_Main_m3L sync.Once

func Get_Main_m3L() gopurs_runtime.Value {
	once_Main_m3L.Do(func() {
		cache_Main_m3L = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL()))}))}
	})
	return cache_Main_m3L
}

var cache_Main_recordValueR gopurs_runtime.Value
var once_Main_recordValueR sync.Once

func Get_Main_recordValueR() gopurs_runtime.Value {
	once_Main_recordValueR.Do(func() {
		cache_Main_recordValueR = BoxRec_Main_2033327781(GRec_Main_2033327781{"71", []int64{int64(92), int64(93)}, struct{}{}, []int64{int64(94)}, []string{"73"}, int64(91), []*Constructor_Data_Tuple_Tuple[int64, []string]{(&Constructor_Data_Tuple_Tuple[int64, []string]{1, int64(1), []string{"1"}}), (&Constructor_Data_Tuple_Tuple[int64, []string]{1, int64(2), []string{"2"}})}, []string{"72"}})
	})
	return cache_Main_recordValueR
}

var cache_Main_m3R gopurs_runtime.Value
var once_Main_m3R sync.Once

func Get_Main_m3R() gopurs_runtime.Value {
	once_Main_m3R.Do(func() {
		cache_Main_m3R = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}))}
	})
	return cache_Main_m3R
}

var cache_Main_m4L gopurs_runtime.Value
var once_Main_m4L sync.Once

func Get_Main_m4L() gopurs_runtime.Value {
	once_Main_m4L.Do(func() {
		cache_Main_m4L = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL()))}}))}
	})
	return cache_Main_m4L
}

var cache_Main_m4R gopurs_runtime.Value
var once_Main_m4R sync.Once

func Get_Main_m4R() gopurs_runtime.Value {
	once_Main_m4R.Do(func() {
		cache_Main_m4R = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}}))}
	})
	return cache_Main_m4R
}

var cache_Main_m5L gopurs_runtime.Value
var once_Main_m5L sync.Once

func Get_Main_m5L() gopurs_runtime.Value {
	once_Main_m5L.Do(func() {
		cache_Main_m5L = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.Int(int64(1)), []int64{int64(2), int64(3)}, gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{int64(3), int64(4)})), gopurs_runtime.IntArray([]int64{int64(5), int64(6)}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL())), GRec_Main_1615181700{func(record GRec_Main_2937441285) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Int(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.IntArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_690815662_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(record.P_zArrayA))}
		}(UnboxRec_Main_2937441285(Get_Main_recordValueL()))}}))}
	})
	return cache_Main_m5L
}

var cache_Main_m5R gopurs_runtime.Value
var once_Main_m5R sync.Once

func Get_Main_m5R() gopurs_runtime.Value {
	once_Main_m5R.Do(func() {
		cache_Main_m5R = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0), gopurs_runtime.StrWithCodeUnits("1", 1), []int64{int64(2), int64(3)}, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"3", "4"})), gopurs_runtime.StringArray([]string{"5", "6"}), gopurs_runtime.IntArray([]int64{int64(7), int64(8)}), func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR())), GRec_Main_1615181700{func(record GRec_Main_2033327781) GRec_Main_2333658174 {
			return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(UnboxRec_Main_2033327781(Get_Main_recordValueR()))}}))}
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
			var __t52 gopurs_runtime.Value
			if __local_var_7_8.Type == 9 {
				switch __local_var_7_8.IntVal {
				case 3852365315:
					arrayIntrinsic_arg_10 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_10
					arrayIntrinsic_arg_11 := gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V1)
					_ = arrayIntrinsic_arg_11
					__t52 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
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
					goto end_branch_52
				case 769986722:
					__t52 = __local_var_7_8
					goto end_branch_52
				case 2727978561:
					arrayIntrinsic_arg_12 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_12
					arrayIntrinsic_arg_13 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0
					_ = arrayIntrinsic_arg_13
					__t52 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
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
					goto end_branch_52
				case 1830062304:
					arrayIntrinsic_arg_14 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_14
					arrayIntrinsic_arg_15 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_fa
					_ = arrayIntrinsic_arg_15
					arrayIntrinsic_arg_18 := func(_dollar_m_8 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
						arrayIntrinsic_arg_16 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_16
						arrayIntrinsic_arg_17 := (_dollar_m_8).V1
						_ = arrayIntrinsic_arg_17
						return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_8).V0, func() []string {
							arr_val_arrayMap16 := arrayIntrinsic_arg_17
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
					_ = arrayIntrinsic_arg_18
					arrayIntrinsic_arg_19 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
					_ = arrayIntrinsic_arg_19
					arrayIntrinsic_arg_20 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_20
					arrayIntrinsic_arg_21 := gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_zArrayA)
					_ = arrayIntrinsic_arg_21
					__t52 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_a.IntVal)), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_arrayIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_empty, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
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
						arr_val_arrayMap14 := arrayIntrinsic_arg_19
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := arr_val_arrayMap14
						_ = arr_go_arrayMap14
						res_go_arrayMap14 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap14))
						for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
							res_go_arrayMap14[i_arrayMap14] = arrayIntrinsic_arg_18(v_arrayMap14)
						}
						return res_go_arrayMap14
					}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_21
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
					goto end_branch_52
				case 3190619783:
					arrayIntrinsic_arg_22 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_22
					arrayIntrinsic_arg_23 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_fa
					_ = arrayIntrinsic_arg_23
					arrayIntrinsic_arg_26 := func(_dollar_m_8 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
						arrayIntrinsic_arg_24 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_24
						arrayIntrinsic_arg_25 := (_dollar_m_8).V1
						_ = arrayIntrinsic_arg_25
						return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_8).V0, func() []string {
							arr_val_arrayMap17 := arrayIntrinsic_arg_25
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
					_ = arrayIntrinsic_arg_26
					arrayIntrinsic_arg_27 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
					_ = arrayIntrinsic_arg_27
					arrayIntrinsic_arg_28 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_28
					arrayIntrinsic_arg_29 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_zArrayA)
					_ = arrayIntrinsic_arg_29
					__t52 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_a.IntVal)), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_arrayIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_empty, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap15 := arrayIntrinsic_arg_23
						_ = arr_val_arrayMap15
						arr_go_arrayMap15 := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
						_ = arr_go_arrayMap15
						res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
						for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
							res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15.IntVal)
						}
						return res_go_arrayMap15
					}()), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap15 := arrayIntrinsic_arg_27
						_ = arr_val_arrayMap15
						arr_go_arrayMap15 := arr_val_arrayMap15
						_ = arr_go_arrayMap15
						res_go_arrayMap15 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap15))
						for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
							res_go_arrayMap15[i_arrayMap15] = arrayIntrinsic_arg_26(v_arrayMap15)
						}
						return res_go_arrayMap15
					}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap15 := arrayIntrinsic_arg_29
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
					goto end_branch_52
				case 108241190:
					arrayIntrinsic_arg_30 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_30
					arrayIntrinsic_arg_31 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V3)
					_ = arrayIntrinsic_arg_31
					arrayIntrinsic_arg_32 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_32
					arrayIntrinsic_arg_33 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V4
					_ = arrayIntrinsic_arg_33
					arrayIntrinsic_arg_34 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_34
					arrayIntrinsic_arg_35 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_fa
					_ = arrayIntrinsic_arg_35
					arrayIntrinsic_arg_38 := func(_dollar_m_8 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
						arrayIntrinsic_arg_36 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_36
						arrayIntrinsic_arg_37 := (_dollar_m_8).V1
						_ = arrayIntrinsic_arg_37
						return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_8).V0, func() []string {
							arr_val_arrayMap16 := arrayIntrinsic_arg_37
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
					_ = arrayIntrinsic_arg_38
					arrayIntrinsic_arg_39 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
					_ = arrayIntrinsic_arg_39
					arrayIntrinsic_arg_40 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_40
					arrayIntrinsic_arg_41 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_zArrayA)
					_ = arrayIntrinsic_arg_41
					arrayIntrinsic_arg_42 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_42
					arrayIntrinsic_arg_43 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V7.P_nested.P_fa
					_ = arrayIntrinsic_arg_43
					arrayIntrinsic_arg_46 := func(_dollar_m_8 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
						arrayIntrinsic_arg_44 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_44
						arrayIntrinsic_arg_45 := (_dollar_m_8).V1
						_ = arrayIntrinsic_arg_45
						return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_8).V0, func() []string {
							arr_val_arrayMap17 := arrayIntrinsic_arg_45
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
					_ = arrayIntrinsic_arg_46
					arrayIntrinsic_arg_47 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
					_ = arrayIntrinsic_arg_47
					arrayIntrinsic_arg_48 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_48
					arrayIntrinsic_arg_49 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V7.P_nested.P_zArrayA)
					_ = arrayIntrinsic_arg_49
					__t52 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap13 := arrayIntrinsic_arg_31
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
						arr_val_arrayMap13 := arrayIntrinsic_arg_33
						_ = arr_val_arrayMap13
						arr_go_arrayMap13 := gopurs_runtime.ArrayValues(arr_val_arrayMap13)
						_ = arr_go_arrayMap13
						res_go_arrayMap13 := make([]string, len(arr_go_arrayMap13))
						for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
							res_go_arrayMap13[i_arrayMap13] = Data_Show_ShowIntImpl(v_arrayMap13.IntVal)
						}
						return res_go_arrayMap13
					}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V5, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_35
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := gopurs_runtime.ArrayValues(arr_val_arrayMap14)
						_ = arr_go_arrayMap14
						res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
						for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
							res_go_arrayMap14[i_arrayMap14] = Data_Show_ShowIntImpl(v_arrayMap14.IntVal)
						}
						return res_go_arrayMap14
					}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V6.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap14 := arrayIntrinsic_arg_39
						_ = arr_val_arrayMap14
						arr_go_arrayMap14 := arr_val_arrayMap14
						_ = arr_go_arrayMap14
						res_go_arrayMap14 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap14))
						for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
							res_go_arrayMap14[i_arrayMap14] = arrayIntrinsic_arg_38(v_arrayMap14)
						}
						return res_go_arrayMap14
					}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap14 := arrayIntrinsic_arg_41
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
						arr_val_arrayMap15 := arrayIntrinsic_arg_43
						_ = arr_val_arrayMap15
						arr_go_arrayMap15 := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
						_ = arr_go_arrayMap15
						res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
						for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
							res_go_arrayMap15[i_arrayMap15] = Data_Show_ShowIntImpl(v_arrayMap15.IntVal)
						}
						return res_go_arrayMap15
					}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_8.UnsafePtr).V7.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
						arr_val_arrayMap15 := arrayIntrinsic_arg_47
						_ = arr_val_arrayMap15
						arr_go_arrayMap15 := arr_val_arrayMap15
						_ = arr_go_arrayMap15
						res_go_arrayMap15 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap15))
						for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
							res_go_arrayMap15[i_arrayMap15] = arrayIntrinsic_arg_46(v_arrayMap15)
						}
						return res_go_arrayMap15
					}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap15 := arrayIntrinsic_arg_49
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
					goto end_branch_52
				case 2066233029:
					arrayIntrinsic_arg_50 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
					_ = arrayIntrinsic_arg_50
					arrayIntrinsic_arg_51 := func() [][][]int64 {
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
					_ = arrayIntrinsic_arg_51
					__t52 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
						arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
							arr_val_arrayMap13 := arrayIntrinsic_arg_51
							_ = arr_val_arrayMap13
							arrayIntrinsic_callback_52 := arrayIntrinsic_arg_50
							arr_go_arrayMap13 := arr_val_arrayMap13
							_ = arr_go_arrayMap13
							res_go_arrayMap13 := make([]gopurs_runtime.Value, len(arr_go_arrayMap13))
							for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
								res_go_arrayMap13[i_arrayMap13] = gopurs_runtime.Apply(arrayIntrinsic_callback_52, func() gopurs_runtime.Value {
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
					goto end_branch_52
				}
			}
			{
				__t52 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_52:
			__local_var_8_9 := __t52
			_ = __local_var_8_9
			var __t80 bool
			if __local_var_8_9.Type == 9 {
				switch __local_var_8_9.IntVal {
				case 3852365315:
					var __t_tag_53 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_53
					var __t_and_56 bool = false
					if __t_tag_53.Type == 9 && __t_tag_53.IntVal == 3852365315 {
						__local_var_25_54 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0
						__local_var_26_55 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0
						__t_and_56 = ((__local_var_25_54.StrVal()) == (__local_var_26_55.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_3_0_1.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V1)).IntVal) != (0))
					}
					__t80 = __t_and_56
					goto end_branch_80
				case 769986722:
					var __t_tag_57 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_57
					__t80 = (__t_tag_57.Type == 9 && __t_tag_57.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0))
					goto end_branch_80
				case 2727978561:
					var __t_tag_58 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_58
					var __t_and_61 bool = false
					if __t_tag_58.Type == 9 && __t_tag_58.IntVal == 2727978561 {
						arrayEq_arg_59 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0
						_ = arrayEq_arg_59
						arrayEq_arg_60 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0
						_ = arrayEq_arg_60
						__t_and_61 = func() bool {
							arrayEq_leftValue := arrayEq_arg_59
							arrayEq_rightValue := arrayEq_arg_60
							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							return true
						}()
					}
					__t80 = __t_and_61
					goto end_branch_80
				case 1830062304:
					var __t_tag_62 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_62
					__t80 = (__t_tag_62.Type == 9 && __t_tag_62.IntVal == 1830062304) && (Call_Main___gopurs_lifted_1(__local_var_1_2, __local_var_2_3, __local_var_3_4, __local_var_4_5, _dollar_cse_3_0_1, BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0)))
					goto end_branch_80
				case 3190619783:
					var __t_tag_63 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_63
					__t80 = (__t_tag_63.Type == 9 && __t_tag_63.IntVal == 3190619783) && (Call_Main___gopurs_lifted_1(__local_var_1_2, __local_var_2_3, __local_var_3_4, __local_var_4_5, _dollar_cse_3_0_1, BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0.P_nested)))
					goto end_branch_80
				case 108241190:
					var __t_tag_64 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_64
					var __t_and_77 bool = false
					if __t_tag_64.Type == 9 && __t_tag_64.IntVal == 108241190 {
						var __t_and_67 bool = false
						if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V0) {
							__local_var_27_65 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V1
							__local_var_28_66 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V1
							__t_and_67 = (__local_var_27_65.StrVal()) == (__local_var_28_66.StrVal())
						}
						var __t_and_70 bool = false
						if __t_and_67 {
							arrayEq_arg_68 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V2
							_ = arrayEq_arg_68
							arrayEq_arg_69 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V2
							_ = arrayEq_arg_69
							__t_and_70 = func() bool {
								arrayEq_leftValue := arrayEq_arg_68
								arrayEq_rightValue := arrayEq_arg_69
								arrayEq_left_70 := arrayEq_leftValue
								_ = arrayEq_left_70
								arrayEq_right_70 := arrayEq_rightValue
								_ = arrayEq_right_70
								return gopurs_runtime.EqualIntArray(arrayEq_left_70, arrayEq_right_70)
								return true
							}()
						}
						var __t_and_73 bool = false
						if (__t_and_70) && ((gopurs_runtime.Apply2(_dollar_cse_3_0_1.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V3)).IntVal) != (0)) {
							arrayEq_arg_71 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V4
							_ = arrayEq_arg_71
							arrayEq_arg_72 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V4
							_ = arrayEq_arg_72
							__t_and_73 = func() bool {
								arrayEq_leftValue := arrayEq_arg_71
								arrayEq_rightValue := arrayEq_arg_72
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						var __t_and_76 bool = false
						if __t_and_73 {
							arrayEq_arg_74 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V5
							_ = arrayEq_arg_74
							arrayEq_arg_75 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V5
							_ = arrayEq_arg_75
							__t_and_76 = func() bool {
								arrayEq_leftValue := arrayEq_arg_74
								arrayEq_rightValue := arrayEq_arg_75
								if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
									return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
								} else {
									return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								}
								return true
							}()
						}
						__t_and_77 = ((__t_and_76) && (Call_Main___gopurs_lifted_1(__local_var_1_2, __local_var_2_3, __local_var_3_4, __local_var_4_5, _dollar_cse_3_0_1, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V6), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_1(__local_var_1_2, __local_var_2_3, __local_var_3_4, __local_var_4_5, _dollar_cse_3_0_1, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V7.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m0R().UnsafePtr).V7.P_nested)))
					}
					__t80 = __t_and_77
					goto end_branch_80
				}
			}
			{
				var __t_and_79 bool = false
				if __local_var_8_9.Type == 9 && __local_var_8_9.IntVal == 2066233029 {
					var __t_tag_78 gopurs_runtime.Value = Get_Main_m0R()
					_ = __t_tag_78
					__t_and_79 = (__t_tag_78.Type == 9 && __t_tag_78.IntVal == 2066233029) && ((gopurs_runtime.Apply2(_dollar_cse_46_6_7.V0, func() gopurs_runtime.Value {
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
				__t80 = __t_and_79
			}
		end_branch_80:
			__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M0", 8), gopurs_runtime.Bool(__t80))
			__local_var_1_81 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				_unused11_1_82 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
				_ = _unused11_1_82
				var _dollar_cse_3_2_84 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
				_ = _dollar_cse_3_2_84
				__local_var_3_85 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_3 gopurs_runtime.Value, _dollar_y_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_3.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_4.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_2_84.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_3.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_4.UnsafePtr).V1).IntVal) != (0)))
				})})))})
				_ = __local_var_3_85
				__local_var_4_86 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
				_ = __local_var_4_86
				__local_var_5_87 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
				_ = __local_var_5_87
				var __local_var_6_88 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
				_ = __local_var_6_88
				__local_var_7_89 := gopurs_runtime.Value{}
				_ = __local_var_7_89
				var _dollar_cse_46_8_90 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_2_84))}))))
				_ = _dollar_cse_46_8_90
				__local_var_31_91 := int64(0)
				__local_var_2_83 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M1", 8), gopurs_runtime.Bool((true) && ((__local_var_31_91) == (int64(0)))))
				__local_var_3_92 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					_unused22_3_93 := gopurs_runtime.Apply(__local_var_2_83, gopurs_runtime.Value{})
					_ = _unused22_3_93
					var _dollar_cse_3_4_95 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_5()))
					_ = _dollar_cse_3_4_95
					__local_var_5_96 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_5 gopurs_runtime.Value, _dollar_y_6 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_5.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_6.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_4_95.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_5.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_6.UnsafePtr).V1).IntVal) != (0)))
					})})))})
					_ = __local_var_5_96
					__local_var_6_97 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
					_ = __local_var_6_97
					__local_var_7_98 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
					_ = __local_var_7_98
					var __local_var_8_99 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_6()))
					_ = __local_var_8_99
					var _dollar_cse_46_10_101 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_4_95))}))))
					_ = _dollar_cse_46_10_101
					__local_var_11_102 := Get_Main_m2L()
					_ = __local_var_11_102
					var __t146 gopurs_runtime.Value
					if __local_var_11_102.Type == 9 {
						switch __local_var_11_102.IntVal {
						case 3852365315:
							arrayIntrinsic_arg_104 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_104
							arrayIntrinsic_arg_105 := gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V1)
							_ = arrayIntrinsic_arg_105
							__t146 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap19 := arrayIntrinsic_arg_105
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
							goto end_branch_146
						case 769986722:
							__t146 = __local_var_11_102
							goto end_branch_146
						case 2727978561:
							arrayIntrinsic_arg_106 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_106
							arrayIntrinsic_arg_107 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0
							_ = arrayIntrinsic_arg_107
							__t146 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap19 := arrayIntrinsic_arg_107
								_ = arr_val_arrayMap19
								arr_go_arrayMap19 := gopurs_runtime.ArrayValues(arr_val_arrayMap19)
								_ = arr_go_arrayMap19
								res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
								for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
									res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19.IntVal)
								}
								return res_go_arrayMap19
							}())}))}
							goto end_branch_146
						case 1830062304:
							arrayIntrinsic_arg_108 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_108
							arrayIntrinsic_arg_109 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_fa
							_ = arrayIntrinsic_arg_109
							arrayIntrinsic_arg_112 := func(_dollar_m_12 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
								arrayIntrinsic_arg_110 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_110
								arrayIntrinsic_arg_111 := (_dollar_m_12).V1
								_ = arrayIntrinsic_arg_111
								return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_12).V0, func() []string {
									arr_val_arrayMap22 := arrayIntrinsic_arg_111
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
							_ = arrayIntrinsic_arg_112
							arrayIntrinsic_arg_113 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
							_ = arrayIntrinsic_arg_113
							arrayIntrinsic_arg_114 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_114
							arrayIntrinsic_arg_115 := gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_zArrayA)
							_ = arrayIntrinsic_arg_115
							__t146 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_a.IntVal)), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_arrayIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_empty, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap20 := arrayIntrinsic_arg_109
								_ = arr_val_arrayMap20
								arr_go_arrayMap20 := gopurs_runtime.ArrayValues(arr_val_arrayMap20)
								_ = arr_go_arrayMap20
								res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
								for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
									res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20.IntVal)
								}
								return res_go_arrayMap20
							}()), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
								arr_val_arrayMap20 := arrayIntrinsic_arg_113
								_ = arr_val_arrayMap20
								arr_go_arrayMap20 := arr_val_arrayMap20
								_ = arr_go_arrayMap20
								res_go_arrayMap20 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap20))
								for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
									res_go_arrayMap20[i_arrayMap20] = arrayIntrinsic_arg_112(v_arrayMap20)
								}
								return res_go_arrayMap20
							}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap20 := arrayIntrinsic_arg_115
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
							goto end_branch_146
						case 3190619783:
							arrayIntrinsic_arg_116 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_116
							arrayIntrinsic_arg_117 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_nested.P_fa
							_ = arrayIntrinsic_arg_117
							arrayIntrinsic_arg_120 := func(_dollar_m_12 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
								arrayIntrinsic_arg_118 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_118
								arrayIntrinsic_arg_119 := (_dollar_m_12).V1
								_ = arrayIntrinsic_arg_119
								return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_12).V0, func() []string {
									arr_val_arrayMap23 := arrayIntrinsic_arg_119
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
							_ = arrayIntrinsic_arg_120
							arrayIntrinsic_arg_121 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
							_ = arrayIntrinsic_arg_121
							arrayIntrinsic_arg_122 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_122
							arrayIntrinsic_arg_123 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_nested.P_zArrayA)
							_ = arrayIntrinsic_arg_123
							__t146 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_nested.P_a.IntVal)), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_nested.P_arrayIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_nested.P_empty, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap21 := arrayIntrinsic_arg_117
								_ = arr_val_arrayMap21
								arr_go_arrayMap21 := gopurs_runtime.ArrayValues(arr_val_arrayMap21)
								_ = arr_go_arrayMap21
								res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
								for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
									res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21.IntVal)
								}
								return res_go_arrayMap21
							}()), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
								arr_val_arrayMap21 := arrayIntrinsic_arg_121
								_ = arr_val_arrayMap21
								arr_go_arrayMap21 := arr_val_arrayMap21
								_ = arr_go_arrayMap21
								res_go_arrayMap21 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap21))
								for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
									res_go_arrayMap21[i_arrayMap21] = arrayIntrinsic_arg_120(v_arrayMap21)
								}
								return res_go_arrayMap21
							}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap21 := arrayIntrinsic_arg_123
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
							goto end_branch_146
						case 108241190:
							arrayIntrinsic_arg_124 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_124
							arrayIntrinsic_arg_125 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V3)
							_ = arrayIntrinsic_arg_125
							arrayIntrinsic_arg_126 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_126
							arrayIntrinsic_arg_127 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V4
							_ = arrayIntrinsic_arg_127
							arrayIntrinsic_arg_128 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_128
							arrayIntrinsic_arg_129 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V6.P_fa
							_ = arrayIntrinsic_arg_129
							arrayIntrinsic_arg_132 := func(_dollar_m_12 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
								arrayIntrinsic_arg_130 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_130
								arrayIntrinsic_arg_131 := (_dollar_m_12).V1
								_ = arrayIntrinsic_arg_131
								return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_12).V0, func() []string {
									arr_val_arrayMap22 := arrayIntrinsic_arg_131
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
							_ = arrayIntrinsic_arg_132
							arrayIntrinsic_arg_133 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
							_ = arrayIntrinsic_arg_133
							arrayIntrinsic_arg_134 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_134
							arrayIntrinsic_arg_135 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V6.P_zArrayA)
							_ = arrayIntrinsic_arg_135
							arrayIntrinsic_arg_136 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_136
							arrayIntrinsic_arg_137 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V7.P_nested.P_fa
							_ = arrayIntrinsic_arg_137
							arrayIntrinsic_arg_140 := func(_dollar_m_12 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
								arrayIntrinsic_arg_138 := Get_Data_Show_showIntImpl()
								_ = arrayIntrinsic_arg_138
								arrayIntrinsic_arg_139 := (_dollar_m_12).V1
								_ = arrayIntrinsic_arg_139
								return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_12).V0, func() []string {
									arr_val_arrayMap23 := arrayIntrinsic_arg_139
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
							_ = arrayIntrinsic_arg_140
							arrayIntrinsic_arg_141 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
							_ = arrayIntrinsic_arg_141
							arrayIntrinsic_arg_142 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_142
							arrayIntrinsic_arg_143 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V7.P_nested.P_zArrayA)
							_ = arrayIntrinsic_arg_143
							__t146 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap19 := arrayIntrinsic_arg_125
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
								arr_val_arrayMap19 := arrayIntrinsic_arg_127
								_ = arr_val_arrayMap19
								arr_go_arrayMap19 := gopurs_runtime.ArrayValues(arr_val_arrayMap19)
								_ = arr_go_arrayMap19
								res_go_arrayMap19 := make([]string, len(arr_go_arrayMap19))
								for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
									res_go_arrayMap19[i_arrayMap19] = Data_Show_ShowIntImpl(v_arrayMap19.IntVal)
								}
								return res_go_arrayMap19
							}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V5, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V6.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V6.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V6.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap20 := arrayIntrinsic_arg_129
								_ = arr_val_arrayMap20
								arr_go_arrayMap20 := gopurs_runtime.ArrayValues(arr_val_arrayMap20)
								_ = arr_go_arrayMap20
								res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
								for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
									res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20.IntVal)
								}
								return res_go_arrayMap20
							}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V6.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
								arr_val_arrayMap20 := arrayIntrinsic_arg_133
								_ = arr_val_arrayMap20
								arr_go_arrayMap20 := arr_val_arrayMap20
								_ = arr_go_arrayMap20
								res_go_arrayMap20 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap20))
								for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
									res_go_arrayMap20[i_arrayMap20] = arrayIntrinsic_arg_132(v_arrayMap20)
								}
								return res_go_arrayMap20
							}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap20 := arrayIntrinsic_arg_135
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
							}()))}, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V7.P_nested.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V7.P_nested.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V7.P_nested.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap21 := arrayIntrinsic_arg_137
								_ = arr_val_arrayMap21
								arr_go_arrayMap21 := gopurs_runtime.ArrayValues(arr_val_arrayMap21)
								_ = arr_go_arrayMap21
								res_go_arrayMap21 := make([]string, len(arr_go_arrayMap21))
								for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
									res_go_arrayMap21[i_arrayMap21] = Data_Show_ShowIntImpl(v_arrayMap21.IntVal)
								}
								return res_go_arrayMap21
							}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V7.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
								arr_val_arrayMap21 := arrayIntrinsic_arg_141
								_ = arr_val_arrayMap21
								arr_go_arrayMap21 := arr_val_arrayMap21
								_ = arr_go_arrayMap21
								res_go_arrayMap21 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap21))
								for i_arrayMap21, v_arrayMap21 := range arr_go_arrayMap21 {
									res_go_arrayMap21[i_arrayMap21] = arrayIntrinsic_arg_140(v_arrayMap21)
								}
								return res_go_arrayMap21
							}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
								arr_val_arrayMap21 := arrayIntrinsic_arg_143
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
							goto end_branch_146
						case 2066233029:
							arrayIntrinsic_arg_144 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
							_ = arrayIntrinsic_arg_144
							arrayIntrinsic_arg_145 := func() [][][]int64 {
								arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
									arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_102.UnsafePtr).V0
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
							_ = arrayIntrinsic_arg_145
							__t146 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
								arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
									arr_val_arrayMap19 := arrayIntrinsic_arg_145
									_ = arr_val_arrayMap19
									arrayIntrinsic_callback_146 := arrayIntrinsic_arg_144
									arr_go_arrayMap19 := arr_val_arrayMap19
									_ = arr_go_arrayMap19
									res_go_arrayMap19 := make([]gopurs_runtime.Value, len(arr_go_arrayMap19))
									for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
										res_go_arrayMap19[i_arrayMap19] = gopurs_runtime.Apply(arrayIntrinsic_callback_146, func() gopurs_runtime.Value {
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
							goto end_branch_146
						}
					}
					{
						__t146 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
					}
				end_branch_146:
					__local_var_12_103 := __t146
					_ = __local_var_12_103
					var __t174 bool
					if __local_var_12_103.Type == 9 {
						switch __local_var_12_103.IntVal {
						case 3852365315:
							var __t_tag_147 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_147
							var __t_and_150 bool = false
							if __t_tag_147.Type == 9 && __t_tag_147.IntVal == 3852365315 {
								__local_var_33_148 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V0
								__local_var_34_149 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0
								__t_and_150 = ((__local_var_33_148.StrVal()) == (__local_var_34_149.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_3_4_95.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V1)).IntVal) != (0))
							}
							__t174 = __t_and_150
							goto end_branch_174
						case 769986722:
							var __t_tag_151 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_151
							__t174 = (__t_tag_151.Type == 9 && __t_tag_151.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0))
							goto end_branch_174
						case 2727978561:
							var __t_tag_152 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_152
							var __t_and_155 bool = false
							if __t_tag_152.Type == 9 && __t_tag_152.IntVal == 2727978561 {
								arrayEq_arg_153 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V0
								_ = arrayEq_arg_153
								arrayEq_arg_154 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0
								_ = arrayEq_arg_154
								__t_and_155 = func() bool {
									arrayEq_leftValue := arrayEq_arg_153
									arrayEq_rightValue := arrayEq_arg_154
									return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									return true
								}()
							}
							__t174 = __t_and_155
							goto end_branch_174
						case 1830062304:
							var __t_tag_156 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_156
							__t174 = (__t_tag_156.Type == 9 && __t_tag_156.IntVal == 1830062304) && (Call_Main___gopurs_lifted_2(__local_var_5_96, __local_var_6_97, __local_var_7_98, __local_var_8_99, _dollar_cse_3_4_95, BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V0), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0)))
							goto end_branch_174
						case 3190619783:
							var __t_tag_157 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_157
							__t174 = (__t_tag_157.Type == 9 && __t_tag_157.IntVal == 3190619783) && (Call_Main___gopurs_lifted_2(__local_var_5_96, __local_var_6_97, __local_var_7_98, __local_var_8_99, _dollar_cse_3_4_95, BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V0.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0.P_nested)))
							goto end_branch_174
						case 108241190:
							var __t_tag_158 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_158
							var __t_and_171 bool = false
							if __t_tag_158.Type == 9 && __t_tag_158.IntVal == 108241190 {
								var __t_and_161 bool = false
								if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V0) {
									__local_var_35_159 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V1
									__local_var_36_160 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V1
									__t_and_161 = (__local_var_35_159.StrVal()) == (__local_var_36_160.StrVal())
								}
								var __t_and_164 bool = false
								if __t_and_161 {
									arrayEq_arg_162 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V2
									_ = arrayEq_arg_162
									arrayEq_arg_163 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V2
									_ = arrayEq_arg_163
									__t_and_164 = func() bool {
										arrayEq_leftValue := arrayEq_arg_162
										arrayEq_rightValue := arrayEq_arg_163
										arrayEq_left_164 := arrayEq_leftValue
										_ = arrayEq_left_164
										arrayEq_right_164 := arrayEq_rightValue
										_ = arrayEq_right_164
										return gopurs_runtime.EqualIntArray(arrayEq_left_164, arrayEq_right_164)
										return true
									}()
								}
								var __t_and_167 bool = false
								if (__t_and_164) && ((gopurs_runtime.Apply2(_dollar_cse_3_4_95.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V3)).IntVal) != (0)) {
									arrayEq_arg_165 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V4
									_ = arrayEq_arg_165
									arrayEq_arg_166 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V4
									_ = arrayEq_arg_166
									__t_and_167 = func() bool {
										arrayEq_leftValue := arrayEq_arg_165
										arrayEq_rightValue := arrayEq_arg_166
										return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
										return true
									}()
								}
								var __t_and_170 bool = false
								if __t_and_167 {
									arrayEq_arg_168 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V5
									_ = arrayEq_arg_168
									arrayEq_arg_169 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V5
									_ = arrayEq_arg_169
									__t_and_170 = func() bool {
										arrayEq_leftValue := arrayEq_arg_168
										arrayEq_rightValue := arrayEq_arg_169
										if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
											return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
										} else {
											return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
										}
										return true
									}()
								}
								__t_and_171 = ((__t_and_170) && (Call_Main___gopurs_lifted_2(__local_var_5_96, __local_var_6_97, __local_var_7_98, __local_var_8_99, _dollar_cse_3_4_95, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V6), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_2(__local_var_5_96, __local_var_6_97, __local_var_7_98, __local_var_8_99, _dollar_cse_3_4_95, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V7.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m2R().UnsafePtr).V7.P_nested)))
							}
							__t174 = __t_and_171
							goto end_branch_174
						}
					}
					{
						var __t_and_173 bool = false
						if __local_var_12_103.Type == 9 && __local_var_12_103.IntVal == 2066233029 {
							var __t_tag_172 gopurs_runtime.Value = Get_Main_m2R()
							_ = __t_tag_172
							__t_and_173 = (__t_tag_172.Type == 9 && __t_tag_172.IntVal == 2066233029) && ((gopurs_runtime.Apply2(_dollar_cse_46_10_101.V0, func() gopurs_runtime.Value {
								arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_12_103.UnsafePtr).V0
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
						__t174 = __t_and_173
					}
				end_branch_174:
					__local_var_4_94 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M2", 8), gopurs_runtime.Bool(__t174))
					__local_var_5_175 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						_unused33_5_176 := gopurs_runtime.Apply(__local_var_4_94, gopurs_runtime.Value{})
						_ = _unused33_5_176
						var _dollar_cse_3_6_178 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_7()))
						_ = _dollar_cse_3_6_178
						__local_var_7_179 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_7 gopurs_runtime.Value, _dollar_y_8 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_7.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_8.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_6_178.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_7.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_8.UnsafePtr).V1).IntVal) != (0)))
						})})))})
						_ = __local_var_7_179
						__local_var_8_180 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
						_ = __local_var_8_180
						__local_var_9_181 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
						_ = __local_var_9_181
						var __local_var_10_182 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_8()))
						_ = __local_var_10_182
						var _dollar_cse_46_12_183 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_6_178))}))))
						_ = _dollar_cse_46_12_183
						__local_var_40_184 := UnboxRec_Main_2937441285(Get_Main_recordValueL())
						arrayIntrinsic_arg_186 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_186
						arrayIntrinsic_arg_187 := __local_var_40_184.P_fa
						_ = arrayIntrinsic_arg_187
						arrayIntrinsic_arg_190 := func(_dollar_m_14 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
							arrayIntrinsic_arg_188 := Get_Data_Show_showIntImpl()
							_ = arrayIntrinsic_arg_188
							arrayIntrinsic_arg_189 := (_dollar_m_14).V1
							_ = arrayIntrinsic_arg_189
							return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_14).V0, func() []string {
								arr_val_arrayMap22 := arrayIntrinsic_arg_189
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
						_ = arrayIntrinsic_arg_190
						arrayIntrinsic_arg_191 := __local_var_40_184.P_recursiveA
						_ = arrayIntrinsic_arg_191
						arrayIntrinsic_arg_192 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_192
						arrayIntrinsic_arg_193 := __local_var_40_184.P_zArrayA
						_ = arrayIntrinsic_arg_193
						__local_var_39_185 := GRec_Main_1554996257{Data_Show_ShowIntImpl(__local_var_40_184.P_a), __local_var_40_184.P_arrayIgnore, __local_var_40_184.P_empty, gopurs_runtime.IntArray(__local_var_40_184.P_fIgnore), gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap20 := arrayIntrinsic_arg_187
							_ = arr_val_arrayMap20
							arr_go_arrayMap20 := arr_val_arrayMap20
							_ = arr_go_arrayMap20
							res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
							for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
								res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
							}
							return res_go_arrayMap20
						}()), __local_var_40_184.P_ignore, func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
							arr_val_arrayMap20 := arrayIntrinsic_arg_191
							_ = arr_val_arrayMap20
							arr_go_arrayMap20 := arr_val_arrayMap20
							_ = arr_go_arrayMap20
							res_go_arrayMap20 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap20))
							for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
								res_go_arrayMap20[i_arrayMap20] = arrayIntrinsic_arg_190(v_arrayMap20)
							}
							return res_go_arrayMap20
						}(), func() []string {
							arr_val_arrayMap20 := arrayIntrinsic_arg_193
							_ = arr_val_arrayMap20
							arr_go_arrayMap20 := arr_val_arrayMap20
							_ = arr_go_arrayMap20
							res_go_arrayMap20 := make([]string, len(arr_go_arrayMap20))
							for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
								res_go_arrayMap20[i_arrayMap20] = Data_Show_ShowIntImpl(v_arrayMap20)
							}
							return res_go_arrayMap20
						}()}
						_ = __local_var_39_185
						var __t_and_196 bool = false
						if true {
							__local_var_43_194 := func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_185).P_a
							__local_var_44_195 := func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(UnboxRec_Main_2033327781(Get_Main_recordValueR())).P_a
							__t_and_196 = ((__local_var_43_194.StrVal()) == (__local_var_44_195.StrVal())) && (((gopurs_runtime.Apply2(__local_var_10_182.V0, gopurs_runtime.IntArray(func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_185).P_arrayIgnore), gopurs_runtime.IntArray(func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(UnboxRec_Main_2033327781(Get_Main_recordValueR())).P_arrayIgnore)).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_9_181, func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_185).P_fIgnore, func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(UnboxRec_Main_2033327781(Get_Main_recordValueR())).P_fIgnore).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_8_180, func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_185).P_fa, func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(UnboxRec_Main_2033327781(Get_Main_recordValueR())).P_fa).IntVal) != (0)) && (((func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_185).P_ignore) == (func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(UnboxRec_Main_2033327781(Get_Main_recordValueR())).P_ignore)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_179, "eq"), gopurs_runtime.BoxReboxedStructPtrSlice(func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_185).P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.BoxReboxedStructPtrSlice(func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(UnboxRec_Main_2033327781(Get_Main_recordValueR())).P_recursiveA, 2339352186, Rebox_Main_749979413_138441832)).IntVal) != (0)) && ((gopurs_runtime.Apply2(_dollar_cse_3_6_178.V0, gopurs_runtime.Array(func(record GRec_Main_1554996257) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, record.P_fIgnore, record.P_fa, record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(__local_var_39_185).P_zArrayA), gopurs_runtime.Array(func(record GRec_Main_2033327781) GRec_Main_2333658174 {
								return GRec_Main_2333658174{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, record.P_empty, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(record.P_recursiveA, 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(UnboxRec_Main_2033327781(Get_Main_recordValueR())).P_zArrayA)).IntVal) != (0)))))))
						}
						__local_var_6_177 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M3", 8), gopurs_runtime.Bool(__t_and_196))
						__local_var_7_197 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							_unused44_7_198 := gopurs_runtime.Apply(__local_var_6_177, gopurs_runtime.Value{})
							_ = _unused44_7_198
							var _dollar_cse_3_8_200 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_9()))
							_ = _dollar_cse_3_8_200
							__local_var_9_201 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_9 gopurs_runtime.Value, _dollar_y_10 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_8_200.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V1).IntVal) != (0)))
							})})))})
							_ = __local_var_9_201
							__local_var_10_202 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
							_ = __local_var_10_202
							__local_var_11_203 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
							_ = __local_var_11_203
							var __local_var_12_204 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_10()))
							_ = __local_var_12_204
							var _dollar_cse_46_14_206 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_8_200))}))))
							_ = _dollar_cse_46_14_206
							__local_var_15_207 := Get_Main_m4L()
							_ = __local_var_15_207
							var __t251 gopurs_runtime.Value
							if __local_var_15_207.Type == 9 {
								switch __local_var_15_207.IntVal {
								case 3852365315:
									arrayIntrinsic_arg_209 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_209
									arrayIntrinsic_arg_210 := gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V1)
									_ = arrayIntrinsic_arg_210
									__t251 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap25 := arrayIntrinsic_arg_210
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
									goto end_branch_251
								case 769986722:
									__t251 = __local_var_15_207
									goto end_branch_251
								case 2727978561:
									arrayIntrinsic_arg_211 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_211
									arrayIntrinsic_arg_212 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0
									_ = arrayIntrinsic_arg_212
									__t251 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap25 := arrayIntrinsic_arg_212
										_ = arr_val_arrayMap25
										arr_go_arrayMap25 := gopurs_runtime.ArrayValues(arr_val_arrayMap25)
										_ = arr_go_arrayMap25
										res_go_arrayMap25 := make([]string, len(arr_go_arrayMap25))
										for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25 {
											res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25.IntVal)
										}
										return res_go_arrayMap25
									}())}))}
									goto end_branch_251
								case 1830062304:
									arrayIntrinsic_arg_213 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_213
									arrayIntrinsic_arg_214 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_fa
									_ = arrayIntrinsic_arg_214
									arrayIntrinsic_arg_217 := func(_dollar_m_16 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
										arrayIntrinsic_arg_215 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_215
										arrayIntrinsic_arg_216 := (_dollar_m_16).V1
										_ = arrayIntrinsic_arg_216
										return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_16).V0, func() []string {
											arr_val_arrayMap28 := arrayIntrinsic_arg_216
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
									_ = arrayIntrinsic_arg_217
									arrayIntrinsic_arg_218 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
									_ = arrayIntrinsic_arg_218
									arrayIntrinsic_arg_219 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_219
									arrayIntrinsic_arg_220 := gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_zArrayA)
									_ = arrayIntrinsic_arg_220
									__t251 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_a.IntVal)), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_arrayIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_empty, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap26 := arrayIntrinsic_arg_214
										_ = arr_val_arrayMap26
										arr_go_arrayMap26 := gopurs_runtime.ArrayValues(arr_val_arrayMap26)
										_ = arr_go_arrayMap26
										res_go_arrayMap26 := make([]string, len(arr_go_arrayMap26))
										for i_arrayMap26, v_arrayMap26 := range arr_go_arrayMap26 {
											res_go_arrayMap26[i_arrayMap26] = Data_Show_ShowIntImpl(v_arrayMap26.IntVal)
										}
										return res_go_arrayMap26
									}()), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
										arr_val_arrayMap26 := arrayIntrinsic_arg_218
										_ = arr_val_arrayMap26
										arr_go_arrayMap26 := arr_val_arrayMap26
										_ = arr_go_arrayMap26
										res_go_arrayMap26 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap26))
										for i_arrayMap26, v_arrayMap26 := range arr_go_arrayMap26 {
											res_go_arrayMap26[i_arrayMap26] = arrayIntrinsic_arg_217(v_arrayMap26)
										}
										return res_go_arrayMap26
									}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap26 := arrayIntrinsic_arg_220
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
									goto end_branch_251
								case 3190619783:
									arrayIntrinsic_arg_221 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_221
									arrayIntrinsic_arg_222 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_nested.P_fa
									_ = arrayIntrinsic_arg_222
									arrayIntrinsic_arg_225 := func(_dollar_m_16 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
										arrayIntrinsic_arg_223 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_223
										arrayIntrinsic_arg_224 := (_dollar_m_16).V1
										_ = arrayIntrinsic_arg_224
										return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_16).V0, func() []string {
											arr_val_arrayMap29 := arrayIntrinsic_arg_224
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
									_ = arrayIntrinsic_arg_225
									arrayIntrinsic_arg_226 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
									_ = arrayIntrinsic_arg_226
									arrayIntrinsic_arg_227 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_227
									arrayIntrinsic_arg_228 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_nested.P_zArrayA)
									_ = arrayIntrinsic_arg_228
									__t251 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_nested.P_a.IntVal)), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_nested.P_arrayIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_nested.P_empty, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap27 := arrayIntrinsic_arg_222
										_ = arr_val_arrayMap27
										arr_go_arrayMap27 := gopurs_runtime.ArrayValues(arr_val_arrayMap27)
										_ = arr_go_arrayMap27
										res_go_arrayMap27 := make([]string, len(arr_go_arrayMap27))
										for i_arrayMap27, v_arrayMap27 := range arr_go_arrayMap27 {
											res_go_arrayMap27[i_arrayMap27] = Data_Show_ShowIntImpl(v_arrayMap27.IntVal)
										}
										return res_go_arrayMap27
									}()), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
										arr_val_arrayMap27 := arrayIntrinsic_arg_226
										_ = arr_val_arrayMap27
										arr_go_arrayMap27 := arr_val_arrayMap27
										_ = arr_go_arrayMap27
										res_go_arrayMap27 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap27))
										for i_arrayMap27, v_arrayMap27 := range arr_go_arrayMap27 {
											res_go_arrayMap27[i_arrayMap27] = arrayIntrinsic_arg_225(v_arrayMap27)
										}
										return res_go_arrayMap27
									}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap27 := arrayIntrinsic_arg_228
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
									goto end_branch_251
								case 108241190:
									arrayIntrinsic_arg_229 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_229
									arrayIntrinsic_arg_230 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V3)
									_ = arrayIntrinsic_arg_230
									arrayIntrinsic_arg_231 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_231
									arrayIntrinsic_arg_232 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V4
									_ = arrayIntrinsic_arg_232
									arrayIntrinsic_arg_233 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_233
									arrayIntrinsic_arg_234 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V6.P_fa
									_ = arrayIntrinsic_arg_234
									arrayIntrinsic_arg_237 := func(_dollar_m_16 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
										arrayIntrinsic_arg_235 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_235
										arrayIntrinsic_arg_236 := (_dollar_m_16).V1
										_ = arrayIntrinsic_arg_236
										return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_16).V0, func() []string {
											arr_val_arrayMap28 := arrayIntrinsic_arg_236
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
									_ = arrayIntrinsic_arg_237
									arrayIntrinsic_arg_238 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
									_ = arrayIntrinsic_arg_238
									arrayIntrinsic_arg_239 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_239
									arrayIntrinsic_arg_240 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V6.P_zArrayA)
									_ = arrayIntrinsic_arg_240
									arrayIntrinsic_arg_241 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_241
									arrayIntrinsic_arg_242 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V7.P_nested.P_fa
									_ = arrayIntrinsic_arg_242
									arrayIntrinsic_arg_245 := func(_dollar_m_16 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
										arrayIntrinsic_arg_243 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_243
										arrayIntrinsic_arg_244 := (_dollar_m_16).V1
										_ = arrayIntrinsic_arg_244
										return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_16).V0, func() []string {
											arr_val_arrayMap29 := arrayIntrinsic_arg_244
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
									_ = arrayIntrinsic_arg_245
									arrayIntrinsic_arg_246 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
									_ = arrayIntrinsic_arg_246
									arrayIntrinsic_arg_247 := Get_Data_Show_showIntImpl()
									_ = arrayIntrinsic_arg_247
									arrayIntrinsic_arg_248 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V7.P_nested.P_zArrayA)
									_ = arrayIntrinsic_arg_248
									__t251 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap25 := arrayIntrinsic_arg_230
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
										arr_val_arrayMap25 := arrayIntrinsic_arg_232
										_ = arr_val_arrayMap25
										arr_go_arrayMap25 := gopurs_runtime.ArrayValues(arr_val_arrayMap25)
										_ = arr_go_arrayMap25
										res_go_arrayMap25 := make([]string, len(arr_go_arrayMap25))
										for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25 {
											res_go_arrayMap25[i_arrayMap25] = Data_Show_ShowIntImpl(v_arrayMap25.IntVal)
										}
										return res_go_arrayMap25
									}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V5, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V6.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V6.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V6.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap26 := arrayIntrinsic_arg_234
										_ = arr_val_arrayMap26
										arr_go_arrayMap26 := gopurs_runtime.ArrayValues(arr_val_arrayMap26)
										_ = arr_go_arrayMap26
										res_go_arrayMap26 := make([]string, len(arr_go_arrayMap26))
										for i_arrayMap26, v_arrayMap26 := range arr_go_arrayMap26 {
											res_go_arrayMap26[i_arrayMap26] = Data_Show_ShowIntImpl(v_arrayMap26.IntVal)
										}
										return res_go_arrayMap26
									}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V6.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
										arr_val_arrayMap26 := arrayIntrinsic_arg_238
										_ = arr_val_arrayMap26
										arr_go_arrayMap26 := arr_val_arrayMap26
										_ = arr_go_arrayMap26
										res_go_arrayMap26 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap26))
										for i_arrayMap26, v_arrayMap26 := range arr_go_arrayMap26 {
											res_go_arrayMap26[i_arrayMap26] = arrayIntrinsic_arg_237(v_arrayMap26)
										}
										return res_go_arrayMap26
									}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap26 := arrayIntrinsic_arg_240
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
									}()))}, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V7.P_nested.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V7.P_nested.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V7.P_nested.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap27 := arrayIntrinsic_arg_242
										_ = arr_val_arrayMap27
										arr_go_arrayMap27 := gopurs_runtime.ArrayValues(arr_val_arrayMap27)
										_ = arr_go_arrayMap27
										res_go_arrayMap27 := make([]string, len(arr_go_arrayMap27))
										for i_arrayMap27, v_arrayMap27 := range arr_go_arrayMap27 {
											res_go_arrayMap27[i_arrayMap27] = Data_Show_ShowIntImpl(v_arrayMap27.IntVal)
										}
										return res_go_arrayMap27
									}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V7.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
										arr_val_arrayMap27 := arrayIntrinsic_arg_246
										_ = arr_val_arrayMap27
										arr_go_arrayMap27 := arr_val_arrayMap27
										_ = arr_go_arrayMap27
										res_go_arrayMap27 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap27))
										for i_arrayMap27, v_arrayMap27 := range arr_go_arrayMap27 {
											res_go_arrayMap27[i_arrayMap27] = arrayIntrinsic_arg_245(v_arrayMap27)
										}
										return res_go_arrayMap27
									}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
										arr_val_arrayMap27 := arrayIntrinsic_arg_248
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
									goto end_branch_251
								case 2066233029:
									arrayIntrinsic_arg_249 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
									_ = arrayIntrinsic_arg_249
									arrayIntrinsic_arg_250 := func() [][][]int64 {
										arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
											arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_15_207.UnsafePtr).V0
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
									_ = arrayIntrinsic_arg_250
									__t251 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
										arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
											arr_val_arrayMap25 := arrayIntrinsic_arg_250
											_ = arr_val_arrayMap25
											arrayIntrinsic_callback_251 := arrayIntrinsic_arg_249
											arr_go_arrayMap25 := arr_val_arrayMap25
											_ = arr_go_arrayMap25
											res_go_arrayMap25 := make([]gopurs_runtime.Value, len(arr_go_arrayMap25))
											for i_arrayMap25, v_arrayMap25 := range arr_go_arrayMap25 {
												res_go_arrayMap25[i_arrayMap25] = gopurs_runtime.Apply(arrayIntrinsic_callback_251, func() gopurs_runtime.Value {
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
									goto end_branch_251
								}
							}
							{
								__t251 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
							}
						end_branch_251:
							__local_var_16_208 := __t251
							_ = __local_var_16_208
							var __t279 bool
							if __local_var_16_208.Type == 9 {
								switch __local_var_16_208.IntVal {
								case 3852365315:
									var __t_tag_252 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_252
									var __t_and_255 bool = false
									if __t_tag_252.Type == 9 && __t_tag_252.IntVal == 3852365315 {
										__local_var_46_253 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V0
										__local_var_47_254 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0
										__t_and_255 = ((__local_var_46_253.StrVal()) == (__local_var_47_254.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_3_8_200.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V1)).IntVal) != (0))
									}
									__t279 = __t_and_255
									goto end_branch_279
								case 769986722:
									var __t_tag_256 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_256
									__t279 = (__t_tag_256.Type == 9 && __t_tag_256.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0))
									goto end_branch_279
								case 2727978561:
									var __t_tag_257 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_257
									var __t_and_260 bool = false
									if __t_tag_257.Type == 9 && __t_tag_257.IntVal == 2727978561 {
										arrayEq_arg_258 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V0
										_ = arrayEq_arg_258
										arrayEq_arg_259 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0
										_ = arrayEq_arg_259
										__t_and_260 = func() bool {
											arrayEq_leftValue := arrayEq_arg_258
											arrayEq_rightValue := arrayEq_arg_259
											return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
											return true
										}()
									}
									__t279 = __t_and_260
									goto end_branch_279
								case 1830062304:
									var __t_tag_261 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_261
									__t279 = (__t_tag_261.Type == 9 && __t_tag_261.IntVal == 1830062304) && (Call_Main___gopurs_lifted_3(__local_var_10_202, __local_var_11_203, __local_var_12_204, __local_var_9_201, _dollar_cse_3_8_200, BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V0), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0)))
									goto end_branch_279
								case 3190619783:
									var __t_tag_262 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_262
									__t279 = (__t_tag_262.Type == 9 && __t_tag_262.IntVal == 3190619783) && (Call_Main___gopurs_lifted_3(__local_var_10_202, __local_var_11_203, __local_var_12_204, __local_var_9_201, _dollar_cse_3_8_200, BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V0.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0.P_nested)))
									goto end_branch_279
								case 108241190:
									var __t_tag_263 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_263
									var __t_and_276 bool = false
									if __t_tag_263.Type == 9 && __t_tag_263.IntVal == 108241190 {
										var __t_and_266 bool = false
										if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V0) {
											__local_var_48_264 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V1
											__local_var_49_265 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V1
											__t_and_266 = (__local_var_48_264.StrVal()) == (__local_var_49_265.StrVal())
										}
										var __t_and_269 bool = false
										if __t_and_266 {
											arrayEq_arg_267 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V2
											_ = arrayEq_arg_267
											arrayEq_arg_268 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V2
											_ = arrayEq_arg_268
											__t_and_269 = func() bool {
												arrayEq_leftValue := arrayEq_arg_267
												arrayEq_rightValue := arrayEq_arg_268
												arrayEq_left_269 := arrayEq_leftValue
												_ = arrayEq_left_269
												arrayEq_right_269 := arrayEq_rightValue
												_ = arrayEq_right_269
												return gopurs_runtime.EqualIntArray(arrayEq_left_269, arrayEq_right_269)
												return true
											}()
										}
										var __t_and_272 bool = false
										if (__t_and_269) && ((gopurs_runtime.Apply2(_dollar_cse_3_8_200.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V3)).IntVal) != (0)) {
											arrayEq_arg_270 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V4
											_ = arrayEq_arg_270
											arrayEq_arg_271 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V4
											_ = arrayEq_arg_271
											__t_and_272 = func() bool {
												arrayEq_leftValue := arrayEq_arg_270
												arrayEq_rightValue := arrayEq_arg_271
												return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
												return true
											}()
										}
										var __t_and_275 bool = false
										if __t_and_272 {
											arrayEq_arg_273 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V5
											_ = arrayEq_arg_273
											arrayEq_arg_274 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V5
											_ = arrayEq_arg_274
											__t_and_275 = func() bool {
												arrayEq_leftValue := arrayEq_arg_273
												arrayEq_rightValue := arrayEq_arg_274
												if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
													return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
												} else {
													return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
												}
												return true
											}()
										}
										__t_and_276 = ((__t_and_275) && (Call_Main___gopurs_lifted_3(__local_var_10_202, __local_var_11_203, __local_var_12_204, __local_var_9_201, _dollar_cse_3_8_200, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V6), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_3(__local_var_10_202, __local_var_11_203, __local_var_12_204, __local_var_9_201, _dollar_cse_3_8_200, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V7.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m4R().UnsafePtr).V7.P_nested)))
									}
									__t279 = __t_and_276
									goto end_branch_279
								}
							}
							{
								var __t_and_278 bool = false
								if __local_var_16_208.Type == 9 && __local_var_16_208.IntVal == 2066233029 {
									var __t_tag_277 gopurs_runtime.Value = Get_Main_m4R()
									_ = __t_tag_277
									__t_and_278 = (__t_tag_277.Type == 9 && __t_tag_277.IntVal == 2066233029) && ((gopurs_runtime.Apply2(_dollar_cse_46_14_206.V0, func() gopurs_runtime.Value {
										arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_208.UnsafePtr).V0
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
								__t279 = __t_and_278
							}
						end_branch_279:
							__local_var_8_199 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M4", 8), gopurs_runtime.Bool(__t279))
							__local_var_9_280 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								_unused55_9_281 := gopurs_runtime.Apply(__local_var_8_199, gopurs_runtime.Value{})
								_ = _unused55_9_281
								var _dollar_cse_3_10_283 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_11()))
								_ = _dollar_cse_3_10_283
								__local_var_11_284 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_11 gopurs_runtime.Value, _dollar_y_12 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_10_283.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_11.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_12.UnsafePtr).V1).IntVal) != (0)))
								})})))})
								_ = __local_var_11_284
								__local_var_12_285 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
								_ = __local_var_12_285
								__local_var_13_286 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
								_ = __local_var_13_286
								var __local_var_14_287 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_12()))
								_ = __local_var_14_287
								var _dollar_cse_46_16_289 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_10_283))}))))
								_ = _dollar_cse_46_16_289
								__local_var_17_290 := Get_Main_m5L()
								_ = __local_var_17_290
								var __t334 gopurs_runtime.Value
								if __local_var_17_290.Type == 9 {
									switch __local_var_17_290.IntVal {
									case 3852365315:
										arrayIntrinsic_arg_292 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_292
										arrayIntrinsic_arg_293 := gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V1)
										_ = arrayIntrinsic_arg_293
										__t334 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap28 := arrayIntrinsic_arg_293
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
										goto end_branch_334
									case 769986722:
										__t334 = __local_var_17_290
										goto end_branch_334
									case 2727978561:
										arrayIntrinsic_arg_294 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_294
										arrayIntrinsic_arg_295 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0
										_ = arrayIntrinsic_arg_295
										__t334 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap28 := arrayIntrinsic_arg_295
											_ = arr_val_arrayMap28
											arr_go_arrayMap28 := gopurs_runtime.ArrayValues(arr_val_arrayMap28)
											_ = arr_go_arrayMap28
											res_go_arrayMap28 := make([]string, len(arr_go_arrayMap28))
											for i_arrayMap28, v_arrayMap28 := range arr_go_arrayMap28 {
												res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28.IntVal)
											}
											return res_go_arrayMap28
										}())}))}
										goto end_branch_334
									case 1830062304:
										arrayIntrinsic_arg_296 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_296
										arrayIntrinsic_arg_297 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_fa
										_ = arrayIntrinsic_arg_297
										arrayIntrinsic_arg_300 := func(_dollar_m_18 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
											arrayIntrinsic_arg_298 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_298
											arrayIntrinsic_arg_299 := (_dollar_m_18).V1
											_ = arrayIntrinsic_arg_299
											return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_18).V0, func() []string {
												arr_val_arrayMap31 := arrayIntrinsic_arg_299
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
										_ = arrayIntrinsic_arg_300
										arrayIntrinsic_arg_301 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
										_ = arrayIntrinsic_arg_301
										arrayIntrinsic_arg_302 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_302
										arrayIntrinsic_arg_303 := gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_zArrayA)
										_ = arrayIntrinsic_arg_303
										__t334 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_a.IntVal)), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_arrayIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_empty, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap29 := arrayIntrinsic_arg_297
											_ = arr_val_arrayMap29
											arr_go_arrayMap29 := gopurs_runtime.ArrayValues(arr_val_arrayMap29)
											_ = arr_go_arrayMap29
											res_go_arrayMap29 := make([]string, len(arr_go_arrayMap29))
											for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29 {
												res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29.IntVal)
											}
											return res_go_arrayMap29
										}()), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
											arr_val_arrayMap29 := arrayIntrinsic_arg_301
											_ = arr_val_arrayMap29
											arr_go_arrayMap29 := arr_val_arrayMap29
											_ = arr_go_arrayMap29
											res_go_arrayMap29 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap29))
											for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29 {
												res_go_arrayMap29[i_arrayMap29] = arrayIntrinsic_arg_300(v_arrayMap29)
											}
											return res_go_arrayMap29
										}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap29 := arrayIntrinsic_arg_303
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
										goto end_branch_334
									case 3190619783:
										arrayIntrinsic_arg_304 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_304
										arrayIntrinsic_arg_305 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_nested.P_fa
										_ = arrayIntrinsic_arg_305
										arrayIntrinsic_arg_308 := func(_dollar_m_18 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
											arrayIntrinsic_arg_306 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_306
											arrayIntrinsic_arg_307 := (_dollar_m_18).V1
											_ = arrayIntrinsic_arg_307
											return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_18).V0, func() []string {
												arr_val_arrayMap32 := arrayIntrinsic_arg_307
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
										_ = arrayIntrinsic_arg_308
										arrayIntrinsic_arg_309 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
										_ = arrayIntrinsic_arg_309
										arrayIntrinsic_arg_310 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_310
										arrayIntrinsic_arg_311 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_nested.P_zArrayA)
										_ = arrayIntrinsic_arg_311
										__t334 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_nested.P_a.IntVal)), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_nested.P_arrayIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_nested.P_empty, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap30 := arrayIntrinsic_arg_305
											_ = arr_val_arrayMap30
											arr_go_arrayMap30 := gopurs_runtime.ArrayValues(arr_val_arrayMap30)
											_ = arr_go_arrayMap30
											res_go_arrayMap30 := make([]string, len(arr_go_arrayMap30))
											for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
												res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30.IntVal)
											}
											return res_go_arrayMap30
										}()), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
											arr_val_arrayMap30 := arrayIntrinsic_arg_309
											_ = arr_val_arrayMap30
											arr_go_arrayMap30 := arr_val_arrayMap30
											_ = arr_go_arrayMap30
											res_go_arrayMap30 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap30))
											for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
												res_go_arrayMap30[i_arrayMap30] = arrayIntrinsic_arg_308(v_arrayMap30)
											}
											return res_go_arrayMap30
										}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap30 := arrayIntrinsic_arg_311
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
										goto end_branch_334
									case 108241190:
										arrayIntrinsic_arg_312 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_312
										arrayIntrinsic_arg_313 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V3)
										_ = arrayIntrinsic_arg_313
										arrayIntrinsic_arg_314 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_314
										arrayIntrinsic_arg_315 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V4
										_ = arrayIntrinsic_arg_315
										arrayIntrinsic_arg_316 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_316
										arrayIntrinsic_arg_317 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V6.P_fa
										_ = arrayIntrinsic_arg_317
										arrayIntrinsic_arg_320 := func(_dollar_m_18 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
											arrayIntrinsic_arg_318 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_318
											arrayIntrinsic_arg_319 := (_dollar_m_18).V1
											_ = arrayIntrinsic_arg_319
											return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_18).V0, func() []string {
												arr_val_arrayMap31 := arrayIntrinsic_arg_319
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
										_ = arrayIntrinsic_arg_320
										arrayIntrinsic_arg_321 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
										_ = arrayIntrinsic_arg_321
										arrayIntrinsic_arg_322 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_322
										arrayIntrinsic_arg_323 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V6.P_zArrayA)
										_ = arrayIntrinsic_arg_323
										arrayIntrinsic_arg_324 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_324
										arrayIntrinsic_arg_325 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V7.P_nested.P_fa
										_ = arrayIntrinsic_arg_325
										arrayIntrinsic_arg_328 := func(_dollar_m_18 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
											arrayIntrinsic_arg_326 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_326
											arrayIntrinsic_arg_327 := (_dollar_m_18).V1
											_ = arrayIntrinsic_arg_327
											return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_18).V0, func() []string {
												arr_val_arrayMap32 := arrayIntrinsic_arg_327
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
										_ = arrayIntrinsic_arg_328
										arrayIntrinsic_arg_329 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
										_ = arrayIntrinsic_arg_329
										arrayIntrinsic_arg_330 := Get_Data_Show_showIntImpl()
										_ = arrayIntrinsic_arg_330
										arrayIntrinsic_arg_331 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V7.P_nested.P_zArrayA)
										_ = arrayIntrinsic_arg_331
										__t334 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap28 := arrayIntrinsic_arg_313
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
											arr_val_arrayMap28 := arrayIntrinsic_arg_315
											_ = arr_val_arrayMap28
											arr_go_arrayMap28 := gopurs_runtime.ArrayValues(arr_val_arrayMap28)
											_ = arr_go_arrayMap28
											res_go_arrayMap28 := make([]string, len(arr_go_arrayMap28))
											for i_arrayMap28, v_arrayMap28 := range arr_go_arrayMap28 {
												res_go_arrayMap28[i_arrayMap28] = Data_Show_ShowIntImpl(v_arrayMap28.IntVal)
											}
											return res_go_arrayMap28
										}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V5, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V6.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V6.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V6.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap29 := arrayIntrinsic_arg_317
											_ = arr_val_arrayMap29
											arr_go_arrayMap29 := gopurs_runtime.ArrayValues(arr_val_arrayMap29)
											_ = arr_go_arrayMap29
											res_go_arrayMap29 := make([]string, len(arr_go_arrayMap29))
											for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29 {
												res_go_arrayMap29[i_arrayMap29] = Data_Show_ShowIntImpl(v_arrayMap29.IntVal)
											}
											return res_go_arrayMap29
										}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V6.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
											arr_val_arrayMap29 := arrayIntrinsic_arg_321
											_ = arr_val_arrayMap29
											arr_go_arrayMap29 := arr_val_arrayMap29
											_ = arr_go_arrayMap29
											res_go_arrayMap29 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap29))
											for i_arrayMap29, v_arrayMap29 := range arr_go_arrayMap29 {
												res_go_arrayMap29[i_arrayMap29] = arrayIntrinsic_arg_320(v_arrayMap29)
											}
											return res_go_arrayMap29
										}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap29 := arrayIntrinsic_arg_323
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
										}()))}, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V7.P_nested.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V7.P_nested.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V7.P_nested.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap30 := arrayIntrinsic_arg_325
											_ = arr_val_arrayMap30
											arr_go_arrayMap30 := gopurs_runtime.ArrayValues(arr_val_arrayMap30)
											_ = arr_go_arrayMap30
											res_go_arrayMap30 := make([]string, len(arr_go_arrayMap30))
											for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
												res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30.IntVal)
											}
											return res_go_arrayMap30
										}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V7.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
											arr_val_arrayMap30 := arrayIntrinsic_arg_329
											_ = arr_val_arrayMap30
											arr_go_arrayMap30 := arr_val_arrayMap30
											_ = arr_go_arrayMap30
											res_go_arrayMap30 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap30))
											for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
												res_go_arrayMap30[i_arrayMap30] = arrayIntrinsic_arg_328(v_arrayMap30)
											}
											return res_go_arrayMap30
										}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
											arr_val_arrayMap30 := arrayIntrinsic_arg_331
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
										goto end_branch_334
									case 2066233029:
										arrayIntrinsic_arg_332 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
										_ = arrayIntrinsic_arg_332
										arrayIntrinsic_arg_333 := func() [][][]int64 {
											arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
												arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_17_290.UnsafePtr).V0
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
										_ = arrayIntrinsic_arg_333
										__t334 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
											arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
												arr_val_arrayMap28 := arrayIntrinsic_arg_333
												_ = arr_val_arrayMap28
												arrayIntrinsic_callback_334 := arrayIntrinsic_arg_332
												arr_go_arrayMap28 := arr_val_arrayMap28
												_ = arr_go_arrayMap28
												res_go_arrayMap28 := make([]gopurs_runtime.Value, len(arr_go_arrayMap28))
												for i_arrayMap28, v_arrayMap28 := range arr_go_arrayMap28 {
													res_go_arrayMap28[i_arrayMap28] = gopurs_runtime.Apply(arrayIntrinsic_callback_334, func() gopurs_runtime.Value {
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
										goto end_branch_334
									}
								}
								{
									__t334 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
								}
							end_branch_334:
								__local_var_18_291 := __t334
								_ = __local_var_18_291
								var __t362 bool
								if __local_var_18_291.Type == 9 {
									switch __local_var_18_291.IntVal {
									case 3852365315:
										var __t_tag_335 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_335
										var __t_and_338 bool = false
										if __t_tag_335.Type == 9 && __t_tag_335.IntVal == 3852365315 {
											__local_var_51_336 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V0
											__local_var_52_337 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0
											__t_and_338 = ((__local_var_51_336.StrVal()) == (__local_var_52_337.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_3_10_283.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V1)).IntVal) != (0))
										}
										__t362 = __t_and_338
										goto end_branch_362
									case 769986722:
										var __t_tag_339 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_339
										__t362 = (__t_tag_339.Type == 9 && __t_tag_339.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0))
										goto end_branch_362
									case 2727978561:
										var __t_tag_340 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_340
										var __t_and_343 bool = false
										if __t_tag_340.Type == 9 && __t_tag_340.IntVal == 2727978561 {
											arrayEq_arg_341 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V0
											_ = arrayEq_arg_341
											arrayEq_arg_342 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0
											_ = arrayEq_arg_342
											__t_and_343 = func() bool {
												arrayEq_leftValue := arrayEq_arg_341
												arrayEq_rightValue := arrayEq_arg_342
												return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
												return true
											}()
										}
										__t362 = __t_and_343
										goto end_branch_362
									case 1830062304:
										var __t_tag_344 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_344
										__t362 = (__t_tag_344.Type == 9 && __t_tag_344.IntVal == 1830062304) && (Call_Main___gopurs_lifted_4(__local_var_11_284, __local_var_12_285, __local_var_13_286, __local_var_14_287, _dollar_cse_3_10_283, BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V0), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0)))
										goto end_branch_362
									case 3190619783:
										var __t_tag_345 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_345
										__t362 = (__t_tag_345.Type == 9 && __t_tag_345.IntVal == 3190619783) && (Call_Main___gopurs_lifted_4(__local_var_11_284, __local_var_12_285, __local_var_13_286, __local_var_14_287, _dollar_cse_3_10_283, BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V0.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0.P_nested)))
										goto end_branch_362
									case 108241190:
										var __t_tag_346 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_346
										var __t_and_359 bool = false
										if __t_tag_346.Type == 9 && __t_tag_346.IntVal == 108241190 {
											var __t_and_349 bool = false
											if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V0) {
												__local_var_53_347 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V1
												__local_var_54_348 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V1
												__t_and_349 = (__local_var_53_347.StrVal()) == (__local_var_54_348.StrVal())
											}
											var __t_and_352 bool = false
											if __t_and_349 {
												arrayEq_arg_350 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V2
												_ = arrayEq_arg_350
												arrayEq_arg_351 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V2
												_ = arrayEq_arg_351
												__t_and_352 = func() bool {
													arrayEq_leftValue := arrayEq_arg_350
													arrayEq_rightValue := arrayEq_arg_351
													arrayEq_left_352 := arrayEq_leftValue
													_ = arrayEq_left_352
													arrayEq_right_352 := arrayEq_rightValue
													_ = arrayEq_right_352
													return gopurs_runtime.EqualIntArray(arrayEq_left_352, arrayEq_right_352)
													return true
												}()
											}
											var __t_and_355 bool = false
											if (__t_and_352) && ((gopurs_runtime.Apply2(_dollar_cse_3_10_283.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V3)).IntVal) != (0)) {
												arrayEq_arg_353 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V4
												_ = arrayEq_arg_353
												arrayEq_arg_354 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V4
												_ = arrayEq_arg_354
												__t_and_355 = func() bool {
													arrayEq_leftValue := arrayEq_arg_353
													arrayEq_rightValue := arrayEq_arg_354
													return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
													return true
												}()
											}
											var __t_and_358 bool = false
											if __t_and_355 {
												arrayEq_arg_356 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V5
												_ = arrayEq_arg_356
												arrayEq_arg_357 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V5
												_ = arrayEq_arg_357
												__t_and_358 = func() bool {
													arrayEq_leftValue := arrayEq_arg_356
													arrayEq_rightValue := arrayEq_arg_357
													if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
														return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
													} else {
														return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
													}
													return true
												}()
											}
											__t_and_359 = ((__t_and_358) && (Call_Main___gopurs_lifted_4(__local_var_11_284, __local_var_12_285, __local_var_13_286, __local_var_14_287, _dollar_cse_3_10_283, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V6), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_4(__local_var_11_284, __local_var_12_285, __local_var_13_286, __local_var_14_287, _dollar_cse_3_10_283, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V7.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m5R().UnsafePtr).V7.P_nested)))
										}
										__t362 = __t_and_359
										goto end_branch_362
									}
								}
								{
									var __t_and_361 bool = false
									if __local_var_18_291.Type == 9 && __local_var_18_291.IntVal == 2066233029 {
										var __t_tag_360 gopurs_runtime.Value = Get_Main_m5R()
										_ = __t_tag_360
										__t_and_361 = (__t_tag_360.Type == 9 && __t_tag_360.IntVal == 2066233029) && ((gopurs_runtime.Apply2(_dollar_cse_46_16_289.V0, func() gopurs_runtime.Value {
											arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_18_291.UnsafePtr).V0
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
									__t362 = __t_and_361
								}
							end_branch_362:
								__local_var_10_282 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - M5", 8), gopurs_runtime.Bool(__t362))
								__local_var_11_363 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									_unused66_11_364 := gopurs_runtime.Apply(__local_var_10_282, gopurs_runtime.Value{})
									_ = _unused66_11_364
									__ffi_effect_arg_366 := "map - M6"
									_ = __ffi_effect_arg_366
									var _dollar_cse_3_12_367 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_13()))
									_ = _dollar_cse_3_12_367
									__local_var_13_368 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3488646686_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_13 gopurs_runtime.Value, _dollar_y_14 gopurs_runtime.Value) gopurs_runtime.Value {
										return gopurs_runtime.Bool((((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(_dollar_cse_3_12_367.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_13.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_14.UnsafePtr).V1).IntVal) != (0)))
									})})))})
									_ = __local_var_13_368
									__local_var_14_369 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
									_ = __local_var_14_369
									__local_var_15_370 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
									_ = __local_var_15_370
									var __local_var_16_371 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_14()))
									_ = __local_var_16_371
									var _dollar_cse_46_18_373 *Constructor_Data_Eq_Eq[[][][]gopurs_runtime.Value] = Rebox_Main_3790796878_1161550504(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1939691112_3790796878(_dollar_cse_3_12_367))}))))
									_ = _dollar_cse_46_18_373
									__local_var_19_374 := Get_Main_m6L()
									_ = __local_var_19_374
									var __t418 gopurs_runtime.Value
									if __local_var_19_374.Type == 9 {
										switch __local_var_19_374.IntVal {
										case 3852365315:
											arrayIntrinsic_arg_376 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_376
											arrayIntrinsic_arg_377 := gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V1)
											_ = arrayIntrinsic_arg_377
											__t418 = gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer((&Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.IntVal)), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap30 := arrayIntrinsic_arg_377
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
											goto end_branch_418
										case 769986722:
											__t418 = __local_var_19_374
											goto end_branch_418
										case 2727978561:
											arrayIntrinsic_arg_378 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_378
											arrayIntrinsic_arg_379 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0
											_ = arrayIntrinsic_arg_379
											__t418 = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap30 := arrayIntrinsic_arg_379
												_ = arr_val_arrayMap30
												arr_go_arrayMap30 := gopurs_runtime.ArrayValues(arr_val_arrayMap30)
												_ = arr_go_arrayMap30
												res_go_arrayMap30 := make([]string, len(arr_go_arrayMap30))
												for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
													res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30.IntVal)
												}
												return res_go_arrayMap30
											}())}))}
											goto end_branch_418
										case 1830062304:
											arrayIntrinsic_arg_380 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_380
											arrayIntrinsic_arg_381 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_fa
											_ = arrayIntrinsic_arg_381
											arrayIntrinsic_arg_384 := func(_dollar_m_20 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
												arrayIntrinsic_arg_382 := Get_Data_Show_showIntImpl()
												_ = arrayIntrinsic_arg_382
												arrayIntrinsic_arg_383 := (_dollar_m_20).V1
												_ = arrayIntrinsic_arg_383
												return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_20).V0, func() []string {
													arr_val_arrayMap33 := arrayIntrinsic_arg_383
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
											_ = arrayIntrinsic_arg_384
											arrayIntrinsic_arg_385 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
											_ = arrayIntrinsic_arg_385
											arrayIntrinsic_arg_386 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_386
											arrayIntrinsic_arg_387 := gopurs_runtime.Array((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_zArrayA)
											_ = arrayIntrinsic_arg_387
											__t418 = gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_a.IntVal)), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_arrayIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_empty, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_fIgnore, gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap31 := arrayIntrinsic_arg_381
												_ = arr_val_arrayMap31
												arr_go_arrayMap31 := gopurs_runtime.ArrayValues(arr_val_arrayMap31)
												_ = arr_go_arrayMap31
												res_go_arrayMap31 := make([]string, len(arr_go_arrayMap31))
												for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31 {
													res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31.IntVal)
												}
												return res_go_arrayMap31
											}()), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
												arr_val_arrayMap31 := arrayIntrinsic_arg_385
												_ = arr_val_arrayMap31
												arr_go_arrayMap31 := arr_val_arrayMap31
												_ = arr_go_arrayMap31
												res_go_arrayMap31 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap31))
												for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31 {
													res_go_arrayMap31[i_arrayMap31] = arrayIntrinsic_arg_384(v_arrayMap31)
												}
												return res_go_arrayMap31
											}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap31 := arrayIntrinsic_arg_387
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
											goto end_branch_418
										case 3190619783:
											arrayIntrinsic_arg_388 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_388
											arrayIntrinsic_arg_389 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_nested.P_fa
											_ = arrayIntrinsic_arg_389
											arrayIntrinsic_arg_392 := func(_dollar_m_20 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
												arrayIntrinsic_arg_390 := Get_Data_Show_showIntImpl()
												_ = arrayIntrinsic_arg_390
												arrayIntrinsic_arg_391 := (_dollar_m_20).V1
												_ = arrayIntrinsic_arg_391
												return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_20).V0, func() []string {
													arr_val_arrayMap34 := arrayIntrinsic_arg_391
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
											_ = arrayIntrinsic_arg_392
											arrayIntrinsic_arg_393 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
											_ = arrayIntrinsic_arg_393
											arrayIntrinsic_arg_394 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_394
											arrayIntrinsic_arg_395 := gopurs_runtime.Array((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_nested.P_zArrayA)
											_ = arrayIntrinsic_arg_395
											__t418 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_nested.P_a.IntVal)), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_nested.P_arrayIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_nested.P_empty, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap32 := arrayIntrinsic_arg_389
												_ = arr_val_arrayMap32
												arr_go_arrayMap32 := gopurs_runtime.ArrayValues(arr_val_arrayMap32)
												_ = arr_go_arrayMap32
												res_go_arrayMap32 := make([]string, len(arr_go_arrayMap32))
												for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32 {
													res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32.IntVal)
												}
												return res_go_arrayMap32
											}()), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
												arr_val_arrayMap32 := arrayIntrinsic_arg_393
												_ = arr_val_arrayMap32
												arr_go_arrayMap32 := arr_val_arrayMap32
												_ = arr_go_arrayMap32
												res_go_arrayMap32 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap32))
												for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32 {
													res_go_arrayMap32[i_arrayMap32] = arrayIntrinsic_arg_392(v_arrayMap32)
												}
												return res_go_arrayMap32
											}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap32 := arrayIntrinsic_arg_395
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
											goto end_branch_418
										case 108241190:
											arrayIntrinsic_arg_396 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_396
											arrayIntrinsic_arg_397 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V3)
											_ = arrayIntrinsic_arg_397
											arrayIntrinsic_arg_398 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_398
											arrayIntrinsic_arg_399 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V4
											_ = arrayIntrinsic_arg_399
											arrayIntrinsic_arg_400 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_400
											arrayIntrinsic_arg_401 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V6.P_fa
											_ = arrayIntrinsic_arg_401
											arrayIntrinsic_arg_404 := func(_dollar_m_20 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
												arrayIntrinsic_arg_402 := Get_Data_Show_showIntImpl()
												_ = arrayIntrinsic_arg_402
												arrayIntrinsic_arg_403 := (_dollar_m_20).V1
												_ = arrayIntrinsic_arg_403
												return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_20).V0, func() []string {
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
											_ = arrayIntrinsic_arg_404
											arrayIntrinsic_arg_405 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V6.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
											_ = arrayIntrinsic_arg_405
											arrayIntrinsic_arg_406 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_406
											arrayIntrinsic_arg_407 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V6.P_zArrayA)
											_ = arrayIntrinsic_arg_407
											arrayIntrinsic_arg_408 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_408
											arrayIntrinsic_arg_409 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V7.P_nested.P_fa
											_ = arrayIntrinsic_arg_409
											arrayIntrinsic_arg_412 := func(_dollar_m_20 *Constructor_Data_Tuple_Tuple[int64, []int64]) *Constructor_Data_Tuple_Tuple[int64, []string] {
												arrayIntrinsic_arg_410 := Get_Data_Show_showIntImpl()
												_ = arrayIntrinsic_arg_410
												arrayIntrinsic_arg_411 := (_dollar_m_20).V1
												_ = arrayIntrinsic_arg_411
												return (&Constructor_Data_Tuple_Tuple[int64, []string]{1, (_dollar_m_20).V0, func() []string {
													arr_val_arrayMap34 := arrayIntrinsic_arg_411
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
											_ = arrayIntrinsic_arg_412
											arrayIntrinsic_arg_413 := gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V7.P_nested.P_recursiveA, 2339352186, Rebox_Main_749979413_138441832), Rebox_Main_138441832_690815662)
											_ = arrayIntrinsic_arg_413
											arrayIntrinsic_arg_414 := Get_Data_Show_showIntImpl()
											_ = arrayIntrinsic_arg_414
											arrayIntrinsic_arg_415 := gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V7.P_nested.P_zArrayA)
											_ = arrayIntrinsic_arg_415
											__t418 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0, gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V1.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V2, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap30 := arrayIntrinsic_arg_397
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
												arr_val_arrayMap30 := arrayIntrinsic_arg_399
												_ = arr_val_arrayMap30
												arr_go_arrayMap30 := gopurs_runtime.ArrayValues(arr_val_arrayMap30)
												_ = arr_go_arrayMap30
												res_go_arrayMap30 := make([]string, len(arr_go_arrayMap30))
												for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
													res_go_arrayMap30[i_arrayMap30] = Data_Show_ShowIntImpl(v_arrayMap30.IntVal)
												}
												return res_go_arrayMap30
											}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V5, GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V6.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V6.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V6.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V6.P_fIgnore, gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap31 := arrayIntrinsic_arg_401
												_ = arr_val_arrayMap31
												arr_go_arrayMap31 := gopurs_runtime.ArrayValues(arr_val_arrayMap31)
												_ = arr_go_arrayMap31
												res_go_arrayMap31 := make([]string, len(arr_go_arrayMap31))
												for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31 {
													res_go_arrayMap31[i_arrayMap31] = Data_Show_ShowIntImpl(v_arrayMap31.IntVal)
												}
												return res_go_arrayMap31
											}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V6.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
												arr_val_arrayMap31 := arrayIntrinsic_arg_405
												_ = arr_val_arrayMap31
												arr_go_arrayMap31 := arr_val_arrayMap31
												_ = arr_go_arrayMap31
												res_go_arrayMap31 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap31))
												for i_arrayMap31, v_arrayMap31 := range arr_go_arrayMap31 {
													res_go_arrayMap31[i_arrayMap31] = arrayIntrinsic_arg_404(v_arrayMap31)
												}
												return res_go_arrayMap31
											}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap31 := arrayIntrinsic_arg_407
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
											}()))}, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V7.P_nested.P_a.IntVal)), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V7.P_nested.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V7.P_nested.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap32 := arrayIntrinsic_arg_409
												_ = arr_val_arrayMap32
												arr_go_arrayMap32 := gopurs_runtime.ArrayValues(arr_val_arrayMap32)
												_ = arr_go_arrayMap32
												res_go_arrayMap32 := make([]string, len(arr_go_arrayMap32))
												for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32 {
													res_go_arrayMap32[i_arrayMap32] = Data_Show_ShowIntImpl(v_arrayMap32.IntVal)
												}
												return res_go_arrayMap32
											}()), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V7.P_nested.P_ignore, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []string] {
												arr_val_arrayMap32 := arrayIntrinsic_arg_413
												_ = arr_val_arrayMap32
												arr_go_arrayMap32 := arr_val_arrayMap32
												_ = arr_go_arrayMap32
												res_go_arrayMap32 := make([]*Constructor_Data_Tuple_Tuple[int64, []string], len(arr_go_arrayMap32))
												for i_arrayMap32, v_arrayMap32 := range arr_go_arrayMap32 {
													res_go_arrayMap32[i_arrayMap32] = arrayIntrinsic_arg_412(v_arrayMap32)
												}
												return res_go_arrayMap32
											}(), 2339352186, Rebox_Main_1200068938_138441832), Rebox_Main_138441832_749979413), gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
												arr_val_arrayMap32 := arrayIntrinsic_arg_415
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
											goto end_branch_418
										case 2066233029:
											arrayIntrinsic_arg_416 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Show_showIntImpl()))
											_ = arrayIntrinsic_arg_416
											arrayIntrinsic_arg_417 := func() [][][]int64 {
												arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
													arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_374.UnsafePtr).V0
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
											_ = arrayIntrinsic_arg_417
											__t418 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
												arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
													arr_val_arrayMap30 := arrayIntrinsic_arg_417
													_ = arr_val_arrayMap30
													arrayIntrinsic_callback_418 := arrayIntrinsic_arg_416
													arr_go_arrayMap30 := arr_val_arrayMap30
													_ = arr_go_arrayMap30
													res_go_arrayMap30 := make([]gopurs_runtime.Value, len(arr_go_arrayMap30))
													for i_arrayMap30, v_arrayMap30 := range arr_go_arrayMap30 {
														res_go_arrayMap30[i_arrayMap30] = gopurs_runtime.Apply(arrayIntrinsic_callback_418, func() gopurs_runtime.Value {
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
											goto end_branch_418
										}
									}
									{
										__t418 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
									}
								end_branch_418:
									__local_var_20_375 := __t418
									_ = __local_var_20_375
									var __t446 bool
									if __local_var_20_375.Type == 9 {
										switch __local_var_20_375.IntVal {
										case 3852365315:
											var __t_tag_419 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_419
											var __t_and_422 bool = false
											if __t_tag_419.Type == 9 && __t_tag_419.IntVal == 3852365315 {
												__local_var_56_420 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V0
												__local_var_57_421 := (*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0
												__t_and_422 = ((__local_var_56_420.StrVal()) == (__local_var_57_421.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_3_12_367.V0, gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M0[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V1)).IntVal) != (0))
											}
											__t446 = __t_and_422
											goto end_branch_446
										case 769986722:
											var __t_tag_423 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_423
											__t446 = (__t_tag_423.Type == 9 && __t_tag_423.IntVal == 769986722) && (((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V0) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0))
											goto end_branch_446
										case 2727978561:
											var __t_tag_424 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_424
											var __t_and_427 bool = false
											if __t_tag_424.Type == 9 && __t_tag_424.IntVal == 2727978561 {
												arrayEq_arg_425 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V0
												_ = arrayEq_arg_425
												arrayEq_arg_426 := (*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0
												_ = arrayEq_arg_426
												__t_and_427 = func() bool {
													arrayEq_leftValue := arrayEq_arg_425
													arrayEq_rightValue := arrayEq_arg_426
													return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
													return true
												}()
											}
											__t446 = __t_and_427
											goto end_branch_446
										case 1830062304:
											var __t_tag_428 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_428
											__t446 = (__t_tag_428.Type == 9 && __t_tag_428.IntVal == 1830062304) && (Call_Main___gopurs_lifted_5(__local_var_13_368, __local_var_14_369, __local_var_15_370, __local_var_16_371, _dollar_cse_3_12_367, BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V0), BoxRec_Main_2333658174((*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0)))
											goto end_branch_446
										case 3190619783:
											var __t_tag_429 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_429
											__t446 = (__t_tag_429.Type == 9 && __t_tag_429.IntVal == 3190619783) && (Call_Main___gopurs_lifted_5(__local_var_13_368, __local_var_14_369, __local_var_15_370, __local_var_16_371, _dollar_cse_3_12_367, BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V0.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0.P_nested)))
											goto end_branch_446
										case 108241190:
											var __t_tag_430 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_430
											var __t_and_443 bool = false
											if __t_tag_430.Type == 9 && __t_tag_430.IntVal == 108241190 {
												var __t_and_433 bool = false
												if ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V0) == ((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V0) {
													__local_var_58_431 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V1
													__local_var_59_432 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V1
													__t_and_433 = (__local_var_58_431.StrVal()) == (__local_var_59_432.StrVal())
												}
												var __t_and_436 bool = false
												if __t_and_433 {
													arrayEq_arg_434 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V2
													_ = arrayEq_arg_434
													arrayEq_arg_435 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V2
													_ = arrayEq_arg_435
													__t_and_436 = func() bool {
														arrayEq_leftValue := arrayEq_arg_434
														arrayEq_rightValue := arrayEq_arg_435
														arrayEq_left_436 := arrayEq_leftValue
														_ = arrayEq_left_436
														arrayEq_right_436 := arrayEq_rightValue
														_ = arrayEq_right_436
														return gopurs_runtime.EqualIntArray(arrayEq_left_436, arrayEq_right_436)
														return true
													}()
												}
												var __t_and_439 bool = false
												if (__t_and_436) && ((gopurs_runtime.Apply2(_dollar_cse_3_12_367.V0, gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V3)).IntVal) != (0)) {
													arrayEq_arg_437 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V4
													_ = arrayEq_arg_437
													arrayEq_arg_438 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V4
													_ = arrayEq_arg_438
													__t_and_439 = func() bool {
														arrayEq_leftValue := arrayEq_arg_437
														arrayEq_rightValue := arrayEq_arg_438
														return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
														return true
													}()
												}
												var __t_and_442 bool = false
												if __t_and_439 {
													arrayEq_arg_440 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V5
													_ = arrayEq_arg_440
													arrayEq_arg_441 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V5
													_ = arrayEq_arg_441
													__t_and_442 = func() bool {
														arrayEq_leftValue := arrayEq_arg_440
														arrayEq_rightValue := arrayEq_arg_441
														if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
															return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
														} else {
															return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
														}
														return true
													}()
												}
												__t_and_443 = ((__t_and_442) && (Call_Main___gopurs_lifted_5(__local_var_13_368, __local_var_14_369, __local_var_15_370, __local_var_16_371, _dollar_cse_3_12_367, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V6), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_5(__local_var_13_368, __local_var_14_369, __local_var_15_370, __local_var_16_371, _dollar_cse_3_12_367, BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V7.P_nested), BoxRec_Main_2333658174((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(Get_Main_m6R().UnsafePtr).V7.P_nested)))
											}
											__t446 = __t_and_443
											goto end_branch_446
										}
									}
									{
										var __t_and_445 bool = false
										if __local_var_20_375.Type == 9 && __local_var_20_375.IntVal == 2066233029 {
											var __t_tag_444 gopurs_runtime.Value = Get_Main_m6R()
											_ = __t_tag_444
											__t_and_445 = (__t_tag_444.Type == 9 && __t_tag_444.IntVal == 2066233029) && ((gopurs_runtime.Apply2(_dollar_cse_46_18_373.V0, func() gopurs_runtime.Value {
												arr := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_20_375.UnsafePtr).V0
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
										__t446 = __t_and_445
									}
								end_branch_446:
									__ffi_effect_arg_447 := __t446
									return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_366, __ffi_effect_arg_447)
								})
								__local_var_12_448 := __local_var_11_363
								return gopurs_runtime.Apply(__local_var_12_448, gopurs_runtime.Value{})
							}
							__local_var_10_449 := __local_var_9_280
							return __local_var_10_449(gopurs_runtime.Value{})
						}
						__local_var_8_450 := __local_var_7_197
						return __local_var_8_450(gopurs_runtime.Value{})
					}
					__local_var_6_451 := __local_var_5_175
					return __local_var_6_451(gopurs_runtime.Value{})
				}
				__local_var_4_452 := __local_var_3_92
				return __local_var_4_452(gopurs_runtime.Value{})
			})
			__local_var_2_453 := __local_var_1_81
			return __local_var_2_453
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
			__native_fn_8 := func(_dollar_v4_0 GRec_Main_1615181700) gopurs_runtime.Value {
				arrayIntrinsic_arg_0 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := _dollar_v4_0.P_nested.P_fa
				_ = arrayIntrinsic_arg_1
				arrayIntrinsic_arg_4 := func(_dollar_m_1 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arrayIntrinsic_arg_2 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_2
					arrayIntrinsic_arg_3 := (_dollar_m_1).V1
					_ = arrayIntrinsic_arg_3
					return (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (_dollar_m_1).V0, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap10 := arrayIntrinsic_arg_3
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
				_ = arrayIntrinsic_arg_4
				arrayIntrinsic_arg_5 := _dollar_v4_0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_5
				arrayIntrinsic_arg_6 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_6
				arrayIntrinsic_arg_7 := _dollar_v4_0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_7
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
					arr_val_arrayMap8 := arrayIntrinsic_arg_5
					_ = arr_val_arrayMap8
					arr_go_arrayMap8 := arr_val_arrayMap8
					_ = arr_go_arrayMap8
					res_go_arrayMap8 := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(arr_go_arrayMap8))
					for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
						res_go_arrayMap8[i_arrayMap8] = arrayIntrinsic_arg_4(v_arrayMap8)
					}
					return res_go_arrayMap8
				}(), 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap8 := arrayIntrinsic_arg_7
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
			arrayIntrinsic_arg_9 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_v4_0 gopurs_runtime.Value) gopurs_runtime.Value {
				return __native_fn_8(func() struct {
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
			}), __native_fn_8)))
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
				arr := [][][]struct {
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
										return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2937441285(orig.P_nested))
									}()
								}
								return gopurs_runtime.Array(boxed)
							}()
						}
						return gopurs_runtime.Array(boxed)
					}()
				}
				return gopurs_runtime.Array(boxed)
			}())
			_ = arrayIntrinsic_arg_10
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
						arr_val_arrayMap2 := arrayIntrinsic_arg_10
						_ = arr_val_arrayMap2
						arrayIntrinsic_callback_11 := arrayIntrinsic_arg_9
						arr_go_arrayMap2 := arr_val_arrayMap2
						_ = arr_go_arrayMap2
						res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
						for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
							res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_11, v_arrayMap2)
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
				arrayIntrinsic_arg_4 := func(_dollar_m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arrayIntrinsic_arg_2 := _dollar_f_1
					_ = arrayIntrinsic_arg_2
					arrayIntrinsic_arg_3 := (_dollar_m_3).V1
					_ = arrayIntrinsic_arg_3
					return (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (_dollar_m_3).V0, func() []gopurs_runtime.Value {
						arr_val_arrayMap7 := arrayIntrinsic_arg_3
						_ = arr_val_arrayMap7
						arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
						arr_go_arrayMap7 := arr_val_arrayMap7
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap7)
						}
						return res_go_arrayMap7
					}()})
				}
				_ = arrayIntrinsic_arg_4
				arrayIntrinsic_arg_5 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_recursiveA
				_ = arrayIntrinsic_arg_5
				arrayIntrinsic_arg_6 := _dollar_f_1
				_ = arrayIntrinsic_arg_6
				arrayIntrinsic_arg_7 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_zArrayA
				_ = arrayIntrinsic_arg_7
				return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2333658174{gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_a), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_arrayIgnore, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_empty, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_fa), (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_ignore, func() []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arr_val_arrayMap5 := arrayIntrinsic_arg_5
					_ = arr_val_arrayMap5
					arr_go_arrayMap5 := arr_val_arrayMap5
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_4(v_arrayMap5)
					}
					return res_go_arrayMap5
				}(), func() []gopurs_runtime.Value {
					arr_val_arrayMap5 := arrayIntrinsic_arg_7
					_ = arr_val_arrayMap5
					arrayIntrinsic_callback_8 := arrayIntrinsic_arg_6
					arr_go_arrayMap5 := arr_val_arrayMap5
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_8, v_arrayMap5)
					}
					return res_go_arrayMap5
				}()}}))}
			case 3190619783:
				arrayIntrinsic_arg_10 := func(_dollar_m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arrayIntrinsic_arg_8 := _dollar_f_1
					_ = arrayIntrinsic_arg_8
					arrayIntrinsic_arg_9 := (_dollar_m_3).V1
					_ = arrayIntrinsic_arg_9
					return (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (_dollar_m_3).V0, func() []gopurs_runtime.Value {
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
				_ = arrayIntrinsic_arg_10
				arrayIntrinsic_arg_11 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_11
				arrayIntrinsic_arg_12 := _dollar_f_1
				_ = arrayIntrinsic_arg_12
				arrayIntrinsic_arg_13 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_13
				return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_a), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_arrayIgnore, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_empty, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_fa), (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested.P_ignore, func() []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arr_val_arrayMap6 := arrayIntrinsic_arg_11
					_ = arr_val_arrayMap6
					arr_go_arrayMap6 := arr_val_arrayMap6
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_10(v_arrayMap6)
					}
					return res_go_arrayMap6
				}(), func() []gopurs_runtime.Value {
					arr_val_arrayMap6 := arrayIntrinsic_arg_13
					_ = arr_val_arrayMap6
					arrayIntrinsic_callback_14 := arrayIntrinsic_arg_12
					arr_go_arrayMap6 := arr_val_arrayMap6
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_14, v_arrayMap6)
					}
					return res_go_arrayMap6
				}()}}}))}
			case 108241190:
				arrayIntrinsic_arg_14 := _dollar_f_1
				_ = arrayIntrinsic_arg_14
				arrayIntrinsic_arg_15 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V3
				_ = arrayIntrinsic_arg_15
				arrayIntrinsic_arg_18 := func(_dollar_m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arrayIntrinsic_arg_16 := _dollar_f_1
					_ = arrayIntrinsic_arg_16
					arrayIntrinsic_arg_17 := (_dollar_m_3).V1
					_ = arrayIntrinsic_arg_17
					return (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (_dollar_m_3).V0, func() []gopurs_runtime.Value {
						arr_val_arrayMap7 := arrayIntrinsic_arg_17
						_ = arr_val_arrayMap7
						arrayIntrinsic_callback_18 := arrayIntrinsic_arg_16
						arr_go_arrayMap7 := arr_val_arrayMap7
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_18, v_arrayMap7)
						}
						return res_go_arrayMap7
					}()})
				}
				_ = arrayIntrinsic_arg_18
				arrayIntrinsic_arg_19 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_recursiveA
				_ = arrayIntrinsic_arg_19
				arrayIntrinsic_arg_20 := _dollar_f_1
				_ = arrayIntrinsic_arg_20
				arrayIntrinsic_arg_21 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_zArrayA
				_ = arrayIntrinsic_arg_21
				arrayIntrinsic_arg_24 := func(_dollar_m_3 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arrayIntrinsic_arg_22 := _dollar_f_1
					_ = arrayIntrinsic_arg_22
					arrayIntrinsic_arg_23 := (_dollar_m_3).V1
					_ = arrayIntrinsic_arg_23
					return (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (_dollar_m_3).V0, func() []gopurs_runtime.Value {
						arr_val_arrayMap8 := arrayIntrinsic_arg_23
						_ = arr_val_arrayMap8
						arrayIntrinsic_callback_24 := arrayIntrinsic_arg_22
						arr_go_arrayMap8 := arr_val_arrayMap8
						_ = arr_go_arrayMap8
						res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
						for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
							res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_24, v_arrayMap8)
						}
						return res_go_arrayMap8
					}()})
				}
				_ = arrayIntrinsic_arg_24
				arrayIntrinsic_arg_25 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_25
				arrayIntrinsic_arg_26 := _dollar_f_1
				_ = arrayIntrinsic_arg_26
				arrayIntrinsic_arg_27 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_27
				return gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V2, func() []gopurs_runtime.Value {
					arr_val_arrayMap4 := arrayIntrinsic_arg_15
					_ = arr_val_arrayMap4
					arrayIntrinsic_callback_16 := arrayIntrinsic_arg_14
					arr_go_arrayMap4 := arr_val_arrayMap4
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_16, v_arrayMap4)
					}
					return res_go_arrayMap4
				}(), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V4), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V5, GRec_Main_2333658174{gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_a), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_fa), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V6.P_ignore, func() []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arr_val_arrayMap5 := arrayIntrinsic_arg_19
					_ = arr_val_arrayMap5
					arr_go_arrayMap5 := arr_val_arrayMap5
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_18(v_arrayMap5)
					}
					return res_go_arrayMap5
				}(), func() []gopurs_runtime.Value {
					arr_val_arrayMap5 := arrayIntrinsic_arg_21
					_ = arr_val_arrayMap5
					arrayIntrinsic_callback_22 := arrayIntrinsic_arg_20
					arr_go_arrayMap5 := arr_val_arrayMap5
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_22, v_arrayMap5)
					}
					return res_go_arrayMap5
				}()}, GRec_Main_1615181700{GRec_Main_2333658174{gopurs_runtime.Apply(_dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_a), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_arrayIgnore, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_empty, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_fa), (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V7.P_nested.P_ignore, func() []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arr_val_arrayMap6 := arrayIntrinsic_arg_25
					_ = arr_val_arrayMap6
					arr_go_arrayMap6 := arr_val_arrayMap6
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_24(v_arrayMap6)
					}
					return res_go_arrayMap6
				}(), func() []gopurs_runtime.Value {
					arr_val_arrayMap6 := arrayIntrinsic_arg_27
					_ = arr_val_arrayMap6
					arrayIntrinsic_callback_28 := arrayIntrinsic_arg_26
					arr_go_arrayMap6 := arr_val_arrayMap6
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]gopurs_runtime.Value, len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.Apply(arrayIntrinsic_callback_28, v_arrayMap6)
					}
					return res_go_arrayMap6
				}()}}}))}
			case 2066233029:
				arrayIntrinsic_arg_28 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), _dollar_f_1))
				_ = arrayIntrinsic_arg_28
				arrayIntrinsic_arg_29 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0
				_ = arrayIntrinsic_arg_29
				return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() [][][]gopurs_runtime.Value {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap4 := arrayIntrinsic_arg_29
						_ = arr_val_arrayMap4
						arrayIntrinsic_callback_30 := arrayIntrinsic_arg_28
						arr_go_arrayMap4 := arr_val_arrayMap4
						_ = arr_go_arrayMap4
						res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
						for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
							res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_30, func() gopurs_runtime.Value {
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
			__native_fn_6 := func(_dollar_v4_4 GRec_Main_1615181700) gopurs_runtime.Value {
				arrayIntrinsic_arg_2 := func(_dollar_m_5 *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arrayIntrinsic_arg_0 := _dollar_f_1
					_ = arrayIntrinsic_arg_0
					arrayIntrinsic_arg_1 := (_dollar_m_5).V1
					_ = arrayIntrinsic_arg_1
					return (&Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value]{1, (_dollar_m_5).V0, func() []gopurs_runtime.Value {
						arr_val_arrayMap12 := arrayIntrinsic_arg_1
						_ = arr_val_arrayMap12
						arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
						arr_go_arrayMap12 := arr_val_arrayMap12
						_ = arr_go_arrayMap12
						res_go_arrayMap12 := make([]gopurs_runtime.Value, len(arr_go_arrayMap12))
						for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
							res_go_arrayMap12[i_arrayMap12] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, v_arrayMap12)
						}
						return res_go_arrayMap12
					}()})
				}
				_ = arrayIntrinsic_arg_2
				arrayIntrinsic_arg_3 := _dollar_v4_4.P_nested.P_recursiveA
				_ = arrayIntrinsic_arg_3
				arrayIntrinsic_arg_4 := _dollar_f_1
				_ = arrayIntrinsic_arg_4
				arrayIntrinsic_arg_5 := _dollar_v4_4.P_nested.P_zArrayA
				_ = arrayIntrinsic_arg_5
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Apply(_dollar_f_1, _dollar_v4_4.P_nested.P_a), gopurs_runtime.IntArray(_dollar_v4_4.P_nested.P_arrayIgnore), func() gopurs_runtime.Value {
					orig := _dollar_v4_4.P_nested.P_empty
					_ = orig
					return gopurs_runtime.RecordDict0()
				}(), _dollar_v4_4.P_nested.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, _dollar_v4_4.P_nested.P_fa), gopurs_runtime.Int(_dollar_v4_4.P_nested.P_ignore), gopurs_runtime.BoxReboxedStructPtrSlice(func() []*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value] {
					arr_val_arrayMap10 := arrayIntrinsic_arg_3
					_ = arr_val_arrayMap10
					arr_go_arrayMap10 := arr_val_arrayMap10
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]*Constructor_Data_Tuple_Tuple[int64, []gopurs_runtime.Value], len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						res_go_arrayMap10[i_arrayMap10] = arrayIntrinsic_arg_2(v_arrayMap10)
					}
					return res_go_arrayMap10
				}(), 2339352186, Rebox_Main_749979413_138441832), gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap10 := arrayIntrinsic_arg_5
					_ = arr_val_arrayMap10
					arrayIntrinsic_callback_6 := arrayIntrinsic_arg_4
					arr_go_arrayMap10 := arr_val_arrayMap10
					_ = arr_go_arrayMap10
					res_go_arrayMap10 := make([]gopurs_runtime.Value, len(arr_go_arrayMap10))
					for i_arrayMap10, v_arrayMap10 := range arr_go_arrayMap10 {
						res_go_arrayMap10[i_arrayMap10] = gopurs_runtime.Apply(arrayIntrinsic_callback_6, v_arrayMap10)
					}
					return res_go_arrayMap10
				}())}))
			}
			arrayIntrinsic_arg_7 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "map"), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_v4_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return __native_fn_6(func() struct {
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
			}), __native_fn_6)))
			_ = arrayIntrinsic_arg_7
			arrayIntrinsic_arg_8 := gopurs_runtime.Apply(_dollar_m_2, _dollar_arg0_3)
			_ = arrayIntrinsic_arg_8
			return gopurs_runtime.Array(func() []gopurs_runtime.Value {
				arr_val_arrayMap4 := arrayIntrinsic_arg_8
				_ = arr_val_arrayMap4
				arrayIntrinsic_callback_9 := arrayIntrinsic_arg_7
				arr_go_arrayMap4 := gopurs_runtime.ArrayValues(arr_val_arrayMap4)
				_ = arr_go_arrayMap4
				res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
				for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
					res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_9, v_arrayMap4)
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
