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

func Get_Main_contravariantTest() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_contravariantTest)
}

var cache_Main_adapt gopurs_runtime.Value
var once_Main_adapt sync.Once

func Get_Main_adapt() gopurs_runtime.Value {
	once_Main_adapt.Do(func() {
		cache_Main_adapt = gopurs_runtime.Apply(Call_Data_Functor_Contravariant_cmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](Call_Main_contravariantTest(gopurs_runtime.Value{Type: 9, IntVal: 85171506, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](Get_Data_Predicate_contravariantPredicate()))}))), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordGet(v_0, "value")
		}))
	})
	return cache_Main_adapt
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(7)))
		__local_var_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		n_1_1 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_1_2, gopurs_runtime.Value{})
		_ = n_1_1
		var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)})
		_ = __t_tag_4
		_dollar___unused_2_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - empty constructor", 24), gopurs_runtime.Bool((__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2074462008)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		v_3_6 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((v1_3.IntVal) == (n_1_1.IntVal))
		})}))})
		_dollar___unused_3_5 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - predicate", 16), gopurs_runtime.Bool((v_3_6.Type == 9 && v_3_6.IntVal == 3720114489) && (((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(v_3_6.UnsafePtr).V0, gopurs_runtime.RecordDict1("value", n_1_1)).IntVal) != (0)) && (((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(v_3_6.UnsafePtr).V0, gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(0)))).IntVal) != (0)) != (true)))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_5
		v_4_8 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v1_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(v1_4, gopurs_runtime.Func(func(v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v2_5.IntVal) == (n_1_1.IntVal))
			}))
		})}))})
		_dollar___unused_4_7 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - triple contravariance", 28), gopurs_runtime.Bool((v_4_8.Type == 9 && v_4_8.IntVal == 2375191994) && ((gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value])(v_4_8.UnsafePtr).V0, gopurs_runtime.Func(func(v1_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(v1_5, gopurs_runtime.RecordDict1("value", n_1_1))
		})).IntVal) != (0))), gopurs_runtime.Value{})
		_ = _dollar___unused_4_7
		v_5_10 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_5
		})}))})
		_ = v_5_10
		var __t_and_17 bool = false
		if v_5_10.Type == 9 && v_5_10.IntVal == 227416251 {
			var __t_and_16 bool = false
			if ((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value])(v_5_10.UnsafePtr).V0) == (int64(42)) {
				arrayEq_arg_11 := gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value])(v_5_10.UnsafePtr).V1, gopurs_runtime.IntArray([]int64{n_1_1.IntVal}))
				_ = arrayEq_arg_11
				arrayEq_arg_12 := []int64{n_1_1.IntVal}
				_ = arrayEq_arg_12
				var __t_and_15 bool = false
				if func() bool {
					arrayEq_leftValue := arrayEq_arg_11
					arrayEq_rightValue := arrayEq_arg_12
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}() {
					arrayEq_arg_13 := gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value])(v_5_10.UnsafePtr).V1, gopurs_runtime.StringArray([]string{"x"}))
					_ = arrayEq_arg_13
					arrayEq_arg_14 := []string{"x"}
					_ = arrayEq_arg_14
					__t_and_15 = func() bool {
						arrayEq_leftValue := arrayEq_arg_13
						arrayEq_rightValue := arrayEq_arg_14
						arrayEq_left_15 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
						_ = arrayEq_left_15
						arrayEq_right_15 := arrayEq_rightValue
						_ = arrayEq_right_15
						if (len(arrayEq_left_15)) != (len(arrayEq_right_15)) {
							return false
						}
						for arrayEq_index_15 := range arrayEq_left_15 {
							if ((arrayEq_left_15)[arrayEq_index_15].StrVal()) != ((arrayEq_right_15)[arrayEq_index_15]) {
								return false
							}
						}
						return true
					}()
				}
				__t_and_16 = __t_and_15
			}
			__t_and_17 = __t_and_16
		}
		_dollar___unused_5_9 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - quantified argument stays unchanged", 42), gopurs_runtime.Bool(__t_and_17), gopurs_runtime.Value{})
		_ = _dollar___unused_5_9
		v_6_19 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(v1_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((v1_6.IntVal) == (n_1_1.IntVal))
		})}))})
		_dollar___unused_6_18 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - constrained constructor", 30), gopurs_runtime.Bool((v_6_19.Type == 9 && v_6_19.IntVal == 3712677948) && ((((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(v_6_19.UnsafePtr).V0) == (int64(42))) && (((gopurs_runtime.Apply((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(v_6_19.UnsafePtr).V1, gopurs_runtime.RecordDict1("value", n_1_1)).IntVal) != (0)) && (((gopurs_runtime.Apply((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(v_6_19.UnsafePtr).V1, gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(0)))).IntVal) != (0)) != (true))))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_18
		v_7_21 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.IntAddFunc(int64(2)))), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v1_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((v1_7.IntVal) == (n_1_1.IntVal))
		}), gopurs_runtime.Int(int64(42))})}))})
		_dollar___unused_7_20 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - function and first tuple argument", 40), gopurs_runtime.Bool((v_7_21.Type == 9 && v_7_21.IntVal == 1063363133) && (((int64(len((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(v_7_21.UnsafePtr).V0))) == (int64(1))) && (((gopurs_runtime.Apply(gopurs_runtime.ArrayAccess(gopurs_runtime.Array((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(v_7_21.UnsafePtr).V0), 0), gopurs_runtime.RecordDict1("value", n_1_1)).IntVal) == (int64(9))) && (((gopurs_runtime.Apply(((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(v_7_21.UnsafePtr).V1).V0, gopurs_runtime.RecordDict1("value", n_1_1)).IntVal) != (0)) && ((((gopurs_runtime.Apply(((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(v_7_21.UnsafePtr).V1).V0, gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(0)))).IntVal) != (0)) != (true)) && ((((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(v_7_21.UnsafePtr).V1).V1.IntVal) == (int64(42)))))))), gopurs_runtime.Value{})
		_ = _dollar___unused_7_20
		v_8_23 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 4013407934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("nested", gopurs_runtime.Array1(gopurs_runtime.RecordDict1("x", gopurs_runtime.Func(func(r_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(r_8, "a").IntVal) == (n_1_1.IntVal))
		}))))}))})
		_dollar___unused_8_22 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("cmap - nested records", 21), gopurs_runtime.Bool((v_8_23.Type == 9 && v_8_23.IntVal == 4013407934) && (((int64(gopurs_runtime.ArrayLength(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}((*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(v_8_23.UnsafePtr).V0)))) == (int64(1))) && (((gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}((*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(v_8_23.UnsafePtr).V0), 0), "x"), gopurs_runtime.RecordDict1("a", gopurs_runtime.RecordDict1("value", n_1_1))).IntVal) != (0)) && (((gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}((*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(v_8_23.UnsafePtr).V0), 0), "x"), gopurs_runtime.RecordDict1("a", gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(0))))).IntVal) != (0)) != (true))))), gopurs_runtime.Value{})
		_ = _dollar___unused_8_22
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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

func Call_Main_contravariantTest(dictContravariant_0 gopurs_runtime.Value) gopurs_runtime.Value {
	cmap3_1_0 := Call_Data_Functor_Contravariant_cmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](dictContravariant_0))
	cmap4_2_1 := Call_Data_Functor_Contravariant_cmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](dictContravariant_0))
	_ = cmap4_2_1
	return gopurs_runtime.Value{Type: 9, IntVal: 85171506, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_3 gopurs_runtime.Value) gopurs_runtime.Value {
		cmap7_4_2 := gopurs_runtime.Apply(cmap3_1_0, f_3)
		_ = cmap7_4_2
		map2_5_3 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), f_3))
		_ = map2_5_3
		lmap1_6_4 := Call_Data_Bifunctor_lmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]](Get_Data_Bifunctor_bifunctorTuple()), gopurs_runtime.Func2(func(v_6 gopurs_runtime.Value, x_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(v_6, gopurs_runtime.Apply(f_3, x_7))
		}))
		_ = lmap1_6_4
		return gopurs_runtime.Func(func(m_7 gopurs_runtime.Value) gopurs_runtime.Value {
			if m_7.Type == 9 {
				switch m_7.IntVal {
				case 2074462008:
					return gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
				case 3720114489:
					return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, gopurs_runtime.Apply(f_3, x_8))
					})}))}
				case 2375191994:
					return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, gopurs_runtime.Func(func(x_9 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(x_8, gopurs_runtime.Func(func(x_10 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply(x_9, gopurs_runtime.Apply(f_3, x_10))
							}))
						}))
					})}))}
				case 227416251:
					return m_7
				case 3712677948:
					return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, gopurs_runtime.Apply(cmap7_4_2, (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V1)}))}
				case 1063363133:
					return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map2_5_3, gopurs_runtime.Array((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0))), gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Apply(lmap1_6_4, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V1)}))}))}
				case 4013407934:
					arrayIntrinsic_arg_5 := func(v1_8 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordUpdate1(v1_8, "x", gopurs_runtime.Apply2(cmap4_2_1, gopurs_runtime.Func(func(v2_9 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordUpdate1(v2_9, "a", gopurs_runtime.Apply(f_3, gopurs_runtime.RecordGet(v2_9, "a")))
						}), gopurs_runtime.RecordGet(v1_8, "x")))
					}
					_ = arrayIntrinsic_arg_5
					arrayIntrinsic_arg_6 := gopurs_runtime.RecordGet((*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, "nested")
					_ = arrayIntrinsic_arg_6
					return gopurs_runtime.Value{Type: 9, IntVal: 4013407934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate1((*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(m_7.UnsafePtr).V0, "nested", gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap11 := arrayIntrinsic_arg_6
						_ = arr_val_arrayMap11
						arr_go_arrayMap11 := gopurs_runtime.ArrayValues(arr_val_arrayMap11)
						_ = arr_go_arrayMap11
						res_go_arrayMap11 := make([]gopurs_runtime.Value, len(arr_go_arrayMap11))
						for i_arrayMap11, v_arrayMap11 := range arr_go_arrayMap11 {
							res_go_arrayMap11[i_arrayMap11] = arrayIntrinsic_arg_5(v_arrayMap11)
						}
						return res_go_arrayMap11
					}()))}))}
				}
			}
			{
				return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		})
	})}))}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys1 = gopurs_runtime.InternRecordKeys1("nested")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys1 {
	return cache___gopurs_record_keys_Main_0
}
