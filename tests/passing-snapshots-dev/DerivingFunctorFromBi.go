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
		cache_Main_functorTest = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			if m_1.Type == 9 {
				switch m_1.IntVal {
				case 3720114489:
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Apply(Call_Data_Bifunctor_lmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]](Get_Data_Bifunctor_bifunctorTuple()), f_0), gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test1[gopurs_runtime.Value])(m_1.UnsafePtr).V0)}))}))}
					goto end_branch_4
				case 2375191994:
					arrayIntrinsic_arg_0 := f_0
					_ = arrayIntrinsic_arg_0
					arrayIntrinsic_arg_1 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_1.UnsafePtr).V0).V0
					_ = arrayIntrinsic_arg_1
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap5 := arrayIntrinsic_arg_1
						_ = arr_val_arrayMap5
						arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
						arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, v_arrayMap5)
						}
						return res_go_arrayMap5
					}()), gopurs_runtime.Apply(f_0, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_1.UnsafePtr).V0).V1)})}))}
					goto end_branch_4
				case 227416251:
					arrayIntrinsic_arg_2 := f_0
					_ = arrayIntrinsic_arg_2
					arrayIntrinsic_arg_3 := gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0, "y").UnsafePtr).V0, "a")
					_ = arrayIntrinsic_arg_3
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate2((*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0, "x", gopurs_runtime.Apply(Call_Data_Bifunctor_lmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]](Get_Data_Bifunctor_bifunctorTuple()), gopurs_runtime.Func(func(v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordUpdate1(v1_2, "a", gopurs_runtime.Apply(f_0, gopurs_runtime.RecordGet(v1_2, "a")))
					})), gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0, "x")), "y", gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate1((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0, "y").UnsafePtr).V0, "a", gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap7 := arrayIntrinsic_arg_3
						_ = arr_val_arrayMap7
						arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
						arr_go_arrayMap7 := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap7)
						}
						return res_go_arrayMap7
					}())), gopurs_runtime.RecordUpdate1((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0, "y").UnsafePtr).V1, "a", gopurs_runtime.Apply(f_0, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0, "y").UnsafePtr).V1, "a")))}))})}))}
					goto end_branch_4
				}
			}
			{
				__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_4:
			return __t4
		})}))}
	})
	return cache_Main_functorTest
}

var cache_Main_foldableTest gopurs_runtime.Value
var once_Main_foldableTest sync.Once

func Get_Main_foldableTest() gopurs_runtime.Value {
	once_Main_foldableTest.Do(func() {
		cache_Main_foldableTest = gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictMonoid_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var Semigroup0_1_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}))
			_ = Semigroup0_1_0
			mempty_2_1 := Call_Data_Monoid_mempty(Call_Data_Monoid_monoidFn(dictMonoid_0))
			_ = mempty_2_1
			var Semigroup0_3_2 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}))
			_ = Semigroup0_3_2
			var Semigroup0_4_3 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}))
			_ = Semigroup0_4_3
			return gopurs_runtime.Func2(func(f_5 gopurs_runtime.Value, m_6 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t4 gopurs_runtime.Value
				if m_6.Type == 9 {
					switch m_6.IntVal {
					case 3720114489:
						__t4 = gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(Semigroup0_1_0), gopurs_runtime.Apply(f_5, ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_6.UnsafePtr).V0).V0), gopurs_runtime.Apply(mempty_2_1, ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_6.UnsafePtr).V0).V1))
						goto end_branch_4
					case 2375191994:
						__t4 = gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}))), gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_0)), f_5, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_6.UnsafePtr).V0).V0), gopurs_runtime.Apply(f_5, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_6.UnsafePtr).V0).V1))
						goto end_branch_4
					case 227416251:
						__t4 = gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(Semigroup0_3_2), gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(Semigroup0_4_3), gopurs_runtime.Apply(f_5, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_6.UnsafePtr).V0, "x").UnsafePtr).V0, "a")), gopurs_runtime.Apply(mempty_2_1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_6.UnsafePtr).V0, "x").UnsafePtr).V1)), gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}))), gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_0)), f_5, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_6.UnsafePtr).V0, "y").UnsafePtr).V0, "a")), gopurs_runtime.Apply(f_5, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_6.UnsafePtr).V0, "y").UnsafePtr).V1, "a"))))
						goto end_branch_4
					}
				}
				{
					__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_4:
				return __t4
			})
		}), gopurs_runtime.Func3(func(f_0 gopurs_runtime.Value, z_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t11 gopurs_runtime.Value
			if m_2.Type == 9 {
				switch m_2.IntVal {
				case 3720114489:
					__t11 = Call_Data_Function_go__const(gopurs_runtime.Apply2(f_0, z_1, ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_2.UnsafePtr).V0).V0), ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_2.UnsafePtr).V0).V1)
					goto end_branch_11
				case 2375191994:
					arrayIntrinsic_arg_5 := f_0
					arrayIntrinsic_arg_6 := z_1
					arrayIntrinsic_arg_7 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_2.UnsafePtr).V0).V0
					__t11 = gopurs_runtime.Apply2(f_0, func() gopurs_runtime.Value {
						arr_val_foldlArray4 := arrayIntrinsic_arg_7
						res_go_foldlArray4 := arrayIntrinsic_arg_6
						arr_go_foldlArray4 := gopurs_runtime.ArrayValues(arr_val_foldlArray4)
						_ = arr_go_foldlArray4
						for _, v_foldlArray4 := range arr_go_foldlArray4 {
							res_go_foldlArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_5, res_go_foldlArray4, v_foldlArray4)
						}
						return res_go_foldlArray4
					}(), ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_2.UnsafePtr).V0).V1)
					goto end_branch_11
				case 227416251:
					arrayIntrinsic_arg_8 := f_0
					arrayIntrinsic_arg_9 := Call_Data_Function_go__const(gopurs_runtime.Apply2(f_0, z_1, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_2.UnsafePtr).V0, "x").UnsafePtr).V0, "a")), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_2.UnsafePtr).V0, "x").UnsafePtr).V1)
					arrayIntrinsic_arg_10 := gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_2.UnsafePtr).V0, "y").UnsafePtr).V0, "a")
					__t11 = gopurs_runtime.Apply2(f_0, func() gopurs_runtime.Value {
						arr_val_foldlArray4 := arrayIntrinsic_arg_10
						res_go_foldlArray4 := arrayIntrinsic_arg_9
						arr_go_foldlArray4 := gopurs_runtime.ArrayValues(arr_val_foldlArray4)
						_ = arr_go_foldlArray4
						for _, v_foldlArray4 := range arr_go_foldlArray4 {
							res_go_foldlArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_8, res_go_foldlArray4, v_foldlArray4)
						}
						return res_go_foldlArray4
					}(), gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_2.UnsafePtr).V0, "y").UnsafePtr).V1, "a"))
					goto end_branch_11
				}
			}
			{
				__t11 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_11:
			return __t11
		}), gopurs_runtime.Func3(func(f_0 gopurs_runtime.Value, z_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t18 gopurs_runtime.Value
			if m_2.Type == 9 {
				switch m_2.IntVal {
				case 3720114489:
					__t18 = gopurs_runtime.Apply2(f_0, ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_2.UnsafePtr).V0).V0, z_1)
					goto end_branch_18
				case 2375191994:
					arrayIntrinsic_arg_12 := f_0
					arrayIntrinsic_arg_13 := gopurs_runtime.Apply2(f_0, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_2.UnsafePtr).V0).V1, z_1)
					arrayIntrinsic_arg_14 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_2.UnsafePtr).V0).V0
					__t18 = func() gopurs_runtime.Value {
						arr_val_foldrArray3 := arrayIntrinsic_arg_14
						res_go_foldrArray3 := arrayIntrinsic_arg_13
						arr_go_foldrArray3 := gopurs_runtime.ArrayValues(arr_val_foldrArray3)
						_ = arr_go_foldrArray3
						for i_foldrArray3 := len(arr_go_foldrArray3) - 1; i_foldrArray3 >= 0; i_foldrArray3-- {
							res_go_foldrArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_12, arr_go_foldrArray3[i_foldrArray3], res_go_foldrArray3)
						}
						return res_go_foldrArray3
					}()
					goto end_branch_18
				case 227416251:
					arrayIntrinsic_arg_15 := f_0
					arrayIntrinsic_arg_16 := gopurs_runtime.Apply2(f_0, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_2.UnsafePtr).V0, "y").UnsafePtr).V1, "a"), z_1)
					arrayIntrinsic_arg_17 := gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_2.UnsafePtr).V0, "y").UnsafePtr).V0, "a")
					__t18 = gopurs_runtime.Apply2(f_0, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(m_2.UnsafePtr).V0, "x").UnsafePtr).V0, "a"), func() gopurs_runtime.Value {
						arr_val_foldrArray4 := arrayIntrinsic_arg_17
						res_go_foldrArray4 := arrayIntrinsic_arg_16
						arr_go_foldrArray4 := gopurs_runtime.ArrayValues(arr_val_foldrArray4)
						_ = arr_go_foldrArray4
						for i_foldrArray4 := len(arr_go_foldrArray4) - 1; i_foldrArray4 >= 0; i_foldrArray4-- {
							res_go_foldrArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_15, arr_go_foldrArray4[i_foldrArray4], res_go_foldrArray4)
						}
						return res_go_foldrArray4
					}())
					goto end_branch_18
				}
			}
			{
				__t18 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_18:
			return __t18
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
			return gopurs_runtime.Apply3(Call_Data_Traversable_traverse(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main_traversableTest())), dictApplicative_0, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_2
			}), v_1)
		}), gopurs_runtime.Func(func(dictApplicative_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var Functor0_1_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}))
			_ = Functor0_1_0
			var Apply0_2_1 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}))
			_ = Apply0_2_1
			return gopurs_runtime.Func2(func(f_3 gopurs_runtime.Value, m_4 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t5 gopurs_runtime.Value
				if m_4.Type == 9 {
					switch m_4.IntVal {
					case 3720114489:
						__t5 = gopurs_runtime.Apply2(Call_Data_Functor_go__map(Functor0_1_0), gopurs_runtime.Func(func(v1_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v1_5)}))}
						}), gopurs_runtime.Apply2(Call_Data_Bitraversable_ltraverse(gopurs_runtime.CoerceToStruct[Constructor_Data_Bitraversable_Bitraversable[gopurs_runtime.Value]](Get_Data_Bitraversable_bitraversableTuple()), gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0)), f_3, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test1[gopurs_runtime.Value])(m_4.UnsafePtr).V0)}))
						goto end_branch_5
					case 2375191994:
						__t5 = gopurs_runtime.Apply2(Call_Data_Functor_go__map(Functor0_1_0), gopurs_runtime.Func(func(v1_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v1_5)}))}
						}), gopurs_runtime.Apply2(Call_Control_Apply_apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}))), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}))), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_0, f_3, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_4.UnsafePtr).V0).V0)), gopurs_runtime.Apply(f_3, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_4.UnsafePtr).V0).V1)))
						goto end_branch_5
					case 227416251:
						__local_var_5_2 := (*Constructor_Main_Test3[gopurs_runtime.Value])(m_4.UnsafePtr).V0
						__local_var_6_3 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet(__local_var_5_2, "y").UnsafePtr).V0
						__local_var_6_4 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet(__local_var_5_2, "y").UnsafePtr).V1
						__t5 = gopurs_runtime.Apply2(Call_Control_Apply_apply(Apply0_2_1), gopurs_runtime.Apply2(Call_Data_Functor_go__map(Functor0_1_0), gopurs_runtime.Func2(func(v1_6 gopurs_runtime.Value, v2_7 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate2(__local_var_5_2, "x", v1_6, "y", v2_7)}))}
						}), gopurs_runtime.Apply2(Call_Data_Bitraversable_ltraverse(gopurs_runtime.CoerceToStruct[Constructor_Data_Bitraversable_Bitraversable[gopurs_runtime.Value]](Get_Data_Bitraversable_bitraversableTuple()), gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0)), gopurs_runtime.Func(func(v1_6 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(Call_Data_Functor_go__map(Functor0_1_0), gopurs_runtime.Func(func(v2_7 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.RecordUpdate1(v1_6, "a", v2_7)
							}), gopurs_runtime.Apply(f_3, gopurs_runtime.RecordGet(v1_6, "a")))
						}), gopurs_runtime.RecordGet(__local_var_5_2, "x"))), gopurs_runtime.Apply2(Call_Control_Apply_apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}))), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}))), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply2(Call_Data_Functor_go__map(Functor0_1_0), gopurs_runtime.Func(func(v2_7 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordUpdate1(__local_var_6_3, "a", v2_7)
						}), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_0, f_3, gopurs_runtime.RecordGet(__local_var_6_3, "a")))), gopurs_runtime.Apply2(Call_Data_Functor_go__map(Functor0_1_0), gopurs_runtime.Func(func(v2_7 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordUpdate1(__local_var_6_4, "a", v2_7)
						}), gopurs_runtime.Apply(f_3, gopurs_runtime.RecordGet(__local_var_6_4, "a")))))
						goto end_branch_5
					}
				}
				{
					__t5 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_5:
				return __t5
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
		__ffi_effect_arg_7 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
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
	var eqTuple_1_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Tuple_eqTuple(dictEq_0, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	_ = eqTuple_1_0
	eqArray1_2_1 := Call_Data_Eq_eqArray(dictEq_0)
	_ = eqArray1_2_1
	var eqTuple1_3_2 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Tuple_eqTuple(eqArray1_2_1, dictEq_0))
	_ = eqTuple1_3_2
	eqRec1_4_3 := Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StrWithCodeUnits("a", 1)
	})), dictEq_0))
	_ = eqRec1_4_3
	var eqTuple2_5_4 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Tuple_eqTuple(eqRec1_4_3, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	_ = eqTuple2_5_4
	var eqTuple3_6_5 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Tuple_eqTuple(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_6 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StrWithCodeUnits("a", 1)
	})), eqArray1_2_1)), eqRec1_4_3))
	_ = eqTuple3_6_5
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_7 gopurs_runtime.Value, y_8 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if x_7.Type == 9 && x_7.IntVal == 3720114489 {
				return gopurs_runtime.Bool((y_8.Type == 9 && y_8.IntVal == 3720114489) && ((gopurs_runtime.Apply2(eqTuple_1_0.V0, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test1[gopurs_runtime.Value])(x_7.UnsafePtr).V0)}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test1[gopurs_runtime.Value])(y_8.UnsafePtr).V0)}).IntVal) != (0)))
			}
		}
		{
			if x_7.Type == 9 && x_7.IntVal == 2375191994 {
				return gopurs_runtime.Bool((y_8.Type == 9 && y_8.IntVal == 2375191994) && ((gopurs_runtime.Apply2(eqTuple1_3_2.V0, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test2[gopurs_runtime.Value])(x_7.UnsafePtr).V0)}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test2[gopurs_runtime.Value])(y_8.UnsafePtr).V0)}).IntVal) != (0)))
			}
		}
		{
			return gopurs_runtime.Bool((x_7.Type == 9 && x_7.IntVal == 227416251) && ((y_8.Type == 9 && y_8.IntVal == 227416251) && (((gopurs_runtime.Apply2(eqTuple2_5_4.V0, gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(x_7.UnsafePtr).V0, "x"), gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(y_8.UnsafePtr).V0, "x")).IntVal) != (0)) && ((gopurs_runtime.Apply2(eqTuple3_6_5.V0, gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(x_7.UnsafePtr).V0, "y"), gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(y_8.UnsafePtr).V0, "y")).IntVal) != (0)))))
		}
	})}))}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("x", "y")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

//go:noinline
func Call_Main_check(name_0 string, value_1 gopurs_runtime.Value, expected_2 []int64, mapped_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_4_0 := gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - map")), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqTest(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorTest())), Get_Data_Show_showIntImpl(), value_1), mapped_3).IntVal) != (0)))
		_dollar___unused_5_1 := gopurs_runtime.Apply(__local_var_4_0, gopurs_runtime.Value{})
		_ = _dollar___unused_5_1
		arrayEq_arg_5 := gopurs_runtime.Apply3(Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableTest())), gopurs_runtime.Func2(func(xs_6 gopurs_runtime.Value, x_7 gopurs_runtime.Value) gopurs_runtime.Value {
			concatArr_arg_3 := xs_6
			concatArr_arg_4 := []int64{x_7.IntVal}
			return gopurs_runtime.ConcatArrayPair(concatArr_arg_3, gopurs_runtime.IntArray(concatArr_arg_4))
		}), gopurs_runtime.IntArray([]int64{}), value_1)
		_ = arrayEq_arg_5
		arrayEq_arg_6 := expected_2
		_ = arrayEq_arg_6
		_dollar___unused_6_2 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - foldl")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_5
			arrayEq_rightValue := arrayEq_arg_6
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_6_2
		var __t19 []int64
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t19 = []int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal}
				goto end_branch_19
			case 2375191994:
				__t19 = func() []int64 {
					arr_val_fr_8 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arr_val_fr_8
					res_go_fr_8 := []int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}
					arr_go_fr_8 := gopurs_runtime.ArrayValues(arr_val_fr_8)
					_ = arr_go_fr_8
					for i_fr_8 := len(arr_go_fr_8) - 1; i_fr_8 >= 0; i_fr_8-- {
						acc_fr_8 := res_go_fr_8
						_ = acc_fr_8
						v_fr_8 := arr_go_fr_8[i_fr_8]
						_ = v_fr_8
						concatArr_arg_9 := []int64{v_fr_8.IntVal}
						concatArr_arg_10 := acc_fr_8
						res_go_fr_8 = func() []int64 {
							concatNat_l_11 := concatArr_arg_9
							concatNat_r_11 := concatArr_arg_10
							if len(concatNat_l_11) == 0 {
								return concatNat_r_11
							}
							if len(concatNat_r_11) == 0 {
								return concatNat_l_11
							}
							concatNat_out_11 := make([]int64, len(concatNat_l_11)+len(concatNat_r_11))
							copy(concatNat_out_11, concatNat_l_11)
							copy(concatNat_out_11[len(concatNat_l_11):], concatNat_r_11)
							return concatNat_out_11
						}()
					}
					return res_go_fr_8
				}()
				goto end_branch_19
			case 227416251:
				concatArr_arg_12 := []int64{gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
						_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
						if (_k) == (Get___gopurs_record_keys_Main_0()) {
							return _v
						}
					}
					return gopurs_runtime.RecordGet(_rec, "x")
				}((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0).UnsafePtr).V0, "a").IntVal}
				concatArr_arg_17 := func() []int64 {
					arr_val_fr_13 := gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
						if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
							_k, _, _v := gopurs_runtime.RecordFields2(_rec)
							if (_k) == (Get___gopurs_record_keys_Main_0()) {
								return _v
							}
						}
						return gopurs_runtime.RecordGet(_rec, "y")
					}((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0).UnsafePtr).V0, "a")
					_ = arr_val_fr_13
					res_go_fr_13 := []int64{gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
						if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
							_k, _, _v := gopurs_runtime.RecordFields2(_rec)
							if (_k) == (Get___gopurs_record_keys_Main_0()) {
								return _v
							}
						}
						return gopurs_runtime.RecordGet(_rec, "y")
					}((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0).UnsafePtr).V1, "a").IntVal}
					arr_go_fr_13 := gopurs_runtime.ArrayValues(arr_val_fr_13)
					_ = arr_go_fr_13
					for i_fr_13 := len(arr_go_fr_13) - 1; i_fr_13 >= 0; i_fr_13-- {
						acc_fr_13 := res_go_fr_13
						_ = acc_fr_13
						v_fr_13 := arr_go_fr_13[i_fr_13]
						_ = v_fr_13
						concatArr_arg_14 := []int64{v_fr_13.IntVal}
						concatArr_arg_15 := acc_fr_13
						res_go_fr_13 = func() []int64 {
							concatNat_l_16 := concatArr_arg_14
							concatNat_r_16 := concatArr_arg_15
							if len(concatNat_l_16) == 0 {
								return concatNat_r_16
							}
							if len(concatNat_r_16) == 0 {
								return concatNat_l_16
							}
							concatNat_out_16 := make([]int64, len(concatNat_l_16)+len(concatNat_r_16))
							copy(concatNat_out_16, concatNat_l_16)
							copy(concatNat_out_16[len(concatNat_l_16):], concatNat_r_16)
							return concatNat_out_16
						}()
					}
					return res_go_fr_13
				}()
				__t19 = func() []int64 {
					concatNat_l_18 := concatArr_arg_12
					concatNat_r_18 := concatArr_arg_17
					if len(concatNat_l_18) == 0 {
						return concatNat_r_18
					}
					if len(concatNat_r_18) == 0 {
						return concatNat_l_18
					}
					concatNat_out_18 := make([]int64, len(concatNat_l_18)+len(concatNat_r_18))
					copy(concatNat_out_18, concatNat_l_18)
					copy(concatNat_out_18[len(concatNat_l_18):], concatNat_r_18)
					return concatNat_out_18
				}()
				goto end_branch_19
			}
		}
		{
			__t19 = gopurs_runtime.Fail[[]int64]("Failed pattern match")
		}
	end_branch_19:
		arrayEq_arg_20 := __t19
		_ = arrayEq_arg_20
		arrayEq_arg_21 := expected_2
		_ = arrayEq_arg_21
		_dollar___unused_7_7 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - foldr")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_20
			arrayEq_rightValue := arrayEq_arg_21
			arrayEq_left_22 := arrayEq_leftValue
			_ = arrayEq_left_22
			arrayEq_right_22 := arrayEq_rightValue
			_ = arrayEq_right_22
			return gopurs_runtime.EqualIntArray(arrayEq_left_22, arrayEq_right_22)
			return true
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		arrayEq_arg_23 := gopurs_runtime.Apply3(Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableTest())), Get_Data_Monoid_monoidArray(), gopurs_runtime.Func(func(x_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.IntArray([]int64{x_8.IntVal})
		}), value_1)
		_ = arrayEq_arg_23
		arrayEq_arg_24 := expected_2
		_ = arrayEq_arg_24
		_dollar___unused_8_22 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - foldMap")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_23
			arrayEq_rightValue := arrayEq_arg_24
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_8_22
		seen_9_25 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		var Call_local_Main_visit_10_26 func(gopurs_runtime.Value) gopurs_runtime.Value = func(x_10 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_11_27 := Data_Show_ShowIntImpl(x_10.IntVal)
			refMod_ref_28 := seen_9_25
			return gopurs_runtime.Apply2(Call_Control_Monad_ap(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect())), gopurs_runtime.Apply2(Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect())), gopurs_runtime.Func2(func(v_12 gopurs_runtime.Value, x_13 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_13
			}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_st_28 := gopurs_runtime.AsEffectRef(refMod_ref_28)
				refMod_st_28.Mu.Lock()
				refMod_cur_28 := refMod_st_28.Val
				concatArr_arg_29 := refMod_cur_28
				concatArr_arg_30 := []int64{x_10.IntVal}
				refMod_st_28.Val = gopurs_runtime.ConcatArrayPair(concatArr_arg_29, gopurs_runtime.IntArray(concatArr_arg_30))
				refMod_val_28 := gopurs_runtime.Value{}
				refMod_st_28.Mu.Unlock()
				return refMod_val_28
			})), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Str(__local_var_11_27)
			}))
		}
		_ = Call_local_Main_visit_10_26
		var visit_10_26 gopurs_runtime.Value
		_ = visit_10_26
		visit_10_26 = gopurs_runtime.Func(func(x_10_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_local_Main_visit_10_26(x_10_loop_val)
		})
		traversed_11_31 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Data_Traversable_traverse(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main_traversableTest())), gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()))}, visit_10_26, value_1), gopurs_runtime.Value{})
		_dollar___unused_12_32 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - traverse")), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqTest(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), traversed_11_31, mapped_3).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_32
		refRd_st_34 := gopurs_runtime.AsEffectRef(seen_9_25)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		visited_13_33 := refRd_val_34
		arrayEq_arg_36 := visited_13_33
		_ = arrayEq_arg_36
		arrayEq_arg_37 := expected_2
		_ = arrayEq_arg_37
		_dollar___unused_14_35 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - traverse order")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_36
			arrayEq_rightValue := arrayEq_arg_37
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_14_35
		refWr_st_39 := gopurs_runtime.AsEffectRef(seen_9_25)
		refWr_st_39.Mu.Lock()
		refWr_st_39.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_39.Mu.Unlock()
		sequenced_16_40 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Data_Traversable_traverse(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main_traversableTest())), gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()))}, gopurs_runtime.Func(func(x_16 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_16
		}), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorTest())), visit_10_26, value_1)), gopurs_runtime.Value{})
		_dollar___unused_17_41 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - sequence")), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_eqTest(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), sequenced_16_40, mapped_3).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_17_41
		refRd_st_43 := gopurs_runtime.AsEffectRef(seen_9_25)
		refRd_st_43.Mu.Lock()
		refRd_val_43 := refRd_st_43.Val
		refRd_st_43.Mu.Unlock()
		sequencedOrder_18_42 := refRd_val_43
		arrayEq_arg_44 := sequencedOrder_18_42
		_ = arrayEq_arg_44
		arrayEq_arg_45 := expected_2
		_ = arrayEq_arg_45
		return gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - sequence order")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_44
			arrayEq_rightValue := arrayEq_arg_45
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
	})
}
