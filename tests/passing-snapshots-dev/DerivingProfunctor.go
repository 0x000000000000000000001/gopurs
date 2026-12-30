package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_Test0 gopurs_runtime.Value
var once_Main_Test0 sync.Once

func Get_Main_Test0() gopurs_runtime.Value {
	once_Main_Test0.Do(func() {
		cache_Main_Test0 = gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_Test0
}

//go:noinline
func Get_Main_Test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

//go:noinline
func Get_Main_Test2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1}))}
		})
	})
}

//go:noinline
func Get_Main_Test3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(value3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1, value2, value3}))}
				})
			})
		})
	})
}

//go:noinline
func Get_Main_Test4() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(value0), gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](value1)}))}
		})
	})
}

func Get_Main_Test5() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_derived_Profunctor_24() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Profunctor_24)
}

var cache_Main_adapt gopurs_runtime.Value
var once_Main_adapt sync.Once

func Get_Main_adapt() gopurs_runtime.Value {
	once_Main_adapt.Do(func() {
		cache_Main_adapt = gopurs_runtime.Apply2(Call_Data_Profunctor_dimap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Call_Main_derived_Profunctor_24(gopurs_runtime.Value{Type: 9, IntVal: 2367018778, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()))}))), gopurs_runtime.Func(func(_dollar_w0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordGet(_dollar_w0_0, "value")
		}), Get_Data_Show_showIntImpl())
	})
	return cache_Main_adapt
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(7)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(__local_var_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		n_2_1 := refRd_val_2
		_ = n_2_1
		var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)})
		_ = __t_tag_4
		_unused20_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - empty constructor", 25), gopurs_runtime.Bool((__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2074462008)), gopurs_runtime.Value{})
		_ = _unused20_3_3
		__local_var_4_6 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_w0_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_4.IntVal) == (n_2_1.IntVal))
		}), gopurs_runtime.Int(gopurs_runtime.IntAdd(n_2_1.IntVal, int64(1)))}))})
		_unused41_4_5 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - predicate and result", 28), gopurs_runtime.Bool((__local_var_4_6.Type == 9 && __local_var_4_6.IntVal == 3720114489) && (((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_6.UnsafePtr).V0, gopurs_runtime.RecordDict1("value", n_2_1)).IntVal) != (0)) && ((((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_6.UnsafePtr).V0, gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(0)))).IntVal) != (0)) != (true)) && (((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_6.UnsafePtr).V1.StrVal()) == ("8"))))), gopurs_runtime.Value{})
		_ = _unused41_4_5
		__local_var_5_8 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_5
		})}))})
		_ = __local_var_5_8
		var __t_and_15 bool = false
		if __local_var_5_8.Type == 9 && __local_var_5_8.IntVal == 2375191994 {
			var __t_and_14 bool = false
			if ((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_8.UnsafePtr).V0) == (int64(42)) {
				arrayEq_arg_9 := gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_8.UnsafePtr).V1, gopurs_runtime.IntArray([]int64{n_2_1.IntVal}))
				_ = arrayEq_arg_9
				arrayEq_arg_10 := []int64{n_2_1.IntVal}
				_ = arrayEq_arg_10
				var __t_and_13 bool = false
				if func() bool {
					arrayEq_leftValue := arrayEq_arg_9
					arrayEq_rightValue := arrayEq_arg_10
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}() {
					arrayEq_arg_11 := gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_8.UnsafePtr).V1, gopurs_runtime.StringArray([]string{"x"}))
					_ = arrayEq_arg_11
					arrayEq_arg_12 := []string{"x"}
					_ = arrayEq_arg_12
					__t_and_13 = func() bool {
						arrayEq_leftValue := arrayEq_arg_11
						arrayEq_rightValue := arrayEq_arg_12
						return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
				}
				__t_and_14 = __t_and_13
			}
			__t_and_15 = __t_and_14
		}
		_unused68_5_7 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - quantified argument stays unchanged", 43), gopurs_runtime.Bool(__t_and_15), gopurs_runtime.Value{})
		_ = _unused68_5_7
		__local_var_6_17 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAddFunc(int64(2)), gopurs_runtime.IntAddFunc(int64(3))}))})
		_unused92_6_16 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - both, left-only and right-only arguments", 48), gopurs_runtime.Bool((__local_var_6_17.Type == 9 && __local_var_6_17.IntVal == 227416251) && ((((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_17.UnsafePtr).V0) == (int64(42))) && (((gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_17.UnsafePtr).V1, gopurs_runtime.RecordDict1("value", n_2_1)).StrVal()) == ("8")) && (((gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_17.UnsafePtr).V2, gopurs_runtime.RecordDict1("value", n_2_1)).IntVal) == (int64(9))) && ((gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_17.UnsafePtr).V3, gopurs_runtime.Int(int64(4))).StrVal()) == ("7")))))), gopurs_runtime.Value{})
		_ = _unused92_6_16
		__local_var_7_19 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.IntAddFunc(int64(1)))), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, n_2_1, gopurs_runtime.Int(int64(42))})}))})
		_unused118_7_18 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - function and first tuple argument", 41), gopurs_runtime.Bool((__local_var_7_19.Type == 9 && __local_var_7_19.IntVal == 3712677948) && (((int64(len((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_19.UnsafePtr).V0))) == (int64(1))) && (((gopurs_runtime.Apply(gopurs_runtime.ArrayAccess(gopurs_runtime.Array((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_19.UnsafePtr).V0), 0), gopurs_runtime.RecordDict1("value", n_2_1)).IntVal) == (int64(8))) && (((((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_19.UnsafePtr).V1).V0.StrVal()) == ("7")) && ((((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_19.UnsafePtr).V1).V1.IntVal) == (int64(42))))))), gopurs_runtime.Value{})
		_ = _unused118_7_18
		__local_var_8_21 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("nested", gopurs_runtime.Array1(gopurs_runtime.RecordDict1("x", gopurs_runtime.Func(func(r_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordDict1("b", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(r_8, "a").IntVal, int64(1))))
		}))))}))})
		_unused142_8_20 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - nested records", 22), gopurs_runtime.Bool((__local_var_8_21.Type == 9 && __local_var_8_21.IntVal == 1063363133) && (((int64(gopurs_runtime.ArrayLength(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_21.UnsafePtr).V0)))) == (int64(1))) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("b", 1)
		})}))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_21.UnsafePtr).V0), 0), "x"), gopurs_runtime.RecordDict1("a", gopurs_runtime.RecordDict1("value", n_2_1))), gopurs_runtime.RecordDict1("b", gopurs_runtime.StrWithCodeUnits("8", 1))).IntVal) != (0)))), gopurs_runtime.Value{})
		_ = _unused142_8_20
		__ffi_effect_arg_23 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_23)
	})
}

type Constructor_Main_Test0[T_f any, T_a any, T_b any] struct {
	Rc uint32
}

type Constructor_Main_Test1[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_b
}

type Constructor_Main_Test2[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
}

type Constructor_Main_Test3[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
	V3 gopurs_runtime.Value
}

type Constructor_Main_Test4[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 []gopurs_runtime.Value
	V1 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
}

type Constructor_Main_Test5[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

func Call_Main_derived_Profunctor_24(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2367018778, UnsafePtr: unsafe.Pointer((&Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]{1, gopurs_runtime.Func3(func(_dollar_f_1 gopurs_runtime.Value, _dollar_g_2 gopurs_runtime.Value, _dollar_m_3 gopurs_runtime.Value) gopurs_runtime.Value {
		if _dollar_m_3.Type == 9 {
			switch _dollar_m_3.IntVal {
			case 2074462008:
				return gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
			case 3720114489:
				return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0, gopurs_runtime.Apply(_dollar_f_1, x_4))
				}), gopurs_runtime.Apply(_dollar_g_2, (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V1)}))}
			case 2375191994:
				return _dollar_m_3
			case 227416251:
				__native_fn_0 := func(_dollar_id_4 int64) int64 {
					return _dollar_id_4
				}
				__native_fn_1 := func(_dollar_id_4 int64) int64 {
					return _dollar_id_4
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0, gopurs_runtime.Apply3(Call_Data_Profunctor_dimap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dict_0_0)), _dollar_f_1, _dollar_g_2, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V1), gopurs_runtime.Apply3(Call_Data_Profunctor_dimap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dict_0_0)), _dollar_f_1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_id_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Int(__native_fn_0(_dollar_id_4.IntVal))
				}), __native_fn_0), (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V2), gopurs_runtime.Apply3(Call_Data_Profunctor_dimap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dict_0_0)), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_id_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Int(__native_fn_1(_dollar_id_4.IntVal))
				}), __native_fn_1), _dollar_g_2, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V3)}))}
			case 3712677948:
				arrayIntrinsic_arg_2 := gopurs_runtime.Func2(func(_dollar_v1_4 gopurs_runtime.Value, _dollar_arg2_5 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(_dollar_v1_4, gopurs_runtime.Apply(_dollar_f_1, _dollar_arg2_5))
				})
				_ = arrayIntrinsic_arg_2
				arrayIntrinsic_arg_3 := (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0
				_ = arrayIntrinsic_arg_3
				return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, func() []gopurs_runtime.Value {
					arr_val_arrayMap4 := arrayIntrinsic_arg_3
					_ = arr_val_arrayMap4
					arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
					arr_go_arrayMap4 := arr_val_arrayMap4
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap4)
					}
					return res_go_arrayMap4
				}(), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(_dollar_g_2, ((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V1).V0), ((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V1).V1})}))}
			case 1063363133:
				return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("nested", gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap5 := gopurs_runtime.RecordGet((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0, "nested")
					_ = arr_val_arrayMap5
					arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						_ = v_arrayMap5
						res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.RecordDict1("x", gopurs_runtime.Apply3(Call_Data_Profunctor_dimap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dict_0_0)), gopurs_runtime.Func(func(_dollar_v5_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordDict1("a", gopurs_runtime.Apply(_dollar_f_1, gopurs_runtime.RecordGet(_dollar_v5_5, "a")))
						}), gopurs_runtime.Func(func(_dollar_v5_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordDict1("b", gopurs_runtime.Apply(_dollar_g_2, gopurs_runtime.RecordGet(_dollar_v5_5, "b")))
						}), gopurs_runtime.RecordGet(v_arrayMap5, "x")))
					}
					return res_go_arrayMap5
				}()))}))}
			}
		}
		{
			return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	})}))}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys1 = gopurs_runtime.InternRecordKeys1("nested")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys1 {
	return cache___gopurs_record_keys_Main_0
}
