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

var cache_Main__dollar_dict_3 gopurs_runtime.Value
var once_Main__dollar_dict_3 sync.Once

func Get_Main__dollar_dict_3() gopurs_runtime.Value {
	once_Main__dollar_dict_3.Do(func() {
		cache_Main__dollar_dict_3 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		})}))}
	})
	return cache_Main__dollar_dict_3
}

func Get_Main_derived_Eq_26() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Eq_26)
}

var cache_Main_derived_Functor_23 gopurs_runtime.Value
var once_Main_derived_Functor_23 sync.Once

func Get_Main_derived_Functor_23() gopurs_runtime.Value {
	once_Main_derived_Functor_23.Do(func() {
		cache_Main_derived_Functor_23 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			if _dollar_m_1.Type == 9 {
				switch _dollar_m_1.IntVal {
				case 3720114489:
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(_dollar_f_0, ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0).V0), ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0).V1})}))}
					goto end_branch_4
				case 2375191994:
					arrayIntrinsic_arg_0 := _dollar_f_0
					_ = arrayIntrinsic_arg_0
					arrayIntrinsic_arg_1 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0).V0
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
					}()), gopurs_runtime.Apply(_dollar_f_0, ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0).V1)})}))}
					goto end_branch_4
				case 227416251:
					arrayIntrinsic_arg_2 := _dollar_f_0
					_ = arrayIntrinsic_arg_2
					arrayIntrinsic_arg_3 := gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0, "y").UnsafePtr).V0, "a")
					_ = arrayIntrinsic_arg_3
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("a", gopurs_runtime.Apply(_dollar_f_0, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0, "x").UnsafePtr).V0, "a"))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0, "x").UnsafePtr).V1}))}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("a", gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
					}())), gopurs_runtime.RecordDict1("a", gopurs_runtime.Apply(_dollar_f_0, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0, "y").UnsafePtr).V1, "a")))}))})}))}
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
	return cache_Main_derived_Functor_23
}

var cache_Main_derived_Foldable_24 gopurs_runtime.Value
var once_Main_derived_Foldable_24 sync.Once

func Get_Main_derived_Foldable_24() gopurs_runtime.Value {
	once_Main_derived_Foldable_24.Do(func() {
		cache_Main_derived_Foldable_24 = gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(mdict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			_dollar_cse_31_1_0 := Call_Data_Monoid_mempty(mdict_0_0)
			_ = _dollar_cse_31_1_0
			var _dollar_cse_32_2_1 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Semigroup0"), gopurs_runtime.Value{}))
			_ = _dollar_cse_32_2_1
			return gopurs_runtime.Func2(func(_dollar_f_3 gopurs_runtime.Value, _dollar_m_4 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t2 gopurs_runtime.Value
				if _dollar_m_4.Type == 9 {
					switch _dollar_m_4.IntVal {
					case 3720114489:
						__t2 = gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Semigroup0"), gopurs_runtime.Value{}))), gopurs_runtime.Apply(_dollar_f_3, ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V0), _dollar_cse_31_1_0)
						goto end_branch_2
					case 2375191994:
						__t2 = gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Semigroup0"), gopurs_runtime.Value{}))), gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](mdict_0_0)), _dollar_f_3, ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V0), gopurs_runtime.Apply(_dollar_f_3, ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V1))
						goto end_branch_2
					case 227416251:
						__t2 = gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(_dollar_cse_32_2_1), gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Semigroup0"), gopurs_runtime.Value{}))), gopurs_runtime.Apply(_dollar_f_3, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0, "x").UnsafePtr).V0, "a")), _dollar_cse_31_1_0), gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Semigroup0"), gopurs_runtime.Value{}))), gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](mdict_0_0)), _dollar_f_3, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0, "y").UnsafePtr).V0, "a")), gopurs_runtime.Apply(_dollar_f_3, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0, "y").UnsafePtr).V1, "a"))))
						goto end_branch_2
					}
				}
				{
					__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_2:
				return __t2
			})
		}), gopurs_runtime.Func3(func(_dollar_f_0 gopurs_runtime.Value, _dollar_z_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t9 gopurs_runtime.Value
			if _dollar_m_2.Type == 9 {
				switch _dollar_m_2.IntVal {
				case 3720114489:
					__t9 = gopurs_runtime.Apply2(_dollar_f_0, _dollar_z_1, ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0).V0)
					goto end_branch_9
				case 2375191994:
					arrayIntrinsic_arg_3 := _dollar_f_0
					arrayIntrinsic_arg_4 := _dollar_z_1
					arrayIntrinsic_arg_5 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0).V0
					__t9 = gopurs_runtime.Apply2(_dollar_f_0, func() gopurs_runtime.Value {
						arr_val_foldlArray4 := arrayIntrinsic_arg_5
						res_go_foldlArray4 := arrayIntrinsic_arg_4
						arr_go_foldlArray4 := gopurs_runtime.ArrayValues(arr_val_foldlArray4)
						_ = arr_go_foldlArray4
						for _, v_foldlArray4 := range arr_go_foldlArray4 {
							res_go_foldlArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_3, res_go_foldlArray4, v_foldlArray4)
						}
						return res_go_foldlArray4
					}(), ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0).V1)
					goto end_branch_9
				case 227416251:
					arrayIntrinsic_arg_6 := _dollar_f_0
					arrayIntrinsic_arg_7 := gopurs_runtime.Apply2(_dollar_f_0, _dollar_z_1, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "x").UnsafePtr).V0, "a"))
					arrayIntrinsic_arg_8 := gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "y").UnsafePtr).V0, "a")
					__t9 = gopurs_runtime.Apply2(_dollar_f_0, func() gopurs_runtime.Value {
						arr_val_foldlArray4 := arrayIntrinsic_arg_8
						res_go_foldlArray4 := arrayIntrinsic_arg_7
						arr_go_foldlArray4 := gopurs_runtime.ArrayValues(arr_val_foldlArray4)
						_ = arr_go_foldlArray4
						for _, v_foldlArray4 := range arr_go_foldlArray4 {
							res_go_foldlArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_6, res_go_foldlArray4, v_foldlArray4)
						}
						return res_go_foldlArray4
					}(), gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "y").UnsafePtr).V1, "a"))
					goto end_branch_9
				}
			}
			{
				__t9 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_9:
			return __t9
		}), gopurs_runtime.Func3(func(_dollar_f_0 gopurs_runtime.Value, _dollar_z_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t16 gopurs_runtime.Value
			if _dollar_m_2.Type == 9 {
				switch _dollar_m_2.IntVal {
				case 3720114489:
					__t16 = gopurs_runtime.Apply2(_dollar_f_0, ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0).V0, _dollar_z_1)
					goto end_branch_16
				case 2375191994:
					arrayIntrinsic_arg_10 := _dollar_f_0
					arrayIntrinsic_arg_11 := gopurs_runtime.Apply2(_dollar_f_0, ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0).V1, _dollar_z_1)
					arrayIntrinsic_arg_12 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0).V0
					__t16 = func() gopurs_runtime.Value {
						arr_val_foldrArray3 := arrayIntrinsic_arg_12
						res_go_foldrArray3 := arrayIntrinsic_arg_11
						arr_go_foldrArray3 := gopurs_runtime.ArrayValues(arr_val_foldrArray3)
						_ = arr_go_foldrArray3
						for i_foldrArray3 := len(arr_go_foldrArray3) - 1; i_foldrArray3 >= 0; i_foldrArray3-- {
							res_go_foldrArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_10, arr_go_foldrArray3[i_foldrArray3], res_go_foldrArray3)
						}
						return res_go_foldrArray3
					}()
					goto end_branch_16
				case 227416251:
					arrayIntrinsic_arg_13 := _dollar_f_0
					arrayIntrinsic_arg_14 := gopurs_runtime.Apply2(_dollar_f_0, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "y").UnsafePtr).V1, "a"), _dollar_z_1)
					arrayIntrinsic_arg_15 := gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "y").UnsafePtr).V0, "a")
					__t16 = gopurs_runtime.Apply2(_dollar_f_0, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, "x").UnsafePtr).V0, "a"), func() gopurs_runtime.Value {
						arr_val_foldrArray4 := arrayIntrinsic_arg_15
						res_go_foldrArray4 := arrayIntrinsic_arg_14
						arr_go_foldrArray4 := gopurs_runtime.ArrayValues(arr_val_foldrArray4)
						_ = arr_go_foldrArray4
						for i_foldrArray4 := len(arr_go_foldrArray4) - 1; i_foldrArray4 >= 0; i_foldrArray4-- {
							res_go_foldrArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_13, arr_go_foldrArray4[i_foldrArray4], res_go_foldrArray4)
						}
						return res_go_foldrArray4
					}())
					goto end_branch_16
				}
			}
			{
				__t16 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_16:
			return __t16
		})}))}
	})
	return cache_Main_derived_Foldable_24
}

var cache_Main_derived_Traversable_25 gopurs_runtime.Value
var once_Main_derived_Traversable_25 sync.Once

func Get_Main_derived_Traversable_25() gopurs_runtime.Value {
	once_Main_derived_Traversable_25.Do(func() {
		cache_Main_derived_Traversable_25 = gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer((&Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_derived_Foldable_24()))}
		}), gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_derived_Functor_23()))}
		}), gopurs_runtime.Func(func(mdict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var _dollar_cse_35_1_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
			_ = _dollar_cse_35_1_0
			var _dollar_cse_36_2_1 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_35_1_0.V0, gopurs_runtime.Value{}))
			_ = _dollar_cse_36_2_1
			return gopurs_runtime.Func(func(_dollar_m_3 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t6 gopurs_runtime.Value
				if _dollar_m_3.Type == 9 {
					switch _dollar_m_3.IntVal {
					case 3720114489:
						var _dollar_cse_40_4_2 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_4_2
						__t6 = gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_36_2_1), gopurs_runtime.Func(func(_dollar_t0_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar_t0_4)}))}
						}), gopurs_runtime.Apply2(Call_Control_Apply_apply(_dollar_cse_40_4_2), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_40_4_2.V0, gopurs_runtime.Value{}))), Get_Data_Tuple_Tuple(), ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0).V0), gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "pure"), gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0).V1.IntVal))))
						goto end_branch_6
					case 2375191994:
						var _dollar_cse_40_4_3 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_4_3
						__t6 = gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_36_2_1), gopurs_runtime.Func(func(_dollar_t0_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar_t0_4)}))}
						}), gopurs_runtime.Apply2(Call_Control_Apply_apply(_dollar_cse_40_4_3), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_40_4_3.V0, gopurs_runtime.Value{}))), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_0, gopurs_runtime.Func(func(_dollar_id_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return _dollar_id_5
						}), ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0).V0)), ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0).V1))
						goto end_branch_6
					case 227416251:
						var _dollar_cse_40_4_4 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_4_4
						var _dollar_cse_40_4_5 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_4_5
						__t6 = gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_36_2_1), gopurs_runtime.Func(func(_dollar_t0_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, _dollar_t0_4}))}
						}), gopurs_runtime.Apply2(Call_Control_Apply_apply(_dollar_cse_35_1_0), gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_36_2_1), gopurs_runtime.Func2(func(_dollar_rt0_0_4 gopurs_runtime.Value, _dollar_rt0_1_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordDict2("x", "y", _dollar_rt0_0_4, _dollar_rt0_1_5)
						}), gopurs_runtime.Apply2(Call_Control_Apply_apply(_dollar_cse_40_4_4), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_40_4_4.V0, gopurs_runtime.Value{}))), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_36_2_1), gopurs_runtime.Func(func(_dollar_rt2_0_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordDict1("a", _dollar_rt2_0_5)
						}), gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0, "x").UnsafePtr).V0, "a"))), gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "pure"), gopurs_runtime.Int((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0, "x").UnsafePtr).V1.IntVal)))), gopurs_runtime.Apply2(Call_Control_Apply_apply(_dollar_cse_40_4_5), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_40_4_5.V0, gopurs_runtime.Value{}))), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_36_2_1), gopurs_runtime.Func(func(_dollar_rt2_0_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordDict1("a", _dollar_rt2_0_5)
						}), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_0, gopurs_runtime.Func(func(_dollar_id_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return _dollar_id_5
						}), gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0, "y").UnsafePtr).V0, "a")))), gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_36_2_1), gopurs_runtime.Func(func(_dollar_rt2_0_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordDict1("a", _dollar_rt2_0_5)
						}), gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0, "y").UnsafePtr).V1, "a")))))
						goto end_branch_6
					}
				}
				{
					__t6 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_6:
				return __t6
			})
		}), gopurs_runtime.Func(func(mdict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var _dollar_cse_33_1_7 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
			_ = _dollar_cse_33_1_7
			var _dollar_cse_34_2_8 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_33_1_7.V0, gopurs_runtime.Value{}))
			_ = _dollar_cse_34_2_8
			return gopurs_runtime.Func2(func(_dollar_f_3 gopurs_runtime.Value, _dollar_m_4 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t13 gopurs_runtime.Value
				if _dollar_m_4.Type == 9 {
					switch _dollar_m_4.IntVal {
					case 3720114489:
						var _dollar_cse_40_5_9 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_5_9
						__t13 = gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_34_2_8), gopurs_runtime.Func(func(_dollar_t0_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar_t0_5)}))}
						}), gopurs_runtime.Apply2(Call_Control_Apply_apply(_dollar_cse_40_5_9), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_40_5_9.V0, gopurs_runtime.Value{}))), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply(_dollar_f_3, ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V0)), gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "pure"), gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V1.IntVal))))
						goto end_branch_13
					case 2375191994:
						var _dollar_cse_40_5_10 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_5_10
						__t13 = gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_34_2_8), gopurs_runtime.Func(func(_dollar_t0_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar_t0_5)}))}
						}), gopurs_runtime.Apply2(Call_Control_Apply_apply(_dollar_cse_40_5_10), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_40_5_10.V0, gopurs_runtime.Value{}))), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_0, _dollar_f_3, ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V0)), gopurs_runtime.Apply(_dollar_f_3, ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V1)))
						goto end_branch_13
					case 227416251:
						var _dollar_cse_40_5_11 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_5_11
						var _dollar_cse_40_5_12 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_5_12
						__t13 = gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_34_2_8), gopurs_runtime.Func(func(_dollar_t0_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, _dollar_t0_5}))}
						}), gopurs_runtime.Apply2(Call_Control_Apply_apply(_dollar_cse_33_1_7), gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_34_2_8), gopurs_runtime.Func2(func(_dollar_rt0_0_5 gopurs_runtime.Value, _dollar_rt0_1_6 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordDict2("x", "y", _dollar_rt0_0_5, _dollar_rt0_1_6)
						}), gopurs_runtime.Apply2(Call_Control_Apply_apply(_dollar_cse_40_5_11), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_40_5_11.V0, gopurs_runtime.Value{}))), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_34_2_8), gopurs_runtime.Func(func(_dollar_rt2_0_6 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordDict1("a", _dollar_rt2_0_6)
						}), gopurs_runtime.Apply(_dollar_f_3, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0, "x").UnsafePtr).V0, "a")))), gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "pure"), gopurs_runtime.Int((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0, "x").UnsafePtr).V1.IntVal)))), gopurs_runtime.Apply2(Call_Control_Apply_apply(_dollar_cse_40_5_12), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_40_5_12.V0, gopurs_runtime.Value{}))), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_34_2_8), gopurs_runtime.Func(func(_dollar_rt2_0_6 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordDict1("a", _dollar_rt2_0_6)
						}), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_0, _dollar_f_3, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0, "y").UnsafePtr).V0, "a")))), gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_34_2_8), gopurs_runtime.Func(func(_dollar_rt2_0_6 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordDict1("a", _dollar_rt2_0_6)
						}), gopurs_runtime.Apply(_dollar_f_3, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0, "y").UnsafePtr).V1, "a"))))))
						goto end_branch_13
					}
				}
				{
					__t13 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_13:
				return __t13
			})
		})}))}
	})
	return cache_Main_derived_Traversable_25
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
		_unused18_2_3 := gopurs_runtime.Apply(Call_Main_check("left argument", gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, n_1_1, gopurs_runtime.Int(int64(42))})}))}, []int64{int64(7)}, gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("7", 1), gopurs_runtime.Int(int64(42))})}))}), gopurs_runtime.Value{})
		_ = _unused18_2_3
		_unused33_3_4 := gopurs_runtime.Apply(Call_Main_check("both arguments", gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.IntArray([]int64{n_1_1.IntVal, gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1))}), gopurs_runtime.Int(gopurs_runtime.IntAdd(n_1_1.IntVal, int64(2)))})}))}, []int64{int64(7), int64(8), int64(9)}, gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.StringArray([]string{"7", "8"}), gopurs_runtime.StrWithCodeUnits("9", 1)})}))}), gopurs_runtime.Value{})
		_ = _unused33_3_4
		_unused53_4_5 := gopurs_runtime.Apply(Call_Main_check("nested records", gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("a", n_1_1), gopurs_runtime.Int(int64(42))}))}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("a", gopurs_runtime.IntArray([]int64{gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1)), gopurs_runtime.IntAdd(n_1_1.IntVal, int64(2))})), gopurs_runtime.RecordDict1("a", gopurs_runtime.Int(gopurs_runtime.IntAdd(n_1_1.IntVal, int64(3))))}))})}))}, []int64{int64(7), int64(8), int64(9), int64(10)}, gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("a", gopurs_runtime.StrWithCodeUnits("7", 1)), gopurs_runtime.Int(int64(42))}))}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("a", gopurs_runtime.StringArray([]string{"8", "9"})), gopurs_runtime.RecordDict1("a", gopurs_runtime.StrWithCodeUnits("10", 2))}))})}))}), gopurs_runtime.Value{})
		_ = _unused53_4_5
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

func Call_Main_derived_Eq_26(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var _dollar_cse_1_1_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Tuple_eqTuple(dict_0_0, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	_ = _dollar_cse_1_1_0
	var _dollar_cse_2_2_1 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(dict_0_0))
	_ = _dollar_cse_2_2_1
	var _dollar_cse_4_3_2 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Tuple_eqTuple(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(_dollar_cse_2_2_1)}, dict_0_0))
	_ = _dollar_cse_4_3_2
	var _dollar_cse_19_4_3 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, dict_0_0)))
	_ = _dollar_cse_19_4_3
	var _dollar_cse_28_5_4 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_5 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StrWithCodeUnits("y", 1)
	})}))}, Call_Data_Tuple_eqTuple(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(_dollar_cse_2_2_1)})), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(_dollar_cse_19_4_3)})), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_5 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StrWithCodeUnits("x", 1)
	})}))}, Call_Data_Tuple_eqTuple(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(_dollar_cse_19_4_3)}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))))
	_ = _dollar_cse_28_5_4
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_6 gopurs_runtime.Value, _dollar_y_7 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if _dollar_x_6.Type == 9 && _dollar_x_6.IntVal == 3720114489 {
				return gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 3720114489) && ((gopurs_runtime.Apply2(_dollar_cse_1_1_0.V0, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0)}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0)}).IntVal) != (0)))
			}
		}
		{
			if _dollar_x_6.Type == 9 && _dollar_x_6.IntVal == 2375191994 {
				return gopurs_runtime.Bool((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 2375191994) && ((gopurs_runtime.Apply2(_dollar_cse_4_3_2.V0, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0)}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0)}).IntVal) != (0)))
			}
		}
		{
			return gopurs_runtime.Bool((_dollar_x_6.Type == 9 && _dollar_x_6.IntVal == 227416251) && ((_dollar_y_7.Type == 9 && _dollar_y_7.IntVal == 227416251) && ((gopurs_runtime.Apply2(_dollar_cse_28_5_4.V0, (*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_x_6.UnsafePtr).V0, (*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_y_7.UnsafePtr).V0).IntVal) != (0))))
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
		__local_var_4_0 := gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - map")), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_derived_Eq_26(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_derived_Functor_23())), Get_Data_Show_showIntImpl(), value_1), mapped_3).IntVal) != (0)))
		_unused11_5_1 := gopurs_runtime.Apply(__local_var_4_0, gopurs_runtime.Value{})
		_ = _unused11_5_1
		var __t17 []int64
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t17 = []int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal}
				goto end_branch_17
			case 2375191994:
				concatArr_arg_7 := func() []int64 {
					arr_val_fl_3 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arr_val_fl_3
					res_go_fl_3 := []int64{}
					arr_go_fl_3 := gopurs_runtime.BorrowIntArray(arr_val_fl_3)
					_ = arr_go_fl_3
					for _, v_fl_3 := range arr_go_fl_3 {
						acc_fl_3 := res_go_fl_3
						_ = acc_fl_3
						_ = v_fl_3
						concatArr_arg_4 := acc_fl_3
						concatArr_arg_5 := []int64{v_fl_3}
						res_go_fl_3 = func() []int64 {
							concatNat_l_6 := concatArr_arg_4
							concatNat_r_6 := concatArr_arg_5
							if len(concatNat_l_6) == 0 {
								return concatNat_r_6
							}
							if len(concatNat_r_6) == 0 {
								return concatNat_l_6
							}
							concatNat_out_6 := make([]int64, len(concatNat_l_6)+len(concatNat_r_6))
							copy(concatNat_out_6, concatNat_l_6)
							copy(concatNat_out_6[len(concatNat_l_6):], concatNat_r_6)
							return concatNat_out_6
						}()
					}
					return res_go_fl_3
				}()
				concatArr_arg_8 := []int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}
				__t17 = func() []int64 {
					concatNat_l_9 := concatArr_arg_7
					concatNat_r_9 := concatArr_arg_8
					if len(concatNat_l_9) == 0 {
						return concatNat_r_9
					}
					if len(concatNat_r_9) == 0 {
						return concatNat_l_9
					}
					concatNat_out_9 := make([]int64, len(concatNat_l_9)+len(concatNat_r_9))
					copy(concatNat_out_9, concatNat_l_9)
					copy(concatNat_out_9[len(concatNat_l_9):], concatNat_r_9)
					return concatNat_out_9
				}()
				goto end_branch_17
			case 227416251:
				concatArr_arg_14 := func() []int64 {
					arr_val_fl_10 := gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
						if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
							_k, _, _v := gopurs_runtime.RecordFields2(_rec)
							if (_k) == (Get___gopurs_record_keys_Main_0()) {
								return _v
							}
						}
						return gopurs_runtime.RecordGet(_rec, "y")
					}((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0).UnsafePtr).V0, "a")
					_ = arr_val_fl_10
					res_go_fl_10 := []int64{gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
						if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
							_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
							if (_k) == (Get___gopurs_record_keys_Main_0()) {
								return _v
							}
						}
						return gopurs_runtime.RecordGet(_rec, "x")
					}((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0).UnsafePtr).V0, "a").IntVal}
					arr_go_fl_10 := gopurs_runtime.BorrowIntArray(arr_val_fl_10)
					_ = arr_go_fl_10
					for _, v_fl_10 := range arr_go_fl_10 {
						acc_fl_10 := res_go_fl_10
						_ = acc_fl_10
						_ = v_fl_10
						concatArr_arg_11 := acc_fl_10
						concatArr_arg_12 := []int64{v_fl_10}
						res_go_fl_10 = func() []int64 {
							concatNat_l_13 := concatArr_arg_11
							concatNat_r_13 := concatArr_arg_12
							if len(concatNat_l_13) == 0 {
								return concatNat_r_13
							}
							if len(concatNat_r_13) == 0 {
								return concatNat_l_13
							}
							concatNat_out_13 := make([]int64, len(concatNat_l_13)+len(concatNat_r_13))
							copy(concatNat_out_13, concatNat_l_13)
							copy(concatNat_out_13[len(concatNat_l_13):], concatNat_r_13)
							return concatNat_out_13
						}()
					}
					return res_go_fl_10
				}()
				concatArr_arg_15 := []int64{gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
						_k, _, _v := gopurs_runtime.RecordFields2(_rec)
						if (_k) == (Get___gopurs_record_keys_Main_0()) {
							return _v
						}
					}
					return gopurs_runtime.RecordGet(_rec, "y")
				}((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0).UnsafePtr).V1, "a").IntVal}
				__t17 = func() []int64 {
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
				goto end_branch_17
			}
		}
		{
			__t17 = gopurs_runtime.Fail[[]int64]("Failed pattern match")
		}
	end_branch_17:
		arrayEq_arg_18 := __t17
		_ = arrayEq_arg_18
		arrayEq_arg_19 := expected_2
		_ = arrayEq_arg_19
		_unused25_6_2 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - foldl")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_18
			arrayEq_rightValue := arrayEq_arg_19
			arrayEq_left_20 := arrayEq_leftValue
			_ = arrayEq_left_20
			arrayEq_right_20 := arrayEq_rightValue
			_ = arrayEq_right_20
			return gopurs_runtime.EqualIntArray(arrayEq_left_20, arrayEq_right_20)
			return true
		}()), gopurs_runtime.Value{})
		_ = _unused25_6_2
		var __t38 []int64
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t38 = []int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal}
				goto end_branch_38
			case 2375191994:
				__t38 = func() []int64 {
					arr_val_fr_21 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arr_val_fr_21
					res_go_fr_21 := []int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}
					if arr_val_fr_21.Type == gopurs_runtime.TypeInt32Array {
						arr_go_fr_21_32 := gopurs_runtime.Int32Slice(arr_val_fr_21)
						_ = arr_go_fr_21_32
						for i_fr_21 := len(arr_go_fr_21_32) - 1; i_fr_21 >= 0; i_fr_21-- {
							acc_fr_21 := res_go_fr_21
							_ = acc_fr_21
							v_fr_21 := int64(arr_go_fr_21_32[i_fr_21])
							_ = v_fr_21
							concatArr_arg_22 := []int64{v_fr_21}
							concatArr_arg_23 := acc_fr_21
							res_go_fr_21 = func() []int64 {
								concatNat_l_24 := concatArr_arg_22
								concatNat_r_24 := concatArr_arg_23
								if len(concatNat_l_24) == 0 {
									return concatNat_r_24
								}
								if len(concatNat_r_24) == 0 {
									return concatNat_l_24
								}
								concatNat_out_24 := make([]int64, len(concatNat_l_24)+len(concatNat_r_24))
								copy(concatNat_out_24, concatNat_l_24)
								copy(concatNat_out_24[len(concatNat_l_24):], concatNat_r_24)
								return concatNat_out_24
							}()
						}
					} else {
						arr_go_fr_21 := gopurs_runtime.BorrowIntArray(arr_val_fr_21)
						_ = arr_go_fr_21
						for i_fr_21 := len(arr_go_fr_21) - 1; i_fr_21 >= 0; i_fr_21-- {
							acc_fr_21 := res_go_fr_21
							_ = acc_fr_21
							v_fr_21 := arr_go_fr_21[i_fr_21]
							_ = v_fr_21
							concatArr_arg_25 := []int64{v_fr_21}
							concatArr_arg_26 := acc_fr_21
							res_go_fr_21 = func() []int64 {
								concatNat_l_27 := concatArr_arg_25
								concatNat_r_27 := concatArr_arg_26
								if len(concatNat_l_27) == 0 {
									return concatNat_r_27
								}
								if len(concatNat_r_27) == 0 {
									return concatNat_l_27
								}
								concatNat_out_27 := make([]int64, len(concatNat_l_27)+len(concatNat_r_27))
								copy(concatNat_out_27, concatNat_l_27)
								copy(concatNat_out_27[len(concatNat_l_27):], concatNat_r_27)
								return concatNat_out_27
							}()
						}
					}
					return res_go_fr_21
				}()
				goto end_branch_38
			case 227416251:
				concatArr_arg_28 := []int64{gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
						_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
						if (_k) == (Get___gopurs_record_keys_Main_0()) {
							return _v
						}
					}
					return gopurs_runtime.RecordGet(_rec, "x")
				}((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0).UnsafePtr).V0, "a").IntVal}
				concatArr_arg_36 := func() []int64 {
					arr_val_fr_29 := gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
						if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
							_k, _, _v := gopurs_runtime.RecordFields2(_rec)
							if (_k) == (Get___gopurs_record_keys_Main_0()) {
								return _v
							}
						}
						return gopurs_runtime.RecordGet(_rec, "y")
					}((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0).UnsafePtr).V0, "a")
					_ = arr_val_fr_29
					res_go_fr_29 := []int64{gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
						if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
							_k, _, _v := gopurs_runtime.RecordFields2(_rec)
							if (_k) == (Get___gopurs_record_keys_Main_0()) {
								return _v
							}
						}
						return gopurs_runtime.RecordGet(_rec, "y")
					}((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0).UnsafePtr).V1, "a").IntVal}
					if arr_val_fr_29.Type == gopurs_runtime.TypeInt32Array {
						arr_go_fr_29_32 := gopurs_runtime.Int32Slice(arr_val_fr_29)
						_ = arr_go_fr_29_32
						for i_fr_29 := len(arr_go_fr_29_32) - 1; i_fr_29 >= 0; i_fr_29-- {
							acc_fr_29 := res_go_fr_29
							_ = acc_fr_29
							v_fr_29 := int64(arr_go_fr_29_32[i_fr_29])
							_ = v_fr_29
							concatArr_arg_30 := []int64{v_fr_29}
							concatArr_arg_31 := acc_fr_29
							res_go_fr_29 = func() []int64 {
								concatNat_l_32 := concatArr_arg_30
								concatNat_r_32 := concatArr_arg_31
								if len(concatNat_l_32) == 0 {
									return concatNat_r_32
								}
								if len(concatNat_r_32) == 0 {
									return concatNat_l_32
								}
								concatNat_out_32 := make([]int64, len(concatNat_l_32)+len(concatNat_r_32))
								copy(concatNat_out_32, concatNat_l_32)
								copy(concatNat_out_32[len(concatNat_l_32):], concatNat_r_32)
								return concatNat_out_32
							}()
						}
					} else {
						arr_go_fr_29 := gopurs_runtime.BorrowIntArray(arr_val_fr_29)
						_ = arr_go_fr_29
						for i_fr_29 := len(arr_go_fr_29) - 1; i_fr_29 >= 0; i_fr_29-- {
							acc_fr_29 := res_go_fr_29
							_ = acc_fr_29
							v_fr_29 := arr_go_fr_29[i_fr_29]
							_ = v_fr_29
							concatArr_arg_33 := []int64{v_fr_29}
							concatArr_arg_34 := acc_fr_29
							res_go_fr_29 = func() []int64 {
								concatNat_l_35 := concatArr_arg_33
								concatNat_r_35 := concatArr_arg_34
								if len(concatNat_l_35) == 0 {
									return concatNat_r_35
								}
								if len(concatNat_r_35) == 0 {
									return concatNat_l_35
								}
								concatNat_out_35 := make([]int64, len(concatNat_l_35)+len(concatNat_r_35))
								copy(concatNat_out_35, concatNat_l_35)
								copy(concatNat_out_35[len(concatNat_l_35):], concatNat_r_35)
								return concatNat_out_35
							}()
						}
					}
					return res_go_fr_29
				}()
				__t38 = func() []int64 {
					concatNat_l_37 := concatArr_arg_28
					concatNat_r_37 := concatArr_arg_36
					if len(concatNat_l_37) == 0 {
						return concatNat_r_37
					}
					if len(concatNat_r_37) == 0 {
						return concatNat_l_37
					}
					concatNat_out_37 := make([]int64, len(concatNat_l_37)+len(concatNat_r_37))
					copy(concatNat_out_37, concatNat_l_37)
					copy(concatNat_out_37[len(concatNat_l_37):], concatNat_r_37)
					return concatNat_out_37
				}()
				goto end_branch_38
			}
		}
		{
			__t38 = gopurs_runtime.Fail[[]int64]("Failed pattern match")
		}
	end_branch_38:
		arrayEq_arg_39 := __t38
		_ = arrayEq_arg_39
		arrayEq_arg_40 := expected_2
		_ = arrayEq_arg_40
		_unused39_7_20 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - foldr")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_39
			arrayEq_rightValue := arrayEq_arg_40
			arrayEq_left_41 := arrayEq_leftValue
			_ = arrayEq_left_41
			arrayEq_right_41 := arrayEq_rightValue
			_ = arrayEq_right_41
			return gopurs_runtime.EqualIntArray(arrayEq_left_41, arrayEq_right_41)
			return true
		}()), gopurs_runtime.Value{})
		_ = _unused39_7_20
		arrayEq_arg_42 := gopurs_runtime.Apply3(Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_derived_Foldable_24())), Get_Data_Monoid_monoidArray(), gopurs_runtime.Func(func(x_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.IntArray([]int64{x_8.IntVal})
		}), value_1)
		_ = arrayEq_arg_42
		arrayEq_arg_43 := expected_2
		_ = arrayEq_arg_43
		_unused51_8_41 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - foldMap")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_42
			arrayEq_rightValue := arrayEq_arg_43
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
		_ = _unused51_8_41
		seen_9_44 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		var Call_local_Main_visit_10_45 func(int64) gopurs_runtime.Value = func(x_10 int64) gopurs_runtime.Value {
			__local_var_11_46 := Data_Show_ShowIntImpl(x_10)
			refMod_ref_47 := seen_9_44
			return gopurs_runtime.Apply2(Call_Control_Monad_ap(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect())), gopurs_runtime.Apply2(Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect())), gopurs_runtime.Apply(Get_Data_Function_go__const(), gopurs_runtime.Func(func(x_12 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_12
			})), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_st_47 := gopurs_runtime.AsEffectRef(refMod_ref_47)
				refMod_st_47.Mu.Lock()
				refMod_cur_47 := refMod_st_47.Val
				concatArr_arg_48 := refMod_cur_47
				concatArr_arg_49 := []int64{x_10}
				refMod_st_47.Val = gopurs_runtime.IntArray(func() []int64 {
					concatNat_l_50 := gopurs_runtime.BorrowIntArray(concatArr_arg_48)
					concatNat_r_50 := concatArr_arg_49
					if len(concatNat_l_50) == 0 {
						return concatNat_r_50
					}
					if len(concatNat_r_50) == 0 {
						return concatNat_l_50
					}
					concatNat_out_50 := make([]int64, len(concatNat_l_50)+len(concatNat_r_50))
					copy(concatNat_out_50, concatNat_l_50)
					copy(concatNat_out_50[len(concatNat_l_50):], concatNat_r_50)
					return concatNat_out_50
				}())
				refMod_val_47 := gopurs_runtime.Value{}
				refMod_st_47.Mu.Unlock()
				return refMod_val_47
			})), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Str(__local_var_11_46)
			}))
		}
		_ = Call_local_Main_visit_10_45
		var visit_10_45 gopurs_runtime.Value
		_ = visit_10_45
		visit_10_45 = gopurs_runtime.Func(func(x_10_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_local_Main_visit_10_45(x_10_loop_val.IntVal)
		})
		traversed_11_51 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Data_Traversable_traverse(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main_derived_Traversable_25())), gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()))}, visit_10_45, value_1), gopurs_runtime.Value{})
		_unused82_12_52 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - traverse")), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_derived_Eq_26(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), traversed_11_51, mapped_3).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused82_12_52
		refRd_st_54 := gopurs_runtime.AsEffectRef(seen_9_44)
		refRd_st_54.Mu.Lock()
		refRd_val_54 := refRd_st_54.Val
		refRd_st_54.Mu.Unlock()
		visited_13_53 := refRd_val_54
		arrayEq_arg_56 := visited_13_53
		_ = arrayEq_arg_56
		arrayEq_arg_57 := expected_2
		_ = arrayEq_arg_57
		_unused94_14_55 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - traverse order")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_56
			arrayEq_rightValue := arrayEq_arg_57
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
		_ = _unused94_14_55
		refWr_st_59 := gopurs_runtime.AsEffectRef(seen_9_44)
		refWr_st_59.Mu.Lock()
		refWr_st_59.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_59.Mu.Unlock()
		sequenced_16_60 := gopurs_runtime.Apply3(Call_Data_Traversable_sequence(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main_derived_Traversable_25())), gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()))}, gopurs_runtime.Apply2(Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_derived_Functor_23())), visit_10_45, value_1), gopurs_runtime.Value{})
		_unused117_17_61 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - sequence")), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_derived_Eq_26(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq"), sequenced_16_60, mapped_3).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused117_17_61
		refRd_st_63 := gopurs_runtime.AsEffectRef(seen_9_44)
		refRd_st_63.Mu.Lock()
		refRd_val_63 := refRd_st_63.Val
		refRd_st_63.Mu.Unlock()
		sequencedOrder_18_62 := refRd_val_63
		arrayEq_arg_64 := sequencedOrder_18_62
		_ = arrayEq_arg_64
		arrayEq_arg_65 := expected_2
		_ = arrayEq_arg_65
		return gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - sequence order")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_64
			arrayEq_rightValue := arrayEq_arg_65
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
	})
}
