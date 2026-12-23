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

var cache_Main__dollar_cse_2 gopurs_runtime.Value
var once_Main__dollar_cse_2 sync.Once

func Get_Main__dollar_cse_2() gopurs_runtime.Value {
	once_Main__dollar_cse_2.Do(func() {
		cache_Main__dollar_cse_2 = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_2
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

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("nested", 6)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_cse_62 gopurs_runtime.Value
var once_Main__dollar_cse_62 sync.Once

func Get_Main__dollar_cse_62() gopurs_runtime.Value {
	once_Main__dollar_cse_62.Do(func() {
		cache_Main__dollar_cse_62 = gopurs_runtime.Apply3(Get_Data_Eq_eqRowCons(), Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))})
	})
	return cache_Main__dollar_cse_62
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("zArrayA", 7)
		})}))}
	})
	return cache_Main__dollar_dict_1
}

var cache_Main__dollar_cse_37 gopurs_runtime.Value
var once_Main__dollar_cse_37 sync.Once

func Get_Main__dollar_cse_37() gopurs_runtime.Value {
	once_Main__dollar_cse_37.Do(func() {
		cache_Main__dollar_cse_37 = gopurs_runtime.Apply3(Get_Data_Eq_eqRowCons(), Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))})
	})
	return cache_Main__dollar_cse_37
}

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main__dollar_dict_2
}

var cache_Main__dollar_dict_4 gopurs_runtime.Value
var once_Main__dollar_dict_4 sync.Once

func Get_Main__dollar_dict_4() gopurs_runtime.Value {
	once_Main__dollar_dict_4.Do(func() {
		cache_Main__dollar_dict_4 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("ignore", 6)
		})}))}
	})
	return cache_Main__dollar_dict_4
}

var cache_Main__dollar_dict_6 gopurs_runtime.Value
var once_Main__dollar_dict_6 sync.Once

func Get_Main__dollar_dict_6() gopurs_runtime.Value {
	once_Main__dollar_dict_6.Do(func() {
		cache_Main__dollar_dict_6 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("fa", 2)
		})}))}
	})
	return cache_Main__dollar_dict_6
}

var cache_Main__dollar_dict_8 gopurs_runtime.Value
var once_Main__dollar_dict_8 sync.Once

func Get_Main__dollar_dict_8() gopurs_runtime.Value {
	once_Main__dollar_dict_8.Do(func() {
		cache_Main__dollar_dict_8 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("fIgnore", 7)
		})}))}
	})
	return cache_Main__dollar_dict_8
}

var cache_Main__dollar_dict_9 gopurs_runtime.Value
var once_Main__dollar_dict_9 sync.Once

func Get_Main__dollar_dict_9() gopurs_runtime.Value {
	once_Main__dollar_dict_9.Do(func() {
		cache_Main__dollar_dict_9 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main__dollar_dict_9
}

var cache_Main__dollar_dict_11 gopurs_runtime.Value
var once_Main__dollar_dict_11 sync.Once

func Get_Main__dollar_dict_11() gopurs_runtime.Value {
	once_Main__dollar_dict_11.Do(func() {
		cache_Main__dollar_dict_11 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("arrayIgnore", 11)
		})}))}
	})
	return cache_Main__dollar_dict_11
}

var cache_Main__dollar_dict_13 gopurs_runtime.Value
var once_Main__dollar_dict_13 sync.Once

func Get_Main__dollar_dict_13() gopurs_runtime.Value {
	once_Main__dollar_dict_13.Do(func() {
		cache_Main__dollar_dict_13 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		})}))}
	})
	return cache_Main__dollar_dict_13
}

var cache_Main__dollar_dict_18 gopurs_runtime.Value
var once_Main__dollar_dict_18 sync.Once

func Get_Main__dollar_dict_18() gopurs_runtime.Value {
	once_Main__dollar_dict_18.Do(func() {
		cache_Main__dollar_dict_18 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_0_0
			var __local_var_1_1 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
			_ = __local_var_1_1
			var __local_var_2_2 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
			_ = __local_var_2_2
			var __local_var_3_3 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
			_ = __local_var_3_3
			return Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(__local_var_3_3.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_2_2.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__local_var_1_1.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))})
		}()
	})
	return cache_Main__dollar_dict_18
}

func Get_Main_derived_Eq_35() gopurs_runtime.Value {
	return gopurs_runtime.Func4(Call_Main_derived_Eq_35)
}

var cache_Main__dollar_dict_21 gopurs_runtime.Value
var once_Main__dollar_dict_21 sync.Once

func Get_Main__dollar_dict_21() gopurs_runtime.Value {
	once_Main__dollar_dict_21.Do(func() {
		cache_Main__dollar_dict_21 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[][]struct {
				P_nested struct {
					P_a           string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          []string
					P_ignore      int64
					P_zArrayA     []string
				}
			}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_5()))
			_ = __local_var_0_0
			var _dollar_cse_34_1_1 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_6()))
			_ = _dollar_cse_34_1_1
			__local_var_2_2 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
			_ = __local_var_2_2
			__local_var_3_3 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
			_ = __local_var_3_3
			var __local_var_4_4 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_7()))
			_ = __local_var_4_4
			return Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_6 gopurs_runtime.Value, _dollar_y_7 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t19 gopurs_runtime.Value
				if _dollar_x_6.Type == 9 {
					switch _dollar_x_6.IntVal {
					case 3852365315:
						__t19 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 3852365315))
						goto end_branch_19
					case 769986722:
						__t19 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_1_1.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V1)).IntVal) != (0))))
						goto end_branch_19
					case 2727978561:
						__t19 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0)))
						goto end_branch_19
					case 1830062304:
						var __t_and_8 bool = false
						if _dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 1830062304 {
							arrayEq_arg_6 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0
							_ = arrayEq_arg_6
							arrayEq_arg_7 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0
							_ = arrayEq_arg_7
							__t_and_8 = func() bool {
								arrayEq_leftValue := arrayEq_arg_6
								arrayEq_rightValue := arrayEq_arg_7
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						__t19 = gopurs_runtime.Bool(__t_and_8)
						goto end_branch_19
					case 3190619783:
						__t19 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 3190619783) && (Call_Main___gopurs_lifted_1(__local_var_2_2, __local_var_3_3, __local_var_4_4, _dollar_cse_34_1_1, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0))))
						goto end_branch_19
					case 108241190:
						__t19 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 108241190) && (Call_Main___gopurs_lifted_1(__local_var_2_2, __local_var_3_3, __local_var_4_4, _dollar_cse_34_1_1, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0.P_nested))))
						goto end_branch_19
					case 2066233029:
						var __t_and_18 bool = false
						if _dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 2066233029 {
							var __t_and_11 bool = false
							if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V1.StrVal())) {
								arrayEq_arg_9 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V2
								_ = arrayEq_arg_9
								arrayEq_arg_10 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V2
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
							var __t_and_14 bool = false
							if (__t_and_11) && ((gopurs_runtime.Apply2(_dollar_cse_34_1_1.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V3)).IntVal) != (0)) {
								arrayEq_arg_12 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V4
								_ = arrayEq_arg_12
								arrayEq_arg_13 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V4
								_ = arrayEq_arg_13
								__t_and_14 = func() bool {
									arrayEq_leftValue := arrayEq_arg_12
									arrayEq_rightValue := arrayEq_arg_13
									return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									return true
								}()
							}
							var __t_and_17 bool = false
							if __t_and_14 {
								arrayEq_arg_15 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V5
								_ = arrayEq_arg_15
								arrayEq_arg_16 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V5
								_ = arrayEq_arg_16
								__t_and_17 = func() bool {
									arrayEq_leftValue := arrayEq_arg_15
									arrayEq_rightValue := arrayEq_arg_16
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
									return true
								}()
							}
							__t_and_18 = ((__t_and_17) && (Call_Main___gopurs_lifted_1(__local_var_2_2, __local_var_3_3, __local_var_4_4, _dollar_cse_34_1_1, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_1(__local_var_2_2, __local_var_3_3, __local_var_4_4, _dollar_cse_34_1_1, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V7.P_nested)))
						}
						__t19 = gopurs_runtime.Bool(__t_and_18)
						goto end_branch_19
					}
				}
				{
					__t19 = gopurs_runtime.Bool((_dollar_x_6.Type == 9 && _dollar_x_6.IntVal == 1168316772) && ((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0).IntVal) != (0))))
				}
			end_branch_19:
				return __t19
			})}))})
		}()
	})
	return cache_Main__dollar_dict_21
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

var cache_Main__dollar_dict_22 gopurs_runtime.Value
var once_Main__dollar_dict_22 sync.Once

func Get_Main__dollar_dict_22() gopurs_runtime.Value {
	once_Main__dollar_dict_22.Do(func() {
		cache_Main__dollar_dict_22 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main__dollar_dict_22
}

func Get_Main_traverseStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_traverseStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](dict_0_0_box))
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

var cache_Main_m4 gopurs_runtime.Value
var once_Main_m4 sync.Once

func Get_Main_m4() gopurs_runtime.Value {
	once_Main_m4.Do(func() {
		cache_Main_m4 = gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})}))}
	})
	return cache_Main_m4
}

func Get_Main_traverseStr__2254894809() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__2254894809(__eta_norm_0_unused_0_box))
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

func Get_Main_traverseStr__2342071389() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__2342071389(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m5 gopurs_runtime.Value
var once_Main_m5 sync.Once

func Get_Main_m5() gopurs_runtime.Value {
	once_Main_m5.Do(func() {
		cache_Main_m5 = gopurs_runtime.Value{Type: 9, IntVal: 108241190, UnsafePtr: unsafe.Pointer((&Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_1408298119{func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})}}))}
	})
	return cache_Main_m5
}

func Get_Main_traverseStr__2440995640() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__2440995640(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m6 gopurs_runtime.Value
var once_Main_m6 sync.Once

func Get_Main_m6() gopurs_runtime.Value {
	once_Main_m6.Do(func() {
		cache_Main_m6 = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(1), gopurs_runtime.StrWithCodeUnits("a", 1), []int64{}, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"b"})), gopurs_runtime.StringArray([]string{"c"}), gopurs_runtime.IntArray([]int64{}), func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}}), GRec_Main_1408298119{func(record GRec_Main_2827508889) GRec_Main_2562909917 {
			return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
		}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})}}))}
	})
	return cache_Main_m6
}

func Get_Main_traverseStr__2519111067() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__2519111067(__eta_norm_0_unused_0_box))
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

func Get_Main_traverseStr__2528172220() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__2528172220(__eta_norm_0_unused_0_box))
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

func Get_Main_traverseStr__2606287647() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__2606287647(__eta_norm_0_unused_0_box))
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

func Get_Main_traverseStr__3304439034() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__3304439034(__eta_norm_0_unused_0_box))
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

func Get_Main_traverseStr__3391615614() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_traverseStr__3391615614(__eta_norm_0_unused_0_box))
	})
}

func Get_Main_sequenceStr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sequenceStr(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](dict_0_0_box))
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

func Get_Main_sequenceStr__1234926494() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__1234926494(__eta_norm_0_unused_0_box))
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

func Get_Main_sequenceStr__1753356543() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__1753356543(__eta_norm_0_unused_0_box))
	})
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
			}(), record.P_ignore, gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
				arr := record.P_zArrayA
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}())}
		}(Get_Main_recordValue_prime____nat())}}))}
	})
	return cache_Main_m5_prime_
}

func Get_Main_sequenceStr__1914164793() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__1914164793(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_m6_prime_ gopurs_runtime.Value
var once_Main_m6_prime_ sync.Once

func Get_Main_m6_prime_() gopurs_runtime.Value {
	once_Main_m6_prime_.Do(func() {
		cache_Main_m6_prime_ = gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(1), gopurs_runtime.StringArray([]string{"a"}), []int64{}, gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
			arr := [][]string{[]string{"b"}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.StringArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()), func() gopurs_runtime.Value {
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
			}(), record.P_ignore, gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
				arr := record.P_zArrayA
				boxed := make([]gopurs_runtime.Value, len(arr))
				for i, v := range arr {
					boxed[i] = gopurs_runtime.StringArray(v)
				}
				return gopurs_runtime.Array(boxed)
			}())}
		}(Get_Main_recordValue_prime____nat()), GRec_Main_1408298119{func(record GRec_Main_2023679871) GRec_Main_2562909917 {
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
		}(Get_Main_recordValue_prime____nat())}}))}
	})
	return cache_Main_m6_prime_
}

func Get_Main_sequenceStr__2327574298() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__2327574298(__eta_norm_0_unused_0_box))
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

func Get_Main_sequenceStr__2846004347() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__2846004347(__eta_norm_0_unused_0_box))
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

func Get_Main_sequenceStr__3876242012() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__3876242012(__eta_norm_0_unused_0_box))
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
		}(Get_Main_recordValue_prime____nat())}))}
	})
	return cache_Main_m4_prime_
}

func Get_Main_sequenceStr__673922520() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__673922520(__eta_norm_0_unused_0_box))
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

func Get_Main_sequenceStr__821516989() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_sequenceStr__821516989(__eta_norm_0_unused_0_box))
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			var __local_var_0_1 *Constructor_Data_Eq_Eq[[][]struct {
				P_nested struct {
					P_a           string
					P_arrayIgnore []int64
					P_fIgnore     []int64
					P_fa          []string
					P_ignore      int64
					P_zArrayA     []string
				}
			}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_40()))
			_ = __local_var_0_1
			var _dollar_cse_34_1_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_41()))
			_ = _dollar_cse_34_1_2
			__local_var_2_3 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
			_ = __local_var_2_3
			__local_var_3_4 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
			_ = __local_var_3_4
			var __local_var_4_5 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_42()))
			_ = __local_var_4_5
			__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m0", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_6 gopurs_runtime.Value, _dollar_y_7 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t20 gopurs_runtime.Value
				if _dollar_x_6.Type == 9 {
					switch _dollar_x_6.IntVal {
					case 3852365315:
						__t20 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 3852365315))
						goto end_branch_20
					case 769986722:
						__t20 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_1_2.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V1)).IntVal) != (0))))
						goto end_branch_20
					case 2727978561:
						__t20 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0)))
						goto end_branch_20
					case 1830062304:
						var __t_and_9 bool = false
						if _dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 1830062304 {
							arrayEq_arg_7 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0
							_ = arrayEq_arg_7
							arrayEq_arg_8 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0
							_ = arrayEq_arg_8
							__t_and_9 = func() bool {
								arrayEq_leftValue := arrayEq_arg_7
								arrayEq_rightValue := arrayEq_arg_8
								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
								return true
							}()
						}
						__t20 = gopurs_runtime.Bool(__t_and_9)
						goto end_branch_20
					case 3190619783:
						__t20 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 3190619783) && (Call_Main___gopurs_lifted_2(__local_var_2_3, __local_var_3_4, __local_var_4_5, _dollar_cse_34_1_2, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0))))
						goto end_branch_20
					case 108241190:
						__t20 = gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 108241190) && (Call_Main___gopurs_lifted_2(__local_var_2_3, __local_var_3_4, __local_var_4_5, _dollar_cse_34_1_2, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0.P_nested))))
						goto end_branch_20
					case 2066233029:
						var __t_and_19 bool = false
						if _dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 2066233029 {
							var __t_and_12 bool = false
							if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V1.StrVal())) {
								arrayEq_arg_10 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V2
								_ = arrayEq_arg_10
								arrayEq_arg_11 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V2
								_ = arrayEq_arg_11
								__t_and_12 = func() bool {
									arrayEq_leftValue := arrayEq_arg_10
									arrayEq_rightValue := arrayEq_arg_11
									arrayEq_left_12 := arrayEq_leftValue
									_ = arrayEq_left_12
									arrayEq_right_12 := arrayEq_rightValue
									_ = arrayEq_right_12
									return gopurs_runtime.EqualIntArray(arrayEq_left_12, arrayEq_right_12)
									return true
								}()
							}
							var __t_and_15 bool = false
							if (__t_and_12) && ((gopurs_runtime.Apply2(_dollar_cse_34_1_2.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V3)).IntVal) != (0)) {
								arrayEq_arg_13 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V4
								_ = arrayEq_arg_13
								arrayEq_arg_14 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V4
								_ = arrayEq_arg_14
								__t_and_15 = func() bool {
									arrayEq_leftValue := arrayEq_arg_13
									arrayEq_rightValue := arrayEq_arg_14
									return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									return true
								}()
							}
							var __t_and_18 bool = false
							if __t_and_15 {
								arrayEq_arg_16 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V5
								_ = arrayEq_arg_16
								arrayEq_arg_17 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V5
								_ = arrayEq_arg_17
								__t_and_18 = func() bool {
									arrayEq_leftValue := arrayEq_arg_16
									arrayEq_rightValue := arrayEq_arg_17
									if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
										return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
									} else {
										return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									}
									return true
								}()
							}
							__t_and_19 = ((__t_and_18) && (Call_Main___gopurs_lifted_2(__local_var_2_3, __local_var_3_4, __local_var_4_5, _dollar_cse_34_1_2, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_2(__local_var_2_3, __local_var_3_4, __local_var_4_5, _dollar_cse_34_1_2, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V7.P_nested)))
						}
						__t20 = gopurs_runtime.Bool(__t_and_19)
						goto end_branch_20
					}
				}
				{
					__t20 = gopurs_runtime.Bool((_dollar_x_6.Type == 9 && _dollar_x_6.IntVal == 1168316772) && ((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_0_1.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0).IntVal) != (0))))
				}
			end_branch_20:
				return __t20
			})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_44(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})).IntVal) != (0)))
			__local_var_1_21 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				_unused9_1_22 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
				_ = _unused9_1_22
				var __local_var_2_24 *Constructor_Data_Eq_Eq[[][]struct {
					P_nested struct {
						P_a           string
						P_arrayIgnore []int64
						P_fIgnore     []int64
						P_fa          []string
						P_ignore      int64
						P_zArrayA     []string
					}
				}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_45()))
				_ = __local_var_2_24
				var _dollar_cse_34_3_25 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_46()))
				_ = _dollar_cse_34_3_25
				__local_var_4_26 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
				_ = __local_var_4_26
				__local_var_5_27 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
				_ = __local_var_5_27
				var __local_var_6_28 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_47()))
				_ = __local_var_6_28
				__local_var_2_23 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m1", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_8 gopurs_runtime.Value, _dollar_y_9 gopurs_runtime.Value) gopurs_runtime.Value {
					var __t43 gopurs_runtime.Value
					if _dollar_x_8.Type == 9 {
						switch _dollar_x_8.IntVal {
						case 3852365315:
							__t43 = gopurs_runtime.Bool((_dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 3852365315))
							goto end_branch_43
						case 769986722:
							__t43 = gopurs_runtime.Bool((_dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_3_25.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V1)).IntVal) != (0))))
							goto end_branch_43
						case 2727978561:
							__t43 = gopurs_runtime.Bool((_dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0)))
							goto end_branch_43
						case 1830062304:
							var __t_and_32 bool = false
							if _dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 1830062304 {
								arrayEq_arg_30 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0
								_ = arrayEq_arg_30
								arrayEq_arg_31 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0
								_ = arrayEq_arg_31
								__t_and_32 = func() bool {
									arrayEq_leftValue := arrayEq_arg_30
									arrayEq_rightValue := arrayEq_arg_31
									return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
									return true
								}()
							}
							__t43 = gopurs_runtime.Bool(__t_and_32)
							goto end_branch_43
						case 3190619783:
							__t43 = gopurs_runtime.Bool((_dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 3190619783) && (Call_Main___gopurs_lifted_3(__local_var_4_26, __local_var_5_27, __local_var_6_28, _dollar_cse_34_3_25, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0))))
							goto end_branch_43
						case 108241190:
							__t43 = gopurs_runtime.Bool((_dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 108241190) && (Call_Main___gopurs_lifted_3(__local_var_4_26, __local_var_5_27, __local_var_6_28, _dollar_cse_34_3_25, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0.P_nested))))
							goto end_branch_43
						case 2066233029:
							var __t_and_42 bool = false
							if _dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 2066233029 {
								var __t_and_35 bool = false
								if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V1.StrVal())) {
									arrayEq_arg_33 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V2
									_ = arrayEq_arg_33
									arrayEq_arg_34 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V2
									_ = arrayEq_arg_34
									__t_and_35 = func() bool {
										arrayEq_leftValue := arrayEq_arg_33
										arrayEq_rightValue := arrayEq_arg_34
										arrayEq_left_35 := arrayEq_leftValue
										_ = arrayEq_left_35
										arrayEq_right_35 := arrayEq_rightValue
										_ = arrayEq_right_35
										return gopurs_runtime.EqualIntArray(arrayEq_left_35, arrayEq_right_35)
										return true
									}()
								}
								var __t_and_38 bool = false
								if (__t_and_35) && ((gopurs_runtime.Apply2(_dollar_cse_34_3_25.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V3)).IntVal) != (0)) {
									arrayEq_arg_36 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V4
									_ = arrayEq_arg_36
									arrayEq_arg_37 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V4
									_ = arrayEq_arg_37
									__t_and_38 = func() bool {
										arrayEq_leftValue := arrayEq_arg_36
										arrayEq_rightValue := arrayEq_arg_37
										return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
										return true
									}()
								}
								var __t_and_41 bool = false
								if __t_and_38 {
									arrayEq_arg_39 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V5
									_ = arrayEq_arg_39
									arrayEq_arg_40 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V5
									_ = arrayEq_arg_40
									__t_and_41 = func() bool {
										arrayEq_leftValue := arrayEq_arg_39
										arrayEq_rightValue := arrayEq_arg_40
										if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
											return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
										} else {
											return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
										}
										return true
									}()
								}
								__t_and_42 = ((__t_and_41) && (Call_Main___gopurs_lifted_3(__local_var_4_26, __local_var_5_27, __local_var_6_28, _dollar_cse_34_3_25, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_3(__local_var_4_26, __local_var_5_27, __local_var_6_28, _dollar_cse_34_3_25, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V7.P_nested)))
							}
							__t43 = gopurs_runtime.Bool(__t_and_42)
							goto end_branch_43
						}
					}
					{
						__t43 = gopurs_runtime.Bool((_dollar_x_8.Type == 9 && _dollar_x_8.IntVal == 1168316772) && ((_dollar_y_9.Type == 9 && _dollar_y_9.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_2_24.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_8.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_9.UnsafePtr).V0).IntVal) != (0))))
					}
				end_branch_43:
					return __t43
				})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_49(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m1()), gopurs_runtime.Array1(Get_Main_m1())).IntVal) != (0)))
				__local_var_3_44 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					_unused18_3_45 := gopurs_runtime.Apply(__local_var_2_23, gopurs_runtime.Value{})
					_ = _unused18_3_45
					var __local_var_4_47 *Constructor_Data_Eq_Eq[[][]struct {
						P_nested struct {
							P_a           string
							P_arrayIgnore []int64
							P_fIgnore     []int64
							P_fa          []string
							P_ignore      int64
							P_zArrayA     []string
						}
					}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_50()))
					_ = __local_var_4_47
					var _dollar_cse_34_5_48 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_51()))
					_ = _dollar_cse_34_5_48
					__local_var_6_49 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
					_ = __local_var_6_49
					__local_var_7_50 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
					_ = __local_var_7_50
					var __local_var_8_51 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_52()))
					_ = __local_var_8_51
					__local_var_4_46 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m2", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_10 gopurs_runtime.Value, _dollar_y_11 gopurs_runtime.Value) gopurs_runtime.Value {
						var __t66 gopurs_runtime.Value
						if _dollar_x_10.Type == 9 {
							switch _dollar_x_10.IntVal {
							case 3852365315:
								__t66 = gopurs_runtime.Bool((_dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 3852365315))
								goto end_branch_66
							case 769986722:
								__t66 = gopurs_runtime.Bool((_dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_5_48.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V1)).IntVal) != (0))))
								goto end_branch_66
							case 2727978561:
								__t66 = gopurs_runtime.Bool((_dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0)))
								goto end_branch_66
							case 1830062304:
								var __t_and_55 bool = false
								if _dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 1830062304 {
									arrayEq_arg_53 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0
									_ = arrayEq_arg_53
									arrayEq_arg_54 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0
									_ = arrayEq_arg_54
									__t_and_55 = func() bool {
										arrayEq_leftValue := arrayEq_arg_53
										arrayEq_rightValue := arrayEq_arg_54
										return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
										return true
									}()
								}
								__t66 = gopurs_runtime.Bool(__t_and_55)
								goto end_branch_66
							case 3190619783:
								__t66 = gopurs_runtime.Bool((_dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 3190619783) && (Call_Main___gopurs_lifted_4(__local_var_6_49, __local_var_7_50, __local_var_8_51, _dollar_cse_34_5_48, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0))))
								goto end_branch_66
							case 108241190:
								__t66 = gopurs_runtime.Bool((_dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 108241190) && (Call_Main___gopurs_lifted_4(__local_var_6_49, __local_var_7_50, __local_var_8_51, _dollar_cse_34_5_48, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0.P_nested))))
								goto end_branch_66
							case 2066233029:
								var __t_and_65 bool = false
								if _dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 2066233029 {
									var __t_and_58 bool = false
									if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V1.StrVal())) {
										arrayEq_arg_56 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V2
										_ = arrayEq_arg_56
										arrayEq_arg_57 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V2
										_ = arrayEq_arg_57
										__t_and_58 = func() bool {
											arrayEq_leftValue := arrayEq_arg_56
											arrayEq_rightValue := arrayEq_arg_57
											arrayEq_left_58 := arrayEq_leftValue
											_ = arrayEq_left_58
											arrayEq_right_58 := arrayEq_rightValue
											_ = arrayEq_right_58
											return gopurs_runtime.EqualIntArray(arrayEq_left_58, arrayEq_right_58)
											return true
										}()
									}
									var __t_and_61 bool = false
									if (__t_and_58) && ((gopurs_runtime.Apply2(_dollar_cse_34_5_48.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V3)).IntVal) != (0)) {
										arrayEq_arg_59 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V4
										_ = arrayEq_arg_59
										arrayEq_arg_60 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V4
										_ = arrayEq_arg_60
										__t_and_61 = func() bool {
											arrayEq_leftValue := arrayEq_arg_59
											arrayEq_rightValue := arrayEq_arg_60
											return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
											return true
										}()
									}
									var __t_and_64 bool = false
									if __t_and_61 {
										arrayEq_arg_62 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V5
										_ = arrayEq_arg_62
										arrayEq_arg_63 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V5
										_ = arrayEq_arg_63
										__t_and_64 = func() bool {
											arrayEq_leftValue := arrayEq_arg_62
											arrayEq_rightValue := arrayEq_arg_63
											if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
												return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
											} else {
												return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
											}
											return true
										}()
									}
									__t_and_65 = ((__t_and_64) && (Call_Main___gopurs_lifted_4(__local_var_6_49, __local_var_7_50, __local_var_8_51, _dollar_cse_34_5_48, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_4(__local_var_6_49, __local_var_7_50, __local_var_8_51, _dollar_cse_34_5_48, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V7.P_nested)))
								}
								__t66 = gopurs_runtime.Bool(__t_and_65)
								goto end_branch_66
							}
						}
						{
							__t66 = gopurs_runtime.Bool((_dollar_x_10.Type == 9 && _dollar_x_10.IntVal == 1168316772) && ((_dollar_y_11.Type == 9 && _dollar_y_11.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_4_47.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_10.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_11.UnsafePtr).V0).IntVal) != (0))))
						}
					end_branch_66:
						return __t66
					})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_54(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))})).IntVal) != (0)))
					__local_var_5_67 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						_unused27_5_68 := gopurs_runtime.Apply(__local_var_4_46, gopurs_runtime.Value{})
						_ = _unused27_5_68
						var __local_var_6_70 *Constructor_Data_Eq_Eq[[][]struct {
							P_nested struct {
								P_a           string
								P_arrayIgnore []int64
								P_fIgnore     []int64
								P_fa          []string
								P_ignore      int64
								P_zArrayA     []string
							}
						}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_55()))
						_ = __local_var_6_70
						var _dollar_cse_34_7_71 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_56()))
						_ = _dollar_cse_34_7_71
						__local_var_8_72 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
						_ = __local_var_8_72
						__local_var_9_73 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
						_ = __local_var_9_73
						var __local_var_10_74 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_57()))
						_ = __local_var_10_74
						__local_var_6_69 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m3", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_12 gopurs_runtime.Value, _dollar_y_13 gopurs_runtime.Value) gopurs_runtime.Value {
							var __t89 gopurs_runtime.Value
							if _dollar_x_12.Type == 9 {
								switch _dollar_x_12.IntVal {
								case 3852365315:
									__t89 = gopurs_runtime.Bool((_dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 3852365315))
									goto end_branch_89
								case 769986722:
									__t89 = gopurs_runtime.Bool((_dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_7_71.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V1)).IntVal) != (0))))
									goto end_branch_89
								case 2727978561:
									__t89 = gopurs_runtime.Bool((_dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0)))
									goto end_branch_89
								case 1830062304:
									var __t_and_78 bool = false
									if _dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 1830062304 {
										arrayEq_arg_76 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0
										_ = arrayEq_arg_76
										arrayEq_arg_77 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0
										_ = arrayEq_arg_77
										__t_and_78 = func() bool {
											arrayEq_leftValue := arrayEq_arg_76
											arrayEq_rightValue := arrayEq_arg_77
											return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
											return true
										}()
									}
									__t89 = gopurs_runtime.Bool(__t_and_78)
									goto end_branch_89
								case 3190619783:
									__t89 = gopurs_runtime.Bool((_dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 3190619783) && (Call_Main___gopurs_lifted_5(__local_var_10_74, __local_var_8_72, __local_var_9_73, _dollar_cse_34_7_71, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0))))
									goto end_branch_89
								case 108241190:
									__t89 = gopurs_runtime.Bool((_dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 108241190) && (Call_Main___gopurs_lifted_5(__local_var_10_74, __local_var_8_72, __local_var_9_73, _dollar_cse_34_7_71, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0.P_nested))))
									goto end_branch_89
								case 2066233029:
									var __t_and_88 bool = false
									if _dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 2066233029 {
										var __t_and_81 bool = false
										if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V1.StrVal())) {
											arrayEq_arg_79 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V2
											_ = arrayEq_arg_79
											arrayEq_arg_80 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V2
											_ = arrayEq_arg_80
											__t_and_81 = func() bool {
												arrayEq_leftValue := arrayEq_arg_79
												arrayEq_rightValue := arrayEq_arg_80
												arrayEq_left_81 := arrayEq_leftValue
												_ = arrayEq_left_81
												arrayEq_right_81 := arrayEq_rightValue
												_ = arrayEq_right_81
												return gopurs_runtime.EqualIntArray(arrayEq_left_81, arrayEq_right_81)
												return true
											}()
										}
										var __t_and_84 bool = false
										if (__t_and_81) && ((gopurs_runtime.Apply2(_dollar_cse_34_7_71.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V3)).IntVal) != (0)) {
											arrayEq_arg_82 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V4
											_ = arrayEq_arg_82
											arrayEq_arg_83 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V4
											_ = arrayEq_arg_83
											__t_and_84 = func() bool {
												arrayEq_leftValue := arrayEq_arg_82
												arrayEq_rightValue := arrayEq_arg_83
												return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
												return true
											}()
										}
										var __t_and_87 bool = false
										if __t_and_84 {
											arrayEq_arg_85 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V5
											_ = arrayEq_arg_85
											arrayEq_arg_86 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V5
											_ = arrayEq_arg_86
											__t_and_87 = func() bool {
												arrayEq_leftValue := arrayEq_arg_85
												arrayEq_rightValue := arrayEq_arg_86
												if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
													return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
												} else {
													return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
												}
												return true
											}()
										}
										__t_and_88 = ((__t_and_87) && (Call_Main___gopurs_lifted_5(__local_var_10_74, __local_var_8_72, __local_var_9_73, _dollar_cse_34_7_71, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_5(__local_var_10_74, __local_var_8_72, __local_var_9_73, _dollar_cse_34_7_71, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V7.P_nested)))
									}
									__t89 = gopurs_runtime.Bool(__t_and_88)
									goto end_branch_89
								}
							}
							{
								__t89 = gopurs_runtime.Bool((_dollar_x_12.Type == 9 && _dollar_x_12.IntVal == 1168316772) && ((_dollar_y_13.Type == 9 && _dollar_y_13.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_6_70.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_12.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_13.UnsafePtr).V0).IntVal) != (0))))
							}
						end_branch_89:
							return __t89
						})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_59(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m3()), gopurs_runtime.Array1(Get_Main_m3())).IntVal) != (0)))
						__local_var_7_90 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							_unused36_7_91 := gopurs_runtime.Apply(__local_var_6_69, gopurs_runtime.Value{})
							_ = _unused36_7_91
							var __local_var_8_93 *Constructor_Data_Eq_Eq[[][]struct {
								P_nested struct {
									P_a           string
									P_arrayIgnore []int64
									P_fIgnore     []int64
									P_fa          []string
									P_ignore      int64
									P_zArrayA     []string
								}
							}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_60()))
							_ = __local_var_8_93
							var _dollar_cse_34_9_94 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_61()))
							_ = _dollar_cse_34_9_94
							__local_var_10_95 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
							_ = __local_var_10_95
							__local_var_11_96 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
							_ = __local_var_11_96
							var __local_var_12_97 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_62()))
							_ = __local_var_12_97
							__local_var_8_92 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m4", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_14 gopurs_runtime.Value, _dollar_y_15 gopurs_runtime.Value) gopurs_runtime.Value {
								var __t112 gopurs_runtime.Value
								if _dollar_x_14.Type == 9 {
									switch _dollar_x_14.IntVal {
									case 3852365315:
										__t112 = gopurs_runtime.Bool((_dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 3852365315))
										goto end_branch_112
									case 769986722:
										__t112 = gopurs_runtime.Bool((_dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_9_94.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V1)).IntVal) != (0))))
										goto end_branch_112
									case 2727978561:
										__t112 = gopurs_runtime.Bool((_dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0)))
										goto end_branch_112
									case 1830062304:
										var __t_and_101 bool = false
										if _dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 1830062304 {
											arrayEq_arg_99 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0
											_ = arrayEq_arg_99
											arrayEq_arg_100 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0
											_ = arrayEq_arg_100
											__t_and_101 = func() bool {
												arrayEq_leftValue := arrayEq_arg_99
												arrayEq_rightValue := arrayEq_arg_100
												return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
												return true
											}()
										}
										__t112 = gopurs_runtime.Bool(__t_and_101)
										goto end_branch_112
									case 3190619783:
										__t112 = gopurs_runtime.Bool((_dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 3190619783) && (Call_Main___gopurs_lifted_6(__local_var_10_95, __local_var_11_96, __local_var_12_97, _dollar_cse_34_9_94, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0))))
										goto end_branch_112
									case 108241190:
										__t112 = gopurs_runtime.Bool((_dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 108241190) && (Call_Main___gopurs_lifted_6(__local_var_10_95, __local_var_11_96, __local_var_12_97, _dollar_cse_34_9_94, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0.P_nested))))
										goto end_branch_112
									case 2066233029:
										var __t_and_111 bool = false
										if _dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 2066233029 {
											var __t_and_104 bool = false
											if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V1.StrVal())) {
												arrayEq_arg_102 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V2
												_ = arrayEq_arg_102
												arrayEq_arg_103 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V2
												_ = arrayEq_arg_103
												__t_and_104 = func() bool {
													arrayEq_leftValue := arrayEq_arg_102
													arrayEq_rightValue := arrayEq_arg_103
													arrayEq_left_104 := arrayEq_leftValue
													_ = arrayEq_left_104
													arrayEq_right_104 := arrayEq_rightValue
													_ = arrayEq_right_104
													return gopurs_runtime.EqualIntArray(arrayEq_left_104, arrayEq_right_104)
													return true
												}()
											}
											var __t_and_107 bool = false
											if (__t_and_104) && ((gopurs_runtime.Apply2(_dollar_cse_34_9_94.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V3)).IntVal) != (0)) {
												arrayEq_arg_105 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V4
												_ = arrayEq_arg_105
												arrayEq_arg_106 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V4
												_ = arrayEq_arg_106
												__t_and_107 = func() bool {
													arrayEq_leftValue := arrayEq_arg_105
													arrayEq_rightValue := arrayEq_arg_106
													return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
													return true
												}()
											}
											var __t_and_110 bool = false
											if __t_and_107 {
												arrayEq_arg_108 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V5
												_ = arrayEq_arg_108
												arrayEq_arg_109 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V5
												_ = arrayEq_arg_109
												__t_and_110 = func() bool {
													arrayEq_leftValue := arrayEq_arg_108
													arrayEq_rightValue := arrayEq_arg_109
													if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
														return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
													} else {
														return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
													}
													return true
												}()
											}
											__t_and_111 = ((__t_and_110) && (Call_Main___gopurs_lifted_6(__local_var_10_95, __local_var_11_96, __local_var_12_97, _dollar_cse_34_9_94, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_6(__local_var_10_95, __local_var_11_96, __local_var_12_97, _dollar_cse_34_9_94, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V7.P_nested)))
										}
										__t112 = gopurs_runtime.Bool(__t_and_111)
										goto end_branch_112
									}
								}
								{
									__t112 = gopurs_runtime.Bool((_dollar_x_14.Type == 9 && _dollar_x_14.IntVal == 1168316772) && ((_dollar_y_15.Type == 9 && _dollar_y_15.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_8_93.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_14.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_15.UnsafePtr).V0).IntVal) != (0))))
								}
							end_branch_112:
								return __t112
							})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_64(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
								return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})}))}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
								return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
							}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})}))})).IntVal) != (0)))
							__local_var_9_113 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								_unused45_9_114 := gopurs_runtime.Apply(__local_var_8_92, gopurs_runtime.Value{})
								_ = _unused45_9_114
								var __local_var_10_116 *Constructor_Data_Eq_Eq[[][]struct {
									P_nested struct {
										P_a           string
										P_arrayIgnore []int64
										P_fIgnore     []int64
										P_fa          []string
										P_ignore      int64
										P_zArrayA     []string
									}
								}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_65()))
								_ = __local_var_10_116
								var _dollar_cse_34_11_117 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_66()))
								_ = _dollar_cse_34_11_117
								__local_var_12_118 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
								_ = __local_var_12_118
								__local_var_13_119 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
								_ = __local_var_13_119
								var __local_var_14_120 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_67()))
								_ = __local_var_14_120
								__local_var_10_115 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m5", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_16 gopurs_runtime.Value, _dollar_y_17 gopurs_runtime.Value) gopurs_runtime.Value {
									var __t135 gopurs_runtime.Value
									if _dollar_x_16.Type == 9 {
										switch _dollar_x_16.IntVal {
										case 3852365315:
											__t135 = gopurs_runtime.Bool((_dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 3852365315))
											goto end_branch_135
										case 769986722:
											__t135 = gopurs_runtime.Bool((_dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_11_117.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V1)).IntVal) != (0))))
											goto end_branch_135
										case 2727978561:
											__t135 = gopurs_runtime.Bool((_dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0)))
											goto end_branch_135
										case 1830062304:
											var __t_and_124 bool = false
											if _dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 1830062304 {
												arrayEq_arg_122 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0
												_ = arrayEq_arg_122
												arrayEq_arg_123 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0
												_ = arrayEq_arg_123
												__t_and_124 = func() bool {
													arrayEq_leftValue := arrayEq_arg_122
													arrayEq_rightValue := arrayEq_arg_123
													return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
													return true
												}()
											}
											__t135 = gopurs_runtime.Bool(__t_and_124)
											goto end_branch_135
										case 3190619783:
											__t135 = gopurs_runtime.Bool((_dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 3190619783) && (Call_Main___gopurs_lifted_7(__local_var_12_118, __local_var_13_119, __local_var_14_120, _dollar_cse_34_11_117, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0))))
											goto end_branch_135
										case 108241190:
											__t135 = gopurs_runtime.Bool((_dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 108241190) && (Call_Main___gopurs_lifted_7(__local_var_12_118, __local_var_13_119, __local_var_14_120, _dollar_cse_34_11_117, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0.P_nested))))
											goto end_branch_135
										case 2066233029:
											var __t_and_134 bool = false
											if _dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 2066233029 {
												var __t_and_127 bool = false
												if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V1.StrVal())) {
													arrayEq_arg_125 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V2
													_ = arrayEq_arg_125
													arrayEq_arg_126 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V2
													_ = arrayEq_arg_126
													__t_and_127 = func() bool {
														arrayEq_leftValue := arrayEq_arg_125
														arrayEq_rightValue := arrayEq_arg_126
														arrayEq_left_127 := arrayEq_leftValue
														_ = arrayEq_left_127
														arrayEq_right_127 := arrayEq_rightValue
														_ = arrayEq_right_127
														return gopurs_runtime.EqualIntArray(arrayEq_left_127, arrayEq_right_127)
														return true
													}()
												}
												var __t_and_130 bool = false
												if (__t_and_127) && ((gopurs_runtime.Apply2(_dollar_cse_34_11_117.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V3)).IntVal) != (0)) {
													arrayEq_arg_128 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V4
													_ = arrayEq_arg_128
													arrayEq_arg_129 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V4
													_ = arrayEq_arg_129
													__t_and_130 = func() bool {
														arrayEq_leftValue := arrayEq_arg_128
														arrayEq_rightValue := arrayEq_arg_129
														return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
														return true
													}()
												}
												var __t_and_133 bool = false
												if __t_and_130 {
													arrayEq_arg_131 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V5
													_ = arrayEq_arg_131
													arrayEq_arg_132 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V5
													_ = arrayEq_arg_132
													__t_and_133 = func() bool {
														arrayEq_leftValue := arrayEq_arg_131
														arrayEq_rightValue := arrayEq_arg_132
														if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
															return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
														} else {
															return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
														}
														return true
													}()
												}
												__t_and_134 = ((__t_and_133) && (Call_Main___gopurs_lifted_7(__local_var_12_118, __local_var_13_119, __local_var_14_120, _dollar_cse_34_11_117, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_7(__local_var_12_118, __local_var_13_119, __local_var_14_120, _dollar_cse_34_11_117, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V7.P_nested)))
											}
											__t135 = gopurs_runtime.Bool(__t_and_134)
											goto end_branch_135
										}
									}
									{
										__t135 = gopurs_runtime.Bool((_dollar_x_16.Type == 9 && _dollar_x_16.IntVal == 1168316772) && ((_dollar_y_17.Type == 9 && _dollar_y_17.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_10_116.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_16.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_17.UnsafePtr).V0).IntVal) != (0))))
									}
								end_branch_135:
									return __t135
								})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_69(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m5()), gopurs_runtime.Array1(Get_Main_m5())).IntVal) != (0)))
								__local_var_11_136 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									_unused54_11_137 := gopurs_runtime.Apply(__local_var_10_115, gopurs_runtime.Value{})
									_ = _unused54_11_137
									var __local_var_12_139 *Constructor_Data_Eq_Eq[[][]struct {
										P_nested struct {
											P_a           string
											P_arrayIgnore []int64
											P_fIgnore     []int64
											P_fa          []string
											P_ignore      int64
											P_zArrayA     []string
										}
									}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_70()))
									_ = __local_var_12_139
									var _dollar_cse_34_13_140 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_71()))
									_ = _dollar_cse_34_13_140
									__local_var_14_141 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
									_ = __local_var_14_141
									__local_var_15_142 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
									_ = __local_var_15_142
									var __local_var_16_143 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_72()))
									_ = __local_var_16_143
									__local_var_12_138 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m6", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_18 gopurs_runtime.Value, _dollar_y_19 gopurs_runtime.Value) gopurs_runtime.Value {
										var __t158 gopurs_runtime.Value
										if _dollar_x_18.Type == 9 {
											switch _dollar_x_18.IntVal {
											case 3852365315:
												__t158 = gopurs_runtime.Bool((_dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 3852365315))
												goto end_branch_158
											case 769986722:
												__t158 = gopurs_runtime.Bool((_dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_13_140.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V1)).IntVal) != (0))))
												goto end_branch_158
											case 2727978561:
												__t158 = gopurs_runtime.Bool((_dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0)))
												goto end_branch_158
											case 1830062304:
												var __t_and_147 bool = false
												if _dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 1830062304 {
													arrayEq_arg_145 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0
													_ = arrayEq_arg_145
													arrayEq_arg_146 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0
													_ = arrayEq_arg_146
													__t_and_147 = func() bool {
														arrayEq_leftValue := arrayEq_arg_145
														arrayEq_rightValue := arrayEq_arg_146
														return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
														return true
													}()
												}
												__t158 = gopurs_runtime.Bool(__t_and_147)
												goto end_branch_158
											case 3190619783:
												__t158 = gopurs_runtime.Bool((_dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 3190619783) && (Call_Main___gopurs_lifted_8(__local_var_14_141, __local_var_15_142, __local_var_16_143, _dollar_cse_34_13_140, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0))))
												goto end_branch_158
											case 108241190:
												__t158 = gopurs_runtime.Bool((_dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 108241190) && (Call_Main___gopurs_lifted_8(__local_var_14_141, __local_var_15_142, __local_var_16_143, _dollar_cse_34_13_140, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0.P_nested))))
												goto end_branch_158
											case 2066233029:
												var __t_and_157 bool = false
												if _dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 2066233029 {
													var __t_and_150 bool = false
													if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V1.StrVal())) {
														arrayEq_arg_148 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V2
														_ = arrayEq_arg_148
														arrayEq_arg_149 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V2
														_ = arrayEq_arg_149
														__t_and_150 = func() bool {
															arrayEq_leftValue := arrayEq_arg_148
															arrayEq_rightValue := arrayEq_arg_149
															arrayEq_left_150 := arrayEq_leftValue
															_ = arrayEq_left_150
															arrayEq_right_150 := arrayEq_rightValue
															_ = arrayEq_right_150
															return gopurs_runtime.EqualIntArray(arrayEq_left_150, arrayEq_right_150)
															return true
														}()
													}
													var __t_and_153 bool = false
													if (__t_and_150) && ((gopurs_runtime.Apply2(_dollar_cse_34_13_140.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V3)).IntVal) != (0)) {
														arrayEq_arg_151 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V4
														_ = arrayEq_arg_151
														arrayEq_arg_152 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V4
														_ = arrayEq_arg_152
														__t_and_153 = func() bool {
															arrayEq_leftValue := arrayEq_arg_151
															arrayEq_rightValue := arrayEq_arg_152
															return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
															return true
														}()
													}
													var __t_and_156 bool = false
													if __t_and_153 {
														arrayEq_arg_154 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V5
														_ = arrayEq_arg_154
														arrayEq_arg_155 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V5
														_ = arrayEq_arg_155
														__t_and_156 = func() bool {
															arrayEq_leftValue := arrayEq_arg_154
															arrayEq_rightValue := arrayEq_arg_155
															if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
																return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
															} else {
																return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
															}
															return true
														}()
													}
													__t_and_157 = ((__t_and_156) && (Call_Main___gopurs_lifted_8(__local_var_14_141, __local_var_15_142, __local_var_16_143, _dollar_cse_34_13_140, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_8(__local_var_14_141, __local_var_15_142, __local_var_16_143, _dollar_cse_34_13_140, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V7.P_nested)))
												}
												__t158 = gopurs_runtime.Bool(__t_and_157)
												goto end_branch_158
											}
										}
										{
											__t158 = gopurs_runtime.Bool((_dollar_x_18.Type == 9 && _dollar_x_18.IntVal == 1168316772) && ((_dollar_y_19.Type == 9 && _dollar_y_19.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_12_139.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_18.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_19.UnsafePtr).V0).IntVal) != (0))))
										}
									end_branch_158:
										return __t158
									})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_74(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m6()), gopurs_runtime.Array1(Get_Main_m6())).IntVal) != (0)))
									__local_var_13_159 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
										_unused63_13_160 := gopurs_runtime.Apply(__local_var_12_138, gopurs_runtime.Value{})
										_ = _unused63_13_160
										var __local_var_14_162 *Constructor_Data_Eq_Eq[[][]struct {
											P_nested struct {
												P_a           string
												P_arrayIgnore []int64
												P_fIgnore     []int64
												P_fa          []string
												P_ignore      int64
												P_zArrayA     []string
											}
										}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_75()))
										_ = __local_var_14_162
										var _dollar_cse_34_15_163 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_76()))
										_ = _dollar_cse_34_15_163
										__local_var_16_164 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
										_ = __local_var_16_164
										__local_var_17_165 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
										_ = __local_var_17_165
										var __local_var_18_166 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_77()))
										_ = __local_var_18_166
										__local_var_14_161 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("traverse - m7", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_20 gopurs_runtime.Value, _dollar_y_21 gopurs_runtime.Value) gopurs_runtime.Value {
											var __t181 gopurs_runtime.Value
											if _dollar_x_20.Type == 9 {
												switch _dollar_x_20.IntVal {
												case 3852365315:
													__t181 = gopurs_runtime.Bool((_dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 3852365315))
													goto end_branch_181
												case 769986722:
													__t181 = gopurs_runtime.Bool((_dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_15_163.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V1)).IntVal) != (0))))
													goto end_branch_181
												case 2727978561:
													__t181 = gopurs_runtime.Bool((_dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0)))
													goto end_branch_181
												case 1830062304:
													var __t_and_170 bool = false
													if _dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 1830062304 {
														arrayEq_arg_168 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0
														_ = arrayEq_arg_168
														arrayEq_arg_169 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0
														_ = arrayEq_arg_169
														__t_and_170 = func() bool {
															arrayEq_leftValue := arrayEq_arg_168
															arrayEq_rightValue := arrayEq_arg_169
															return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
															return true
														}()
													}
													__t181 = gopurs_runtime.Bool(__t_and_170)
													goto end_branch_181
												case 3190619783:
													__t181 = gopurs_runtime.Bool((_dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 3190619783) && (Call_Main___gopurs_lifted_9(__local_var_16_164, __local_var_17_165, __local_var_18_166, _dollar_cse_34_15_163, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0))))
													goto end_branch_181
												case 108241190:
													__t181 = gopurs_runtime.Bool((_dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 108241190) && (Call_Main___gopurs_lifted_9(__local_var_16_164, __local_var_17_165, __local_var_18_166, _dollar_cse_34_15_163, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0.P_nested))))
													goto end_branch_181
												case 2066233029:
													var __t_and_180 bool = false
													if _dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 2066233029 {
														var __t_and_173 bool = false
														if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V1.StrVal())) {
															arrayEq_arg_171 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V2
															_ = arrayEq_arg_171
															arrayEq_arg_172 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V2
															_ = arrayEq_arg_172
															__t_and_173 = func() bool {
																arrayEq_leftValue := arrayEq_arg_171
																arrayEq_rightValue := arrayEq_arg_172
																arrayEq_left_173 := arrayEq_leftValue
																_ = arrayEq_left_173
																arrayEq_right_173 := arrayEq_rightValue
																_ = arrayEq_right_173
																return gopurs_runtime.EqualIntArray(arrayEq_left_173, arrayEq_right_173)
																return true
															}()
														}
														var __t_and_176 bool = false
														if (__t_and_173) && ((gopurs_runtime.Apply2(_dollar_cse_34_15_163.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V3)).IntVal) != (0)) {
															arrayEq_arg_174 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V4
															_ = arrayEq_arg_174
															arrayEq_arg_175 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V4
															_ = arrayEq_arg_175
															__t_and_176 = func() bool {
																arrayEq_leftValue := arrayEq_arg_174
																arrayEq_rightValue := arrayEq_arg_175
																return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																return true
															}()
														}
														var __t_and_179 bool = false
														if __t_and_176 {
															arrayEq_arg_177 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V5
															_ = arrayEq_arg_177
															arrayEq_arg_178 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V5
															_ = arrayEq_arg_178
															__t_and_179 = func() bool {
																arrayEq_leftValue := arrayEq_arg_177
																arrayEq_rightValue := arrayEq_arg_178
																if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
																	return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
																} else {
																	return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																}
																return true
															}()
														}
														__t_and_180 = ((__t_and_179) && (Call_Main___gopurs_lifted_9(__local_var_16_164, __local_var_17_165, __local_var_18_166, _dollar_cse_34_15_163, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_9(__local_var_16_164, __local_var_17_165, __local_var_18_166, _dollar_cse_34_15_163, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V7.P_nested)))
													}
													__t181 = gopurs_runtime.Bool(__t_and_180)
													goto end_branch_181
												}
											}
											{
												__t181 = gopurs_runtime.Bool((_dollar_x_20.Type == 9 && _dollar_x_20.IntVal == 1168316772) && ((_dollar_y_21.Type == 9 && _dollar_y_21.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_14_162.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_20.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_21.UnsafePtr).V0).IntVal) != (0))))
											}
										end_branch_181:
											return __t181
										})}))}), "eq"), gopurs_runtime.Apply2(Get_Main___cached_dict_79(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m7()), gopurs_runtime.Array1(Get_Main_m7())).IntVal) != (0)))
										__local_var_15_182 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
											_unused72_15_183 := gopurs_runtime.Apply(__local_var_14_161, gopurs_runtime.Value{})
											_ = _unused72_15_183
											var __local_var_16_185 *Constructor_Data_Eq_Eq[[][]struct {
												P_nested struct {
													P_a           string
													P_arrayIgnore []int64
													P_fIgnore     []int64
													P_fa          []string
													P_ignore      int64
													P_zArrayA     []string
												}
											}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_80()))
											_ = __local_var_16_185
											var _dollar_cse_34_17_186 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_81()))
											_ = _dollar_cse_34_17_186
											__local_var_18_187 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
											_ = __local_var_18_187
											__local_var_19_188 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
											_ = __local_var_19_188
											var __local_var_20_189 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_82()))
											_ = __local_var_20_189
											__local_var_16_184 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m0", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_22 gopurs_runtime.Value, _dollar_y_23 gopurs_runtime.Value) gopurs_runtime.Value {
												var __t204 gopurs_runtime.Value
												if _dollar_x_22.Type == 9 {
													switch _dollar_x_22.IntVal {
													case 3852365315:
														__t204 = gopurs_runtime.Bool((_dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 3852365315))
														goto end_branch_204
													case 769986722:
														__t204 = gopurs_runtime.Bool((_dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_17_186.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V1)).IntVal) != (0))))
														goto end_branch_204
													case 2727978561:
														__t204 = gopurs_runtime.Bool((_dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0)))
														goto end_branch_204
													case 1830062304:
														var __t_and_193 bool = false
														if _dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 1830062304 {
															arrayEq_arg_191 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0
															_ = arrayEq_arg_191
															arrayEq_arg_192 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0
															_ = arrayEq_arg_192
															__t_and_193 = func() bool {
																arrayEq_leftValue := arrayEq_arg_191
																arrayEq_rightValue := arrayEq_arg_192
																return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																return true
															}()
														}
														__t204 = gopurs_runtime.Bool(__t_and_193)
														goto end_branch_204
													case 3190619783:
														__t204 = gopurs_runtime.Bool((_dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 3190619783) && (Call_Main___gopurs_lifted_10(__local_var_18_187, __local_var_19_188, __local_var_20_189, _dollar_cse_34_17_186, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0))))
														goto end_branch_204
													case 108241190:
														__t204 = gopurs_runtime.Bool((_dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 108241190) && (Call_Main___gopurs_lifted_10(__local_var_18_187, __local_var_19_188, __local_var_20_189, _dollar_cse_34_17_186, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0.P_nested))))
														goto end_branch_204
													case 2066233029:
														var __t_and_203 bool = false
														if _dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 2066233029 {
															var __t_and_196 bool = false
															if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V1.StrVal())) {
																arrayEq_arg_194 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V2
																_ = arrayEq_arg_194
																arrayEq_arg_195 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V2
																_ = arrayEq_arg_195
																__t_and_196 = func() bool {
																	arrayEq_leftValue := arrayEq_arg_194
																	arrayEq_rightValue := arrayEq_arg_195
																	arrayEq_left_196 := arrayEq_leftValue
																	_ = arrayEq_left_196
																	arrayEq_right_196 := arrayEq_rightValue
																	_ = arrayEq_right_196
																	return gopurs_runtime.EqualIntArray(arrayEq_left_196, arrayEq_right_196)
																	return true
																}()
															}
															var __t_and_199 bool = false
															if (__t_and_196) && ((gopurs_runtime.Apply2(_dollar_cse_34_17_186.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V3)).IntVal) != (0)) {
																arrayEq_arg_197 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V4
																_ = arrayEq_arg_197
																arrayEq_arg_198 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V4
																_ = arrayEq_arg_198
																__t_and_199 = func() bool {
																	arrayEq_leftValue := arrayEq_arg_197
																	arrayEq_rightValue := arrayEq_arg_198
																	return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																	return true
																}()
															}
															var __t_and_202 bool = false
															if __t_and_199 {
																arrayEq_arg_200 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V5
																_ = arrayEq_arg_200
																arrayEq_arg_201 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V5
																_ = arrayEq_arg_201
																__t_and_202 = func() bool {
																	arrayEq_leftValue := arrayEq_arg_200
																	arrayEq_rightValue := arrayEq_arg_201
																	if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
																		return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
																	} else {
																		return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																	}
																	return true
																}()
															}
															__t_and_203 = ((__t_and_202) && (Call_Main___gopurs_lifted_10(__local_var_18_187, __local_var_19_188, __local_var_20_189, _dollar_cse_34_17_186, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_10(__local_var_18_187, __local_var_19_188, __local_var_20_189, _dollar_cse_34_17_186, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V7.P_nested)))
														}
														__t204 = gopurs_runtime.Bool(__t_and_203)
														goto end_branch_204
													}
												}
												{
													__t204 = gopurs_runtime.Bool((_dollar_x_22.Type == 9 && _dollar_x_22.IntVal == 1168316772) && ((_dollar_y_23.Type == 9 && _dollar_y_23.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_16_185.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_22.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_23.UnsafePtr).V0).IntVal) != (0))))
												}
											end_branch_204:
												return __t204
											})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_84(), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})).IntVal) != (0)))
											__local_var_17_205 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												_unused81_17_206 := gopurs_runtime.Apply(__local_var_16_184, gopurs_runtime.Value{})
												_ = _unused81_17_206
												var __local_var_18_208 *Constructor_Data_Eq_Eq[[][]struct {
													P_nested struct {
														P_a           string
														P_arrayIgnore []int64
														P_fIgnore     []int64
														P_fa          []string
														P_ignore      int64
														P_zArrayA     []string
													}
												}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_85()))
												_ = __local_var_18_208
												var _dollar_cse_34_19_209 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_86()))
												_ = _dollar_cse_34_19_209
												__local_var_20_210 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
												_ = __local_var_20_210
												__local_var_21_211 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
												_ = __local_var_21_211
												var __local_var_22_212 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_87()))
												_ = __local_var_22_212
												__local_var_18_207 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m1", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_24 gopurs_runtime.Value, _dollar_y_25 gopurs_runtime.Value) gopurs_runtime.Value {
													var __t227 gopurs_runtime.Value
													if _dollar_x_24.Type == 9 {
														switch _dollar_x_24.IntVal {
														case 3852365315:
															__t227 = gopurs_runtime.Bool((_dollar_y_25.Type == 9 && _dollar_y_25.IntVal == 3852365315))
															goto end_branch_227
														case 769986722:
															__t227 = gopurs_runtime.Bool((_dollar_y_25.Type == 9 && _dollar_y_25.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_19_209.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V1)).IntVal) != (0))))
															goto end_branch_227
														case 2727978561:
															__t227 = gopurs_runtime.Bool((_dollar_y_25.Type == 9 && _dollar_y_25.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V0)))
															goto end_branch_227
														case 1830062304:
															var __t_and_216 bool = false
															if _dollar_y_25.Type == 9 && _dollar_y_25.IntVal == 1830062304 {
																arrayEq_arg_214 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V0
																_ = arrayEq_arg_214
																arrayEq_arg_215 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V0
																_ = arrayEq_arg_215
																__t_and_216 = func() bool {
																	arrayEq_leftValue := arrayEq_arg_214
																	arrayEq_rightValue := arrayEq_arg_215
																	return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																	return true
																}()
															}
															__t227 = gopurs_runtime.Bool(__t_and_216)
															goto end_branch_227
														case 3190619783:
															__t227 = gopurs_runtime.Bool((_dollar_y_25.Type == 9 && _dollar_y_25.IntVal == 3190619783) && (Call_Main___gopurs_lifted_11(__local_var_20_210, __local_var_21_211, __local_var_22_212, _dollar_cse_34_19_209, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V0))))
															goto end_branch_227
														case 108241190:
															__t227 = gopurs_runtime.Bool((_dollar_y_25.Type == 9 && _dollar_y_25.IntVal == 108241190) && (Call_Main___gopurs_lifted_11(__local_var_20_210, __local_var_21_211, __local_var_22_212, _dollar_cse_34_19_209, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V0.P_nested))))
															goto end_branch_227
														case 2066233029:
															var __t_and_226 bool = false
															if _dollar_y_25.Type == 9 && _dollar_y_25.IntVal == 2066233029 {
																var __t_and_219 bool = false
																if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V1.StrVal())) {
																	arrayEq_arg_217 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V2
																	_ = arrayEq_arg_217
																	arrayEq_arg_218 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V2
																	_ = arrayEq_arg_218
																	__t_and_219 = func() bool {
																		arrayEq_leftValue := arrayEq_arg_217
																		arrayEq_rightValue := arrayEq_arg_218
																		arrayEq_left_219 := arrayEq_leftValue
																		_ = arrayEq_left_219
																		arrayEq_right_219 := arrayEq_rightValue
																		_ = arrayEq_right_219
																		return gopurs_runtime.EqualIntArray(arrayEq_left_219, arrayEq_right_219)
																		return true
																	}()
																}
																var __t_and_222 bool = false
																if (__t_and_219) && ((gopurs_runtime.Apply2(_dollar_cse_34_19_209.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V3)).IntVal) != (0)) {
																	arrayEq_arg_220 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V4
																	_ = arrayEq_arg_220
																	arrayEq_arg_221 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V4
																	_ = arrayEq_arg_221
																	__t_and_222 = func() bool {
																		arrayEq_leftValue := arrayEq_arg_220
																		arrayEq_rightValue := arrayEq_arg_221
																		return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																		return true
																	}()
																}
																var __t_and_225 bool = false
																if __t_and_222 {
																	arrayEq_arg_223 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V5
																	_ = arrayEq_arg_223
																	arrayEq_arg_224 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V5
																	_ = arrayEq_arg_224
																	__t_and_225 = func() bool {
																		arrayEq_leftValue := arrayEq_arg_223
																		arrayEq_rightValue := arrayEq_arg_224
																		if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
																			return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
																		} else {
																			return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																		}
																		return true
																	}()
																}
																__t_and_226 = ((__t_and_225) && (Call_Main___gopurs_lifted_11(__local_var_20_210, __local_var_21_211, __local_var_22_212, _dollar_cse_34_19_209, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_11(__local_var_20_210, __local_var_21_211, __local_var_22_212, _dollar_cse_34_19_209, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V7.P_nested)))
															}
															__t227 = gopurs_runtime.Bool(__t_and_226)
															goto end_branch_227
														}
													}
													{
														__t227 = gopurs_runtime.Bool((_dollar_x_24.Type == 9 && _dollar_x_24.IntVal == 1168316772) && ((_dollar_y_25.Type == 9 && _dollar_y_25.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_18_208.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_24.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_25.UnsafePtr).V0).IntVal) != (0))))
													}
												end_branch_227:
													return __t227
												})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_89(), Get_Main_m1_prime_()), gopurs_runtime.Array1(Get_Main_m1())).IntVal) != (0)))
												__local_var_19_228 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
													_unused90_19_229 := gopurs_runtime.Apply(__local_var_18_207, gopurs_runtime.Value{})
													_ = _unused90_19_229
													var __local_var_20_231 *Constructor_Data_Eq_Eq[[][]struct {
														P_nested struct {
															P_a           string
															P_arrayIgnore []int64
															P_fIgnore     []int64
															P_fa          []string
															P_ignore      int64
															P_zArrayA     []string
														}
													}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_90()))
													_ = __local_var_20_231
													var _dollar_cse_34_21_232 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_91()))
													_ = _dollar_cse_34_21_232
													__local_var_22_233 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
													_ = __local_var_22_233
													__local_var_23_234 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
													_ = __local_var_23_234
													var __local_var_24_235 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_92()))
													_ = __local_var_24_235
													__local_var_20_230 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m2", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_26 gopurs_runtime.Value, _dollar_y_27 gopurs_runtime.Value) gopurs_runtime.Value {
														var __t250 gopurs_runtime.Value
														if _dollar_x_26.Type == 9 {
															switch _dollar_x_26.IntVal {
															case 3852365315:
																__t250 = gopurs_runtime.Bool((_dollar_y_27.Type == 9 && _dollar_y_27.IntVal == 3852365315))
																goto end_branch_250
															case 769986722:
																__t250 = gopurs_runtime.Bool((_dollar_y_27.Type == 9 && _dollar_y_27.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_21_232.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V1)).IntVal) != (0))))
																goto end_branch_250
															case 2727978561:
																__t250 = gopurs_runtime.Bool((_dollar_y_27.Type == 9 && _dollar_y_27.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V0)))
																goto end_branch_250
															case 1830062304:
																var __t_and_239 bool = false
																if _dollar_y_27.Type == 9 && _dollar_y_27.IntVal == 1830062304 {
																	arrayEq_arg_237 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V0
																	_ = arrayEq_arg_237
																	arrayEq_arg_238 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V0
																	_ = arrayEq_arg_238
																	__t_and_239 = func() bool {
																		arrayEq_leftValue := arrayEq_arg_237
																		arrayEq_rightValue := arrayEq_arg_238
																		return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																		return true
																	}()
																}
																__t250 = gopurs_runtime.Bool(__t_and_239)
																goto end_branch_250
															case 3190619783:
																__t250 = gopurs_runtime.Bool((_dollar_y_27.Type == 9 && _dollar_y_27.IntVal == 3190619783) && (Call_Main___gopurs_lifted_12(__local_var_22_233, __local_var_23_234, __local_var_24_235, _dollar_cse_34_21_232, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V0))))
																goto end_branch_250
															case 108241190:
																__t250 = gopurs_runtime.Bool((_dollar_y_27.Type == 9 && _dollar_y_27.IntVal == 108241190) && (Call_Main___gopurs_lifted_12(__local_var_22_233, __local_var_23_234, __local_var_24_235, _dollar_cse_34_21_232, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V0.P_nested))))
																goto end_branch_250
															case 2066233029:
																var __t_and_249 bool = false
																if _dollar_y_27.Type == 9 && _dollar_y_27.IntVal == 2066233029 {
																	var __t_and_242 bool = false
																	if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V1.StrVal())) {
																		arrayEq_arg_240 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V2
																		_ = arrayEq_arg_240
																		arrayEq_arg_241 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V2
																		_ = arrayEq_arg_241
																		__t_and_242 = func() bool {
																			arrayEq_leftValue := arrayEq_arg_240
																			arrayEq_rightValue := arrayEq_arg_241
																			arrayEq_left_242 := arrayEq_leftValue
																			_ = arrayEq_left_242
																			arrayEq_right_242 := arrayEq_rightValue
																			_ = arrayEq_right_242
																			return gopurs_runtime.EqualIntArray(arrayEq_left_242, arrayEq_right_242)
																			return true
																		}()
																	}
																	var __t_and_245 bool = false
																	if (__t_and_242) && ((gopurs_runtime.Apply2(_dollar_cse_34_21_232.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V3)).IntVal) != (0)) {
																		arrayEq_arg_243 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V4
																		_ = arrayEq_arg_243
																		arrayEq_arg_244 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V4
																		_ = arrayEq_arg_244
																		__t_and_245 = func() bool {
																			arrayEq_leftValue := arrayEq_arg_243
																			arrayEq_rightValue := arrayEq_arg_244
																			return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																			return true
																		}()
																	}
																	var __t_and_248 bool = false
																	if __t_and_245 {
																		arrayEq_arg_246 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V5
																		_ = arrayEq_arg_246
																		arrayEq_arg_247 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V5
																		_ = arrayEq_arg_247
																		__t_and_248 = func() bool {
																			arrayEq_leftValue := arrayEq_arg_246
																			arrayEq_rightValue := arrayEq_arg_247
																			if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
																				return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
																			} else {
																				return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																			}
																			return true
																		}()
																	}
																	__t_and_249 = ((__t_and_248) && (Call_Main___gopurs_lifted_12(__local_var_22_233, __local_var_23_234, __local_var_24_235, _dollar_cse_34_21_232, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_12(__local_var_22_233, __local_var_23_234, __local_var_24_235, _dollar_cse_34_21_232, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V7.P_nested)))
																}
																__t250 = gopurs_runtime.Bool(__t_and_249)
																goto end_branch_250
															}
														}
														{
															__t250 = gopurs_runtime.Bool((_dollar_x_26.Type == 9 && _dollar_x_26.IntVal == 1168316772) && ((_dollar_y_27.Type == 9 && _dollar_y_27.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_20_231.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_26.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_27.UnsafePtr).V0).IntVal) != (0))))
														}
													end_branch_250:
														return __t250
													})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_94(), gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))})).IntVal) != (0)))
													__local_var_21_251 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														_unused99_21_252 := gopurs_runtime.Apply(__local_var_20_230, gopurs_runtime.Value{})
														_ = _unused99_21_252
														var __local_var_22_254 *Constructor_Data_Eq_Eq[[][]struct {
															P_nested struct {
																P_a           string
																P_arrayIgnore []int64
																P_fIgnore     []int64
																P_fa          []string
																P_ignore      int64
																P_zArrayA     []string
															}
														}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_95()))
														_ = __local_var_22_254
														var _dollar_cse_34_23_255 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_96()))
														_ = _dollar_cse_34_23_255
														__local_var_24_256 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
														_ = __local_var_24_256
														__local_var_25_257 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
														_ = __local_var_25_257
														var __local_var_26_258 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_97()))
														_ = __local_var_26_258
														__local_var_22_253 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m3", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_28 gopurs_runtime.Value, _dollar_y_29 gopurs_runtime.Value) gopurs_runtime.Value {
															var __t273 gopurs_runtime.Value
															if _dollar_x_28.Type == 9 {
																switch _dollar_x_28.IntVal {
																case 3852365315:
																	__t273 = gopurs_runtime.Bool((_dollar_y_29.Type == 9 && _dollar_y_29.IntVal == 3852365315))
																	goto end_branch_273
																case 769986722:
																	__t273 = gopurs_runtime.Bool((_dollar_y_29.Type == 9 && _dollar_y_29.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_23_255.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V1)).IntVal) != (0))))
																	goto end_branch_273
																case 2727978561:
																	__t273 = gopurs_runtime.Bool((_dollar_y_29.Type == 9 && _dollar_y_29.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V0)))
																	goto end_branch_273
																case 1830062304:
																	var __t_and_262 bool = false
																	if _dollar_y_29.Type == 9 && _dollar_y_29.IntVal == 1830062304 {
																		arrayEq_arg_260 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V0
																		_ = arrayEq_arg_260
																		arrayEq_arg_261 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V0
																		_ = arrayEq_arg_261
																		__t_and_262 = func() bool {
																			arrayEq_leftValue := arrayEq_arg_260
																			arrayEq_rightValue := arrayEq_arg_261
																			return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																			return true
																		}()
																	}
																	__t273 = gopurs_runtime.Bool(__t_and_262)
																	goto end_branch_273
																case 3190619783:
																	__t273 = gopurs_runtime.Bool((_dollar_y_29.Type == 9 && _dollar_y_29.IntVal == 3190619783) && (Call_Main___gopurs_lifted_13(__local_var_24_256, __local_var_25_257, __local_var_26_258, _dollar_cse_34_23_255, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V0))))
																	goto end_branch_273
																case 108241190:
																	__t273 = gopurs_runtime.Bool((_dollar_y_29.Type == 9 && _dollar_y_29.IntVal == 108241190) && (Call_Main___gopurs_lifted_13(__local_var_24_256, __local_var_25_257, __local_var_26_258, _dollar_cse_34_23_255, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V0.P_nested))))
																	goto end_branch_273
																case 2066233029:
																	var __t_and_272 bool = false
																	if _dollar_y_29.Type == 9 && _dollar_y_29.IntVal == 2066233029 {
																		var __t_and_265 bool = false
																		if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V1.StrVal())) {
																			arrayEq_arg_263 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V2
																			_ = arrayEq_arg_263
																			arrayEq_arg_264 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V2
																			_ = arrayEq_arg_264
																			__t_and_265 = func() bool {
																				arrayEq_leftValue := arrayEq_arg_263
																				arrayEq_rightValue := arrayEq_arg_264
																				arrayEq_left_265 := arrayEq_leftValue
																				_ = arrayEq_left_265
																				arrayEq_right_265 := arrayEq_rightValue
																				_ = arrayEq_right_265
																				return gopurs_runtime.EqualIntArray(arrayEq_left_265, arrayEq_right_265)
																				return true
																			}()
																		}
																		var __t_and_268 bool = false
																		if (__t_and_265) && ((gopurs_runtime.Apply2(_dollar_cse_34_23_255.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V3)).IntVal) != (0)) {
																			arrayEq_arg_266 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V4
																			_ = arrayEq_arg_266
																			arrayEq_arg_267 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V4
																			_ = arrayEq_arg_267
																			__t_and_268 = func() bool {
																				arrayEq_leftValue := arrayEq_arg_266
																				arrayEq_rightValue := arrayEq_arg_267
																				return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																				return true
																			}()
																		}
																		var __t_and_271 bool = false
																		if __t_and_268 {
																			arrayEq_arg_269 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V5
																			_ = arrayEq_arg_269
																			arrayEq_arg_270 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V5
																			_ = arrayEq_arg_270
																			__t_and_271 = func() bool {
																				arrayEq_leftValue := arrayEq_arg_269
																				arrayEq_rightValue := arrayEq_arg_270
																				if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
																					return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
																				} else {
																					return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																				}
																				return true
																			}()
																		}
																		__t_and_272 = ((__t_and_271) && (Call_Main___gopurs_lifted_13(__local_var_24_256, __local_var_25_257, __local_var_26_258, _dollar_cse_34_23_255, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_13(__local_var_24_256, __local_var_25_257, __local_var_26_258, _dollar_cse_34_23_255, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V7.P_nested)))
																	}
																	__t273 = gopurs_runtime.Bool(__t_and_272)
																	goto end_branch_273
																}
															}
															{
																__t273 = gopurs_runtime.Bool((_dollar_x_28.Type == 9 && _dollar_x_28.IntVal == 1168316772) && ((_dollar_y_29.Type == 9 && _dollar_y_29.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_22_254.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_28.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_29.UnsafePtr).V0).IntVal) != (0))))
															}
														end_branch_273:
															return __t273
														})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_99(), Get_Main_m3_prime_()), gopurs_runtime.Array1(Get_Main_m3())).IntVal) != (0)))
														__local_var_23_274 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
															_unused108_23_275 := gopurs_runtime.Apply(__local_var_22_253, gopurs_runtime.Value{})
															_ = _unused108_23_275
															var __local_var_24_277 *Constructor_Data_Eq_Eq[[][]struct {
																P_nested struct {
																	P_a           string
																	P_arrayIgnore []int64
																	P_fIgnore     []int64
																	P_fa          []string
																	P_ignore      int64
																	P_zArrayA     []string
																}
															}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_100()))
															_ = __local_var_24_277
															var _dollar_cse_34_25_278 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_101()))
															_ = _dollar_cse_34_25_278
															__local_var_26_279 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
															_ = __local_var_26_279
															__local_var_27_280 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
															_ = __local_var_27_280
															var __local_var_28_281 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_102()))
															_ = __local_var_28_281
															__local_var_24_276 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m4", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_30 gopurs_runtime.Value, _dollar_y_31 gopurs_runtime.Value) gopurs_runtime.Value {
																var __t296 gopurs_runtime.Value
																if _dollar_x_30.Type == 9 {
																	switch _dollar_x_30.IntVal {
																	case 3852365315:
																		__t296 = gopurs_runtime.Bool((_dollar_y_31.Type == 9 && _dollar_y_31.IntVal == 3852365315))
																		goto end_branch_296
																	case 769986722:
																		__t296 = gopurs_runtime.Bool((_dollar_y_31.Type == 9 && _dollar_y_31.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_25_278.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V1)).IntVal) != (0))))
																		goto end_branch_296
																	case 2727978561:
																		__t296 = gopurs_runtime.Bool((_dollar_y_31.Type == 9 && _dollar_y_31.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V0)))
																		goto end_branch_296
																	case 1830062304:
																		var __t_and_285 bool = false
																		if _dollar_y_31.Type == 9 && _dollar_y_31.IntVal == 1830062304 {
																			arrayEq_arg_283 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V0
																			_ = arrayEq_arg_283
																			arrayEq_arg_284 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V0
																			_ = arrayEq_arg_284
																			__t_and_285 = func() bool {
																				arrayEq_leftValue := arrayEq_arg_283
																				arrayEq_rightValue := arrayEq_arg_284
																				return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																				return true
																			}()
																		}
																		__t296 = gopurs_runtime.Bool(__t_and_285)
																		goto end_branch_296
																	case 3190619783:
																		__t296 = gopurs_runtime.Bool((_dollar_y_31.Type == 9 && _dollar_y_31.IntVal == 3190619783) && (Call_Main___gopurs_lifted_14(__local_var_26_279, __local_var_27_280, __local_var_28_281, _dollar_cse_34_25_278, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V0))))
																		goto end_branch_296
																	case 108241190:
																		__t296 = gopurs_runtime.Bool((_dollar_y_31.Type == 9 && _dollar_y_31.IntVal == 108241190) && (Call_Main___gopurs_lifted_14(__local_var_26_279, __local_var_27_280, __local_var_28_281, _dollar_cse_34_25_278, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V0.P_nested))))
																		goto end_branch_296
																	case 2066233029:
																		var __t_and_295 bool = false
																		if _dollar_y_31.Type == 9 && _dollar_y_31.IntVal == 2066233029 {
																			var __t_and_288 bool = false
																			if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V1.StrVal())) {
																				arrayEq_arg_286 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V2
																				_ = arrayEq_arg_286
																				arrayEq_arg_287 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V2
																				_ = arrayEq_arg_287
																				__t_and_288 = func() bool {
																					arrayEq_leftValue := arrayEq_arg_286
																					arrayEq_rightValue := arrayEq_arg_287
																					arrayEq_left_288 := arrayEq_leftValue
																					_ = arrayEq_left_288
																					arrayEq_right_288 := arrayEq_rightValue
																					_ = arrayEq_right_288
																					return gopurs_runtime.EqualIntArray(arrayEq_left_288, arrayEq_right_288)
																					return true
																				}()
																			}
																			var __t_and_291 bool = false
																			if (__t_and_288) && ((gopurs_runtime.Apply2(_dollar_cse_34_25_278.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V3)).IntVal) != (0)) {
																				arrayEq_arg_289 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V4
																				_ = arrayEq_arg_289
																				arrayEq_arg_290 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V4
																				_ = arrayEq_arg_290
																				__t_and_291 = func() bool {
																					arrayEq_leftValue := arrayEq_arg_289
																					arrayEq_rightValue := arrayEq_arg_290
																					return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																					return true
																				}()
																			}
																			var __t_and_294 bool = false
																			if __t_and_291 {
																				arrayEq_arg_292 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V5
																				_ = arrayEq_arg_292
																				arrayEq_arg_293 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V5
																				_ = arrayEq_arg_293
																				__t_and_294 = func() bool {
																					arrayEq_leftValue := arrayEq_arg_292
																					arrayEq_rightValue := arrayEq_arg_293
																					if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
																						return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
																					} else {
																						return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																					}
																					return true
																				}()
																			}
																			__t_and_295 = ((__t_and_294) && (Call_Main___gopurs_lifted_14(__local_var_26_279, __local_var_27_280, __local_var_28_281, _dollar_cse_34_25_278, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_14(__local_var_26_279, __local_var_27_280, __local_var_28_281, _dollar_cse_34_25_278, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V7.P_nested)))
																		}
																		__t296 = gopurs_runtime.Bool(__t_and_295)
																		goto end_branch_296
																	}
																}
																{
																	__t296 = gopurs_runtime.Bool((_dollar_x_30.Type == 9 && _dollar_x_30.IntVal == 1168316772) && ((_dollar_y_31.Type == 9 && _dollar_y_31.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_24_277.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_30.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_31.UnsafePtr).V0).IntVal) != (0))))
																}
															end_branch_296:
																return __t296
															})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_104(), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2023679871) GRec_Main_2562909917 {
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
															}(Get_Main_recordValue_prime____nat())}))}), gopurs_runtime.Array1(gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
																return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
															}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})}))})).IntVal) != (0)))
															__local_var_25_297 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																_unused117_25_298 := gopurs_runtime.Apply(__local_var_24_276, gopurs_runtime.Value{})
																_ = _unused117_25_298
																var __local_var_26_300 *Constructor_Data_Eq_Eq[[][]struct {
																	P_nested struct {
																		P_a           string
																		P_arrayIgnore []int64
																		P_fIgnore     []int64
																		P_fa          []string
																		P_ignore      int64
																		P_zArrayA     []string
																	}
																}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_105()))
																_ = __local_var_26_300
																var _dollar_cse_34_27_301 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_106()))
																_ = _dollar_cse_34_27_301
																__local_var_28_302 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
																_ = __local_var_28_302
																__local_var_29_303 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
																_ = __local_var_29_303
																var __local_var_30_304 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_107()))
																_ = __local_var_30_304
																__local_var_26_299 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m5", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_32 gopurs_runtime.Value, _dollar_y_33 gopurs_runtime.Value) gopurs_runtime.Value {
																	var __t319 gopurs_runtime.Value
																	if _dollar_x_32.Type == 9 {
																		switch _dollar_x_32.IntVal {
																		case 3852365315:
																			__t319 = gopurs_runtime.Bool((_dollar_y_33.Type == 9 && _dollar_y_33.IntVal == 3852365315))
																			goto end_branch_319
																		case 769986722:
																			__t319 = gopurs_runtime.Bool((_dollar_y_33.Type == 9 && _dollar_y_33.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_27_301.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V1)).IntVal) != (0))))
																			goto end_branch_319
																		case 2727978561:
																			__t319 = gopurs_runtime.Bool((_dollar_y_33.Type == 9 && _dollar_y_33.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V0)))
																			goto end_branch_319
																		case 1830062304:
																			var __t_and_308 bool = false
																			if _dollar_y_33.Type == 9 && _dollar_y_33.IntVal == 1830062304 {
																				arrayEq_arg_306 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V0
																				_ = arrayEq_arg_306
																				arrayEq_arg_307 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V0
																				_ = arrayEq_arg_307
																				__t_and_308 = func() bool {
																					arrayEq_leftValue := arrayEq_arg_306
																					arrayEq_rightValue := arrayEq_arg_307
																					return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																					return true
																				}()
																			}
																			__t319 = gopurs_runtime.Bool(__t_and_308)
																			goto end_branch_319
																		case 3190619783:
																			__t319 = gopurs_runtime.Bool((_dollar_y_33.Type == 9 && _dollar_y_33.IntVal == 3190619783) && (Call_Main___gopurs_lifted_15(__local_var_28_302, __local_var_29_303, __local_var_30_304, _dollar_cse_34_27_301, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V0))))
																			goto end_branch_319
																		case 108241190:
																			__t319 = gopurs_runtime.Bool((_dollar_y_33.Type == 9 && _dollar_y_33.IntVal == 108241190) && (Call_Main___gopurs_lifted_15(__local_var_28_302, __local_var_29_303, __local_var_30_304, _dollar_cse_34_27_301, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V0.P_nested))))
																			goto end_branch_319
																		case 2066233029:
																			var __t_and_318 bool = false
																			if _dollar_y_33.Type == 9 && _dollar_y_33.IntVal == 2066233029 {
																				var __t_and_311 bool = false
																				if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V1.StrVal())) {
																					arrayEq_arg_309 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V2
																					_ = arrayEq_arg_309
																					arrayEq_arg_310 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V2
																					_ = arrayEq_arg_310
																					__t_and_311 = func() bool {
																						arrayEq_leftValue := arrayEq_arg_309
																						arrayEq_rightValue := arrayEq_arg_310
																						arrayEq_left_311 := arrayEq_leftValue
																						_ = arrayEq_left_311
																						arrayEq_right_311 := arrayEq_rightValue
																						_ = arrayEq_right_311
																						return gopurs_runtime.EqualIntArray(arrayEq_left_311, arrayEq_right_311)
																						return true
																					}()
																				}
																				var __t_and_314 bool = false
																				if (__t_and_311) && ((gopurs_runtime.Apply2(_dollar_cse_34_27_301.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V3)).IntVal) != (0)) {
																					arrayEq_arg_312 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V4
																					_ = arrayEq_arg_312
																					arrayEq_arg_313 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V4
																					_ = arrayEq_arg_313
																					__t_and_314 = func() bool {
																						arrayEq_leftValue := arrayEq_arg_312
																						arrayEq_rightValue := arrayEq_arg_313
																						return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																						return true
																					}()
																				}
																				var __t_and_317 bool = false
																				if __t_and_314 {
																					arrayEq_arg_315 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V5
																					_ = arrayEq_arg_315
																					arrayEq_arg_316 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V5
																					_ = arrayEq_arg_316
																					__t_and_317 = func() bool {
																						arrayEq_leftValue := arrayEq_arg_315
																						arrayEq_rightValue := arrayEq_arg_316
																						if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
																							return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
																						} else {
																							return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																						}
																						return true
																					}()
																				}
																				__t_and_318 = ((__t_and_317) && (Call_Main___gopurs_lifted_15(__local_var_28_302, __local_var_29_303, __local_var_30_304, _dollar_cse_34_27_301, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_15(__local_var_28_302, __local_var_29_303, __local_var_30_304, _dollar_cse_34_27_301, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V7.P_nested)))
																			}
																			__t319 = gopurs_runtime.Bool(__t_and_318)
																			goto end_branch_319
																		}
																	}
																	{
																		__t319 = gopurs_runtime.Bool((_dollar_x_32.Type == 9 && _dollar_x_32.IntVal == 1168316772) && ((_dollar_y_33.Type == 9 && _dollar_y_33.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_26_300.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_32.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_33.UnsafePtr).V0).IntVal) != (0))))
																	}
																end_branch_319:
																	return __t319
																})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_109(), Get_Main_m5_prime_()), gopurs_runtime.Array1(Get_Main_m5())).IntVal) != (0)))
																__local_var_27_320 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	_unused126_27_321 := gopurs_runtime.Apply(__local_var_26_299, gopurs_runtime.Value{})
																	_ = _unused126_27_321
																	var __local_var_28_323 *Constructor_Data_Eq_Eq[[][]struct {
																		P_nested struct {
																			P_a           string
																			P_arrayIgnore []int64
																			P_fIgnore     []int64
																			P_fa          []string
																			P_ignore      int64
																			P_zArrayA     []string
																		}
																	}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_110()))
																	_ = __local_var_28_323
																	var _dollar_cse_34_29_324 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_111()))
																	_ = _dollar_cse_34_29_324
																	__local_var_30_325 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
																	_ = __local_var_30_325
																	__local_var_31_326 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
																	_ = __local_var_31_326
																	var __local_var_32_327 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_112()))
																	_ = __local_var_32_327
																	__local_var_28_322 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m6", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_34 gopurs_runtime.Value, _dollar_y_35 gopurs_runtime.Value) gopurs_runtime.Value {
																		var __t342 gopurs_runtime.Value
																		if _dollar_x_34.Type == 9 {
																			switch _dollar_x_34.IntVal {
																			case 3852365315:
																				__t342 = gopurs_runtime.Bool((_dollar_y_35.Type == 9 && _dollar_y_35.IntVal == 3852365315))
																				goto end_branch_342
																			case 769986722:
																				__t342 = gopurs_runtime.Bool((_dollar_y_35.Type == 9 && _dollar_y_35.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_29_324.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V1)).IntVal) != (0))))
																				goto end_branch_342
																			case 2727978561:
																				__t342 = gopurs_runtime.Bool((_dollar_y_35.Type == 9 && _dollar_y_35.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V0)))
																				goto end_branch_342
																			case 1830062304:
																				var __t_and_331 bool = false
																				if _dollar_y_35.Type == 9 && _dollar_y_35.IntVal == 1830062304 {
																					arrayEq_arg_329 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V0
																					_ = arrayEq_arg_329
																					arrayEq_arg_330 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V0
																					_ = arrayEq_arg_330
																					__t_and_331 = func() bool {
																						arrayEq_leftValue := arrayEq_arg_329
																						arrayEq_rightValue := arrayEq_arg_330
																						return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																						return true
																					}()
																				}
																				__t342 = gopurs_runtime.Bool(__t_and_331)
																				goto end_branch_342
																			case 3190619783:
																				__t342 = gopurs_runtime.Bool((_dollar_y_35.Type == 9 && _dollar_y_35.IntVal == 3190619783) && (Call_Main___gopurs_lifted_16(__local_var_30_325, __local_var_31_326, __local_var_32_327, _dollar_cse_34_29_324, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V0))))
																				goto end_branch_342
																			case 108241190:
																				__t342 = gopurs_runtime.Bool((_dollar_y_35.Type == 9 && _dollar_y_35.IntVal == 108241190) && (Call_Main___gopurs_lifted_16(__local_var_30_325, __local_var_31_326, __local_var_32_327, _dollar_cse_34_29_324, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V0.P_nested))))
																				goto end_branch_342
																			case 2066233029:
																				var __t_and_341 bool = false
																				if _dollar_y_35.Type == 9 && _dollar_y_35.IntVal == 2066233029 {
																					var __t_and_334 bool = false
																					if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V1.StrVal())) {
																						arrayEq_arg_332 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V2
																						_ = arrayEq_arg_332
																						arrayEq_arg_333 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V2
																						_ = arrayEq_arg_333
																						__t_and_334 = func() bool {
																							arrayEq_leftValue := arrayEq_arg_332
																							arrayEq_rightValue := arrayEq_arg_333
																							arrayEq_left_334 := arrayEq_leftValue
																							_ = arrayEq_left_334
																							arrayEq_right_334 := arrayEq_rightValue
																							_ = arrayEq_right_334
																							return gopurs_runtime.EqualIntArray(arrayEq_left_334, arrayEq_right_334)
																							return true
																						}()
																					}
																					var __t_and_337 bool = false
																					if (__t_and_334) && ((gopurs_runtime.Apply2(_dollar_cse_34_29_324.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V3)).IntVal) != (0)) {
																						arrayEq_arg_335 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V4
																						_ = arrayEq_arg_335
																						arrayEq_arg_336 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V4
																						_ = arrayEq_arg_336
																						__t_and_337 = func() bool {
																							arrayEq_leftValue := arrayEq_arg_335
																							arrayEq_rightValue := arrayEq_arg_336
																							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																							return true
																						}()
																					}
																					var __t_and_340 bool = false
																					if __t_and_337 {
																						arrayEq_arg_338 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V5
																						_ = arrayEq_arg_338
																						arrayEq_arg_339 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V5
																						_ = arrayEq_arg_339
																						__t_and_340 = func() bool {
																							arrayEq_leftValue := arrayEq_arg_338
																							arrayEq_rightValue := arrayEq_arg_339
																							if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
																								return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
																							} else {
																								return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																							}
																							return true
																						}()
																					}
																					__t_and_341 = ((__t_and_340) && (Call_Main___gopurs_lifted_16(__local_var_30_325, __local_var_31_326, __local_var_32_327, _dollar_cse_34_29_324, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_16(__local_var_30_325, __local_var_31_326, __local_var_32_327, _dollar_cse_34_29_324, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V7.P_nested)))
																				}
																				__t342 = gopurs_runtime.Bool(__t_and_341)
																				goto end_branch_342
																			}
																		}
																		{
																			__t342 = gopurs_runtime.Bool((_dollar_x_34.Type == 9 && _dollar_x_34.IntVal == 1168316772) && ((_dollar_y_35.Type == 9 && _dollar_y_35.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_28_323.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_34.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_35.UnsafePtr).V0).IntVal) != (0))))
																		}
																	end_branch_342:
																		return __t342
																	})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_114(), Get_Main_m6_prime_()), gopurs_runtime.Array1(Get_Main_m6())).IntVal) != (0)))
																	__local_var_29_343 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																		_unused135_29_344 := gopurs_runtime.Apply(__local_var_28_322, gopurs_runtime.Value{})
																		_ = _unused135_29_344
																		var __local_var_30_346 *Constructor_Data_Eq_Eq[[][]struct {
																			P_nested struct {
																				P_a           string
																				P_arrayIgnore []int64
																				P_fIgnore     []int64
																				P_fa          []string
																				P_ignore      int64
																				P_zArrayA     []string
																			}
																		}] = Rebox_Main_3790796878_3698422306(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_115()))
																		_ = __local_var_30_346
																		var _dollar_cse_34_31_347 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_116()))
																		_ = _dollar_cse_34_31_347
																		__local_var_32_348 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
																		_ = __local_var_32_348
																		__local_var_33_349 := gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
																		_ = __local_var_33_349
																		var __local_var_34_350 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_117()))
																		_ = __local_var_34_350
																		__local_var_30_345 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("sequence - m7", 13), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_36 gopurs_runtime.Value, _dollar_y_37 gopurs_runtime.Value) gopurs_runtime.Value {
																			var __t365 gopurs_runtime.Value
																			if _dollar_x_36.Type == 9 {
																				switch _dollar_x_36.IntVal {
																				case 3852365315:
																					__t365 = gopurs_runtime.Bool((_dollar_y_37.Type == 9 && _dollar_y_37.IntVal == 3852365315))
																					goto end_branch_365
																				case 769986722:
																					__t365 = gopurs_runtime.Bool((_dollar_y_37.Type == 9 && _dollar_y_37.IntVal == 769986722) && ((((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V0.StrVal()) == ((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V0.StrVal())) && ((gopurs_runtime.Apply2(_dollar_cse_34_31_347.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V1)).IntVal) != (0))))
																					goto end_branch_365
																				case 2727978561:
																					__t365 = gopurs_runtime.Bool((_dollar_y_37.Type == 9 && _dollar_y_37.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V0)))
																					goto end_branch_365
																				case 1830062304:
																					var __t_and_354 bool = false
																					if _dollar_y_37.Type == 9 && _dollar_y_37.IntVal == 1830062304 {
																						arrayEq_arg_352 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V0
																						_ = arrayEq_arg_352
																						arrayEq_arg_353 := (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V0
																						_ = arrayEq_arg_353
																						__t_and_354 = func() bool {
																							arrayEq_leftValue := arrayEq_arg_352
																							arrayEq_rightValue := arrayEq_arg_353
																							return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																							return true
																						}()
																					}
																					__t365 = gopurs_runtime.Bool(__t_and_354)
																					goto end_branch_365
																				case 3190619783:
																					__t365 = gopurs_runtime.Bool((_dollar_y_37.Type == 9 && _dollar_y_37.IntVal == 3190619783) && (Call_Main___gopurs_lifted_17(__local_var_32_348, __local_var_33_349, __local_var_34_350, _dollar_cse_34_31_347, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V0))))
																					goto end_branch_365
																				case 108241190:
																					__t365 = gopurs_runtime.Bool((_dollar_y_37.Type == 9 && _dollar_y_37.IntVal == 108241190) && (Call_Main___gopurs_lifted_17(__local_var_32_348, __local_var_33_349, __local_var_34_350, _dollar_cse_34_31_347, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V0.P_nested))))
																					goto end_branch_365
																				case 2066233029:
																					var __t_and_364 bool = false
																					if _dollar_y_37.Type == 9 && _dollar_y_37.IntVal == 2066233029 {
																						var __t_and_357 bool = false
																						if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V0)) && (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V1.StrVal()) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V1.StrVal())) {
																							arrayEq_arg_355 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V2
																							_ = arrayEq_arg_355
																							arrayEq_arg_356 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V2
																							_ = arrayEq_arg_356
																							__t_and_357 = func() bool {
																								arrayEq_leftValue := arrayEq_arg_355
																								arrayEq_rightValue := arrayEq_arg_356
																								arrayEq_left_357 := arrayEq_leftValue
																								_ = arrayEq_left_357
																								arrayEq_right_357 := arrayEq_rightValue
																								_ = arrayEq_right_357
																								return gopurs_runtime.EqualIntArray(arrayEq_left_357, arrayEq_right_357)
																								return true
																							}()
																						}
																						var __t_and_360 bool = false
																						if (__t_and_357) && ((gopurs_runtime.Apply2(_dollar_cse_34_31_347.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V3)).IntVal) != (0)) {
																							arrayEq_arg_358 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V4
																							_ = arrayEq_arg_358
																							arrayEq_arg_359 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V4
																							_ = arrayEq_arg_359
																							__t_and_360 = func() bool {
																								arrayEq_leftValue := arrayEq_arg_358
																								arrayEq_rightValue := arrayEq_arg_359
																								return gopurs_runtime.EqualStrArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																								return true
																							}()
																						}
																						var __t_and_363 bool = false
																						if __t_and_360 {
																							arrayEq_arg_361 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V5
																							_ = arrayEq_arg_361
																							arrayEq_arg_362 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V5
																							_ = arrayEq_arg_362
																							__t_and_363 = func() bool {
																								arrayEq_leftValue := arrayEq_arg_361
																								arrayEq_rightValue := arrayEq_arg_362
																								if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
																									return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
																								} else {
																									return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
																								}
																								return true
																							}()
																						}
																						__t_and_364 = ((__t_and_363) && (Call_Main___gopurs_lifted_17(__local_var_32_348, __local_var_33_349, __local_var_34_350, _dollar_cse_34_31_347, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_17(__local_var_32_348, __local_var_33_349, __local_var_34_350, _dollar_cse_34_31_347, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V7.P_nested)))
																					}
																					__t365 = gopurs_runtime.Bool(__t_and_364)
																					goto end_branch_365
																				}
																			}
																			{
																				__t365 = gopurs_runtime.Bool((_dollar_x_36.Type == 9 && _dollar_x_36.IntVal == 1168316772) && ((_dollar_y_37.Type == 9 && _dollar_y_37.IntVal == 1168316772) && ((gopurs_runtime.Apply2(__local_var_30_346.V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_36.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_37.UnsafePtr).V0).IntVal) != (0))))
																			}
																		end_branch_365:
																			return __t365
																		})}))}), "eq"), gopurs_runtime.Apply(Get_Main___cached_dict_119(), Get_Main_m7_prime_()), gopurs_runtime.Array1(Get_Main_m7())).IntVal) != (0)))
																		__local_var_31_366 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																			_unused144_31_367 := gopurs_runtime.Apply(__local_var_30_345, gopurs_runtime.Value{})
																			_ = _unused144_31_367
																			__ffi_effect_arg_369 := "Done"
																			return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_369)
																		})
																		__local_var_32_370 := __local_var_31_366
																		return gopurs_runtime.Apply(__local_var_32_370, gopurs_runtime.Value{})
																	})
																	__local_var_30_371 := __local_var_29_343
																	return gopurs_runtime.Apply(__local_var_30_371, gopurs_runtime.Value{})
																})
																__local_var_28_372 := __local_var_27_320
																return gopurs_runtime.Apply(__local_var_28_372, gopurs_runtime.Value{})
															})
															__local_var_26_373 := __local_var_25_297
															return gopurs_runtime.Apply(__local_var_26_373, gopurs_runtime.Value{})
														})
														__local_var_24_374 := __local_var_23_274
														return gopurs_runtime.Apply(__local_var_24_374, gopurs_runtime.Value{})
													})
													__local_var_22_375 := __local_var_21_251
													return gopurs_runtime.Apply(__local_var_22_375, gopurs_runtime.Value{})
												})
												__local_var_20_376 := __local_var_19_228
												return gopurs_runtime.Apply(__local_var_20_376, gopurs_runtime.Value{})
											})
											__local_var_18_377 := __local_var_17_205
											return gopurs_runtime.Apply(__local_var_18_377, gopurs_runtime.Value{})
										})
										__local_var_16_378 := __local_var_15_182
										return gopurs_runtime.Apply(__local_var_16_378, gopurs_runtime.Value{})
									})
									__local_var_14_379 := __local_var_13_159
									return gopurs_runtime.Apply(__local_var_14_379, gopurs_runtime.Value{})
								})
								__local_var_12_380 := __local_var_11_136
								return gopurs_runtime.Apply(__local_var_12_380, gopurs_runtime.Value{})
							}
							__local_var_10_381 := __local_var_9_113
							return __local_var_10_381(gopurs_runtime.Value{})
						}
						__local_var_8_382 := __local_var_7_90
						return __local_var_8_382(gopurs_runtime.Value{})
					}
					__local_var_6_383 := __local_var_5_67
					return __local_var_6_383(gopurs_runtime.Value{})
				}
				__local_var_4_384 := __local_var_3_44
				return __local_var_4_384(gopurs_runtime.Value{})
			})
			__local_var_2_385 := __local_var_1_21
			return __local_var_2_385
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
		cache_Main___cached_dict_3 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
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
		cache_Main___cached_dict_5 = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_1_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_2_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_3_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_0_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "zArrayA")).IntVal) != (0)))))))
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
		cache_Main___cached_dict_10 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_10
}

var cache_Main___cached_dict_11 gopurs_runtime.Value
var once_Main___cached_dict_11 sync.Once

func Get_Main___cached_dict_11() gopurs_runtime.Value {
	once_Main___cached_dict_11.Do(func() {
		cache_Main___cached_dict_11 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_10()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_11
}

var cache_Main___cached_dict_12 gopurs_runtime.Value
var once_Main___cached_dict_12 sync.Once

func Get_Main___cached_dict_12() gopurs_runtime.Value {
	once_Main___cached_dict_12.Do(func() {
		cache_Main___cached_dict_12 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_12
}

var cache_Main___cached_dict_13 gopurs_runtime.Value
var once_Main___cached_dict_13 sync.Once

func Get_Main___cached_dict_13() gopurs_runtime.Value {
	once_Main___cached_dict_13.Do(func() {
		cache_Main___cached_dict_13 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_12()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_13
}

var cache_Main___cached_dict_14 gopurs_runtime.Value
var once_Main___cached_dict_14 sync.Once

func Get_Main___cached_dict_14() gopurs_runtime.Value {
	once_Main___cached_dict_14.Do(func() {
		cache_Main___cached_dict_14 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_14
}

var cache_Main___cached_dict_15 gopurs_runtime.Value
var once_Main___cached_dict_15 sync.Once

func Get_Main___cached_dict_15() gopurs_runtime.Value {
	once_Main___cached_dict_15.Do(func() {
		cache_Main___cached_dict_15 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_14()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_15
}

var cache_Main___cached_dict_16 gopurs_runtime.Value
var once_Main___cached_dict_16 sync.Once

func Get_Main___cached_dict_16() gopurs_runtime.Value {
	once_Main___cached_dict_16.Do(func() {
		cache_Main___cached_dict_16 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_16
}

var cache_Main___cached_dict_17 gopurs_runtime.Value
var once_Main___cached_dict_17 sync.Once

func Get_Main___cached_dict_17() gopurs_runtime.Value {
	once_Main___cached_dict_17.Do(func() {
		cache_Main___cached_dict_17 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_16()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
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
		cache_Main___cached_dict_20 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_20
}

var cache_Main___cached_dict_21 gopurs_runtime.Value
var once_Main___cached_dict_21 sync.Once

func Get_Main___cached_dict_21() gopurs_runtime.Value {
	once_Main___cached_dict_21.Do(func() {
		cache_Main___cached_dict_21 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_20()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_21
}

var cache_Main___cached_dict_22 gopurs_runtime.Value
var once_Main___cached_dict_22 sync.Once

func Get_Main___cached_dict_22() gopurs_runtime.Value {
	once_Main___cached_dict_22.Do(func() {
		cache_Main___cached_dict_22 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_22
}

var cache_Main___cached_dict_23 gopurs_runtime.Value
var once_Main___cached_dict_23 sync.Once

func Get_Main___cached_dict_23() gopurs_runtime.Value {
	once_Main___cached_dict_23.Do(func() {
		cache_Main___cached_dict_23 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_22()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_23
}

var cache_Main___cached_dict_24 gopurs_runtime.Value
var once_Main___cached_dict_24 sync.Once

func Get_Main___cached_dict_24() gopurs_runtime.Value {
	once_Main___cached_dict_24.Do(func() {
		cache_Main___cached_dict_24 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_24
}

var cache_Main___cached_dict_25 gopurs_runtime.Value
var once_Main___cached_dict_25 sync.Once

func Get_Main___cached_dict_25() gopurs_runtime.Value {
	once_Main___cached_dict_25.Do(func() {
		cache_Main___cached_dict_25 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_24()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_25
}

var cache_Main___cached_dict_26 gopurs_runtime.Value
var once_Main___cached_dict_26 sync.Once

func Get_Main___cached_dict_26() gopurs_runtime.Value {
	once_Main___cached_dict_26.Do(func() {
		cache_Main___cached_dict_26 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_26
}

var cache_Main___cached_dict_27 gopurs_runtime.Value
var once_Main___cached_dict_27 sync.Once

func Get_Main___cached_dict_27() gopurs_runtime.Value {
	once_Main___cached_dict_27.Do(func() {
		cache_Main___cached_dict_27 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_26()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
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
		cache_Main___cached_dict_29 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_28()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_29
}

var cache_Main___cached_dict_30 gopurs_runtime.Value
var once_Main___cached_dict_30 sync.Once

func Get_Main___cached_dict_30() gopurs_runtime.Value {
	once_Main___cached_dict_30.Do(func() {
		cache_Main___cached_dict_30 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_30
}

var cache_Main___cached_dict_31 gopurs_runtime.Value
var once_Main___cached_dict_31 sync.Once

func Get_Main___cached_dict_31() gopurs_runtime.Value {
	once_Main___cached_dict_31.Do(func() {
		cache_Main___cached_dict_31 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_30()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_31
}

var cache_Main___cached_dict_32 gopurs_runtime.Value
var once_Main___cached_dict_32 sync.Once

func Get_Main___cached_dict_32() gopurs_runtime.Value {
	once_Main___cached_dict_32.Do(func() {
		cache_Main___cached_dict_32 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_32
}

var cache_Main___cached_dict_33 gopurs_runtime.Value
var once_Main___cached_dict_33 sync.Once

func Get_Main___cached_dict_33() gopurs_runtime.Value {
	once_Main___cached_dict_33.Do(func() {
		cache_Main___cached_dict_33 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_32()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_33
}

var cache_Main___cached_dict_34 gopurs_runtime.Value
var once_Main___cached_dict_34 sync.Once

func Get_Main___cached_dict_34() gopurs_runtime.Value {
	once_Main___cached_dict_34.Do(func() {
		cache_Main___cached_dict_34 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_34
}

var cache_Main___cached_dict_35 gopurs_runtime.Value
var once_Main___cached_dict_35 sync.Once

func Get_Main___cached_dict_35() gopurs_runtime.Value {
	once_Main___cached_dict_35.Do(func() {
		cache_Main___cached_dict_35 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_34()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_35
}

var cache_Main___cached_dict_36 gopurs_runtime.Value
var once_Main___cached_dict_36 sync.Once

func Get_Main___cached_dict_36() gopurs_runtime.Value {
	once_Main___cached_dict_36.Do(func() {
		cache_Main___cached_dict_36 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_36
}

var cache_Main___cached_dict_37 gopurs_runtime.Value
var once_Main___cached_dict_37 sync.Once

func Get_Main___cached_dict_37() gopurs_runtime.Value {
	once_Main___cached_dict_37.Do(func() {
		cache_Main___cached_dict_37 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_36()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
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
		cache_Main___cached_dict_39 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_38()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_39
}

var cache_Main___cached_dict_40 gopurs_runtime.Value
var once_Main___cached_dict_40 sync.Once

func Get_Main___cached_dict_40() gopurs_runtime.Value {
	once_Main___cached_dict_40.Do(func() {
		cache_Main___cached_dict_40 = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_1_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_2_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_3_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_0_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_4, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_5, "nested"), "zArrayA")).IntVal) != (0)))))))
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
		cache_Main___cached_dict_44 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_43()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_44
}

var cache_Main___cached_dict_45 gopurs_runtime.Value
var once_Main___cached_dict_45 sync.Once

func Get_Main___cached_dict_45() gopurs_runtime.Value {
	once_Main___cached_dict_45.Do(func() {
		cache_Main___cached_dict_45 = func() gopurs_runtime.Value {
			__local_var_2_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_3_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_4_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_5_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_6 gopurs_runtime.Value, rb_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_4_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_2_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_6, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_7, "nested"), "zArrayA")).IntVal) != (0)))))))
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
		cache_Main___cached_dict_49 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_48()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_49
}

var cache_Main___cached_dict_50 gopurs_runtime.Value
var once_Main___cached_dict_50 sync.Once

func Get_Main___cached_dict_50() gopurs_runtime.Value {
	once_Main___cached_dict_50.Do(func() {
		cache_Main___cached_dict_50 = func() gopurs_runtime.Value {
			__local_var_4_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_5_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_6_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_7_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_8 gopurs_runtime.Value, rb_9 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_8, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_9, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_8, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_9, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_8, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_9, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_8, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_9, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_8, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_9, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_4_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_8, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_9, "nested"), "zArrayA")).IntVal) != (0)))))))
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
		cache_Main___cached_dict_54 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_53()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_54
}

var cache_Main___cached_dict_55 gopurs_runtime.Value
var once_Main___cached_dict_55 sync.Once

func Get_Main___cached_dict_55() gopurs_runtime.Value {
	once_Main___cached_dict_55.Do(func() {
		cache_Main___cached_dict_55 = func() gopurs_runtime.Value {
			__local_var_6_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_7_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_8_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_9_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_10 gopurs_runtime.Value, rb_11 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_10, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_11, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_9_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_10, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_11, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_8_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_10, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_11, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_10, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_11, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_10, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_11, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_10, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_11, "nested"), "zArrayA")).IntVal) != (0)))))))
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
		cache_Main___cached_dict_59 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_58()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_59
}

var cache_Main___cached_dict_60 gopurs_runtime.Value
var once_Main___cached_dict_60 sync.Once

func Get_Main___cached_dict_60() gopurs_runtime.Value {
	once_Main___cached_dict_60.Do(func() {
		cache_Main___cached_dict_60 = func() gopurs_runtime.Value {
			__local_var_8_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_9_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_10_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_11_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_12 gopurs_runtime.Value, rb_13 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_12, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_13, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_11_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_12, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_13, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_10_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_12, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_13, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_9_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_12, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_13, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_12, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_13, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_8_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_12, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_13, "nested"), "zArrayA")).IntVal) != (0)))))))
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
		cache_Main___cached_dict_64 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_63()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_64
}

var cache_Main___cached_dict_65 gopurs_runtime.Value
var once_Main___cached_dict_65 sync.Once

func Get_Main___cached_dict_65() gopurs_runtime.Value {
	once_Main___cached_dict_65.Do(func() {
		cache_Main___cached_dict_65 = func() gopurs_runtime.Value {
			__local_var_10_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_11_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_12_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_13_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_14 gopurs_runtime.Value, rb_15 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_14, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_15, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_13_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_14, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_15, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_12_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_14, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_15, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_11_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_14, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_15, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_14, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_15, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_10_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_14, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_15, "nested"), "zArrayA")).IntVal) != (0)))))))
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
		cache_Main___cached_dict_69 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_68()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_69
}

var cache_Main___cached_dict_70 gopurs_runtime.Value
var once_Main___cached_dict_70 sync.Once

func Get_Main___cached_dict_70() gopurs_runtime.Value {
	once_Main___cached_dict_70.Do(func() {
		cache_Main___cached_dict_70 = func() gopurs_runtime.Value {
			__local_var_12_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_13_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_14_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_15_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_16 gopurs_runtime.Value, rb_17 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_15_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_14_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_13_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_12_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "nested"), "zArrayA")).IntVal) != (0)))))))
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
		cache_Main___cached_dict_74 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_73()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_74
}

var cache_Main___cached_dict_75 gopurs_runtime.Value
var once_Main___cached_dict_75 sync.Once

func Get_Main___cached_dict_75() gopurs_runtime.Value {
	once_Main___cached_dict_75.Do(func() {
		cache_Main___cached_dict_75 = func() gopurs_runtime.Value {
			__local_var_14_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_15_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_16_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_17_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_18 gopurs_runtime.Value, rb_19 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_18, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_19, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_17_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_18, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_19, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_16_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_18, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_19, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_15_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_18, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_19, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_18, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_19, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_14_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_18, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_19, "nested"), "zArrayA")).IntVal) != (0)))))))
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
		cache_Main___cached_dict_79 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_78()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_79
}

var cache_Main___cached_dict_80 gopurs_runtime.Value
var once_Main___cached_dict_80 sync.Once

func Get_Main___cached_dict_80() gopurs_runtime.Value {
	once_Main___cached_dict_80.Do(func() {
		cache_Main___cached_dict_80 = func() gopurs_runtime.Value {
			__local_var_16_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_17_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_18_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_19_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_20 gopurs_runtime.Value, rb_21 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_20, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_21, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_19_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_20, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_21, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_18_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_20, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_21, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_17_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_20, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_21, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_20, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_21, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_16_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_20, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_21, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_80
}

var cache_Main___cached_dict_81 gopurs_runtime.Value
var once_Main___cached_dict_81 sync.Once

func Get_Main___cached_dict_81() gopurs_runtime.Value {
	once_Main___cached_dict_81.Do(func() {
		cache_Main___cached_dict_81 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_81
}

var cache_Main___cached_dict_82 gopurs_runtime.Value
var once_Main___cached_dict_82 sync.Once

func Get_Main___cached_dict_82() gopurs_runtime.Value {
	once_Main___cached_dict_82.Do(func() {
		cache_Main___cached_dict_82 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_82
}

var cache_Main___cached_dict_83 gopurs_runtime.Value
var once_Main___cached_dict_83 sync.Once

func Get_Main___cached_dict_83() gopurs_runtime.Value {
	once_Main___cached_dict_83.Do(func() {
		cache_Main___cached_dict_83 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_83
}

var cache_Main___cached_dict_84 gopurs_runtime.Value
var once_Main___cached_dict_84 sync.Once

func Get_Main___cached_dict_84() gopurs_runtime.Value {
	once_Main___cached_dict_84.Do(func() {
		cache_Main___cached_dict_84 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_83()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_84
}

var cache_Main___cached_dict_85 gopurs_runtime.Value
var once_Main___cached_dict_85 sync.Once

func Get_Main___cached_dict_85() gopurs_runtime.Value {
	once_Main___cached_dict_85.Do(func() {
		cache_Main___cached_dict_85 = func() gopurs_runtime.Value {
			__local_var_18_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_19_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_20_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_21_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_22 gopurs_runtime.Value, rb_23 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_22, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_23, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_21_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_22, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_23, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_20_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_22, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_23, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_19_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_22, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_23, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_22, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_23, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_18_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_22, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_23, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_85
}

var cache_Main___cached_dict_86 gopurs_runtime.Value
var once_Main___cached_dict_86 sync.Once

func Get_Main___cached_dict_86() gopurs_runtime.Value {
	once_Main___cached_dict_86.Do(func() {
		cache_Main___cached_dict_86 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_86
}

var cache_Main___cached_dict_87 gopurs_runtime.Value
var once_Main___cached_dict_87 sync.Once

func Get_Main___cached_dict_87() gopurs_runtime.Value {
	once_Main___cached_dict_87.Do(func() {
		cache_Main___cached_dict_87 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_87
}

var cache_Main___cached_dict_88 gopurs_runtime.Value
var once_Main___cached_dict_88 sync.Once

func Get_Main___cached_dict_88() gopurs_runtime.Value {
	once_Main___cached_dict_88.Do(func() {
		cache_Main___cached_dict_88 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_88
}

var cache_Main___cached_dict_89 gopurs_runtime.Value
var once_Main___cached_dict_89 sync.Once

func Get_Main___cached_dict_89() gopurs_runtime.Value {
	once_Main___cached_dict_89.Do(func() {
		cache_Main___cached_dict_89 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_88()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_89
}

var cache_Main___cached_dict_90 gopurs_runtime.Value
var once_Main___cached_dict_90 sync.Once

func Get_Main___cached_dict_90() gopurs_runtime.Value {
	once_Main___cached_dict_90.Do(func() {
		cache_Main___cached_dict_90 = func() gopurs_runtime.Value {
			__local_var_20_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_21_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_22_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_23_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_24 gopurs_runtime.Value, rb_25 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_24, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_25, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_23_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_24, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_25, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_22_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_24, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_25, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_21_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_24, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_25, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_24, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_25, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_20_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_24, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_25, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_90
}

var cache_Main___cached_dict_91 gopurs_runtime.Value
var once_Main___cached_dict_91 sync.Once

func Get_Main___cached_dict_91() gopurs_runtime.Value {
	once_Main___cached_dict_91.Do(func() {
		cache_Main___cached_dict_91 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_91
}

var cache_Main___cached_dict_92 gopurs_runtime.Value
var once_Main___cached_dict_92 sync.Once

func Get_Main___cached_dict_92() gopurs_runtime.Value {
	once_Main___cached_dict_92.Do(func() {
		cache_Main___cached_dict_92 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_92
}

var cache_Main___cached_dict_93 gopurs_runtime.Value
var once_Main___cached_dict_93 sync.Once

func Get_Main___cached_dict_93() gopurs_runtime.Value {
	once_Main___cached_dict_93.Do(func() {
		cache_Main___cached_dict_93 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_93
}

var cache_Main___cached_dict_94 gopurs_runtime.Value
var once_Main___cached_dict_94 sync.Once

func Get_Main___cached_dict_94() gopurs_runtime.Value {
	once_Main___cached_dict_94.Do(func() {
		cache_Main___cached_dict_94 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_93()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_94
}

var cache_Main___cached_dict_95 gopurs_runtime.Value
var once_Main___cached_dict_95 sync.Once

func Get_Main___cached_dict_95() gopurs_runtime.Value {
	once_Main___cached_dict_95.Do(func() {
		cache_Main___cached_dict_95 = func() gopurs_runtime.Value {
			__local_var_22_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_23_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_24_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_25_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_26 gopurs_runtime.Value, rb_27 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_26, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_27, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_25_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_26, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_27, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_24_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_26, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_27, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_23_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_26, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_27, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_26, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_27, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_22_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_26, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_27, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_95
}

var cache_Main___cached_dict_96 gopurs_runtime.Value
var once_Main___cached_dict_96 sync.Once

func Get_Main___cached_dict_96() gopurs_runtime.Value {
	once_Main___cached_dict_96.Do(func() {
		cache_Main___cached_dict_96 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_96
}

var cache_Main___cached_dict_97 gopurs_runtime.Value
var once_Main___cached_dict_97 sync.Once

func Get_Main___cached_dict_97() gopurs_runtime.Value {
	once_Main___cached_dict_97.Do(func() {
		cache_Main___cached_dict_97 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_97
}

var cache_Main___cached_dict_98 gopurs_runtime.Value
var once_Main___cached_dict_98 sync.Once

func Get_Main___cached_dict_98() gopurs_runtime.Value {
	once_Main___cached_dict_98.Do(func() {
		cache_Main___cached_dict_98 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_98
}

var cache_Main___cached_dict_99 gopurs_runtime.Value
var once_Main___cached_dict_99 sync.Once

func Get_Main___cached_dict_99() gopurs_runtime.Value {
	once_Main___cached_dict_99.Do(func() {
		cache_Main___cached_dict_99 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_98()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_99
}

var cache_Main___cached_dict_100 gopurs_runtime.Value
var once_Main___cached_dict_100 sync.Once

func Get_Main___cached_dict_100() gopurs_runtime.Value {
	once_Main___cached_dict_100.Do(func() {
		cache_Main___cached_dict_100 = func() gopurs_runtime.Value {
			__local_var_24_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_25_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_26_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_27_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_28 gopurs_runtime.Value, rb_29 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_28, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_29, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_27_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_28, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_29, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_26_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_28, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_29, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_25_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_28, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_29, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_28, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_29, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_24_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_28, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_29, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_100
}

var cache_Main___cached_dict_101 gopurs_runtime.Value
var once_Main___cached_dict_101 sync.Once

func Get_Main___cached_dict_101() gopurs_runtime.Value {
	once_Main___cached_dict_101.Do(func() {
		cache_Main___cached_dict_101 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_101
}

var cache_Main___cached_dict_102 gopurs_runtime.Value
var once_Main___cached_dict_102 sync.Once

func Get_Main___cached_dict_102() gopurs_runtime.Value {
	once_Main___cached_dict_102.Do(func() {
		cache_Main___cached_dict_102 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_102
}

var cache_Main___cached_dict_103 gopurs_runtime.Value
var once_Main___cached_dict_103 sync.Once

func Get_Main___cached_dict_103() gopurs_runtime.Value {
	once_Main___cached_dict_103.Do(func() {
		cache_Main___cached_dict_103 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_103
}

var cache_Main___cached_dict_104 gopurs_runtime.Value
var once_Main___cached_dict_104 sync.Once

func Get_Main___cached_dict_104() gopurs_runtime.Value {
	once_Main___cached_dict_104.Do(func() {
		cache_Main___cached_dict_104 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_103()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_104
}

var cache_Main___cached_dict_105 gopurs_runtime.Value
var once_Main___cached_dict_105 sync.Once

func Get_Main___cached_dict_105() gopurs_runtime.Value {
	once_Main___cached_dict_105.Do(func() {
		cache_Main___cached_dict_105 = func() gopurs_runtime.Value {
			__local_var_26_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_27_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_28_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_29_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_30 gopurs_runtime.Value, rb_31 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_30, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_31, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_29_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_30, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_31, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_28_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_30, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_31, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_27_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_30, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_31, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_30, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_31, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_26_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_30, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_31, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_105
}

var cache_Main___cached_dict_106 gopurs_runtime.Value
var once_Main___cached_dict_106 sync.Once

func Get_Main___cached_dict_106() gopurs_runtime.Value {
	once_Main___cached_dict_106.Do(func() {
		cache_Main___cached_dict_106 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_106
}

var cache_Main___cached_dict_107 gopurs_runtime.Value
var once_Main___cached_dict_107 sync.Once

func Get_Main___cached_dict_107() gopurs_runtime.Value {
	once_Main___cached_dict_107.Do(func() {
		cache_Main___cached_dict_107 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_107
}

var cache_Main___cached_dict_108 gopurs_runtime.Value
var once_Main___cached_dict_108 sync.Once

func Get_Main___cached_dict_108() gopurs_runtime.Value {
	once_Main___cached_dict_108.Do(func() {
		cache_Main___cached_dict_108 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_108
}

var cache_Main___cached_dict_109 gopurs_runtime.Value
var once_Main___cached_dict_109 sync.Once

func Get_Main___cached_dict_109() gopurs_runtime.Value {
	once_Main___cached_dict_109.Do(func() {
		cache_Main___cached_dict_109 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_108()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_109
}

var cache_Main___cached_dict_110 gopurs_runtime.Value
var once_Main___cached_dict_110 sync.Once

func Get_Main___cached_dict_110() gopurs_runtime.Value {
	once_Main___cached_dict_110.Do(func() {
		cache_Main___cached_dict_110 = func() gopurs_runtime.Value {
			__local_var_28_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_29_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_30_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_31_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_32 gopurs_runtime.Value, rb_33 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_32, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_33, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_31_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_32, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_33, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_30_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_32, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_33, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_29_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_32, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_33, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_32, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_33, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_28_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_32, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_33, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_110
}

var cache_Main___cached_dict_111 gopurs_runtime.Value
var once_Main___cached_dict_111 sync.Once

func Get_Main___cached_dict_111() gopurs_runtime.Value {
	once_Main___cached_dict_111.Do(func() {
		cache_Main___cached_dict_111 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_111
}

var cache_Main___cached_dict_112 gopurs_runtime.Value
var once_Main___cached_dict_112 sync.Once

func Get_Main___cached_dict_112() gopurs_runtime.Value {
	once_Main___cached_dict_112.Do(func() {
		cache_Main___cached_dict_112 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_112
}

var cache_Main___cached_dict_113 gopurs_runtime.Value
var once_Main___cached_dict_113 sync.Once

func Get_Main___cached_dict_113() gopurs_runtime.Value {
	once_Main___cached_dict_113.Do(func() {
		cache_Main___cached_dict_113 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_113
}

var cache_Main___cached_dict_114 gopurs_runtime.Value
var once_Main___cached_dict_114 sync.Once

func Get_Main___cached_dict_114() gopurs_runtime.Value {
	once_Main___cached_dict_114.Do(func() {
		cache_Main___cached_dict_114 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_113()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_114
}

var cache_Main___cached_dict_115 gopurs_runtime.Value
var once_Main___cached_dict_115 sync.Once

func Get_Main___cached_dict_115() gopurs_runtime.Value {
	once_Main___cached_dict_115.Do(func() {
		cache_Main___cached_dict_115 = func() gopurs_runtime.Value {
			__local_var_30_0 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_31_1 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
			__local_var_32_2 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			__local_var_33_3 := Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
			return Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1431860450_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_419578083]{1, gopurs_runtime.Func2(func(ra_34 gopurs_runtime.Value, rb_35 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_34, "nested"), "a").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_35, "nested"), "a").StrVal())) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_33_3, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_34, "nested"), "arrayIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_35, "nested"), "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_32_2, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_34, "nested"), "fIgnore"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_35, "nested"), "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_31_1, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_34, "nested"), "fa"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_35, "nested"), "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_34, "nested"), "ignore").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_35, "nested"), "ignore").IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_30_0, "eq"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_34, "nested"), "zArrayA"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_35, "nested"), "zArrayA")).IntVal) != (0)))))))
			})})))}))
		}()
	})
	return cache_Main___cached_dict_115
}

var cache_Main___cached_dict_116 gopurs_runtime.Value
var once_Main___cached_dict_116 sync.Once

func Get_Main___cached_dict_116() gopurs_runtime.Value {
	once_Main___cached_dict_116.Do(func() {
		cache_Main___cached_dict_116 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_116
}

var cache_Main___cached_dict_117 gopurs_runtime.Value
var once_Main___cached_dict_117 sync.Once

func Get_Main___cached_dict_117() gopurs_runtime.Value {
	once_Main___cached_dict_117.Do(func() {
		cache_Main___cached_dict_117 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_117
}

var cache_Main___cached_dict_118 gopurs_runtime.Value
var once_Main___cached_dict_118 sync.Once

func Get_Main___cached_dict_118() gopurs_runtime.Value {
	once_Main___cached_dict_118.Do(func() {
		cache_Main___cached_dict_118 = Call_Main_derived_Traversable_43(gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))})
	})
	return cache_Main___cached_dict_118
}

var cache_Main___cached_dict_119 gopurs_runtime.Value
var once_Main___cached_dict_119 sync.Once

func Get_Main___cached_dict_119() gopurs_runtime.Value {
	once_Main___cached_dict_119.Do(func() {
		cache_Main___cached_dict_119 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main___cached_dict_118()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
	})
	return cache_Main___cached_dict_119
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

func Call_Main___gopurs_lifted_0(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], __cap_4 gopurs_runtime.Value, ra_8_loop gopurs_runtime.Value, rb_9_loop gopurs_runtime.Value) bool {
	var ra_8 gopurs_runtime.Value = ra_8_loop
	_ = ra_8
	var rb_9 gopurs_runtime.Value = rb_9_loop
	_ = rb_9
	return ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_4, "eq"), gopurs_runtime.RecordGet(ra_8, "a"), gopurs_runtime.RecordGet(rb_9, "a")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_8, "arrayIgnore"), gopurs_runtime.RecordGet(rb_9, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_8, "fIgnore"), gopurs_runtime.RecordGet(rb_9, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_8, "fa"), gopurs_runtime.RecordGet(rb_9, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_8, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_9, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_8, "zArrayA"), gopurs_runtime.RecordGet(rb_9, "zArrayA")).IntVal) != (0))))))
}

func Call_Main_derived_Eq_35(dict_0_0 gopurs_runtime.Value, dict_1_1 gopurs_runtime.Value, dict_2_2 gopurs_runtime.Value, dict_3_3 gopurs_runtime.Value) gopurs_runtime.Value {
	var _dollar_cse_34_4_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(dict_3_3)))
	_ = _dollar_cse_34_4_0
	__local_var_5_1 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "eq1"), dict_3_3)
	_ = __local_var_5_1
	__local_var_6_2 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	_ = __local_var_6_2
	var __local_var_7_3 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
	_ = __local_var_7_3
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_9 gopurs_runtime.Value, _dollar_y_10 gopurs_runtime.Value) gopurs_runtime.Value {
		if _dollar_x_9.Type == 9 {
			switch _dollar_x_9.IntVal {
			case 3852365315:
				return gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 3852365315))
			case 769986722:
				return gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 769986722) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_3_3, "eq"), (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply2(_dollar_cse_34_4_0.V0, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V1), gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V1)).IntVal) != (0))))
			case 2727978561:
				return gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 2727978561) && (((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0) == ((*Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0)))
			case 1830062304:
				return gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 1830062304) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "eq1"), dict_3_3, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0).IntVal) != (0)))
			case 3190619783:
				return gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 3190619783) && (Call_Main___gopurs_lifted_0(__local_var_5_1, __local_var_6_2, __local_var_7_3, _dollar_cse_34_4_0, dict_3_3, BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0), BoxRec_Main_2562909917((*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0))))
			case 108241190:
				return gopurs_runtime.Bool((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 108241190) && (Call_Main___gopurs_lifted_0(__local_var_5_1, __local_var_6_2, __local_var_7_3, _dollar_cse_34_4_0, dict_3_3, BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0.P_nested))))
			case 2066233029:
				var __t_and_8 bool = false
				if _dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 2066233029 {
					var __t_and_7 bool = false
					if (((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0) == ((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_3_3, "eq"), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V1, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V1).IntVal) != (0)) {
						arrayEq_arg_5 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V2
						_ = arrayEq_arg_5
						arrayEq_arg_6 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V2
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
					__t_and_8 = (((((__t_and_7) && ((gopurs_runtime.Apply2(_dollar_cse_34_4_0.V0, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V3), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V3)).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "eq1"), dict_3_3, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V4, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V4).IntVal) != (0))) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "eq1"), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V5, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V5).IntVal) != (0))) && (Call_Main___gopurs_lifted_0(__local_var_5_1, __local_var_6_2, __local_var_7_3, _dollar_cse_34_4_0, dict_3_3, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V6), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V6)))) && (Call_Main___gopurs_lifted_0(__local_var_5_1, __local_var_6_2, __local_var_7_3, _dollar_cse_34_4_0, dict_3_3, BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V7.P_nested), BoxRec_Main_2562909917((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V7.P_nested)))
				}
				return gopurs_runtime.Bool(__t_and_8)
			}
		}
		{
			return gopurs_runtime.Bool((_dollar_x_9.Type == 9 && _dollar_x_9.IntVal == 1168316772) && ((_dollar_y_10.Type == 9 && _dollar_y_10.IntVal == 1168316772) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_1_1, "eq"), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_9.UnsafePtr).V0, (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_10.UnsafePtr).V0).IntVal) != (0))))
		}
	})}))}
}

func Call_Main___gopurs_lifted_1(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_5_loop gopurs_runtime.Value, rb_6_loop gopurs_runtime.Value) bool {
	var ra_5 gopurs_runtime.Value = ra_5_loop
	_ = ra_5
	var rb_6 gopurs_runtime.Value = rb_6_loop
	_ = rb_6
	return ((gopurs_runtime.RecordGet(ra_5, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_6, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_5, "arrayIgnore"), gopurs_runtime.RecordGet(rb_6, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_5, "fIgnore"), gopurs_runtime.RecordGet(rb_6, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_5, "fa"), gopurs_runtime.RecordGet(rb_6, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_5, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_6, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_5, "zArrayA"), gopurs_runtime.RecordGet(rb_6, "zArrayA")).IntVal) != (0))))))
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
				__native_fn_14 := func(_dollar_v2_3 GRec_Main_1408298119) gopurs_runtime.Value {
					arrayIntrinsic_arg_12 := _dollar_f_1
					_ = arrayIntrinsic_arg_12
					arrayIntrinsic_arg_13 := _dollar_v2_3.P_nested.P_zArrayA
					_ = arrayIntrinsic_arg_13
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Apply(_dollar_f_1, _dollar_v2_3.P_nested.P_a), gopurs_runtime.IntArray(_dollar_v2_3.P_nested.P_arrayIgnore), _dollar_v2_3.P_nested.P_fIgnore, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), _dollar_f_1, _dollar_v2_3.P_nested.P_fa), gopurs_runtime.Int(_dollar_v2_3.P_nested.P_ignore), gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
					}())}))
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "map"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "map"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_v2_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return __native_fn_14(func() struct {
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
				}), __native_fn_14)), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0)}))}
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
					return gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_t0_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, UnboxRec_Main_2562909917(_dollar_t0_8)}))}
					}), func(_dollar_t0_8 GRec_Main_2562909917) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_8}))}
					}), gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.Func3(func(_dollar_rt0_0_8 gopurs_runtime.Value, _dollar_rt0_3_9 gopurs_runtime.Value, _dollar_rt0_5_10 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{_dollar_rt0_0_8, gopurs_runtime.IntArray(__fcap_5), __fcap_6, _dollar_rt0_3_9, gopurs_runtime.Int(__fcap_7), _dollar_rt0_5_10})
					}), __local_var_7_4.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_id_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_8
					}), __local_var_7_4.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, gopurs_runtime.Func(func(_dollar_id_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_8
					}), gopurs_runtime.Array(__local_var_7_4.P_zArrayA))))
				case 108241190:
					__local_var_7_8 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V0
					__fcap_9 := __local_var_7_8.P_nested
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
					}), gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_rt0_0_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, _dollar_rt0_0_8)
					}), func(_dollar_rt0_0_8 GRec_Main_2562909917) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2562909917(_dollar_rt0_0_8))
					}), gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.Func3(func(_dollar_rt1_0_8 gopurs_runtime.Value, _dollar_rt1_3_9 gopurs_runtime.Value, _dollar_rt1_5_10 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{_dollar_rt1_0_8, gopurs_runtime.IntArray(__fcap_9.P_arrayIgnore), __fcap_9.P_fIgnore, _dollar_rt1_3_9, gopurs_runtime.Int(__fcap_9.P_ignore), _dollar_rt1_5_10})
					}), __local_var_7_8.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_id_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_8
					}), __local_var_7_8.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, gopurs_runtime.Func(func(_dollar_id_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_8
					}), gopurs_runtime.Array(__local_var_7_8.P_nested.P_zArrayA)))))
				case 2066233029:
					__local_var_7_10 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V0
					__local_var_8_11 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V2
					__local_var_9_12 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V5
					__local_var_10_13 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V6
					__local_var_11_14 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V7
					__fcap_15 := __local_var_10_13.P_arrayIgnore
					__fcap_16 := __local_var_10_13.P_fIgnore
					__fcap_17 := __local_var_10_13.P_ignore
					__fcap_18 := __local_var_11_14.P_nested
					return gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func5(func(_dollar_t1_12 gopurs_runtime.Value, _dollar_t3_13 gopurs_runtime.Value, _dollar_t4_14 gopurs_runtime.Value, _dollar_t6_15 gopurs_runtime.Value, _dollar_t7_16 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __local_var_7_10, _dollar_t1_12, __local_var_8_11, gopurs_runtime.ArrayValues(_dollar_t3_13), _dollar_t4_14, __local_var_9_12, UnboxRec_Main_2562909917(_dollar_t6_15), func() struct {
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
						return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __local_var_7_10, _dollar_t1_12, __local_var_8_11, _dollar_t3_13, _dollar_t4_14, __local_var_9_12, _dollar_t6_15, _dollar_t7_16}))}
					}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V1), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, gopurs_runtime.Func(func(_dollar_id_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_12
					}), gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_id_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_12
					}), (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V4)), gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.Func3(func(_dollar_rt0_0_12 gopurs_runtime.Value, _dollar_rt0_3_13 gopurs_runtime.Value, _dollar_rt0_5_14 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{_dollar_rt0_0_12, gopurs_runtime.IntArray(__fcap_15), __fcap_16, _dollar_rt0_3_13, gopurs_runtime.Int(__fcap_17), _dollar_rt0_5_14})
					}), __local_var_10_13.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_id_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_12
					}), __local_var_10_13.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, gopurs_runtime.Func(func(_dollar_id_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_12
					}), gopurs_runtime.Array(__local_var_10_13.P_zArrayA)))), gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_rt0_0_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, _dollar_rt0_0_12)
					}), func(_dollar_rt0_0_12 GRec_Main_2562909917) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2562909917(_dollar_rt0_0_12))
					}), gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.Func3(func(_dollar_rt1_0_12 gopurs_runtime.Value, _dollar_rt1_3_13 gopurs_runtime.Value, _dollar_rt1_5_14 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{_dollar_rt1_0_12, gopurs_runtime.IntArray(__fcap_18.P_arrayIgnore), __fcap_18.P_fIgnore, _dollar_rt1_3_13, gopurs_runtime.Int(__fcap_18.P_ignore), _dollar_rt1_5_14})
					}), __local_var_11_14.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_id_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_12
					}), __local_var_11_14.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, gopurs_runtime.Func(func(_dollar_id_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return _dollar_id_12
					}), gopurs_runtime.Array(__local_var_11_14.P_nested.P_zArrayA)))))
				case 1168316772:
					return gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.Func(func(_dollar_t0_7 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_7}))}
					}), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_tv0_7 gopurs_runtime.Value) gopurs_runtime.Value {
						__native_fn_20 := func(_dollar_tv1_8 GRec_Main_1408298119) gopurs_runtime.Value {
							__fcap_19 := _dollar_tv1_8.P_nested
							return gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_rt2_0_9 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, _dollar_rt2_0_9)
							}), func(_dollar_rt2_0_9 GRec_Main_2562909917) gopurs_runtime.Value {
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2562909917(_dollar_rt2_0_9))
							}), gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_75_4_2.V1, gopurs_runtime.Apply2(_dollar_cse_76_5_3.V0, gopurs_runtime.Func3(func(_dollar_rt3_0_9 gopurs_runtime.Value, _dollar_rt3_3_10 gopurs_runtime.Value, _dollar_rt3_5_11 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{_dollar_rt3_0_9, gopurs_runtime.IntArray(__fcap_19.P_arrayIgnore), __fcap_19.P_fIgnore, _dollar_rt3_3_10, gopurs_runtime.Int(__fcap_19.P_ignore), _dollar_rt3_5_11})
							}), _dollar_tv1_8.P_nested.P_a), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_id_9 gopurs_runtime.Value) gopurs_runtime.Value {
								return _dollar_id_9
							}), _dollar_tv1_8.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, gopurs_runtime.Func(func(_dollar_id_9 gopurs_runtime.Value) gopurs_runtime.Value {
								return _dollar_id_9
							}), gopurs_runtime.Array(_dollar_tv1_8.P_nested.P_zArrayA))))
						}
						return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_tv1_8 gopurs_runtime.Value) gopurs_runtime.Value {
							return __native_fn_20(func() struct {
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
						}), __native_fn_20), _dollar_tv0_7)
					}), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_6.UnsafePtr).V0))
				}
			}
			{
				return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		})
	}), gopurs_runtime.Func(func(mdict_0_3 gopurs_runtime.Value) gopurs_runtime.Value {
		var _dollar_cse_73_4_22 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_3, "Apply0"), gopurs_runtime.Value{}))
		_ = _dollar_cse_73_4_22
		var _dollar_cse_74_5_23 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_73_4_22.V0, gopurs_runtime.Value{}))
		_ = _dollar_cse_74_5_23
		return gopurs_runtime.Func2(func(_dollar_f_6 gopurs_runtime.Value, _dollar_m_7 gopurs_runtime.Value) gopurs_runtime.Value {
			if _dollar_m_7.Type == 9 {
				switch _dollar_m_7.IntVal {
				case 3852365315:
					return gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_3, "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)})
				case 769986722:
					return gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.Func2(func(_dollar_t0_8 gopurs_runtime.Value, _dollar_t1_9 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 769986722, UnsafePtr: unsafe.Pointer((&Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_8, gopurs_runtime.ArrayValues(_dollar_t1_9)}))}
					}), gopurs_runtime.Apply(_dollar_f_6, (*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V0)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array((*Constructor_Main_M1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V1)))
				case 2727978561:
					return gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_3, "pure"), _dollar_m_7)
				case 1830062304:
					return gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.Func(func(_dollar_t0_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 1830062304, UnsafePtr: unsafe.Pointer((&Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_8}))}
					}), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, (*Constructor_Main_M3[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V0))
				case 3190619783:
					__local_var_8_24 := (*Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V0
					__fcap_25 := __local_var_8_24.P_arrayIgnore
					__fcap_26 := __local_var_8_24.P_fIgnore
					__fcap_27 := __local_var_8_24.P_ignore
					return gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_t0_9 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, UnboxRec_Main_2562909917(_dollar_t0_9)}))}
					}), func(_dollar_t0_9 GRec_Main_2562909917) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_9}))}
					}), gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.Func3(func(_dollar_rt0_0_9 gopurs_runtime.Value, _dollar_rt0_3_10 gopurs_runtime.Value, _dollar_rt0_5_11 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{_dollar_rt0_0_9, gopurs_runtime.IntArray(__fcap_25), __fcap_26, _dollar_rt0_3_10, gopurs_runtime.Int(__fcap_27), _dollar_rt0_5_11})
					}), gopurs_runtime.Apply(_dollar_f_6, __local_var_8_24.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, __local_var_8_24.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array(__local_var_8_24.P_zArrayA))))
				case 108241190:
					__local_var_8_28 := (*Constructor_Main_M5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V0
					__fcap_29 := __local_var_8_28.P_nested
					return gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_t0_9 gopurs_runtime.Value) gopurs_runtime.Value {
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
					}), gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_rt0_0_9 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, _dollar_rt0_0_9)
					}), func(_dollar_rt0_0_9 GRec_Main_2562909917) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2562909917(_dollar_rt0_0_9))
					}), gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.Func3(func(_dollar_rt1_0_9 gopurs_runtime.Value, _dollar_rt1_3_10 gopurs_runtime.Value, _dollar_rt1_5_11 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{_dollar_rt1_0_9, gopurs_runtime.IntArray(__fcap_29.P_arrayIgnore), __fcap_29.P_fIgnore, _dollar_rt1_3_10, gopurs_runtime.Int(__fcap_29.P_ignore), _dollar_rt1_5_11})
					}), gopurs_runtime.Apply(_dollar_f_6, __local_var_8_28.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, __local_var_8_28.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array(__local_var_8_28.P_nested.P_zArrayA)))))
				case 2066233029:
					__local_var_8_30 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V0
					__local_var_9_31 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V2
					__local_var_10_32 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V5
					__local_var_11_33 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V6
					__local_var_12_34 := (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V7
					__fcap_35 := __local_var_11_33.P_arrayIgnore
					__fcap_36 := __local_var_11_33.P_fIgnore
					__fcap_37 := __local_var_11_33.P_ignore
					__fcap_38 := __local_var_12_34.P_nested
					return gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func5(func(_dollar_t1_13 gopurs_runtime.Value, _dollar_t3_14 gopurs_runtime.Value, _dollar_t4_15 gopurs_runtime.Value, _dollar_t6_16 gopurs_runtime.Value, _dollar_t7_17 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __local_var_8_30, _dollar_t1_13, __local_var_9_31, gopurs_runtime.ArrayValues(_dollar_t3_14), _dollar_t4_15, __local_var_10_32, UnboxRec_Main_2562909917(_dollar_t6_16), func() struct {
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
						return gopurs_runtime.Value{Type: 9, IntVal: 2066233029, UnsafePtr: unsafe.Pointer((&Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value]{1, __local_var_8_30, _dollar_t1_13, __local_var_9_31, _dollar_t3_14, _dollar_t4_15, __local_var_10_32, _dollar_t6_16, _dollar_t7_17}))}
					}), gopurs_runtime.Apply(_dollar_f_6, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V1)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array((*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V3))), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, (*Constructor_Main_M6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V4)), gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.Func3(func(_dollar_rt0_0_13 gopurs_runtime.Value, _dollar_rt0_3_14 gopurs_runtime.Value, _dollar_rt0_5_15 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{_dollar_rt0_0_13, gopurs_runtime.IntArray(__fcap_35), __fcap_36, _dollar_rt0_3_14, gopurs_runtime.Int(__fcap_37), _dollar_rt0_5_15})
					}), gopurs_runtime.Apply(_dollar_f_6, __local_var_11_33.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, __local_var_11_33.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array(__local_var_11_33.P_zArrayA)))), gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_rt0_0_13 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, _dollar_rt0_0_13)
					}), func(_dollar_rt0_0_13 GRec_Main_2562909917) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2562909917(_dollar_rt0_0_13))
					}), gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.Func3(func(_dollar_rt1_0_13 gopurs_runtime.Value, _dollar_rt1_3_14 gopurs_runtime.Value, _dollar_rt1_5_15 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{_dollar_rt1_0_13, gopurs_runtime.IntArray(__fcap_38.P_arrayIgnore), __fcap_38.P_fIgnore, _dollar_rt1_3_14, gopurs_runtime.Int(__fcap_38.P_ignore), _dollar_rt1_5_15})
					}), gopurs_runtime.Apply(_dollar_f_6, __local_var_12_34.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, __local_var_12_34.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array(__local_var_12_34.P_nested.P_zArrayA)))))
				case 1168316772:
					return gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.Func(func(_dollar_t0_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 1168316772, UnsafePtr: unsafe.Pointer((&Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value]{1, _dollar_t0_8}))}
					}), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.Func(func(_dollar_tv0_8 gopurs_runtime.Value) gopurs_runtime.Value {
						__native_fn_40 := func(_dollar_tv1_9 GRec_Main_1408298119) gopurs_runtime.Value {
							__fcap_39 := _dollar_tv1_9.P_nested
							return gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_rt2_0_10 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, _dollar_rt2_0_10)
							}), func(_dollar_rt2_0_10 GRec_Main_2562909917) gopurs_runtime.Value {
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, BoxRec_Main_2562909917(_dollar_rt2_0_10))
							}), gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_73_4_22.V1, gopurs_runtime.Apply2(_dollar_cse_74_5_23.V0, gopurs_runtime.Func3(func(_dollar_rt3_0_10 gopurs_runtime.Value, _dollar_rt3_3_11 gopurs_runtime.Value, _dollar_rt3_5_12 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{_dollar_rt3_0_10, gopurs_runtime.IntArray(__fcap_39.P_arrayIgnore), __fcap_39.P_fIgnore, _dollar_rt3_3_11, gopurs_runtime.Int(__fcap_39.P_ignore), _dollar_rt3_5_12})
							}), gopurs_runtime.Apply(_dollar_f_6, _dollar_tv1_9.P_nested.P_a)), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, _dollar_f_6, _dollar_tv1_9.P_nested.P_fa)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_3, _dollar_f_6, gopurs_runtime.Array(_dollar_tv1_9.P_nested.P_zArrayA))))
						}
						return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "traverse"), mdict_0_3, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_tv1_9 gopurs_runtime.Value) gopurs_runtime.Value {
							return __native_fn_40(func() struct {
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
						}), __native_fn_40), _dollar_tv0_8)
					}), (*Constructor_Main_M7[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_7.UnsafePtr).V0))
				}
			}
			{
				return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		})
	})}))}
}

func Call_Main_traverseStr(dict_0_0 *Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dict_0_0.V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))}, Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())))
}

func Call_Main_traverseStr__2254894809(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Main___cached_dict_9(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2827508889) GRec_Main_2562909917 {
		return GRec_Main_2562909917{gopurs_runtime.Str(record.P_a), record.P_arrayIgnore, gopurs_runtime.IntArray(record.P_fIgnore), gopurs_runtime.StringArray(record.P_fa), record.P_ignore, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(record.P_zArrayA))}
	}(GRec_Main_2827508889{"a", []int64{int64(2), int64(3)}, []int64{int64(4)}, []string{"b"}, int64(1), []string{"c"}})}))}))
}

func Call_Main_traverseStr__2342071389(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Main___cached_dict_11(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
}

func Call_Main_traverseStr__2440995640(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Main___cached_dict_13(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m5()))
}

func Call_Main_traverseStr__2519111067(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Main___cached_dict_15(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m6()))
}

func Call_Main_traverseStr__2528172220(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Main___cached_dict_17(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m1()))
}

func Call_Main_traverseStr__2606287647(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Main___cached_dict_19(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main___const_adt_0()))
}

func Call_Main_traverseStr__3304439034(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Main___cached_dict_21(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m7()))
}

func Call_Main_traverseStr__3391615614(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Main___cached_dict_23(), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray())), Get_Main_m3()))
}

func Call_Main_sequenceStr(dict_0_0 *Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply(dict_0_0.V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Control_Applicative_applicativeArray()))})
}

func Call_Main_sequenceStr__1234926494(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply(Get_Main___cached_dict_25(), Get_Main___const_adt_1()))
}

func Call_Main_sequenceStr__1753356543(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply(Get_Main___cached_dict_27(), Get_Main_m3_prime_()))
}

func Call_Main_sequenceStr__1914164793(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply(Get_Main___cached_dict_29(), Get_Main_m5_prime_()))
}

func Call_Main_sequenceStr__2327574298(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply(Get_Main___cached_dict_31(), Get_Main_m6_prime_()))
}

func Call_Main_sequenceStr__2846004347(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply(Get_Main___cached_dict_33(), Get_Main_m7_prime_()))
}

func Call_Main_sequenceStr__3876242012(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply(Get_Main___cached_dict_35(), gopurs_runtime.Value{Type: 9, IntVal: 3852365315, UnsafePtr: unsafe.Pointer(nil)}))
}

func Call_Main_sequenceStr__673922520(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply(Get_Main___cached_dict_37(), gopurs_runtime.Value{Type: 9, IntVal: 3190619783, UnsafePtr: unsafe.Pointer((&Constructor_Main_M4[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(record GRec_Main_2023679871) GRec_Main_2562909917 {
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
	}(Get_Main_recordValue_prime____nat())}))}))
}

func Call_Main_sequenceStr__821516989(__eta_norm_0_unused_0 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply(Get_Main___cached_dict_39(), Get_Main_m1_prime_()))
}

func Call_Main___gopurs_lifted_2(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_5_loop gopurs_runtime.Value, rb_6_loop gopurs_runtime.Value) bool {
	var ra_5 gopurs_runtime.Value = ra_5_loop
	_ = ra_5
	var rb_6 gopurs_runtime.Value = rb_6_loop
	_ = rb_6
	return ((gopurs_runtime.RecordGet(ra_5, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_6, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_5, "arrayIgnore"), gopurs_runtime.RecordGet(rb_6, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_5, "fIgnore"), gopurs_runtime.RecordGet(rb_6, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_5, "fa"), gopurs_runtime.RecordGet(rb_6, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_5, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_6, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_5, "zArrayA"), gopurs_runtime.RecordGet(rb_6, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_3(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_7_loop gopurs_runtime.Value, rb_8_loop gopurs_runtime.Value) bool {
	var ra_7 gopurs_runtime.Value = ra_7_loop
	_ = ra_7
	var rb_8 gopurs_runtime.Value = rb_8_loop
	_ = rb_8
	return ((gopurs_runtime.RecordGet(ra_7, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_8, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_7, "arrayIgnore"), gopurs_runtime.RecordGet(rb_8, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_7, "fIgnore"), gopurs_runtime.RecordGet(rb_8, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_7, "fa"), gopurs_runtime.RecordGet(rb_8, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_7, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_8, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_7, "zArrayA"), gopurs_runtime.RecordGet(rb_8, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_4(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_9_loop gopurs_runtime.Value, rb_10_loop gopurs_runtime.Value) bool {
	var ra_9 gopurs_runtime.Value = ra_9_loop
	_ = ra_9
	var rb_10 gopurs_runtime.Value = rb_10_loop
	_ = rb_10
	return ((gopurs_runtime.RecordGet(ra_9, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_10, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_9, "arrayIgnore"), gopurs_runtime.RecordGet(rb_10, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_9, "fIgnore"), gopurs_runtime.RecordGet(rb_10, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_9, "fa"), gopurs_runtime.RecordGet(rb_10, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_9, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_10, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_9, "zArrayA"), gopurs_runtime.RecordGet(rb_10, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_5(__cap_0 *Constructor_Data_Eq_Eq[[]int64], __cap_1 gopurs_runtime.Value, __cap_2 gopurs_runtime.Value, __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_11_loop gopurs_runtime.Value, rb_12_loop gopurs_runtime.Value) bool {
	var ra_11 gopurs_runtime.Value = ra_11_loop
	_ = ra_11
	var rb_12 gopurs_runtime.Value = rb_12_loop
	_ = rb_12
	return ((gopurs_runtime.RecordGet(ra_11, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_12, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_0.V0, gopurs_runtime.RecordGet(ra_11, "arrayIgnore"), gopurs_runtime.RecordGet(rb_12, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_2, gopurs_runtime.RecordGet(ra_11, "fIgnore"), gopurs_runtime.RecordGet(rb_12, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_11, "fa"), gopurs_runtime.RecordGet(rb_12, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_11, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_12, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_11, "zArrayA"), gopurs_runtime.RecordGet(rb_12, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_6(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_13_loop gopurs_runtime.Value, rb_14_loop gopurs_runtime.Value) bool {
	var ra_13 gopurs_runtime.Value = ra_13_loop
	_ = ra_13
	var rb_14 gopurs_runtime.Value = rb_14_loop
	_ = rb_14
	return ((gopurs_runtime.RecordGet(ra_13, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_14, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_13, "arrayIgnore"), gopurs_runtime.RecordGet(rb_14, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_13, "fIgnore"), gopurs_runtime.RecordGet(rb_14, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_13, "fa"), gopurs_runtime.RecordGet(rb_14, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_13, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_14, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_13, "zArrayA"), gopurs_runtime.RecordGet(rb_14, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_7(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_15_loop gopurs_runtime.Value, rb_16_loop gopurs_runtime.Value) bool {
	var ra_15 gopurs_runtime.Value = ra_15_loop
	_ = ra_15
	var rb_16 gopurs_runtime.Value = rb_16_loop
	_ = rb_16
	return ((gopurs_runtime.RecordGet(ra_15, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_16, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_15, "arrayIgnore"), gopurs_runtime.RecordGet(rb_16, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_15, "fIgnore"), gopurs_runtime.RecordGet(rb_16, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_15, "fa"), gopurs_runtime.RecordGet(rb_16, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_15, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_16, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_15, "zArrayA"), gopurs_runtime.RecordGet(rb_16, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_8(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_17_loop gopurs_runtime.Value, rb_18_loop gopurs_runtime.Value) bool {
	var ra_17 gopurs_runtime.Value = ra_17_loop
	_ = ra_17
	var rb_18 gopurs_runtime.Value = rb_18_loop
	_ = rb_18
	return ((gopurs_runtime.RecordGet(ra_17, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_18, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_17, "arrayIgnore"), gopurs_runtime.RecordGet(rb_18, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_17, "fIgnore"), gopurs_runtime.RecordGet(rb_18, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_17, "fa"), gopurs_runtime.RecordGet(rb_18, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_17, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_18, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_17, "zArrayA"), gopurs_runtime.RecordGet(rb_18, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_9(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_19_loop gopurs_runtime.Value, rb_20_loop gopurs_runtime.Value) bool {
	var ra_19 gopurs_runtime.Value = ra_19_loop
	_ = ra_19
	var rb_20 gopurs_runtime.Value = rb_20_loop
	_ = rb_20
	return ((gopurs_runtime.RecordGet(ra_19, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_20, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_19, "arrayIgnore"), gopurs_runtime.RecordGet(rb_20, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_19, "fIgnore"), gopurs_runtime.RecordGet(rb_20, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_19, "fa"), gopurs_runtime.RecordGet(rb_20, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_19, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_20, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_19, "zArrayA"), gopurs_runtime.RecordGet(rb_20, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_10(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_21_loop gopurs_runtime.Value, rb_22_loop gopurs_runtime.Value) bool {
	var ra_21 gopurs_runtime.Value = ra_21_loop
	_ = ra_21
	var rb_22 gopurs_runtime.Value = rb_22_loop
	_ = rb_22
	return ((gopurs_runtime.RecordGet(ra_21, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_22, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_21, "arrayIgnore"), gopurs_runtime.RecordGet(rb_22, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_21, "fIgnore"), gopurs_runtime.RecordGet(rb_22, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_21, "fa"), gopurs_runtime.RecordGet(rb_22, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_21, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_22, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_21, "zArrayA"), gopurs_runtime.RecordGet(rb_22, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_11(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_23_loop gopurs_runtime.Value, rb_24_loop gopurs_runtime.Value) bool {
	var ra_23 gopurs_runtime.Value = ra_23_loop
	_ = ra_23
	var rb_24 gopurs_runtime.Value = rb_24_loop
	_ = rb_24
	return ((gopurs_runtime.RecordGet(ra_23, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_24, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_23, "arrayIgnore"), gopurs_runtime.RecordGet(rb_24, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_23, "fIgnore"), gopurs_runtime.RecordGet(rb_24, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_23, "fa"), gopurs_runtime.RecordGet(rb_24, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_23, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_24, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_23, "zArrayA"), gopurs_runtime.RecordGet(rb_24, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_12(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_25_loop gopurs_runtime.Value, rb_26_loop gopurs_runtime.Value) bool {
	var ra_25 gopurs_runtime.Value = ra_25_loop
	_ = ra_25
	var rb_26 gopurs_runtime.Value = rb_26_loop
	_ = rb_26
	return ((gopurs_runtime.RecordGet(ra_25, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_26, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_25, "arrayIgnore"), gopurs_runtime.RecordGet(rb_26, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_25, "fIgnore"), gopurs_runtime.RecordGet(rb_26, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_25, "fa"), gopurs_runtime.RecordGet(rb_26, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_25, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_26, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_25, "zArrayA"), gopurs_runtime.RecordGet(rb_26, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_13(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_27_loop gopurs_runtime.Value, rb_28_loop gopurs_runtime.Value) bool {
	var ra_27 gopurs_runtime.Value = ra_27_loop
	_ = ra_27
	var rb_28 gopurs_runtime.Value = rb_28_loop
	_ = rb_28
	return ((gopurs_runtime.RecordGet(ra_27, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_28, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_27, "arrayIgnore"), gopurs_runtime.RecordGet(rb_28, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_27, "fIgnore"), gopurs_runtime.RecordGet(rb_28, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_27, "fa"), gopurs_runtime.RecordGet(rb_28, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_27, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_28, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_27, "zArrayA"), gopurs_runtime.RecordGet(rb_28, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_14(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_29_loop gopurs_runtime.Value, rb_30_loop gopurs_runtime.Value) bool {
	var ra_29 gopurs_runtime.Value = ra_29_loop
	_ = ra_29
	var rb_30 gopurs_runtime.Value = rb_30_loop
	_ = rb_30
	return ((gopurs_runtime.RecordGet(ra_29, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_30, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_29, "arrayIgnore"), gopurs_runtime.RecordGet(rb_30, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_29, "fIgnore"), gopurs_runtime.RecordGet(rb_30, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_29, "fa"), gopurs_runtime.RecordGet(rb_30, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_29, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_30, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_29, "zArrayA"), gopurs_runtime.RecordGet(rb_30, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_15(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_31_loop gopurs_runtime.Value, rb_32_loop gopurs_runtime.Value) bool {
	var ra_31 gopurs_runtime.Value = ra_31_loop
	_ = ra_31
	var rb_32 gopurs_runtime.Value = rb_32_loop
	_ = rb_32
	return ((gopurs_runtime.RecordGet(ra_31, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_32, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_31, "arrayIgnore"), gopurs_runtime.RecordGet(rb_32, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_31, "fIgnore"), gopurs_runtime.RecordGet(rb_32, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_31, "fa"), gopurs_runtime.RecordGet(rb_32, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_31, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_32, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_31, "zArrayA"), gopurs_runtime.RecordGet(rb_32, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_16(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_33_loop gopurs_runtime.Value, rb_34_loop gopurs_runtime.Value) bool {
	var ra_33 gopurs_runtime.Value = ra_33_loop
	_ = ra_33
	var rb_34 gopurs_runtime.Value = rb_34_loop
	_ = rb_34
	return ((gopurs_runtime.RecordGet(ra_33, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_34, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_33, "arrayIgnore"), gopurs_runtime.RecordGet(rb_34, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_33, "fIgnore"), gopurs_runtime.RecordGet(rb_34, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_33, "fa"), gopurs_runtime.RecordGet(rb_34, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_33, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_34, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_33, "zArrayA"), gopurs_runtime.RecordGet(rb_34, "zArrayA")).IntVal) != (0))))))
}

func Call_Main___gopurs_lifted_17(__cap_0 gopurs_runtime.Value, __cap_1 gopurs_runtime.Value, __cap_2 *Constructor_Data_Eq_Eq[[]int64], __cap_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], ra_35_loop gopurs_runtime.Value, rb_36_loop gopurs_runtime.Value) bool {
	var ra_35 gopurs_runtime.Value = ra_35_loop
	_ = ra_35
	var rb_36 gopurs_runtime.Value = rb_36_loop
	_ = rb_36
	return ((gopurs_runtime.RecordGet(ra_35, "a").StrVal()) == (gopurs_runtime.RecordGet(rb_36, "a").StrVal())) && (((gopurs_runtime.Apply2(__cap_2.V0, gopurs_runtime.RecordGet(ra_35, "arrayIgnore"), gopurs_runtime.RecordGet(rb_36, "arrayIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_1, gopurs_runtime.RecordGet(ra_35, "fIgnore"), gopurs_runtime.RecordGet(rb_36, "fIgnore")).IntVal) != (0)) && (((gopurs_runtime.Apply2(__cap_0, gopurs_runtime.RecordGet(ra_35, "fa"), gopurs_runtime.RecordGet(rb_36, "fa")).IntVal) != (0)) && (((gopurs_runtime.RecordGet(ra_35, "ignore").IntVal) == (gopurs_runtime.RecordGet(rb_36, "ignore").IntVal)) && ((gopurs_runtime.Apply2(__cap_3.V0, gopurs_runtime.RecordGet(ra_35, "zArrayA"), gopurs_runtime.RecordGet(rb_36, "zArrayA")).IntVal) != (0))))))
}

var cache_Main_recordValue_prime____nat GRec_Main_2023679871
var once_Main_recordValue_prime____nat sync.Once

func Get_Main_recordValue_prime____nat() GRec_Main_2023679871 {
	once_Main_recordValue_prime____nat.Do(func() {
		cache_Main_recordValue_prime____nat = GRec_Main_2023679871{[]string{"a"}, []int64{int64(2), int64(3)}, []int64{int64(4)}, [][]string{[]string{"b"}}, int64(1), [][]string{[]string{"c"}}}
	})
	return cache_Main_recordValue_prime____nat
}

var cache_Main___const_adt_0 gopurs_runtime.Value = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{V0: int64(0)}))}

func Get_Main___const_adt_0() gopurs_runtime.Value {
	return cache_Main___const_adt_0
}

var cache_Main___const_adt_1 gopurs_runtime.Value = gopurs_runtime.Value{Type: 9, IntVal: 2727978561, UnsafePtr: unsafe.Pointer((&Constructor_Main_M2[gopurs_runtime.Value, gopurs_runtime.Value]{V0: int64(0)}))}

func Get_Main___const_adt_1() gopurs_runtime.Value {
	return cache_Main___const_adt_1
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
