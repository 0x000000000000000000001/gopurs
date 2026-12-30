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

func Get_Main_Test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_Test2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

//go:noinline
func Get_Main_Test3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1}))}
		})
	})
}

//go:noinline
func Get_Main_Test4() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1}))}
		})
	})
}

//go:noinline
func Get_Main_Test5() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(value0), gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](value1)}))}
		})
	})
}

func Get_Main_Test6() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4013407934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_derived_Contravariant_27() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Contravariant_27)
}

var cache_Main_adapt gopurs_runtime.Value
var once_Main_adapt sync.Once

func Get_Main_adapt() gopurs_runtime.Value {
	once_Main_adapt.Do(func() {
		cache_Main_adapt = gopurs_runtime.Apply(Call_Data_Functor_Contravariant_cmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](Call_Main_derived_Contravariant_27(gopurs_runtime.Value{Type: 9, IntVal: 85171506, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](Get_Data_Predicate_contravariantPredicate()))}))), gopurs_runtime.Func(func(_dollar_w0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordGet(_dollar_w0_0, "value")
		}))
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
		_unused18_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - empty constructor", 24), gopurs_runtime.Bool((__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2074462008)), gopurs_runtime.Value{})
		_ = _unused18_3_3
		__local_var_4_6 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_w0_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_4.IntVal) == (n_2_1.IntVal))
		})}))})
		_unused34_4_5 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - predicate", 16), gopurs_runtime.Bool((__local_var_4_6.Type == 9 && __local_var_4_6.IntVal == 3720114489) && (((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_6.UnsafePtr).V0, gopurs_runtime.RecordDict1("value", n_2_1)).IntVal) != (0)) && (((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_6.UnsafePtr).V0, gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(0)))).IntVal) != (0)) != (true)))), gopurs_runtime.Value{})
		_ = _unused34_4_5
		__local_var_5_8 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_arg43_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(_arg43_5, gopurs_runtime.Func(func(_dollar_w0_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((_dollar_w0_6.IntVal) == (n_2_1.IntVal))
			}))
		})}))})
		_unused54_5_7 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - triple contravariance", 28), gopurs_runtime.Bool((__local_var_5_8.Type == 9 && __local_var_5_8.IntVal == 2375191994) && ((gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_8.UnsafePtr).V0, gopurs_runtime.Func(func(_arg52_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(_arg52_6, gopurs_runtime.RecordDict1("value", n_2_1))
		})).IntVal) != (0))), gopurs_runtime.Value{})
		_ = _unused54_5_7
		__local_var_6_10 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_6
		})}))})
		_ = __local_var_6_10
		var __t_and_17 bool = false
		if __local_var_6_10.Type == 9 && __local_var_6_10.IntVal == 227416251 {
			var __t_and_16 bool = false
			if ((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_10.UnsafePtr).V0) == (int64(42)) {
				arrayEq_arg_11 := gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_10.UnsafePtr).V1, gopurs_runtime.IntArray([]int64{n_2_1.IntVal}))
				_ = arrayEq_arg_11
				arrayEq_arg_12 := []int64{n_2_1.IntVal}
				_ = arrayEq_arg_12
				var __t_and_15 bool = false
				if func() bool {
					arrayEq_leftValue := arrayEq_arg_11
					arrayEq_rightValue := arrayEq_arg_12
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}() {
					arrayEq_arg_13 := gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_10.UnsafePtr).V1, gopurs_runtime.StringArray([]string{"x"}))
					_ = arrayEq_arg_13
					arrayEq_arg_14 := []string{"x"}
					_ = arrayEq_arg_14
					__t_and_15 = func() bool {
						arrayEq_leftValue := arrayEq_arg_13
						arrayEq_rightValue := arrayEq_arg_14
						return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
				}
				__t_and_16 = __t_and_15
			}
			__t_and_17 = __t_and_16
		}
		_unused79_6_9 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - quantified argument stays unchanged", 42), gopurs_runtime.Bool(__t_and_17), gopurs_runtime.Value{})
		_ = _unused79_6_9
		__local_var_7_19 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(_dollar_w0_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_7.IntVal) == (n_2_1.IntVal))
		})}))})
		_unused97_7_18 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - constrained constructor", 30), gopurs_runtime.Bool((__local_var_7_19.Type == 9 && __local_var_7_19.IntVal == 3712677948) && ((((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_19.UnsafePtr).V0) == (int64(42))) && (((gopurs_runtime.Apply((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_19.UnsafePtr).V1, gopurs_runtime.RecordDict1("value", n_2_1)).IntVal) != (0)) && (((gopurs_runtime.Apply((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_19.UnsafePtr).V1, gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(0)))).IntVal) != (0)) != (true))))), gopurs_runtime.Value{})
		_ = _unused97_7_18
		__local_var_8_21 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.IntAddFunc(int64(2)))), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_w0_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_8.IntVal) == (n_2_1.IntVal))
		}), gopurs_runtime.Int(int64(42))})}))})
		_unused125_8_20 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - function and first tuple argument", 40), gopurs_runtime.Bool((__local_var_8_21.Type == 9 && __local_var_8_21.IntVal == 1063363133) && (((int64(len((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_21.UnsafePtr).V0))) == (int64(1))) && (((gopurs_runtime.Apply(gopurs_runtime.ArrayAccess(gopurs_runtime.Array((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_21.UnsafePtr).V0), 0), gopurs_runtime.RecordDict1("value", n_2_1)).IntVal) == (int64(9))) && (((gopurs_runtime.Apply(((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_21.UnsafePtr).V1).V0, gopurs_runtime.RecordDict1("value", n_2_1)).IntVal) != (0)) && ((((gopurs_runtime.Apply(((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_21.UnsafePtr).V1).V0, gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(0)))).IntVal) != (0)) != (true)) && ((((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_21.UnsafePtr).V1).V1.IntVal) == (int64(42)))))))), gopurs_runtime.Value{})
		_ = _unused125_8_20
		__local_var_9_23 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 4013407934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("nested", gopurs_runtime.Array1(gopurs_runtime.RecordDict1("x", gopurs_runtime.Func(func(r_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(r_9, "a").IntVal) == (n_2_1.IntVal))
		}))))}))})
		_unused149_9_22 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - nested records", 21), gopurs_runtime.Bool((__local_var_9_23.Type == 9 && __local_var_9_23.IntVal == 4013407934) && (((int64(gopurs_runtime.ArrayLength(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}((*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_9_23.UnsafePtr).V0)))) == (int64(1))) && (((gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}((*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_9_23.UnsafePtr).V0), 0), "x"), gopurs_runtime.RecordDict1("a", gopurs_runtime.RecordDict1("value", n_2_1))).IntVal) != (0)) && (((gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}((*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_9_23.UnsafePtr).V0), 0), "x"), gopurs_runtime.RecordDict1("a", gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(0))))).IntVal) != (0)) != (true))))), gopurs_runtime.Value{})
		_ = _unused149_9_22
		__ffi_effect_arg_25 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_25)
	})
}

type Constructor_Main_Test0[T_f any, T_a any] struct {
	Rc uint32
}

type Constructor_Main_Test1[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Test2[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Test3[T_f any, T_a any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
}

type Constructor_Main_Test4[T_f any, T_a any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
}

type Constructor_Main_Test5[T_f any, T_a any] struct {
	Rc uint32
	V0 []gopurs_runtime.Value
	V1 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
}

type Constructor_Main_Test6[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

func Call_Main_derived_Contravariant_27(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 85171506, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		if _dollar_m_2.Type == 9 {
			switch _dollar_m_2.IntVal {
			case 2074462008:
				return gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
			case 3720114489:
				return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, gopurs_runtime.Apply(_dollar_f_1, x_3))
				})}))}
			case 2375191994:
				return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(x_3, gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(x_4, gopurs_runtime.Apply(_dollar_f_1, x_5))
						}))
					}))
				})}))}
			case 227416251:
				return _dollar_m_2
			case 3712677948:
				return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, gopurs_runtime.Apply2(Call_Data_Functor_Contravariant_cmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](dict_0_0)), _dollar_f_1, (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1)}))}
			case 1063363133:
				arrayIntrinsic_arg_0 := gopurs_runtime.Func2(func(_dollar_v1_3 gopurs_runtime.Value, _dollar_arg2_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(_dollar_v1_3, gopurs_runtime.Apply(_dollar_f_1, _dollar_arg2_4))
				})
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0
				_ = arrayIntrinsic_arg_1
				return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() []gopurs_runtime.Value {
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
				}(), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1).V0, gopurs_runtime.Apply(_dollar_f_1, x_3))
				}), ((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1).V1})}))}
			case 4013407934:
				return gopurs_runtime.Value{Type: 9, IntVal: 4013407934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("nested", gopurs_runtime.Array(func() []gopurs_runtime.Value {
					arr_val_arrayMap5 := gopurs_runtime.RecordGet((*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "nested")
					_ = arr_val_arrayMap5
					arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						_ = v_arrayMap5
						res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.RecordDict1("x", gopurs_runtime.Apply2(Call_Data_Functor_Contravariant_cmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](dict_0_0)), gopurs_runtime.Func(func(_dollar_v5_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordDict1("a", gopurs_runtime.Apply(_dollar_f_1, gopurs_runtime.RecordGet(_dollar_v5_4, "a")))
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
