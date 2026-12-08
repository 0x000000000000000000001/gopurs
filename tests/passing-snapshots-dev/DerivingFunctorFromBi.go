package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_Test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](value0)}))}
	})
}

func Get_Main_Test2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](value0)}))}
	})
}

func Get_Main_Test3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, value0}))}
	})
}

var cache_Main_functorTest gopurs_runtime.Value
var once_Main_functorTest sync.Once

func Get_Main_functorTest() gopurs_runtime.Value {
	once_Main_functorTest.Do(func() {
		cache_Main_functorTest = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
			lmap2_1_0 := Call_Data_Bifunctor_lmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]](Get_Data_Bifunctor_bifunctorTuple()), f_0)
			_ = lmap2_1_0
			map3_2_1 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_0)
			_ = map3_2_1
			return gopurs_runtime.Func(func(m_3 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t2 gopurs_runtime.Value
				if m_3.Type == 9 {
					switch m_3.IntVal {
					case 3720114489:
						__t2 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Apply(lmap2_1_0, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test1[gopurs_runtime.Value])(m_3.UnsafePtr).V0)}))}))}
						goto end_branch_2
					case 2375191994:
						__t2 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(map3_2_1, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_3.UnsafePtr).V0).V0), gopurs_runtime.Apply(f_0, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_3.UnsafePtr).V0).V1)})}))}
						goto end_branch_2
					case 227416251:
						__t2 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate2((*Constructor_Main_Test3[gopurs_runtime.Value])(m_3.UnsafePtr).V0, "x", gopurs_runtime.Apply(Call_Data_Bifunctor_lmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]](Get_Data_Bifunctor_bifunctorTuple()), gopurs_runtime.Func(func(v1_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordUpdate1(v1_4, "a", gopurs_runtime.Apply(f_0, gopurs_runtime.RecordGet(v1_4, "a")))
						})), gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_3.UnsafePtr).V0, "x")), "y", gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate1((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_3.UnsafePtr).V0, "y").UnsafePtr).V0, "a", gopurs_runtime.Apply(map3_2_1, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_3.UnsafePtr).V0, "y").UnsafePtr).V0, "a"))), gopurs_runtime.RecordUpdate1((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_3.UnsafePtr).V0, "y").UnsafePtr).V1, "a", gopurs_runtime.Apply(f_0, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_3.UnsafePtr).V0, "y").UnsafePtr).V1, "a")))}))})}))}
						goto end_branch_2
					}
				}
				{
					__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_2:
				return __t2
			})
		})}))}
	})
	return cache_Main_functorTest
}

var cache_Main_foldableTest gopurs_runtime.Value
var once_Main_foldableTest sync.Once

func Get_Main_foldableTest() gopurs_runtime.Value {
	once_Main_foldableTest.Do(func() {
		cache_Main_foldableTest = gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictMonoid_0 gopurs_runtime.Value) gopurs_runtime.Value {
			mempty_1_0 := Call_Data_Monoid_mempty(Call_Data_Monoid_monoidFn(dictMonoid_0))
			__local_var_2_1 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Bifoldable_Bifoldable[gopurs_runtime.Value]](Get_Data_Bifoldable_bifoldableTuple()).V0, dictMonoid_0)
			bifoldMap3_3_2 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Bifoldable_Bifoldable[gopurs_runtime.Value]](Get_Data_Bifoldable_bifoldableTuple()).V0, dictMonoid_0)
			foldMap2_4_3 := Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_0))
			append2_5_4 := Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{})))
			_ = append2_5_4
			__local_var_6_5 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Bifoldable_Bifoldable[gopurs_runtime.Value]](Get_Data_Bifoldable_bifoldableTuple()).V0, dictMonoid_0)
			_ = __local_var_6_5
			bifoldMap4_7_6 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Bifoldable_Bifoldable[gopurs_runtime.Value]](Get_Data_Bifoldable_bifoldableTuple()).V0, dictMonoid_0)
			_ = bifoldMap4_7_6
			return gopurs_runtime.Func(func(f_8 gopurs_runtime.Value) gopurs_runtime.Value {
				flip6_9_7 := gopurs_runtime.Apply2(__local_var_2_1, f_8, mempty_1_0)
				_ = flip6_9_7
				foldMap3_10_8 := gopurs_runtime.Apply(foldMap2_4_3, f_8)
				bifoldMap5_11_9 := gopurs_runtime.Apply2(bifoldMap3_3_2, foldMap3_10_8, f_8)
				_ = bifoldMap5_11_9
				return gopurs_runtime.Func(func(m_12 gopurs_runtime.Value) gopurs_runtime.Value {
					var __t10 gopurs_runtime.Value
					if m_12.Type == 9 {
						switch m_12.IntVal {
						case 3720114489:
							__t10 = gopurs_runtime.Apply(flip6_9_7, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test1[gopurs_runtime.Value])(m_12.UnsafePtr).V0)})
							goto end_branch_10
						case 2375191994:
							__t10 = gopurs_runtime.Apply(bifoldMap5_11_9, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test2[gopurs_runtime.Value])(m_12.UnsafePtr).V0)})
							goto end_branch_10
						case 227416251:
							__t10 = gopurs_runtime.Apply2(append2_5_4, gopurs_runtime.Apply3(__local_var_6_5, gopurs_runtime.Func(func(v1_13 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply(f_8, gopurs_runtime.RecordGet(v1_13, "a"))
							}), mempty_1_0, gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_12.UnsafePtr).V0, "x")), gopurs_runtime.Apply3(bifoldMap4_7_6, gopurs_runtime.Func(func(v1_13 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply(foldMap3_10_8, gopurs_runtime.RecordGet(v1_13, "a"))
							}), gopurs_runtime.Func(func(v1_13 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply(f_8, gopurs_runtime.RecordGet(v1_13, "a"))
							}), gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_12.UnsafePtr).V0, "y")))
							goto end_branch_10
						}
					}
					{
						__t10 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
					}
				end_branch_10:
					return __t10
				})
			})
		}), gopurs_runtime.Func(func(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
			foldl2_1_11 := gopurs_runtime.Apply(Get_Data_Foldable_foldlArray(), f_0)
			_ = foldl2_1_11
			return gopurs_runtime.Func2(func(z_2 gopurs_runtime.Value, m_3 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t12 gopurs_runtime.Value
				if m_3.Type == 9 {
					switch m_3.IntVal {
					case 3720114489:
						__t12 = Call_Data_Function_go__const(gopurs_runtime.Apply2(f_0, z_2, ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_3.UnsafePtr).V0).V0), ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_3.UnsafePtr).V0).V1)
						goto end_branch_12
					case 2375191994:
						__t12 = gopurs_runtime.Apply2(f_0, gopurs_runtime.Apply2(foldl2_1_11, z_2, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_3.UnsafePtr).V0).V0), ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_3.UnsafePtr).V0).V1)
						goto end_branch_12
					case 227416251:
						__t12 = gopurs_runtime.Apply2(f_0, gopurs_runtime.Apply2(foldl2_1_11, Call_Data_Function_go__const(gopurs_runtime.Apply2(f_0, z_2, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_3.UnsafePtr).V0, "x").UnsafePtr).V0, "a")), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_3.UnsafePtr).V0, "x").UnsafePtr).V1), gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_3.UnsafePtr).V0, "y").UnsafePtr).V0, "a")), gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_3.UnsafePtr).V0, "y").UnsafePtr).V1, "a"))
						goto end_branch_12
					}
				}
				{
					__t12 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_12:
				return __t12
			})
		}), gopurs_runtime.Func(func(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
			foldr2_1_13 := gopurs_runtime.Apply(Get_Data_Foldable_foldrArray(), f_0)
			_ = foldr2_1_13
			return gopurs_runtime.Func2(func(z_2 gopurs_runtime.Value, m_3 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t14 gopurs_runtime.Value
				if m_3.Type == 9 {
					switch m_3.IntVal {
					case 3720114489:
						__t14 = gopurs_runtime.Apply2(f_0, ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_3.UnsafePtr).V0).V0, z_2)
						goto end_branch_14
					case 2375191994:
						__t14 = gopurs_runtime.Apply2(foldr2_1_13, gopurs_runtime.Apply2(f_0, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_3.UnsafePtr).V0).V1, z_2), ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_3.UnsafePtr).V0).V0)
						goto end_branch_14
					case 227416251:
						__t14 = gopurs_runtime.Apply2(f_0, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_3.UnsafePtr).V0, "x").UnsafePtr).V0, "a"), gopurs_runtime.Apply2(foldr2_1_13, gopurs_runtime.Apply2(f_0, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_3.UnsafePtr).V0, "y").UnsafePtr).V1, "a"), z_2), gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_3.UnsafePtr).V0, "y").UnsafePtr).V0, "a")))
						goto end_branch_14
					}
				}
				{
					__t14 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_14:
				return __t14
			})
		})}))}
	})
	return cache_Main_foldableTest
}

var cache_Main_traversableTest gopurs_runtime.Value
var once_Main_traversableTest sync.Once

func Get_Main_traversableTest() gopurs_runtime.Value {
	once_Main_traversableTest.Do(func() {
		cache_Main_traversableTest = gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer((&Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableTest()))}
		}), gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorTest()))}
		}), gopurs_runtime.Func2(func(dictApplicative_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main_traversableTest()).V3, dictApplicative_0, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_2
			}), v_1)
		}), gopurs_runtime.Func(func(dictApplicative_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var Functor0_1_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}))
			_ = Functor0_1_0
			map3_2_1 := Call_Data_Functor_go__map(Functor0_1_0)
			_ = map3_2_1
			ltraverse2_3_2 := Call_Data_Bitraversable_ltraverse(gopurs_runtime.CoerceToStruct[Constructor_Data_Bitraversable_Bitraversable[gopurs_runtime.Value]](Get_Data_Bitraversable_bitraversableTuple()), gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0))
			map4_4_3 := Call_Data_Functor_go__map(Functor0_1_0)
			_ = map4_4_3
			bitraverse2_5_4 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Bitraversable_Bitraversable[gopurs_runtime.Value]](Get_Data_Bitraversable_bitraversableTuple()).V3, dictApplicative_0)
			traverse2_6_5 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_0)
			apply_7_6 := Call_Control_Apply_apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{})))
			_ = apply_7_6
			map5_8_7 := Call_Data_Functor_go__map(Functor0_1_0)
			_ = map5_8_7
			ltraverse3_9_8 := Call_Data_Bitraversable_ltraverse(gopurs_runtime.CoerceToStruct[Constructor_Data_Bitraversable_Bitraversable[gopurs_runtime.Value]](Get_Data_Bitraversable_bitraversableTuple()), gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0))
			_ = ltraverse3_9_8
			map6_10_9 := Call_Data_Functor_go__map(Functor0_1_0)
			_ = map6_10_9
			bitraverse3_11_10 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Bitraversable_Bitraversable[gopurs_runtime.Value]](Get_Data_Bitraversable_bitraversableTuple()).V3, dictApplicative_0)
			_ = bitraverse3_11_10
			map7_12_11 := Call_Data_Functor_go__map(Functor0_1_0)
			_ = map7_12_11
			return gopurs_runtime.Func(func(f_13 gopurs_runtime.Value) gopurs_runtime.Value {
				ltraverse4_14_12 := gopurs_runtime.Apply(ltraverse2_3_2, f_13)
				_ = ltraverse4_14_12
				traverse3_15_13 := gopurs_runtime.Apply(traverse2_6_5, f_13)
				bitraverse4_16_14 := gopurs_runtime.Apply2(bitraverse2_5_4, traverse3_15_13, f_13)
				_ = bitraverse4_16_14
				return gopurs_runtime.Func(func(m_17 gopurs_runtime.Value) gopurs_runtime.Value {
					var __t16 gopurs_runtime.Value
					if m_17.Type == 9 {
						switch m_17.IntVal {
						case 3720114489:
							__t16 = gopurs_runtime.Apply2(map3_2_1, gopurs_runtime.Func(func(v1_18 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v1_18)}))}
							}), gopurs_runtime.Apply(ltraverse4_14_12, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test1[gopurs_runtime.Value])(m_17.UnsafePtr).V0)}))
							goto end_branch_16
						case 2375191994:
							__t16 = gopurs_runtime.Apply2(map4_4_3, gopurs_runtime.Func(func(v1_18 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v1_18)}))}
							}), gopurs_runtime.Apply(bitraverse4_16_14, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test2[gopurs_runtime.Value])(m_17.UnsafePtr).V0)}))
							goto end_branch_16
						case 227416251:
							__local_var_18_15 := (*Constructor_Main_Test3[gopurs_runtime.Value])(m_17.UnsafePtr).V0
							__t16 = gopurs_runtime.Apply2(apply_7_6, gopurs_runtime.Apply2(map5_8_7, gopurs_runtime.Func2(func(v1_19 gopurs_runtime.Value, v2_20 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate2(__local_var_18_15, "x", v1_19, "y", v2_20)}))}
							}), gopurs_runtime.Apply2(ltraverse3_9_8, gopurs_runtime.Func(func(v1_19 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply2(map6_10_9, gopurs_runtime.Func(func(v2_20 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.RecordUpdate1(v1_19, "a", v2_20)
								}), gopurs_runtime.Apply(f_13, gopurs_runtime.RecordGet(v1_19, "a")))
							}), gopurs_runtime.RecordGet(__local_var_18_15, "x"))), gopurs_runtime.Apply3(bitraverse3_11_10, gopurs_runtime.Func(func(v1_19 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply2(map7_12_11, gopurs_runtime.Func(func(v2_20 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.RecordUpdate1(v1_19, "a", v2_20)
								}), gopurs_runtime.Apply(traverse3_15_13, gopurs_runtime.RecordGet(v1_19, "a")))
							}), gopurs_runtime.Func(func(v1_19 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply2(map6_10_9, gopurs_runtime.Func(func(v2_20 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.RecordUpdate1(v1_19, "a", v2_20)
								}), gopurs_runtime.Apply(f_13, gopurs_runtime.RecordGet(v1_19, "a")))
							}), gopurs_runtime.RecordGet(__local_var_18_15, "y")))
							goto end_branch_16
						}
					}
					{
						__t16 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
					}
				end_branch_16:
					return __t16
				})
			})
		})}))}
	})
	return cache_Main_traversableTest
}

func Get_Main_eqTest() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_eqTest)
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(name_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value, expected_2_box gopurs_runtime.Value, mapped_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(name_0_box.StrVal(), value_1_box, gopurs_runtime.UnboxIntArray(expected_2_box), mapped_3_box)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(7)))
		__local_var_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		n_1_1 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_1_2, gopurs_runtime.Value{})
		_dollar___unused_2_3 := gopurs_runtime.Apply(Call_Main_check("left argument", gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, n_1_1, gopurs_runtime.Int(int64(42))})}))}, []int64{int64(7)}, gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("7", 1), gopurs_runtime.Int(int64(42))})}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		_dollar___unused_3_4 := gopurs_runtime.Apply(Call_Main_check("both arguments", gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.IntArray([]int64{n_1_1.IntVal, gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1))}), gopurs_runtime.Int(gopurs_runtime.IntAdd(n_1_1.IntVal, int64(2)))})}))}, []int64{int64(7), int64(8), int64(9)}, gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray([]string{"7", "8"}), gopurs_runtime.StrWithCodeUnits("9", 1)})}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_4
		_dollar___unused_4_5 := gopurs_runtime.Apply(Call_Main_check("nested records", gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("a", n_1_1), gopurs_runtime.Int(int64(42))}))}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("a", gopurs_runtime.IntArray([]int64{gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1)), gopurs_runtime.IntAdd(n_1_1.IntVal, int64(2))})), gopurs_runtime.RecordDict1("a", gopurs_runtime.Int(gopurs_runtime.IntAdd(n_1_1.IntVal, int64(3))))}))})}))}, []int64{int64(7), int64(8), int64(9), int64(10)}, gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("a", gopurs_runtime.StrWithCodeUnits("7", 1)), gopurs_runtime.Int(int64(42))}))}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("a", gopurs_runtime.StringArray([]string{"8", "9"})), gopurs_runtime.RecordDict1("a", gopurs_runtime.StrWithCodeUnits("10", 2))}))})}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_5
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Test1[T_a any] struct {
	Rc uint32
	V0 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
}

type Constructor_Main_Test2[T_a any] struct {
	Rc uint32
	V0 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
}

type Constructor_Main_Test3[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

func Call_Main_eqTest(dictEq_0 gopurs_runtime.Value) gopurs_runtime.Value {
	eqArray_1_0 := Call_Data_Eq_eqArray(dictEq_0)
	_ = eqArray_1_0
	eqRec1_2_1 := Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StrWithCodeUnits("a", 1)
	}))), dictEq_0))
	_ = eqRec1_2_1
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_3 gopurs_runtime.Value, y_4 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if x_3.Type == 9 && x_3.IntVal == 3720114489 {
				return gopurs_runtime.Bool((y_4.Type == 9 && y_4.IntVal == 3720114489) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Tuple_eqTuple(dictEq_0, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq"), gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test1[gopurs_runtime.Value])(x_3.UnsafePtr).V0)}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test1[gopurs_runtime.Value])(y_4.UnsafePtr).V0)}).IntVal) != (0)))
			}
		}
		{
			if x_3.Type == 9 && x_3.IntVal == 2375191994 {
				return gopurs_runtime.Bool((y_4.Type == 9 && y_4.IntVal == 2375191994) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Tuple_eqTuple(eqArray_1_0, dictEq_0), "eq"), gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test2[gopurs_runtime.Value])(x_3.UnsafePtr).V0)}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test2[gopurs_runtime.Value])(y_4.UnsafePtr).V0)}).IntVal) != (0)))
			}
		}
		{
			return gopurs_runtime.Bool((x_3.Type == 9 && x_3.IntVal == 227416251) && ((y_4.Type == 9 && y_4.IntVal == 227416251) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Tuple_eqTuple(eqRec1_2_1, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq"), gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(x_3.UnsafePtr).V0, "x"), gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(y_4.UnsafePtr).V0, "x")).IntVal) != (0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Tuple_eqTuple(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.StrWithCodeUnits("a", 1)
			}))), eqArray_1_0)), eqRec1_2_1), "eq"), gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(x_3.UnsafePtr).V0, "y"), gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(y_4.UnsafePtr).V0, "y")).IntVal) != (0)))))
		}
	})}))}
}

//go:noinline
func Call_Main_check(name_0 string, value_1 gopurs_runtime.Value, expected_2 []int64, mapped_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_4_0 := gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - map")), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqTest(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorTest()).V0, Get_Data_Show_showIntImpl(), value_1), mapped_3).IntVal) != (0)))
		_dollar___unused_5_1 := gopurs_runtime.Apply(__local_var_4_0, gopurs_runtime.Value{})
		_ = _dollar___unused_5_1
		arrayEq_arg_3 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableTest()).V1, gopurs_runtime.Func2(func(xs_6 gopurs_runtime.Value, x_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), xs_6, gopurs_runtime.IntArray([]int64{x_7.IntVal}))
		}), gopurs_runtime.IntArray([]int64{}), value_1)
		_ = arrayEq_arg_3
		arrayEq_arg_4 := expected_2
		_ = arrayEq_arg_4
		_dollar___unused_6_2 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - foldl")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_3
			arrayEq_rightValue := arrayEq_arg_4
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_6_2
		arrayEq_arg_6 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableTest()).V2, gopurs_runtime.Func2(func(x_7 gopurs_runtime.Value, xs_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{x_7.IntVal}), xs_8)
		}), gopurs_runtime.IntArray([]int64{}), value_1)
		_ = arrayEq_arg_6
		arrayEq_arg_7 := expected_2
		_ = arrayEq_arg_7
		_dollar___unused_7_5 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - foldr")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_6
			arrayEq_rightValue := arrayEq_arg_7
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_7_5
		arrayEq_arg_9 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableTest()).V0, Get_Data_Monoid_monoidArray(), gopurs_runtime.Func(func(x_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.IntArray([]int64{x_8.IntVal})
		}), value_1)
		_ = arrayEq_arg_9
		arrayEq_arg_10 := expected_2
		_ = arrayEq_arg_10
		_dollar___unused_8_8 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - foldMap")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_9
			arrayEq_rightValue := arrayEq_arg_10
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		seen_9_11 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		var Call_local_Main_visit_10_12 func(gopurs_runtime.Value) gopurs_runtime.Value = func(x_10 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_11_13 := Data_Show_ShowIntImpl(x_10.IntVal)
			refMod_ref_14 := seen_9_11
			return gopurs_runtime.Apply2(Call_Control_Monad_ap(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect())), gopurs_runtime.Apply2(Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect())), gopurs_runtime.Func2(func(v_12 gopurs_runtime.Value, x_13 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_13
			}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_st_14 := gopurs_runtime.AsEffectRef(refMod_ref_14)
				refMod_st_14.Mu.Lock()
				refMod_cur_14 := refMod_st_14.Val
				refMod_st_14.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_14, gopurs_runtime.IntArray([]int64{x_10.IntVal}))
				refMod_val_14 := gopurs_runtime.Value{}
				refMod_st_14.Mu.Unlock()
				return refMod_val_14
			})), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Str(__local_var_11_13)
			}))
		}
		_ = Call_local_Main_visit_10_12
		var visit_10_12 gopurs_runtime.Value
		_ = visit_10_12
		visit_10_12 = gopurs_runtime.Func(func(x_10_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_local_Main_visit_10_12(x_10_loop_val)
		})
		traversed_11_15 := gopurs_runtime.Apply(gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main_traversableTest()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()))}, visit_10_12, value_1), gopurs_runtime.Value{})
		_dollar___unused_12_16 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - traverse")), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqTest(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), traversed_11_15, mapped_3).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_16
		refRd_st_18 := gopurs_runtime.AsEffectRef(seen_9_11)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		visited_13_17 := refRd_val_18
		arrayEq_arg_20 := visited_13_17
		_ = arrayEq_arg_20
		arrayEq_arg_21 := expected_2
		_ = arrayEq_arg_21
		_dollar___unused_14_19 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - traverse order")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_20
			arrayEq_rightValue := arrayEq_arg_21
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_14_19
		refWr_st_23 := gopurs_runtime.AsEffectRef(seen_9_11)
		refWr_st_23.Mu.Lock()
		refWr_st_23.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_23.Mu.Unlock()
		sequenced_16_24 := gopurs_runtime.Apply(gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main_traversableTest()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()))}, gopurs_runtime.Func(func(x_16 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_16
		}), gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorTest()).V0, visit_10_12, value_1)), gopurs_runtime.Value{})
		_dollar___unused_17_25 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - sequence")), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqTest(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), sequenced_16_24, mapped_3).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_17_25
		refRd_st_27 := gopurs_runtime.AsEffectRef(seen_9_11)
		refRd_st_27.Mu.Lock()
		refRd_val_27 := refRd_st_27.Val
		refRd_st_27.Mu.Unlock()
		sequencedOrder_18_26 := refRd_val_27
		arrayEq_arg_28 := sequencedOrder_18_26
		_ = arrayEq_arg_28
		arrayEq_arg_29 := expected_2
		_ = arrayEq_arg_29
		return gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - sequence order")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_28
			arrayEq_rightValue := arrayEq_arg_29
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
	})
}
