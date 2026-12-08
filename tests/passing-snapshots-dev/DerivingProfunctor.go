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

func Get_Main_profunctorTest() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_profunctorTest)
}

var cache_Main_adapt gopurs_runtime.Value
var once_Main_adapt sync.Once

func Get_Main_adapt() gopurs_runtime.Value {
	once_Main_adapt.Do(func() {
		cache_Main_adapt = gopurs_runtime.Apply2(Call_Data_Profunctor_dimap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Call_Main_profunctorTest(gopurs_runtime.Value{Type: 9, IntVal: 2367018778, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()))}))), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordGet(v_0, "value")
		}), Get_Data_Show_showIntImpl())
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
		_dollar___unused_2_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - empty constructor", 25), gopurs_runtime.Bool((__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2074462008)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		v_3_6 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((v1_3.IntVal) == (n_1_1.IntVal))
		}), gopurs_runtime.Int(gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1)))}))})
		_dollar___unused_3_5 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - predicate and result", 28), gopurs_runtime.Bool((v_3_6.Type == 9 && v_3_6.IntVal == 3720114489) && (((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_3_6.UnsafePtr).V0, gopurs_runtime.RecordDict1("value", n_1_1)).IntVal) != (0)) && ((((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_3_6.UnsafePtr).V0, gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(0)))).IntVal) != (0)) != (true)) && (((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_3_6.UnsafePtr).V1.StrVal()) == ("8"))))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_5
		v_4_8 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_4
		})}))})
		_ = v_4_8
		var __t_and_15 bool = false
		if v_4_8.Type == 9 && v_4_8.IntVal == 2375191994 {
			var __t_and_14 bool = false
			if ((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_4_8.UnsafePtr).V0) == (int64(42)) {
				arrayEq_arg_9 := gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_4_8.UnsafePtr).V1, gopurs_runtime.IntArray([]int64{n_1_1.IntVal}))
				_ = arrayEq_arg_9
				arrayEq_arg_10 := []int64{n_1_1.IntVal}
				_ = arrayEq_arg_10
				var __t_and_13 bool = false
				if func() bool {
					arrayEq_leftValue := arrayEq_arg_9
					arrayEq_rightValue := arrayEq_arg_10
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}() {
					arrayEq_arg_11 := gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_4_8.UnsafePtr).V1, gopurs_runtime.StringArray([]string{"x"}))
					_ = arrayEq_arg_11
					arrayEq_arg_12 := []string{"x"}
					_ = arrayEq_arg_12
					__t_and_13 = func() bool {
						arrayEq_leftValue := arrayEq_arg_11
						arrayEq_rightValue := arrayEq_arg_12
						arrayEq_left_13 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
						_ = arrayEq_left_13
						arrayEq_right_13 := arrayEq_rightValue
						_ = arrayEq_right_13
						if (len(arrayEq_left_13)) != (len(arrayEq_right_13)) {
							return false
						}
						for arrayEq_index_13 := range arrayEq_left_13 {
							if ((arrayEq_left_13)[arrayEq_index_13].StrVal()) != ((arrayEq_right_13)[arrayEq_index_13]) {
								return false
							}
						}
						return true
					}()
				}
				__t_and_14 = __t_and_13
			}
			__t_and_15 = __t_and_14
		}
		_dollar___unused_4_7 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - quantified argument stays unchanged", 43), gopurs_runtime.Bool(__t_and_15), gopurs_runtime.Value{})
		_ = _dollar___unused_4_7
		v_5_17 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAddFunc(int64(2)), gopurs_runtime.IntAddFunc(int64(3))}))})
		_dollar___unused_5_16 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - both, left-only and right-only arguments", 48), gopurs_runtime.Bool((v_5_17.Type == 9 && v_5_17.IntVal == 227416251) && ((((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_5_17.UnsafePtr).V0) == (int64(42))) && (((gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_5_17.UnsafePtr).V1, gopurs_runtime.RecordDict1("value", n_1_1)).StrVal()) == ("8")) && (((gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_5_17.UnsafePtr).V2, gopurs_runtime.RecordDict1("value", n_1_1)).IntVal) == (int64(9))) && ((gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_5_17.UnsafePtr).V3, gopurs_runtime.Int(int64(4))).StrVal()) == ("7")))))), gopurs_runtime.Value{})
		_ = _dollar___unused_5_16
		v_6_19 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.IntAddFunc(int64(1)))), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, n_1_1, gopurs_runtime.Int(int64(42))})}))})
		_dollar___unused_6_18 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - function and first tuple argument", 41), gopurs_runtime.Bool((v_6_19.Type == 9 && v_6_19.IntVal == 3712677948) && (((int64(len((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_6_19.UnsafePtr).V0))) == (int64(1))) && (((gopurs_runtime.Apply(gopurs_runtime.ArrayAccess(gopurs_runtime.Array((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_6_19.UnsafePtr).V0), 0), gopurs_runtime.RecordDict1("value", n_1_1)).IntVal) == (int64(8))) && (((((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_6_19.UnsafePtr).V1).V0.StrVal()) == ("7")) && ((((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_6_19.UnsafePtr).V1).V1.IntVal) == (int64(42))))))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_18
		v_7_21 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("nested", gopurs_runtime.Array1(gopurs_runtime.RecordDict1("x", gopurs_runtime.Func(func(r_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordDict1("b", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(r_7, "a").IntVal, int64(1))))
		}))))}))})
		_dollar___unused_7_20 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - nested records", 22), gopurs_runtime.Bool((v_7_21.Type == 9 && v_7_21.IntVal == 1063363133) && (((int64(gopurs_runtime.ArrayLength(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_7_21.UnsafePtr).V0)))) == (int64(1))) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("b", 1)
		}))), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_7_21.UnsafePtr).V0), 0), "x"), gopurs_runtime.RecordDict1("a", gopurs_runtime.RecordDict1("value", n_1_1))), gopurs_runtime.RecordDict1("b", gopurs_runtime.StrWithCodeUnits("8", 1))).IntVal) != (0)))), gopurs_runtime.Value{})
		_ = _dollar___unused_7_20
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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

func Call_Main_profunctorTest(dictProfunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
	dimap_1_0 := Call_Data_Profunctor_dimap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0))
	__pfn_1_0 := dictProfunctor_0
	__pfn_2_0 := dictProfunctor_0
	dimap1_4_3 := Call_Data_Profunctor_dimap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0))
	_ = dimap1_4_3
	return gopurs_runtime.Value{Type: 9, IntVal: 2367018778, UnsafePtr: unsafe.Pointer((&Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_5 gopurs_runtime.Value) gopurs_runtime.Value {
		dimap2_6_4 := gopurs_runtime.Apply(dimap_1_0, f_5)
		lcmap2_7_5 := Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](__pfn_1_0), f_5)
		_ = lcmap2_7_5
		map2_8_6 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), f_5))
		_ = map2_8_6
		return gopurs_runtime.Func(func(g_9 gopurs_runtime.Value) gopurs_runtime.Value {
			dimap3_10_7 := gopurs_runtime.Apply(dimap2_6_4, g_9)
			_ = dimap3_10_7
			rmap1_11_8 := Call_Data_Profunctor_rmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](__pfn_2_0), g_9)
			_ = rmap1_11_8
			lmap1_12_9 := Call_Data_Bifunctor_lmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]](Get_Data_Bifunctor_bifunctorTuple()), g_9)
			_ = lmap1_12_9
			return gopurs_runtime.Func(func(m_13 gopurs_runtime.Value) gopurs_runtime.Value {
				if m_13.Type == 9 {
					switch m_13.IntVal {
					case 2074462008:
						return gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
					case 3720114489:
						return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_14 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0, gopurs_runtime.Apply(f_5, x_14))
						}), gopurs_runtime.Apply(g_9, (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V1)}))}
					case 2375191994:
						return m_13
					case 227416251:
						return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0, gopurs_runtime.Apply(dimap3_10_7, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V1), gopurs_runtime.Apply(lcmap2_7_5, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V2), gopurs_runtime.Apply(rmap1_11_8, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V3)}))}
					case 3712677948:
						return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map2_8_6, gopurs_runtime.Array((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0))), gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Apply(lmap1_12_9, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V1)}))}))}
					case 1063363133:
						arrayIntrinsic_arg_10 := func(v1_14 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordUpdate1(v1_14, "x", gopurs_runtime.Apply3(dimap1_4_3, gopurs_runtime.Func(func(v2_15 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.RecordUpdate1(v2_15, "a", gopurs_runtime.Apply(f_5, gopurs_runtime.RecordGet(v2_15, "a")))
							}), gopurs_runtime.Func(func(v2_15 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.RecordUpdate1(v2_15, "b", gopurs_runtime.Apply(g_9, gopurs_runtime.RecordGet(v2_15, "b")))
							}), gopurs_runtime.RecordGet(v1_14, "x")))
						}
						_ = arrayIntrinsic_arg_10
						arrayIntrinsic_arg_11 := gopurs_runtime.RecordGet((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0, "nested")
						_ = arrayIntrinsic_arg_11
						return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate1((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_13.UnsafePtr).V0, "nested", gopurs_runtime.Array(func() []gopurs_runtime.Value {
							arr_val_arrayMap15 := arrayIntrinsic_arg_11
							_ = arr_val_arrayMap15
							arr_go_arrayMap15 := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
							_ = arr_go_arrayMap15
							res_go_arrayMap15 := make([]gopurs_runtime.Value, len(arr_go_arrayMap15))
							for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
								res_go_arrayMap15[i_arrayMap15] = arrayIntrinsic_arg_10(v_arrayMap15)
							}
							return res_go_arrayMap15
						}()))}))}
					}
				}
				{
					return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			})
		})
	})}))}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys1 = gopurs_runtime.InternRecordKeys1("nested")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys1 {
	return cache___gopurs_record_keys_Main_0
}
